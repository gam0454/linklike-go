package service

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"sort"
	"time"

	"link-like-lovelive/internal/dto"
	"link-like-lovelive/internal/gamedata"
	"link-like-lovelive/internal/userdata"
)

// Dream lives (ドリームライブ): each member's series of five stages. Clearing
// a stage spends its 300 dream items (ユメノカケラ and so on) and readies its
// card: dream/set_card then gives the series' DR card (first stage) or a
// limit break of it (the others). A failed live costs nothing.
//
// dreamlivereleaseconditions.tsv condition types: 1 the stage before got
// its card; 3 and 5 holding that many of the stage's item; 6 a grade
// (gradedatas.tsv grade_num); 8 owning a card of that card series; a
// character id: that member's fan level.
const (
	dreamCondStageClear   = 1
	dreamCondItem         = 3
	dreamCondUseItem      = 5
	dreamCondGrade        = 6
	dreamCondCardSeries   = 8
	dreamCondCharacterMin = 1000

	// dreamCardSeriesOffset is a dream series id less its DR card's
	// card series id (61031801 -> 1031801).
	dreamCardSeriesOffset = 60000000
)

// dreamState is what u's dream lives depend on.
type dreamState struct {
	s       *QuestService
	learned map[int]bool
	fans    map[int]CharacterFan
	items   map[int]int64
	cards   map[int]userdata.Card // by card series
	got     map[int]bool          // stages whose card u got
	grade   int                   // u's grade num
	stages  map[int]userdata.QuestStage
}

func (s *QuestService) dreamState(u *userdata.User, now time.Time) (*dreamState, error) {
	d := &dreamState{s: s, items: map[int]int64{}, cards: map[int]userdata.Card{}}
	var err error
	if d.learned, err = s.musicsLearned(u); err != nil {
		return nil, err
	}
	if d.fans, _, err = s.fan.Levels(u); err != nil {
		return nil, err
	}
	items, err := s.users.Items(u.ID)
	if err != nil {
		return nil, err
	}
	for _, it := range items {
		if it.LimitDateTime == nil || it.LimitDateTime.After(now) {
			d.items[it.ItemID] += int64(it.Num)
		}
	}
	cards, err := s.users.Cards(u.ID)
	if err != nil {
		return nil, err
	}
	for _, c := range cards {
		if rec := s.store.CardData(c.CardDatasID); rec != nil {
			d.cards[rec.CardSeriesID] = c
		}
	}
	if d.got, err = s.users.DreamCards(u.ID); err != nil {
		return nil, err
	}
	if d.stages, err = s.users.QuestStages(u.ID, questTypeDream); err != nil {
		return nil, err
	}
	if d.grade, err = s.userGradeNum(u); err != nil {
		return nil, err
	}
	return d, nil
}

// ready tells whether stage st is cleared and waits for its card.
func (d *dreamState) ready(st *gamedata.DreamQuestStagesRecord) bool {
	return d.stages[st.ID].ClearStatus > 0 && !d.got[st.ID]
}

// current is the stages of series seriesID and the index of the one u is
// on (the first whose card u has not got; the last when u got all).
func (d *dreamState) current(seriesID int) ([]*gamedata.DreamQuestStagesRecord, int, bool) {
	stages := d.s.store.DreamSeriesStages(seriesID)
	for i, st := range stages {
		if !d.got[st.ID] {
			return stages, i, false
		}
	}
	return stages, len(stages) - 1, true
}

// seriesCard is the card a player gets with card series seriesID: its
// first evolution stage in carddatas.tsv.
func seriesCard(store *gamedata.Store, seriesID int) *gamedata.CardDatasRecord {
	if store.CardSeries == nil {
		return nil
	}
	se, ok := store.CardSeries.Get(seriesID)
	if !ok {
		return nil
	}
	for _, id := range []int{se.Evolution0ID, se.Evolution1ID, se.Evolution2ID, se.Evolution3ID, se.Evolution4ID} {
		if c := store.CardData(id); id != 0 && c != nil {
			return c
		}
	}
	return nil
}

// conditions is the release conditions of stage st as the client shows
// them, and whether all are met. The card conditions are shown as one.
func (d *dreamState) conditions(st *gamedata.DreamQuestStagesRecord, now time.Time) ([]dto.QuestDreamLiveCondition, bool) {
	store := d.s.store
	out := []dto.QuestDreamLiveCondition{}
	met := true
	cardAt, cardNeed, cardHave, cardName := -1, 0, 0, ""
	for _, c := range store.DreamReleaseConditions[st.ID] {
		if !now.Before(c.EndTime) {
			continue
		}
		if now.Before(c.StartTime) {
			met = false
			continue
		}
		v := c.ConditionsValue
		switch {
		case c.ConditionsType == dreamCondStageClear:
			met = met && d.got[v]
		case c.ConditionsType == dreamCondItem || c.ConditionsType == dreamCondUseItem:
			name := ""
			if it, ok := store.Items.Get(st.UseItem); ok {
				name = it.Name
			}
			n := d.items[st.UseItem]
			out = append(out, dto.QuestDreamLiveCondition{
				ConditionText: fmt.Sprintf("%sを%d個集めよう", name, v), AchieveCount: n, IsRelease: n >= int64(v), IsDisplayProgressNum: true,
			})
			met = met && n >= int64(v)
		case c.ConditionsType == dreamCondGrade:
			name := ""
			if step, ok := store.GradeSteps[v]; ok {
				if g, ok := store.Grades.Get(step.GradeID); ok {
					name = fmt.Sprintf("%s%d", g.Name, step.GradeTier)
				}
			}
			out = append(out, dto.QuestDreamLiveCondition{
				ConditionText: fmt.Sprintf("Gradeを%sまで上げよう", name), AchieveCount: int64(d.grade), IsRelease: d.grade >= v,
			})
			met = met && d.grade >= v
		case c.ConditionsType == dreamCondCardSeries:
			if cardAt < 0 {
				cardAt = len(out)
				out = append(out, dto.QuestDreamLiveCondition{})
				if card := seriesCard(store, v); card != nil {
					cardName = card.Name
				}
			}
			cardNeed++
			if _, ok := d.cards[v]; ok {
				cardHave++
			}
		case c.ConditionsType >= dreamCondCharacterMin:
			name := dreamMemberName(store, c.ConditionsType)
			lv := d.fans[c.ConditionsType].MemberLevel
			out = append(out, dto.QuestDreamLiveCondition{
				ConditionText: fmt.Sprintf("%sのファンレベルを%dまで上げよう", name, v), AchieveCount: int64(lv), IsRelease: lv >= v, IsDisplayProgressNum: true,
			})
			met = met && lv >= v
		default:
			met = false
		}
	}
	if cardAt >= 0 {
		out[cardAt] = dto.QuestDreamLiveCondition{
			ConditionText: fmt.Sprintf("%s既存%d枚をすべて入手しよう", cardName, cardNeed), AchieveCount: int64(cardHave),
			IsRelease: cardHave == cardNeed, IsDisplayProgressNum: true,
		}
		met = met && cardHave == cardNeed
	}
	return out, met
}

// dreamMemberName is character characterID's name as the dream live
// conditions write it: the name of the member's dream series
// (dreamquestseries.tsv has セラス 柳田 リリエンフェルト whole; characters.tsv
// splits it).
func dreamMemberName(store *gamedata.Store, characterID int) string {
	for _, se := range store.DreamSeries.Values() {
		if se.CharactersID == characterID {
			return se.Name
		}
	}
	if ch := store.Character(characterID); ch != nil {
		return ch.NameLast + " " + ch.NameFirst
	}
	return ""
}

// dreamSeriesOut tells whether dream series seriesID is out at now.
func (s *QuestService) dreamSeriesOut(seriesID int, now time.Time) bool {
	if s.store.DreamSeries == nil {
		return false
	}
	se, ok := s.store.DreamSeries.Get(seriesID)
	return ok && !now.Before(se.StartTime) && now.Before(se.EndTime)
}

// playable tells whether u can play stage st now: its series is out, it is
// the stage u is on, not yet cleared, and its conditions are met.
func (d *dreamState) playable(st *gamedata.DreamQuestStagesRecord, now time.Time) bool {
	if !d.s.dreamSeriesOut(st.DreamQuestSeriesID, now) {
		return false
	}
	stages, i, all := d.current(st.DreamQuestSeriesID)
	if all || stages[i].ID != st.ID || d.ready(st) {
		return false
	}
	_, met := d.conditions(st, now)
	return met
}

// info is series se as the client shows it.
func (d *dreamState) info(se *gamedata.DreamQuestSeriesRecord, now time.Time) dto.DreamLiveInfo {
	stages, i, all := d.current(se.ID)
	out := dto.DreamLiveInfo{
		DreamQuestSeriesID: se.ID,
		ConditionList:      []dto.QuestDreamLiveCondition{},
		MusicList:          []dto.StageMusic{},
		DreamLiveSeriesID:  se.DreamLiveSeriesListID,
	}
	if len(stages) == 0 {
		return out
	}
	cur := stages[i]
	out.DreamQuestStagesID = cur.ID
	for j, st := range stages {
		if d.got[st.ID] {
			out.ClearTimes++
			if j > 0 {
				out.LimitBreakTimes++
			}
		}
	}
	out.IsGetCard = d.got[stages[0].ID]
	out.IsClear = all || d.ready(cur)
	out.ConditionList, _ = d.conditions(cur, now)
	out.MusicList = d.s.stageMusics(cur.QuestMusicsType, cur.QuestMusicsDetail, d.learned, now)
	return out
}

// dreamMembers is u's dream lives out now, by dream live series and member
// order.
func (s *QuestService) dreamMembers(u *userdata.User, now time.Time) ([]dto.DreamLiveInfo, error) {
	out := []dto.DreamLiveInfo{}
	if s.store.DreamSeries == nil {
		return out, nil
	}
	d, err := s.dreamState(u, now)
	if err != nil {
		return nil, err
	}
	var series []*gamedata.DreamQuestSeriesRecord
	for _, se := range s.store.DreamSeries.Values() {
		if s.dreamSeriesOut(se.ID, now) {
			series = append(series, se)
		}
	}
	sort.SliceStable(series, func(i, j int) bool {
		if series[i].DreamLiveSeriesListID != series[j].DreamLiveSeriesListID {
			return series[i].DreamLiveSeriesListID < series[j].DreamLiveSeriesListID
		}
		return series[i].OrderID < series[j].OrderID
	})
	for _, se := range series {
		out = append(out, d.info(se, now))
	}
	return out, nil
}

// dreamCardID is the card stage st gives u: the card of its series u owns,
// or the series' first card.
func (s *QuestService) dreamCardID(u *userdata.User, st *gamedata.DreamQuestStagesRecord) (int, error) {
	seriesID := st.DreamQuestSeriesID - dreamCardSeriesOffset
	cards, err := s.users.Cards(u.ID)
	if err != nil {
		return 0, err
	}
	for _, c := range cards {
		if rec := s.store.CardData(c.CardDatasID); rec != nil && rec.CardSeriesID == seriesID {
			return c.CardDatasID, nil
		}
	}
	if card := seriesCard(s.store, seriesID); card != nil {
		return card.ID, nil
	}
	return 0, fmt.Errorf("dream stage %d has no card series %d", st.ID, seriesID)
}

// GetDreamMemberSelect lists u's dream lives.
func (s *QuestService) GetDreamMemberSelect(u *userdata.User) (dto.GetMemberSelectResponse, error) {
	lives, err := s.dreamMembers(u, time.Now())
	return dto.GetMemberSelectResponse{QuestLives: lives}, err
}

// GetDreamResult is the result of u's finished dream live.
func (s *QuestService) GetDreamResult(u *userdata.User, req *dto.DreamGetResultRequest) (dto.DreamGetResultResponse, error) {
	live, err := s.finishedLive(u, req.QuestLiveID)
	if err != nil {
		return dto.DreamGetResultResponse{}, err
	}
	if live.QuestType != questTypeDream {
		return dto.DreamGetResultResponse{}, fmt.Errorf("quest live %q is not a dream live: %w", live.ID, ErrBadRequest)
	}
	var out dto.DreamGetResultResponse
	if err := json.Unmarshal([]byte(live.Result), &out); err != nil {
		return dto.DreamGetResultResponse{}, err
	}
	return out, nil
}

// NotifyDreamMemberReleaseConfirm notes that u saw a newly opened dream
// live; nothing is kept. The official response is null.
func (s *QuestService) NotifyDreamMemberReleaseConfirm(u *userdata.User) (*dto.Empty, error) {
	return nil, nil
}

// SetDreamCard gives u the card of cleared dream stage
// dream_quest_stages_id: the series' DR card for the first stage (with no
// limit break), else a limit break of it up to the stage's place in the
// series.
func (s *QuestService) SetDreamCard(u *userdata.User, req *dto.DreamSetCardRequest) (dto.DreamSetCardResponse, error) {
	now := time.Now()
	st, err := s.questStage(questTypeDream, req.DreamQuestStagesID)
	if err != nil {
		return dto.DreamSetCardResponse{}, err
	}
	d, err := s.dreamState(u, now)
	if err != nil {
		return dto.DreamSetCardResponse{}, err
	}
	if !d.ready(st.dream) {
		return dto.DreamSetCardResponse{}, fmt.Errorf("dream stage %d is not cleared or its card was got: %w", st.ID, ErrBadRequest)
	}
	stages := s.store.DreamSeriesStages(st.dream.DreamQuestSeriesID)
	place := slices.IndexFunc(stages, func(r *gamedata.DreamQuestStagesRecord) bool { return r.ID == st.ID })
	seriesID := st.dream.DreamQuestSeriesID - dreamCardSeriesOffset
	g := &userdata.Grant{}
	cardID, limitBreakCard := 0, 0
	if owned, ok := d.cards[seriesID]; ok {
		cardID, limitBreakCard = owned.CardDatasID, owned.CardDatasID
	} else {
		card := seriesCard(s.store, seriesID)
		if card == nil {
			return dto.DreamSetCardResponse{}, fmt.Errorf("dream stage %d has no card series %d", st.ID, seriesID)
		}
		cardID = card.ID
		g.Cards = []userdata.Card{{CardDatasID: card.ID, LimitBreakTimes: max(place, 0)}}
		addObtainFanPoints(s.store, g, time.Now())
	}
	err = s.users.ReceiveDreamCard(u.ID, st.ID, g, limitBreakCard, max(place, 0))
	if errors.Is(err, userdata.ErrNotFound) {
		return dto.DreamSetCardResponse{}, fmt.Errorf("dream stage %d card was already got: %w", st.ID, ErrBadRequest)
	}
	if err != nil {
		return dto.DreamSetCardResponse{}, err
	}
	return dto.DreamSetCardResponse{CardID: cardID}, nil
}
