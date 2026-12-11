package service

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"time"

	"link-like-lovelive/internal/dto"
	"link-like-lovelive/internal/enums"
	"link-like-lovelive/internal/gamedata"
	"link-like-lovelive/internal/userdata"
)

// School idol stage skill levels (the client's TPopupTrainingLimitBreak):
// 10 at most, one more for each limit break, up to 14.
const (
	cardDefaultSkillLevelMax = 10
	cardSkillLevelMaxCap     = 14

	// Skill types of a skill level up (the client's
	// LevelUpTargetSkillType).
	cardSkillSpecialAppeal = 1
	cardSkillSkill         = 2
)

// cardSkillLevelMax is the highest school idol stage skill level of owned.
func cardSkillLevelMax(owned userdata.Card) int {
	return min(cardDefaultSkillLevelMax+owned.LimitBreakTimes, cardSkillLevelMaxCap)
}

// cardSkillLevel is owned's level of skill skillType (1 when unsaved).
func cardSkillLevel(owned userdata.Card, skillType int) int {
	if skillType == cardSkillSpecialAppeal {
		return max(owned.SpecialAppealLevel, 1)
	}
	return max(owned.SkillLevel, 1)
}

// requiredItem is a step's items as the client lists them (three at
// most).
func requiredItem(costs []gamedata.ItemCost) dto.RequiredItem {
	var r dto.RequiredItem
	slots := []struct{ id, num *int }{{&r.CostItemID1, &r.CostNum1}, {&r.CostItemID2, &r.CostNum2}, {&r.CostItemID3, &r.CostNum3}}
	for i, c := range costs {
		if i >= len(slots) {
			break
		}
		*slots[i].id, *slots[i].num = c.ItemID, c.Num
	}
	return r
}

// growthSteps is the cost of each step of a card growth with what u owns
// of their items: how many steps in a row u can pay for, the items u owns
// and each step's items.
type growthSteps struct {
	owned    map[int]int64
	order    []int
	steps    [][]gamedata.ItemCost
	payable  int
	required []dto.RequiredItem
}

// growth works out steps (each step's items) against u's items.
func (s *CardService) growth(u *userdata.User, steps [][]gamedata.ItemCost) (*growthSteps, error) {
	g := &growthSteps{owned: map[int]int64{}, steps: steps, required: []dto.RequiredItem{}}
	for _, step := range steps {
		for _, c := range step {
			if _, seen := g.owned[c.ItemID]; seen {
				continue
			}
			n, err := itemCount(s.users, u, c.ItemID)
			if err != nil {
				return nil, err
			}
			g.owned[c.ItemID] = n
			g.order = append(g.order, c.ItemID)
		}
	}
	spent := map[int]int64{}
	paying := true
	for _, step := range steps {
		g.required = append(g.required, requiredItem(step))
		for _, c := range step {
			spent[c.ItemID] += int64(c.Num)
			if spent[c.ItemID] > g.owned[c.ItemID] {
				paying = false
			}
		}
		if paying {
			g.payable++
		}
	}
	return g, nil
}

// userItems is the items of g as the client lists them.
func (g *growthSteps) userItems() []dto.UserTrainingItem {
	out := []dto.UserTrainingItem{}
	for _, id := range g.order {
		out = append(out, dto.UserTrainingItem{ItemID: id, OwnNum: g.owned[id]})
	}
	return out
}

// costOf is the items of the first n steps of steps, item id to count.
func costOf(steps [][]gamedata.ItemCost, n int) map[int]int64 {
	out := map[int]int64{}
	for _, step := range steps[:n] {
		for _, c := range step {
			out[c.ItemID] += int64(c.Num)
		}
	}
	return out
}

// skillSteps is the items of each school idol stage skill level up of
// card (skill skillType) from level from to the highest it has a cost
// for, at most to.
func (s *CardService) skillSteps(card *gamedata.CardDatasRecord, skillType, from, to int) [][]gamedata.ItemCost {
	var out [][]gamedata.ItemCost
	for lv := from; lv < to; lv++ {
		costs, ok := s.store.CardSkillLevelUpCost(card.CardSeriesID, skillType, lv)
		if !ok {
			break
		}
		out = append(out, costs)
	}
	return out
}

func checkSkillType(t int) error {
	if t != cardSkillSpecialAppeal && t != cardSkillSkill {
		return fmt.Errorf("bad skill_type %d: %w", t, ErrBadRequest)
	}
	return nil
}

// CheckSkillLevelUp tells how far a card's special appeal or skill can go
// (its max skill level, 10 plus its limit breaks, whatever u's items pay
// for, as the official server sent 10 to a player without the items) and
// each level's items (cardskilllevelupmaterials.tsv). It is possible when
// u's items pay for at least the next level.
func (s *CardService) CheckSkillLevelUp(u *userdata.User, req *dto.CheckSkillLevelUpRequest) (dto.CheckSkillLevelUpResponse, error) {
	if err := checkSkillType(req.SkillType); err != nil {
		return dto.CheckSkillLevelUpResponse{}, err
	}
	owned, card, err := s.ownedCard(u, req.DCardDatasID)
	if err != nil {
		return dto.CheckSkillLevelUpResponse{}, err
	}
	cur := cardSkillLevel(owned, req.SkillType)
	g, err := s.growth(u, s.skillSteps(card, req.SkillType, cur, cardSkillLevelMax(owned)))
	if err != nil {
		return dto.CheckSkillLevelUpResponse{}, err
	}
	return dto.CheckSkillLevelUpResponse{
		IsPossible:         g.payable > 0,
		CurrentSkillLevel:  int64(cur),
		SelectableMaxLevel: int64(cardSkillLevelMax(owned)),
		UserItemList:       g.userItems(),
		RequiredItemList:   g.required,
	}, nil
}

// SkillLevelUp raises a card's special appeal or skill to skill_level,
// spending each level's items. The levels gained count for the skill level
// up missions.
func (s *CardService) SkillLevelUp(u *userdata.User, req *dto.SkillLevelUpRequest) (dto.SkillLevelUpResponse, error) {
	if err := checkSkillType(req.SkillType); err != nil {
		return dto.SkillLevelUpResponse{}, err
	}
	owned, card, err := s.ownedCard(u, req.DCardDatasID)
	if err != nil {
		return dto.SkillLevelUpResponse{}, err
	}
	cur, top := cardSkillLevel(owned, req.SkillType), cardSkillLevelMax(owned)
	to := req.SkillLevel
	if to <= int64(cur) || to > int64(top) {
		return dto.SkillLevelUpResponse{}, fmt.Errorf("card %q: skill %d level %d -> %d (max %d): %w", req.DCardDatasID, req.SkillType, cur, to, top, ErrBadRequest)
	}
	steps := s.skillSteps(card, req.SkillType, cur, int(to))
	if len(steps) != int(to)-cur {
		return dto.SkillLevelUpResponse{}, fmt.Errorf("card %q: no cost to raise skill %d to %d: %w", req.DCardDatasID, req.SkillType, to, ErrBadRequest)
	}
	err = s.users.SetCardSkillLevel(u.ID, owned.CardDatasID, req.SkillType, cur, int(to), costOf(steps, len(steps)))
	if errors.Is(err, userdata.ErrNotEnough) {
		return dto.SkillLevelUpResponse{}, fmt.Errorf("card %q: %v: %w", req.DCardDatasID, err, ErrBadRequest)
	}
	if err != nil {
		return dto.SkillLevelUpResponse{}, err
	}
	if err := addMissionProgress(s.store, s.users, u, enums.MissionConditionTotalSkillLevelUp, to-int64(cur)); err != nil {
		return dto.SkillLevelUpResponse{}, err
	}
	if err := awardStickers(s.store, s.users, u, time.Now()); err != nil {
		return dto.SkillLevelUpResponse{}, err
	}
	return dto.SkillLevelUpResponse{Result: true}, nil
}

// limitBreakSteps is the items of each limit break of card from from to
// the most it has a cost for.
func (s *CardService) limitBreakSteps(card *gamedata.CardDatasRecord, from int) [][]gamedata.ItemCost {
	var out [][]gamedata.ItemCost
	for t := from + 1; t <= cardMaxLimitBreakTimes; t++ {
		costs, ok := s.store.CardLimitBreakCost(card.CardSeriesID, t)
		if !ok {
			break
		}
		out = append(out, costs)
	}
	return out
}

// CheckLimitBreak tells how many limit breaks u can give a card: up to 4
// and as far as u's materials pay for (cardlimitbreakmaterials.tsv), with
// each one's items.
func (s *CardService) CheckLimitBreak(u *userdata.User, req *dto.CardIDRequest) (dto.CheckLimitBreakResponse, error) {
	owned, card, err := s.ownedCard(u, req.DCardDatasID)
	if err != nil {
		return dto.CheckLimitBreakResponse{}, err
	}
	g, err := s.growth(u, s.limitBreakSteps(card, owned.LimitBreakTimes))
	if err != nil {
		return dto.CheckLimitBreakResponse{}, err
	}
	// Opening the limit break (解放) screen counts for its beginner mission.
	if err := countMission(s.store, s.users, u, enums.MissionConditionMemberReleaseScreen); err != nil {
		return dto.CheckLimitBreakResponse{}, err
	}
	return dto.CheckLimitBreakResponse{
		IsPossible:                g.payable > 0,
		CurrentLimitBreakTimes:    int64(owned.LimitBreakTimes),
		SelectableLimitBreakTimes: int64(owned.LimitBreakTimes + g.payable),
		UserItemList:              g.userItems(),
		RequiredItemList:          g.required,
	}, nil
}

// LimitBreak limit breaks a card to limit_break_step times (what the
// client sends is the new count), spending each one's materials. Each
// limit break raises the card's max skill level by one and grants its
// fan points.
func (s *CardService) LimitBreak(u *userdata.User, req *dto.LimitBreakRequest) (dto.LimitBreakResponse, error) {
	owned, card, err := s.ownedCard(u, req.DCardDatasID)
	if err != nil {
		return dto.LimitBreakResponse{}, err
	}
	cur, to := owned.LimitBreakTimes, req.LimitBreakStep
	if to <= int64(cur) || to > cardMaxLimitBreakTimes {
		return dto.LimitBreakResponse{}, fmt.Errorf("card %q: limit break %d -> %d: %w", req.DCardDatasID, cur, to, ErrBadRequest)
	}
	steps := s.limitBreakSteps(card, cur)
	n := int(to) - cur
	if len(steps) < n {
		return dto.LimitBreakResponse{}, fmt.Errorf("card %q: no cost to limit break to %d: %w", req.DCardDatasID, to, ErrBadRequest)
	}
	err = s.users.LimitBreakCard(u.ID, owned.CardDatasID, cur, int(to), costOf(steps, n))
	if errors.Is(err, userdata.ErrNotEnough) {
		return dto.LimitBreakResponse{}, fmt.Errorf("card %q: %v: %w", req.DCardDatasID, err, ErrBadRequest)
	}
	if err != nil {
		return dto.LimitBreakResponse{}, err
	}
	if slices.Contains(s.fan.Characters(), card.CharactersID) {
		for t := cur + 1; t <= int(to); t++ {
			if pt := s.store.LimitBreakFanPoint(card, t); pt > 0 {
				if err := s.fan.AddPoint(u, card.CharactersID, enums.FanlevelPointEarnTypeLimitBreak, pt, card.Name); err != nil {
					return dto.LimitBreakResponse{}, err
				}
			}
		}
	}
	return dto.LimitBreakResponse{Result: true}, nil
}

// CheckEvolution tells whether u can evolve a card (特訓): it has a next
// stage, u has the member fan level it needs and the items
// (cardevolutionmaterials.tsv); with the next stage's max style level.
func (s *CardService) CheckEvolution(u *userdata.User, req *dto.CardIDRequest) (dto.CheckEvolutionResponse, error) {
	_, card, err := s.ownedCard(u, req.DCardDatasID)
	if err != nil {
		return dto.CheckEvolutionResponse{}, err
	}
	out := dto.CheckEvolutionResponse{
		UserItemList:      []dto.UserTrainingItem{},
		RequiredItemList:  []dto.RequiredItem{},
		NextMaxStyleLevel: int64(s.store.CardMaxStyleLevel(card)),
	}
	next, requiredFanLv := s.store.NextEvolution(card)
	if next == nil {
		return out, nil
	}
	out.NextMaxStyleLevel = int64(s.store.CardMaxStyleLevel(next))
	mat, ok := s.store.CardEvolutionMaterials.Get(next.ID)
	if !ok {
		return out, nil
	}
	costs := mat.Costs()
	var step []gamedata.ItemCost
	for _, c := range [...]struct {
		id  int
		num int64
	}{{mat.CostItemsID1, mat.CostNum1}, {mat.CostItemsID2, mat.CostNum2}, {mat.CostItemsID3, mat.CostNum3}} {
		if c.id != 0 && c.num > 0 {
			step = append(step, gamedata.ItemCost{ItemID: c.id, Num: int(c.num)})
		}
	}
	g, err := s.growth(u, [][]gamedata.ItemCost{step})
	if err != nil {
		return dto.CheckEvolutionResponse{}, err
	}
	out.UserItemList, out.RequiredItemList = g.userItems(), g.required
	fans, _, err := s.fan.Levels(u)
	if err != nil {
		return dto.CheckEvolutionResponse{}, err
	}
	enough := true
	for _, id := range slices.Sorted(maps.Keys(costs)) {
		enough = enough && g.owned[id] >= costs[id]
	}
	out.IsPossible = enough && fanOf(fans, card.CharactersID).MemberLevel >= requiredFanLv
	return out, nil
}

// GetDetailRental is a rental card's parameters and character bonus (with
// u's fan levels).
func (s *CardService) GetDetailRental(u *userdata.User, req *dto.GetDetailRentalRequest) (dto.GetDetailRentalResponse, error) {
	r := s.store.RentalCards[req.RentalCardDatasID]
	if r == nil {
		return dto.GetDetailRentalResponse{}, fmt.Errorf("no rental card %d: %w", req.RentalCardDatasID, ErrBadRequest)
	}
	card := s.store.CardData(r.CardDatasID)
	if card == nil {
		return dto.GetDetailRentalResponse{}, fmt.Errorf("rental card %d: no card %d: %w", r.ID, r.CardDatasID, ErrBadRequest)
	}
	fans, _, err := s.fan.Levels(u)
	if err != nil {
		return dto.GetDetailRentalResponse{}, err
	}
	data := userCardData(s.store, card, rentalCard(r), fanOf(fans, card.CharactersID))
	return dto.GetDetailRentalResponse{RentalCardData: dto.RentalCardData{
		RentalCardDatasID: r.ID, CardParameters: data.CardParameters, CharacterBonus: data.CharacterBonus,
	}}, nil
}

// rentalCard is rental card r as an owned card.
func rentalCard(r *gamedata.RentalCardDatasRecord) userdata.Card {
	return userdata.Card{
		CardDatasID: r.CardDatasID, StyleLevel: r.StyleLevel, LimitBreakTimes: r.LimitBreakLevel,
		SpecialAppealLevel: r.SpecialAppealLevel, SkillLevel: r.SkillLevel,
	}
}
