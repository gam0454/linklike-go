package service

import (
	"errors"
	"fmt"
	"log"
	"slices"
	"strconv"
	"time"

	"link-like-lovelive/internal/dto"
	"link-like-lovelive/internal/enums"
	"link-like-lovelive/internal/gamedata"
	"link-like-lovelive/internal/userdata"
)

type CardService struct {
	store *gamedata.Store
	users userdata.Store
	fan   *FanLevelService
}

func NewCardService(store *gamedata.Store, users userdata.Store, fan *FanLevelService) *CardService {
	return &CardService{store: store, users: users, fan: fan}
}

func (s *CardService) GetList(u *userdata.User, req *dto.CardGetListRequest) (dto.CardGetListResponse, error) {
	fans, _, err := s.fan.Levels(u)
	if err != nil {
		return dto.CardGetListResponse{}, err
	}
	list, err := ownedCardData(s.store, s.users, u, fans)
	if err != nil {
		return dto.CardGetListResponse{}, err
	}
	return dto.CardGetListResponse{UserCardDataList: list}, nil
}

// ownedCardData is the card data of every card u owns.
func ownedCardData(store *gamedata.Store, users userdata.Store, u *userdata.User, fans map[int]CharacterFan) ([]dto.UserCardData, error) {
	owned, err := memberCards(store, users, u)
	if err != nil {
		return nil, err
	}
	list := make([]dto.UserCardData, 0, len(owned))
	for _, c := range owned {
		card := store.CardData(c.CardDatasID)
		if card == nil {
			log.Printf("user %d owns card %d which is not in masterdata; skipped", u.ID, c.CardDatasID)
			continue
		}
		list = append(list, userCardData(store, card, c, fanOf(fans, card.CharactersID)))
	}
	return list, nil
}

// withoutMasteryLists clears the music mastery bonus list of every card in
// list: deck/get_list, get_live_setting, rhythm_game/home and the friend
// cards send it as null on the official server (card/get_list sends it).
func withoutMasteryLists(list []dto.UserCardData) []dto.UserCardData {
	for i := range list {
		list[i].CharacterBonus.MusicMasteryBonusList = nil
	}
	return list
}

const (
	cardMaxLimitBreakTimes = 4
	cardMaxAbilityLevel    = 1
)

// userCardData combines the master card with the player's copy of it and the
// player's fan levels with the card's character.
func userCardData(store *gamedata.Store, card *gamedata.CardDatasRecord, owned userdata.Card, fan CharacterFan) dto.UserCardData {
	maxStyle := store.CardMaxStyleLevel(card)
	params := store.CardParameters(card, owned.StyleLevel)
	next, requiredFanLv := store.NextEvolution(card)
	// The character's generation (characters.tsv): 100 for unit characters
	// such as 1053, as officially.
	generation := card.CharactersID / 10
	if ch := store.Character(card.CharactersID); ch != nil {
		generation = ch.GenerationsID
	}

	// carddatas.tsv: special_appeal_series_id (type 1), skill_series_id
	// (type 2) and, from SR up, the ability series in the column the record
	// calls AttributeID (type 3). Cards without a special appeal (unit
	// cards such as B.G.P. 撮影係) list none, as officially; the client
	// hangs on a series 0.
	var skills []dto.SkillData
	if card.SpecialAppealSeriesID != 0 {
		skills = append(skills, dto.SkillData{SkillType: enums.SkillTypeSpecialAppeal, CardSkillSeriesID: card.SpecialAppealSeriesID, SkillLevel: int64(cardSkillLevel(owned, cardSkillSpecialAppeal)), MaxSkillLevel: int64(cardSkillLevelMax(owned))})
	}
	skills = append(skills, dto.SkillData{SkillType: enums.SkillTypeSkill, CardSkillSeriesID: card.SkillSeriesID, SkillLevel: int64(cardSkillLevel(owned, cardSkillSkill)), MaxSkillLevel: int64(cardSkillLevelMax(owned))})
	if card.AttributeID != 0 {
		skills = append(skills, dto.SkillData{SkillType: enums.SkillTypeAbility, CardSkillSeriesID: card.AttributeID, SkillLevel: 1, MaxSkillLevel: cardMaxAbilityLevel})
	}

	return dto.UserCardData{
		DCardDatasID:       owned.ID,
		CardDatasID:        card.ID,
		CardName:           card.Name,
		StyleLevel:         int64(owned.StyleLevel),
		MaxStyleLevel:      int64(maxStyle),
		LimitBreakTimes:    int64(owned.LimitBreakTimes),
		MaxLimitBreakTimes: cardMaxLimitBreakTimes,
		CardParameters: dto.CardParameters{
			Smile:     int64(params.Smile),
			Pure:      int64(params.Pure),
			Cool:      int64(params.Cool),
			Mental:    int64(params.Mental),
			BeatPoint: int64(card.BeatPoint),
		},
		SkillList:        skills,
		CharacterID:      card.CharactersID,
		GenerationsID:    generation,
		SeriesType:       0,
		CardSortOrder:    0,
		CharacterBonus:   characterBonus(card.CharactersID, fan),
		IsEvolvePossible: next != nil && fan.MemberLevel >= requiredFanLv,
		IsEvolveMax:      next == nil,
		MemberFanLevel:   int64(fan.MemberLevel),
		IsLimitBreak:     owned.LimitBreakTimes < cardMaxLimitBreakTimes,
		IsStyleLevelUp:   false,
		RhythmGameSkillList: []dto.RhythmGameSkillData{
			{RhythmGameSkillType: enums.RhythmGameSkillTypeCenterSkill, SkillLevel: int64(max(owned.CenterSkillLevel, 1))},
			{RhythmGameSkillType: enums.RhythmGameSkillTypeNormalSkill, SkillLevel: int64(max(owned.RhythmGameSkillLevel, 1))},
		},
	}
}

// stylePointItemID is スタイルPt. (items.tsv), spent on style level ups.
const stylePointItemID = 3004000

// CheckStyleLevelUp tells how far u can raise a card's style level: up to
// the card's max style level (rarity and evolutions) and as far as u's
// Style Pt. pays for (cardlevels.tsv).
func (s *CardService) CheckStyleLevelUp(u *userdata.User, req *dto.CheckStyleLevelUpRequest) (dto.CheckStyleLevelUpResponse, error) {
	owned, card, err := s.ownedCard(u, req.DCardDatasID)
	if err != nil {
		return dto.CheckStyleLevelUpResponse{}, err
	}
	points, err := itemCount(s.users, u, stylePointItemID)
	if err != nil {
		return dto.CheckStyleLevelUpResponse{}, err
	}

	maxStyle := s.store.CardMaxStyleLevel(card)
	cur := owned.StyleLevel
	spent, _ := s.store.StyleLevelTotalExp(card.Rarity, cur)
	selectable := cur
	for lv := cur + 1; lv <= maxStyle; lv++ {
		total, ok := s.store.StyleLevelTotalExp(card.Rarity, lv)
		if !ok || total-spent > points {
			break
		}
		selectable = lv
	}
	return dto.CheckStyleLevelUpResponse{
		IsPossible:         selectable > cur,
		CurrentStyleLevel:  int64(cur),
		SelectableMaxLevel: int64(selectable),
		StylePoint:         points,
	}, nil
}

// StyleLevelUp raises a card's style level to style_level, spending the
// Style Pt. it costs (cardlevels.tsv). The level must be above the current
// one and within the card's max style level; the levels gained count for
// the style level missions.
func (s *CardService) StyleLevelUp(u *userdata.User, req *dto.StyleLevelUpRequest) (dto.StyleLevelUpResponse, error) {
	owned, card, err := s.ownedCard(u, req.DCardDatasID)
	if err != nil {
		return dto.StyleLevelUpResponse{}, err
	}
	maxStyle := s.store.CardMaxStyleLevel(card)
	cur, to := owned.StyleLevel, req.StyleLevel
	if to <= int64(cur) || to > int64(maxStyle) {
		return dto.StyleLevelUpResponse{}, fmt.Errorf("card %q: style level %d -> %d (max %d): %w", req.DCardDatasID, cur, to, maxStyle, ErrBadRequest)
	}
	spent, okCur := s.store.StyleLevelTotalExp(card.Rarity, cur)
	total, okTo := s.store.StyleLevelTotalExp(card.Rarity, int(to))
	if !okCur || !okTo {
		return dto.StyleLevelUpResponse{}, fmt.Errorf("card %q: no style level cost for rarity %d: %w", req.DCardDatasID, card.Rarity, ErrBadRequest)
	}
	err = s.users.SetStyleLevel(u.ID, owned.CardDatasID, cur, int(to), stylePointItemID, total-spent)
	if errors.Is(err, userdata.ErrNotEnough) {
		return dto.StyleLevelUpResponse{}, fmt.Errorf("card %q: %v: %w", req.DCardDatasID, err, ErrBadRequest)
	}
	if err != nil {
		return dto.StyleLevelUpResponse{}, err
	}
	if err := addMissionProgress(s.store, s.users, u, enums.MissionConditionTotalStyleLevel, to-int64(cur)); err != nil {
		return dto.StyleLevelUpResponse{}, err
	}
	if err := raiseMissionProgress(s.store, s.users, u, enums.MissionConditionMaxStyleLevel, to); err != nil {
		return dto.StyleLevelUpResponse{}, err
	}
	return dto.StyleLevelUpResponse{Result: true}, nil
}

// RhythmGameSkillLevelUp raises a card's center skill or skill to
// skill_level, spending the items it costs (rhythmgameskilllvupitems.tsv
// with the card's level up item series). The level must be above the
// current one and have a cost row for every step; the levels gained count
// for the skill level up missions.
func (s *CardService) RhythmGameSkillLevelUp(u *userdata.User, req *dto.RhythmGameSkillLevelUpRequest) (dto.RhythmGameSkillLevelUpResponse, error) {
	owned, card, err := s.ownedCard(u, req.DCardDatasID)
	if err != nil {
		return dto.RhythmGameSkillLevelUpResponse{}, err
	}
	var cur, series int
	switch req.RhythmGameSkillType {
	case enums.LevelUpTargetRhythmGameSkillTypeCenterSkill:
		cur, series = max(owned.CenterSkillLevel, 1), card.CenterSkillLvUpItemID
	case enums.LevelUpTargetRhythmGameSkillTypeRhythmGameSkill:
		cur, series = max(owned.RhythmGameSkillLevel, 1), card.RhythmGameSkillLvUpItemID
	default:
		return dto.RhythmGameSkillLevelUpResponse{}, fmt.Errorf("bad rhythm_game_skill_type %d: %w", req.RhythmGameSkillType, ErrBadRequest)
	}
	to := req.SkillLevel
	if to <= int64(cur) {
		return dto.RhythmGameSkillLevelUpResponse{}, fmt.Errorf("card %q: skill level %d -> %d: %w", req.DCardDatasID, cur, to, ErrBadRequest)
	}
	costs, ok := s.store.SkillLvUpCost(series, cur, int(to))
	if !ok {
		return dto.RhythmGameSkillLevelUpResponse{}, fmt.Errorf("card %q: no cost to raise skill %d from %d to %d: %w", req.DCardDatasID, req.RhythmGameSkillType, cur, to, ErrBadRequest)
	}
	err = s.users.SetSkillLevel(u.ID, owned.CardDatasID, int(req.RhythmGameSkillType), cur, int(to), costs)
	if errors.Is(err, userdata.ErrNotEnough) {
		return dto.RhythmGameSkillLevelUpResponse{}, fmt.Errorf("card %q: %v: %w", req.DCardDatasID, err, ErrBadRequest)
	}
	if err != nil {
		return dto.RhythmGameSkillLevelUpResponse{}, err
	}
	if err := addMissionProgress(s.store, s.users, u, enums.MissionConditionTotalSkillLevelUp, to-int64(cur)); err != nil {
		return dto.RhythmGameSkillLevelUpResponse{}, err
	}
	return dto.RhythmGameSkillLevelUpResponse{Result: true}, nil
}

// Evolution turns a card into its series' next stage (特訓), spending the
// items cardevolutionmaterials.tsv lists for that stage; stages 3 and 4
// need a member fan level with the character. The card keeps its id,
// levels and limit breaks, and stays in its decks and friend card slots.
// It grants the stage's fan points and counts for the evolution missions.
func (s *CardService) Evolution(u *userdata.User, req *dto.EvolutionRequest) (dto.EvolutionResponse, error) {
	owned, card, err := s.ownedCard(u, req.DCardDatasID)
	if err != nil {
		return dto.EvolutionResponse{}, err
	}
	next, requiredFanLv := s.store.NextEvolution(card)
	if next == nil {
		return dto.EvolutionResponse{}, fmt.Errorf("card %d has no next stage: %w", card.ID, ErrBadRequest)
	}
	if requiredFanLv > 0 {
		fans, _, err := s.fan.Levels(u)
		if err != nil {
			return dto.EvolutionResponse{}, err
		}
		if lv := fanOf(fans, card.CharactersID).MemberLevel; lv < requiredFanLv {
			return dto.EvolutionResponse{}, fmt.Errorf("card %d: member fan level %d < %d: %w", card.ID, lv, requiredFanLv, ErrBadRequest)
		}
	}
	mat, ok := s.store.CardEvolutionMaterials.Get(next.ID)
	if !ok {
		return dto.EvolutionResponse{}, fmt.Errorf("card %d: no evolution materials: %w", next.ID, ErrBadRequest)
	}
	err = s.users.EvolveCard(u.ID, owned.CardDatasID, next.ID, mat.Costs())
	if errors.Is(err, userdata.ErrNotEnough) {
		return dto.EvolutionResponse{}, fmt.Errorf("card %d: %v: %w", card.ID, err, ErrBadRequest)
	}
	if err != nil {
		return dto.EvolutionResponse{}, err
	}
	if pt := s.store.EvolutionFanPoint(next); pt > 0 && slices.Contains(s.fan.Characters(), next.CharactersID) {
		if err := s.fan.AddPoint(u, next.CharactersID, enums.FanlevelPointEarnTypeEvolution, pt, next.Name); err != nil {
			return dto.EvolutionResponse{}, err
		}
	}
	if err := countMission(s.store, s.users, u, enums.MissionConditionTotalEvolution); err != nil {
		return dto.EvolutionResponse{}, err
	}
	return dto.EvolutionResponse{Result: true}, nil
}

// GetDetail is the card data of one card u owns, as in GetList.
func (s *CardService) GetDetail(u *userdata.User, req *dto.GetDetailRequest) (dto.GetDetailResponse, error) {
	owned, card, err := s.ownedCard(u, req.DCardDatasID)
	if err != nil {
		return dto.GetDetailResponse{}, err
	}
	fans, _, err := s.fan.Levels(u)
	if err != nil {
		return dto.GetDetailResponse{}, err
	}
	return dto.GetDetailResponse{UserCardData: userCardData(s.store, card, owned, fanOf(fans, card.CharactersID))}, nil
}

// ownedCard finds u's card by its d_card_datas_id; ErrBadRequest if u does
// not own it.
func (s *CardService) ownedCard(u *userdata.User, dCardDatasID string) (userdata.Card, *gamedata.CardDatasRecord, error) {
	return findOwnedCard(s.store, s.users, u, dCardDatasID)
}

// findOwnedCard finds u's card by its d_card_datas_id; ErrBadRequest if u
// does not own it.
func findOwnedCard(store *gamedata.Store, users userdata.Store, u *userdata.User, dCardDatasID string) (userdata.Card, *gamedata.CardDatasRecord, error) {
	cards, err := memberCards(store, users, u)
	if err != nil {
		return userdata.Card{}, nil, err
	}
	if c, ok := matchOwnedCard(cards, dCardDatasID); ok {
		if card := store.CardData(c.CardDatasID); card != nil {
			return c, card, nil
		}
	}
	return userdata.Card{}, nil, fmt.Errorf("user %d does not own card %q: %w", u.ID, dCardDatasID, ErrBadRequest)
}

// memberCards is u's cards without the ones that are not in the masterdata.
func memberCards(store *gamedata.Store, users userdata.Store, u *userdata.User) ([]userdata.Card, error) {
	cards, err := users.Cards(u.ID)
	if err != nil {
		return nil, err
	}
	out := cards[:0]
	for _, c := range cards {
		if card := store.CardData(c.CardDatasID); card != nil {
			out = append(out, c)
		}
	}
	return out, nil
}

// matchOwnedCard finds the card whose d_card_datas_id is id. A client that
// still holds the ids of the old server (the card_datas id as text) is
// matched by card_datas id.
func matchOwnedCard(cards []userdata.Card, id string) (userdata.Card, bool) {
	for _, c := range cards {
		if c.ID == id {
			return c, true
		}
	}
	if n, err := strconv.Atoi(id); err == nil {
		for _, c := range cards {
			if c.CardDatasID == n {
				return c, true
			}
		}
	}
	return userdata.Card{}, false
}

// itemCount is how many of itemID u holds (unexpired stacks).
func itemCount(users userdata.Store, u *userdata.User, itemID int) (int64, error) {
	items, err := users.Items(u.ID)
	if err != nil {
		return 0, err
	}
	now := time.Now()
	var n int64
	for _, it := range items {
		if it.ItemID == itemID && (it.LimitDateTime == nil || it.LimitDateTime.After(now)) {
			n += int64(it.Num)
		}
	}
	return n, nil
}

// NotifyAutoDeck records that u used the recommended deck (おすすめ編成),
// counting the missions on it. The response has no body fields.
func (s *CardService) NotifyAutoDeck(u *userdata.User) (*dto.Empty, error) {
	if err := countMission(s.store, s.users, u, enums.MissionConditionUsingAutoOrganization); err != nil {
		return nil, err
	}
	return nil, nil
}
