package service

import (
	"encoding/json"
	"errors"
	"fmt"
	"math/rand/v2"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"

	"link-like-lovelive/internal/dto"
	"link-like-lovelive/internal/enums"
	"link-like-lovelive/internal/gamedata"
	"link-like-lovelive/internal/userdata"
	"link-like-lovelive/internal/util"
)

// QuestType (the client's QuestType) is a kind of school idol stage live.
const (
	questTypeStandard = 1
)

// LiveStatusFlagType values.
const (
	liveStatusNoEntry   = 0
	liveStatusAvailable = 1
)

const (
	questAreaSelectName = "エリアセレクト"
	questStarMax        = 3
	questMaxSkipCount   = 10

	// Release condition types (questareareleaseconditions.tsv,
	// questlivereleaseconditions.tsv).
	questReleaseAlways     = 0
	questReleaseStageClear = 1

	// Reward types of a stage's rewards: its fixed drop and its random
	// drop.
	questRewardFixedDrop  = 1
	questRewardRandomDrop = 2
)

// The standard stages' drops (DropRewardSeriesId and
// RandomDropRewardSeriesId of standardqueststages.tsv) are in no table the
// client has. These are the ones of the one stage seen in the official
// captures (105040101): a skill book every clear and one of six items.
// They are used for every standard stage.
var (
	standardFixedDrops  = []int{3006001}
	standardRandomDrops = []int{3006001, 3006011, 3006021, 3006091, 3006101, 3008003}
)

// questDeckExcludedGenerations are the generations whose decks are not
// offered for the school idol stage (105期BGP, a 12-member grand prix
// deck; not in the official get_live_setting).
var questDeckExcludedGenerations = map[int]bool{1059: true}

// Quest music types (the client's eQuestMusicsType).
const (
	questMusicsAll                   = 0
	questMusicsThemeRequiredLearning = 1
	questMusicsThemeNoLearning       = 2
	questMusicsCenter                = 3
	questMusicsMusicType             = 4
)

// QuestService is the school idol stage (/v1/out_quest_live,
// /v1/in_quest_live). Scores are worked out by the client; the server
// keeps each stage's stars and best love, pays the drops and spends what
// a clear costs (stamina, daily tickets or dream items).
type QuestService struct {
	store *gamedata.Store
	users userdata.Store
	fan   *FanLevelService
	decks *DeckService
}

func NewQuestService(store *gamedata.Store, users userdata.Store, fan *FanLevelService) *QuestService {
	return &QuestService{store: store, users: users, fan: fan, decks: NewDeckService(store, users, fan)}
}

// UseRecoveryType values of recovery_stamina.
const (
	useRecoveryJewel = 1
	useRecoveryItem  = 2
)

// stamina is u's stamina as the client gets it.
func (s *QuestService) stamina(u *userdata.User, now time.Time) (dto.UserStamina, error) {
	st, err := currentStamina(s.users, u, now)
	return staminaDTO(st), err
}

// questLiveID is the id of a live of stage stageID: "{quest type}_{stage}".
func questLiveID(questType, stageID int) string { return fmt.Sprintf("%d_%d", questType, stageID) }

// parseQuestLiveID splits a quest live id.
func parseQuestLiveID(id string) (questType, stageID int, ok bool) {
	a, b, found := strings.Cut(id, "_")
	if !found {
		return 0, 0, false
	}
	t, err1 := strconv.Atoi(a)
	st, err2 := strconv.Atoi(b)
	return t, st, err1 == nil && err2 == nil
}

// conditionMet tells whether a release condition holds: its time has come
// and, for a stage clear, the stage is cleared.
func conditionMet(typ, value int, start time.Time, stages map[int]userdata.QuestStage, now time.Time) bool {
	if now.Before(start) {
		return false
	}
	switch typ {
	case questReleaseAlways:
		return true
	case questReleaseStageClear:
		return stages[value].ClearStatus > 0
	}
	return false
}

func (s *QuestService) areaOpen(areaID int, stages map[int]userdata.QuestStage, now time.Time) bool {
	for _, c := range s.store.AreaReleaseConditions[areaID] {
		if !now.Before(c.EndTime) || !conditionMet(c.ConditionsType, c.ConditionsValue, c.StartTime, stages, now) {
			return false
		}
	}
	return true
}

func (s *QuestService) stageOpen(st *gamedata.StandardQuestStagesRecord, stages map[int]userdata.QuestStage, now time.Time) bool {
	if !s.areaOpen(st.StandardQuestAreasID, stages, now) {
		return false
	}
	for _, c := range s.store.StageReleaseConditions[st.ID] {
		if !now.Before(c.EndTime) || !conditionMet(c.ConditionsType, c.ConditionsValue, c.StartTime, stages, now) {
			return false
		}
	}
	return true
}

// areas is the standard areas out now, in id order.
func (s *QuestService) areas(now time.Time) []*gamedata.StandardQuestAreasRecord {
	var out []*gamedata.StandardQuestAreasRecord
	if s.store.StandardAreas == nil {
		return nil
	}
	for _, a := range s.store.StandardAreas.Values() {
		if !now.Before(a.StartTime) && now.Before(a.EndTime) {
			out = append(out, a)
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

func (s *QuestService) areaSelect(u *userdata.User, now time.Time) (dto.GetAreaSelectResponse, error) {
	stages, err := s.users.QuestStages(u.ID, questTypeStandard)
	if err != nil {
		return dto.GetAreaSelectResponse{}, err
	}
	list := []dto.QuestArea{}
	for _, a := range s.areas(now) {
		list = append(list, dto.QuestArea{AreaID: a.ID, IsLock: !s.areaOpen(a.ID, stages, now)})
	}
	st, err := s.stamina(u, now)
	return dto.GetAreaSelectResponse{Name: questAreaSelectName, AreaList: list, UserStamina: st}, err
}

// GetQuestTop is the school idol stage top: the standard areas, the dream
// lives and which kinds of stage are open. Grade and events are not filled
// in yet.
func (s *QuestService) GetQuestTop(u *userdata.User) (dto.GetQuestTopResponse, error) {
	now := time.Now()
	areas, err := s.areaSelect(u, now)
	if err != nil {
		return dto.GetQuestTopResponse{}, err
	}
	dream, err := s.dreamMembers(u, now)
	if err != nil {
		return dto.GetQuestTopResponse{}, err
	}
	grade, err := s.gradeDetail(u)
	if err != nil {
		return dto.GetQuestTopResponse{}, err
	}
	out := dto.GetQuestTopResponse{
		StandardLiveStatus:    liveStatusAvailable,
		DailyLiveStatus:       liveStatusAvailable,
		MusicLiveStatus:       liveStatusAvailable,
		GradeLiveStatus:       liveStatusAvailable,
		DreamLiveStatus:       liveStatusAvailable,
		StandardAreaSelect:    areas,
		DreamLiveMemberSelect: dream,
		GradeDetail:           grade,
		OpenCampaignIDList:    []int{},
	}
	out.RaidEventStatus, out.RaidEventID, out.RaidEventStartDatetime, out.RaidEventEndDatetime = s.raidQuestTop(now)
	s.gcQuestTop(&out, now)
	return out, s.gpQuestTop(u, &out, now)
}

// GetQuestList is which kinds of stage are open.
func (s *QuestService) GetQuestList(u *userdata.User) (dto.GetQuestListResponse, error) {
	now := time.Now()
	st, err := s.stamina(u, now)
	out := dto.GetQuestListResponse{
		StandardLiveStatus: liveStatusAvailable,
		DailyLiveStatus:    liveStatusAvailable,
		MusicLiveStatus:    liveStatusAvailable,
		GradeLiveStatus:    liveStatusAvailable,
		DreamLiveStatus:    liveStatusAvailable,
		UserStamina:        st,
		OpenCampaignIDList: []int{},
	}
	out.RaidEventStatus, out.RaidEventID, out.RaidEventStartDatetime, out.RaidEventEndDatetime = s.raidQuestTop(now)
	if gp := s.currentQuestGrandPrix(now); gp != nil {
		start, end := gp.StartTime.In(gameDayZone), gp.EndTime.In(gameDayZone)
		out.GrandPrixStatus, out.GrandPrixID = liveStatusAvailable, gp.ID
		out.GrandPrixStartDatetime, out.GrandPrixEndDatetime = &start, &end
	}
	return out, err
}

// GetAreaSelect lists the standard areas, locked until their condition
// (clearing the last stage of the area before) is met.
func (s *QuestService) GetAreaSelect(u *userdata.User) (dto.GetAreaSelectResponse, error) {
	return s.areaSelect(u, time.Now())
}

// SetAreaSelectViewHist notes that the area select was seen; nothing is
// kept. The official response is null.
func (s *QuestService) SetAreaSelectViewHist(u *userdata.User) (*dto.Empty, error) {
	return nil, nil
}

// standardStage is stage stageID; ErrBadRequest if there is none.
func (s *QuestService) standardStage(stageID int) (*gamedata.StandardQuestStagesRecord, error) {
	if s.store.StandardStages != nil {
		if st, ok := s.store.StandardStages.Get(stageID); ok {
			return st, nil
		}
	}
	return nil, fmt.Errorf("no standard stage %d: %w", stageID, ErrBadRequest)
}

// GetStageSelect lists the stages of an area with their stars.
func (s *QuestService) GetStageSelect(u *userdata.User, req *dto.GetStageSelectRequest) (dto.GetStageSelectResponse, error) {
	stages, err := s.users.QuestStages(u.ID, questTypeStandard)
	if err != nil {
		return dto.GetStageSelectResponse{}, err
	}
	now := time.Now()
	list := []dto.QuestStage{}
	for _, st := range s.store.AreaStages(req.AreaID) {
		list = append(list, dto.QuestStage{StageID: st.ID, ClearStatus: int64(stages[st.ID].ClearStatus), IsLock: !s.stageOpen(st, stages, now)})
	}
	stamina, err := s.stamina(u, now)
	return dto.GetStageSelectResponse{StageList: list, UserStamina: stamina}, err
}

// stageRewards is what a clear of a standard stage can drop.
func stageRewards() []dto.StageReward {
	out := []dto.StageReward{}
	for _, id := range standardFixedDrops {
		out = append(out, dto.StageReward{ItemID: id, RewardType: questRewardFixedDrop, ItemNum: 1})
	}
	for _, id := range standardRandomDrops {
		out = append(out, dto.StageReward{ItemID: id, RewardType: questRewardRandomDrop, ItemNum: 1})
	}
	return out
}

// GetStageData details the open stages of an area (the one asked for
// shown first) with the musics the asked one can be played with.
func (s *QuestService) GetStageData(u *userdata.User, req *dto.GetStageDataRequest) (dto.GetStageDataResponse, error) {
	view, err := s.standardStage(req.StageID)
	if err != nil {
		return dto.GetStageDataResponse{}, err
	}
	stages, err := s.users.QuestStages(u.ID, questTypeStandard)
	if err != nil {
		return dto.GetStageDataResponse{}, err
	}
	now := time.Now()
	details := []dto.StageDetail{}
	for _, st := range s.store.AreaStages(view.StandardQuestAreasID) {
		if !s.stageOpen(st, stages, now) {
			continue
		}
		rec := stages[st.ID]
		details = append(details, dto.StageDetail{
			StageID:         st.ID,
			IsSkip:          rec.ClearStatus >= questStarMax,
			ClearStatus:     int64(rec.ClearStatus),
			BestLoveMusicID: rec.BestLoveMusicID,
			StageRewardList: stageRewards(),
		})
	}
	stamina, err := s.stamina(u, now)
	if err != nil {
		return dto.GetStageDataResponse{}, err
	}
	learned, err := s.musicsLearned(u)
	return dto.GetStageDataResponse{
		ViewStageID:     view.ID,
		StageDetailList: details,
		UserStamina:     stamina,
		MusicList:       s.stageMusics(view.QuestMusicsType, view.QuestMusicsDetail, learned, now),
	}, err
}

// questDecks is u's decks offered for the school idol stage.
func (s *QuestService) questDecks(u *userdata.User, now time.Time) ([]userdata.StageDeck, error) {
	decks, err := s.decks.decks(u, now)
	if err != nil {
		return nil, err
	}
	return slices.DeleteFunc(decks, func(d userdata.StageDeck) bool { return questDeckExcludedGenerations[d.GenerationsID] }), nil
}

// GetLiveSetting is the live setup screen of a stage: u's decks and cards,
// the rental decks and the musics.
func (s *QuestService) GetLiveSetting(u *userdata.User, req *dto.GetLiveSettingRequest) (dto.GetLiveSettingResponse, error) {
	now := time.Now()
	st, stages, err := s.openStage(u, req.QuestLiveType, req.StageID, now)
	if err != nil {
		return dto.GetLiveSettingResponse{}, err
	}
	decks, err := s.questDecks(u, now)
	if err != nil {
		return dto.GetLiveSettingResponse{}, err
	}
	fans, _, err := s.fan.Levels(u)
	if err != nil {
		return dto.GetLiveSettingResponse{}, err
	}
	cards, err := ownedCardData(s.store, s.users, u, fans)
	if err != nil {
		return dto.GetLiveSettingResponse{}, err
	}
	rentalDecks, rentalCards := s.decks.rental(fans, now)
	stamina, err := s.stamina(u, now)
	if err != nil {
		return dto.GetLiveSettingResponse{}, err
	}
	musics, err := s.musicsOf(u, st, now)
	if err != nil {
		return dto.GetLiveSettingResponse{}, err
	}
	friendCards, err := followCards(s.store, s.users, s.fan, u, enums.FollowCardTypeSchoolIdolStage)
	if err != nil {
		return dto.GetLiveSettingResponse{}, err
	}
	return dto.GetLiveSettingResponse{
		QuestLiveType:      req.QuestLiveType,
		StageID:            st.ID,
		DeckData:           stageDeckDTOs(decks),
		BestLoveMusicsID:   stages[st.ID].BestLoveMusicID,
		UserStamina:        stamina,
		MusicList:          musics,
		UserCardDataList:   withoutMasteryLists(cards),
		RentalDeckData:     rentalDecks,
		RentalCardDataList: rentalCards,
		FriendCardList:     friendCards,
	}, nil
}

// SetLiveSetting sets up u's live of a stage with a deck of u's (saving
// deck_data first when sent) or a rental deck, and a music the stage
// allows.
func (s *QuestService) SetLiveSetting(u *userdata.User, req *dto.SetLiveSettingRequest) (dto.GetLiveInfoResponse, error) {
	now := time.Now()
	st, _, err := s.openStage(u, req.QuestLiveType, req.StageID, now)
	if err != nil {
		return dto.GetLiveInfoResponse{}, err
	}
	if _, _, err := s.questCost(u, st, 1, now); err != nil {
		return dto.GetLiveInfoResponse{}, err
	}
	if st.Type == questTypeGrade {
		if err := s.gradeSetting(u, st, req.ResourceValue); err != nil {
			return dto.GetLiveInfoResponse{}, err
		}
	}
	rehearsal := st.Type == questTypeGrandPrix && req.IsRehearsal
	if st.Type == questTypeGrandPrix {
		if err := s.gpCheckPlayable(u, st, rehearsal, now); err != nil {
			return dto.GetLiveInfoResponse{}, err
		}
	}
	if st.Type == questTypeRaid {
		if _, err := s.raidCheckPlayable(u, st, 1, now); err != nil {
			return dto.GetLiveInfoResponse{}, err
		}
	}
	if st.UseType == stageUseItem {
		if n, err := itemCount(s.users, u, st.UseItem); err != nil {
			return dto.GetLiveInfoResponse{}, err
		} else if n < int64(st.UseNum) {
			return dto.GetLiveInfoResponse{}, fmt.Errorf("stage %d needs %d of item %d, u has %d: %w", st.ID, st.UseNum, st.UseItem, n, ErrBadRequest)
		}
	}
	musics, err := s.musicsOf(u, st, now)
	if err != nil {
		return dto.GetLiveInfoResponse{}, err
	}
	if len(musics) == 0 {
		return dto.GetLiveInfoResponse{}, fmt.Errorf("stage %d has no music: %w", st.ID, ErrBadRequest)
	}
	music := musics[0].MMusicsID
	if req.MusicID != nil {
		music = *req.MusicID
		if !slices.ContainsFunc(musics, func(m dto.StageMusic) bool { return m.MMusicsID == music && m.IsEnable }) {
			return dto.GetLiveInfoResponse{}, fmt.Errorf("stage %d cannot be played with music %d: %w", st.ID, music, ErrBadRequest)
		}
	}
	if err := checkFollowCard(s.store, s.users, s.fan, u, enums.FollowCardTypeSchoolIdolStage, req.FriendCardPlayerID, req.FriendCardID); err != nil {
		return dto.GetLiveInfoResponse{}, err
	}
	live := &userdata.QuestLive{
		ID: questLiveID(st.Type, st.ID), QuestType: st.Type, StageID: st.ID, MusicID: music,
		IsChallenge:        req.IsChallengeMode != nil && *req.IsChallengeMode,
		FriendCardPlayerID: req.FriendCardPlayerID, FriendCardID: req.FriendCardID,
		IsRehearsal: rehearsal,
	}
	switch {
	case req.RentalDeckID != 0:
		if !slices.ContainsFunc(s.store.RentalDecks, func(r gamedata.RentalDecksRecord) bool {
			return r.ID == req.RentalDeckID && !now.Before(r.ReleaseDeckStartTime) && now.Before(r.ReleaseDeckEndTime)
		}) {
			return dto.GetLiveInfoResponse{}, fmt.Errorf("no rental deck %d: %w", req.RentalDeckID, ErrBadRequest)
		}
		live.RentalDeckID = req.RentalDeckID
	case req.DeckData != nil && req.DeckData.GenerationsID != 0:
		saved, err := s.decks.saveDecks(u, []dto.StageDeck{*req.DeckData})
		if err != nil {
			return dto.GetLiveInfoResponse{}, err
		}
		live.DeckID = saved[0].ID
	default:
		decks, err := s.questDecks(u, now)
		if err != nil {
			return dto.GetLiveInfoResponse{}, err
		}
		if !slices.ContainsFunc(decks, func(d userdata.StageDeck) bool { return d.ID == req.DeckID }) {
			return dto.GetLiveInfoResponse{}, fmt.Errorf("no deck %q: %w", req.DeckID, ErrBadRequest)
		}
		live.DeckID = req.DeckID
	}
	if err := s.users.SetQuestLive(u.ID, live); err != nil {
		return dto.GetLiveInfoResponse{}, err
	}
	return s.liveInfo(u, live, now)
}

// liveInfo describes live: its deck (or rental deck), the music center's
// bonuses, the stage's section skills and u's fan levels.
func (s *QuestService) liveInfo(u *userdata.User, live *userdata.QuestLive, now time.Time) (dto.GetLiveInfoResponse, error) {
	fans, _, err := s.fan.Levels(u)
	if err != nil {
		return dto.GetLiveInfoResponse{}, err
	}
	out := dto.GetLiveInfoResponse{
		Result:            true,
		QuestLiveID:       live.ID,
		QuestLiveType:     int64(live.QuestType),
		QuestID:           live.StageID,
		IsChallengeMode:   live.IsChallenge,
		MusicID:           live.MusicID,
		SectionSkillList:  []dto.SectionSkill{},
		GradeAddSkillList: []int64{},
		FanLevelInfoList:  []dto.GetLiveInfoFanLevelInfo{},
	}
	if live.DeckID != "" {
		decks, err := s.decks.decks(u, now)
		if err != nil {
			return dto.GetLiveInfoResponse{}, err
		}
		if i := slices.IndexFunc(decks, func(d userdata.StageDeck) bool { return d.ID == live.DeckID }); i >= 0 {
			out.DeckData = stageDeckDTO(decks[i])
		}
	}
	if live.RentalDeckID != 0 {
		rentals, _ := s.decks.rental(fans, now)
		if i := slices.IndexFunc(rentals, func(r dto.RentalDeck) bool { return r.RentalDeckID == live.RentalDeckID }); i >= 0 {
			out.RentalDeckData = rentals[i]
		}
	}
	if m, ok := s.store.Musics.Get(live.MusicID); ok {
		out.CharacterBonus = characterBonus(m.CenterCharacterID, fanOf(fans, m.CenterCharacterID))
	} else {
		out.CharacterBonus = characterBonus(0, CharacterFan{})
	}
	for _, sec := range s.store.QuestSections[live.StageID] {
		out.SectionSkillList = append(out.SectionSkillList, dto.SectionSkill{SectionNo: sec.SectionNo, SectionSkillsID: sec.SectionSkillsID})
	}
	if live.QuestType == questTypeGrade {
		g, err := s.gradeState(u)
		if err != nil {
			return dto.GetLiveInfoResponse{}, err
		}
		out.GradeAddSkillList = []int64{}
		if g.run != nil {
			out.GradeRetryCount = max(gradeRetryMax-g.run.Retries, 0)
			out.GradeAddSkillList = g.run.Skills
		}
	}
	if live.QuestType == questTypeGrandPrix {
		if err := s.gpLiveInfo(u, live, &out, now); err != nil {
			return dto.GetLiveInfoResponse{}, err
		}
	}
	chars := make([]int, 0, len(fans))
	for id := range fans {
		chars = append(chars, id)
	}
	slices.Sort(chars)
	for _, id := range chars {
		out.FanLevelInfoList = append(out.FanLevelInfoList, dto.GetLiveInfoFanLevelInfo{CharacterID: id, MemberFanLevel: int64(fans[id].MemberLevel)})
	}
	return out, nil
}

// live is u's live id; ErrBadRequest if u has no such live.
func (s *QuestService) live(u *userdata.User, id string) (*userdata.QuestLive, error) {
	live, err := s.users.QuestLive(u.ID)
	if errors.Is(err, userdata.ErrNotFound) || (err == nil && live.ID != id) {
		return nil, fmt.Errorf("no quest live %q: %w", id, ErrBadRequest)
	}
	return live, err
}

// GetLiveInfo describes u's live (as set_live_setting did).
func (s *QuestService) GetLiveInfo(u *userdata.User, req *dto.QuestLiveIDRequest) (dto.GetLiveInfoResponse, error) {
	live, err := s.live(u, req.QuestLiveID)
	if err != nil {
		return dto.GetLiveInfoResponse{}, err
	}
	return s.liveInfo(u, live, time.Now())
}

// SetStart starts u's live.
func (s *QuestService) SetStart(u *userdata.User, req *dto.SetStartRequest) (dto.SetStartResponse, error) {
	now := time.Now()
	if err := checkFollowCard(s.store, s.users, s.fan, u, enums.FollowCardTypeSchoolIdolStage, req.FriendCardPlayerID, req.FriendCardID); err != nil {
		return dto.SetStartResponse{}, err
	}
	err := s.users.StartQuestLive(u.ID, req.QuestLiveID, now)
	if errors.Is(err, userdata.ErrNotFound) {
		return dto.SetStartResponse{}, fmt.Errorf("no quest live %q to start: %w", req.QuestLiveID, ErrBadRequest)
	}
	if err != nil {
		return dto.SetStartResponse{}, err
	}
	return dto.SetStartResponse{QuestStartTime: now.In(gameDayZone)}, nil
}

// drops is one clear's drops of st: for a standard stage a random drop,
// then the fixed ones; for a daily stage its training materials; nothing
// for a dream stage.
func drops(st *questStage) []dto.QuestReward {
	out := []dto.QuestReward{}
	switch st.Type {
	case questTypeStandard:
		out = append(out, dto.QuestReward{ItemID: standardRandomDrops[rand.IntN(len(standardRandomDrops))], ItemNum: 1, RewardType: questRewardRandomDrop})
		for _, id := range standardFixedDrops {
			out = append(out, dto.QuestReward{ItemID: id, ItemNum: 1, RewardType: questRewardFixedDrop})
		}
	case questTypeDaily:
		for _, r := range dailyRewards(st.daily) {
			out = append(out, dto.QuestReward{ItemID: r.ItemID, ItemNum: r.ItemNum, RewardType: r.RewardType})
		}
	}
	return out
}

// grantDrops adds rewards and style points to g.
func (s *QuestService) grantDrops(g *userdata.Grant, rewards []dto.QuestReward, stylePoints int, what string) {
	for _, r := range rewards {
		addReward(s.store, g, 1, r.ItemID, int(r.ItemNum), what)
	}
	if stylePoints > 0 {
		g.Items = append(g.Items, userdata.Item{ID: util.NewUUID(), ItemID: stylePointItemID, Num: stylePoints})
	}
}

// SetFinish ends u's live with the client's score: the stage's stars and
// best love are updated and a clear (love of at least the first score)
// pays the drops and the stage's style points and spends what the stage
// uses (stamina, daily tickets or dream items; as the official server
// does, on set_finish); a failed live costs nothing. A cleared dream stage
// waits for dream/set_card to give its card. The result is kept for
// get_result.
func (s *QuestService) SetFinish(u *userdata.User, req *dto.SetFinishRequest) (dto.SetFinishResponse, error) {
	live, err := s.live(u, req.QuestLiveID)
	if err != nil {
		return dto.SetFinishResponse{}, err
	}
	if live.Finished {
		return dto.SetFinishResponse{}, fmt.Errorf("quest live %q is already finished: %w", live.ID, ErrBadRequest)
	}
	var love int64
	switch {
	case req.Score != nil:
		love = *req.Score
	case req.Score2 != "":
		if love, err = strconv.ParseInt(req.Score2, 10, 64); err != nil {
			return dto.SetFinishResponse{}, fmt.Errorf("bad score %q: %w", req.Score2, ErrBadRequest)
		}
	}
	if love < 0 {
		return dto.SetFinishResponse{}, fmt.Errorf("bad score %d: %w", love, ErrBadRequest)
	}
	if live.QuestType == questTypeGrade {
		return s.gradeFinish(u, live, love, req.PlayReport)
	}
	if live.QuestType == questTypeGrandPrix {
		return s.gpFinish(u, live, love, req.PlayReport)
	}
	if live.QuestType == questTypeRaid {
		return s.raidFinish(u, live, love, req.PlayReport)
	}
	if live.QuestType == questTypeGradeChallenge {
		return s.gcFinish(u, live, love, req.PlayReport)
	}
	st, err := s.questStage(live.QuestType, live.StageID)
	if err != nil {
		return dto.SetFinishResponse{}, err
	}
	stages, err := s.users.QuestStages(u.ID, live.QuestType)
	if err != nil {
		return dto.SetFinishResponse{}, err
	}
	before := stages[st.ID]
	rec := before
	rec.QuestType, rec.StageID = live.QuestType, st.ID
	rec.PlayCount++
	n := st.stars(love)
	cleared := n > 0
	rec.ClearStatus = max(rec.ClearStatus, n)
	if love > rec.BestLove {
		rec.BestLove, rec.BestLoveMusicID, rec.BestPlayReport = love, live.MusicID, req.PlayReport
	}

	g := &userdata.Grant{}
	var cost userdata.QuestCost
	if cleared {
		if cost, _, err = s.questCost(u, st, 1, time.Now()); err != nil {
			return dto.SetFinishResponse{}, err
		}
	}
	var body []byte
	switch st.Type {
	case questTypeLearning:
		result, lErr := s.learningResult(u, live, st, before, rec, love, req.PlayReport, g)
		if lErr != nil {
			return dto.SetFinishResponse{}, lErr
		}
		body, err = json.Marshal(result)
	case questTypeDream:
		result := dto.DreamGetResultResponse{
			StageID:        st.ID,
			QuestLiveType:  int64(live.QuestType),
			IsClear:        cleared,
			ResultLove:     love,
			MusicID:        live.MusicID,
			PlayReport:     req.PlayReport,
			FirstClearFlag: cleared && before.ClearStatus == 0,
		}
		if cleared {
			if result.GetCardID, err = s.dreamCardID(u, st.dream); err != nil {
				return dto.SetFinishResponse{}, err
			}
		}
		body, err = json.Marshal(result)
	default:
		level, exp, mErr := s.musicMasteryOf(u, live.MusicID)
		if mErr != nil {
			return dto.SetFinishResponse{}, mErr
		}
		result := dto.QuestGetResultResponse{
			QuestLiveType:                     int64(live.QuestType),
			StageID:                           st.ID,
			QuestResult:                       cleared,
			ResultLove:                        love,
			BestLove:                          rec.BestLove,
			BeforeBestLove:                    before.BestLove,
			IsChallengeMode:                   live.IsChallenge,
			MusicID:                           live.MusicID,
			RewardList:                        []dto.QuestReward{},
			PlayReport:                        req.PlayReport,
			MastaryLevelBefore:                int64(level),
			MastaryLevelAfter:                 int64(level),
			FirstClearFlag:                    cleared && before.ClearStatus == 0,
			MastaryLevelTotalExperienceBefore: exp,
			FirstCompleteClearFlag:            n == st.starMax() && before.ClearStatus < st.starMax(),
		}
		if cleared {
			result.RewardList = drops(st)
			result.AddStylePoint = int64(st.GainStylePoint)
			s.grantDrops(g, result.RewardList, st.GainStylePoint, fmt.Sprintf("stage %d", st.ID))
		}
		body, err = json.Marshal(result)
	}
	if err != nil {
		return dto.SetFinishResponse{}, err
	}
	live.Result, live.PlayReport = string(body), req.PlayReport
	err = s.users.FinishQuest(u.ID, live, rec, cost, g)
	if errors.Is(err, userdata.ErrNotFound) {
		return dto.SetFinishResponse{}, fmt.Errorf("quest live %q is already finished: %w", live.ID, ErrBadRequest)
	}
	if errors.Is(err, userdata.ErrNotEnough) {
		return dto.SetFinishResponse{}, fmt.Errorf("quest live %q: %v: %w", live.ID, err, ErrBadRequest)
	}
	if err != nil {
		return dto.SetFinishResponse{}, err
	}
	if cleared {
		if err := s.countClear(u, st, 1); err != nil {
			return dto.SetFinishResponse{}, err
		}
	}
	return dto.SetFinishResponse{QuestLiveType: int64(live.QuestType), QuestResult: cleared, AppliedCampaignTypes: s.appliedCampaigns(st, cleared, time.Now())}, nil
}

// countClear counts n clears of st on the standard and daily live clear
// missions.
func (s *QuestService) countClear(u *userdata.User, st *questStage, n int64) error {
	if st.UseType == stageUseStamina {
		if err := addChapterProgress(s.store, s.users, u, chapterConditionUsePlayPoint, int64(st.UseNum)*n); err != nil {
			return err
		}
	}
	switch st.Type {
	case questTypeStandard:
		return addMissionProgress(s.store, s.users, u, enums.MissionConditionStandardLiveClear, n)
	case questTypeDaily:
		return addMissionProgress(s.store, s.users, u, enums.MissionConditionDailyLiveClear, n)
	}
	return nil
}

// appliedCampaigns is the campaigns (the client's CampaignType) a clear of
// st got at now: a learning live's 習得度 campaign.
func (s *QuestService) appliedCampaigns(st *questStage, cleared bool, now time.Time) []int {
	if cleared && st.Type == questTypeLearning && !isExStage(st.learning) && s.learningExpRate(now) > 100 {
		return []int{int(enums.CampaignTypeLearningLiveExpUp)}
	}
	return []int{}
}

// finishedLive is u's finished live id.
func (s *QuestService) finishedLive(u *userdata.User, id string) (*userdata.QuestLive, error) {
	live, err := s.live(u, id)
	if err != nil {
		return nil, err
	}
	if !live.Finished {
		return nil, fmt.Errorf("quest live %q is not finished: %w", live.ID, ErrBadRequest)
	}
	return live, nil
}

// GetResult is the result of u's finished live.
func (s *QuestService) GetResult(u *userdata.User, req *dto.QuestLiveIDRequest) (dto.QuestGetResultResponse, error) {
	live, err := s.finishedLive(u, req.QuestLiveID)
	if err != nil {
		return dto.QuestGetResultResponse{}, err
	}
	switch live.QuestType {
	case questTypeGrade, questTypeDream:
		level, exp, err := s.musicMasteryOf(u, live.MusicID)
		if err != nil {
			return dto.QuestGetResultResponse{}, err
		}
		out := dto.QuestGetResultResponse{
			QuestLiveType: int64(live.QuestType), MusicID: live.MusicID, RewardList: []dto.QuestReward{},
			MastaryLevelBefore: int64(level), MastaryLevelAfter: int64(level), MastaryLevelTotalExperienceBefore: exp,
		}
		if live.QuestType == questTypeGrade {
			var d dto.GradeGetResultResponse
			if err := json.Unmarshal([]byte(live.Result), &d); err != nil {
				return dto.QuestGetResultResponse{}, err
			}
			out.StageID, out.QuestResult, out.ResultLove, out.PlayReport = d.QuestStageID, d.QuestResult, d.ResultLove, d.PlayReport
		} else {
			var d dto.DreamGetResultResponse
			if err := json.Unmarshal([]byte(live.Result), &d); err != nil {
				return dto.QuestGetResultResponse{}, err
			}
			out.StageID, out.QuestResult, out.ResultLove, out.PlayReport = d.StageID, d.IsClear, d.ResultLove, d.PlayReport
			out.FirstClearFlag = d.FirstClearFlag
		}
		return out, nil
	case questTypeGrandPrix:
		var d dto.GrandPrixGetResultResponse
		if err := json.Unmarshal([]byte(live.Result), &d); err != nil {
			return dto.QuestGetResultResponse{}, err
		}
		return dto.QuestGetResultResponse{
			QuestLiveType: d.QuestLiveType, StageID: d.StageID, QuestResult: d.QuestResult, ResultLove: d.ResultLove,
			BestLove: d.BestLove, BeforeBestLove: d.BeforeBestLove, AddStylePoint: d.AddStylePoint,
			IsChallengeMode: d.IsChallengeMode, MusicID: d.MusicID, RewardList: d.RewardList, PlayReport: d.PlayReport,
			MastaryLevelBefore: d.MastaryLevelBefore, MastaryLevelAfter: d.MastaryLevelAfter,
			MastaryLevelTotalExperienceBefore: d.MastaryLevelTotalExperienceBefore,
			FirstClearFlag:                    d.FirstClearFlag, FirstCompleteClearFlag: d.FirstCompleteClearFlag,
		}, nil
	case questTypeRaid:
		var d dto.RaidEventGetResultResponse
		if err := json.Unmarshal([]byte(live.Result), &d); err != nil {
			return dto.QuestGetResultResponse{}, err
		}
		return dto.QuestGetResultResponse{
			QuestLiveType: d.QuestLiveType, StageID: d.QuestStageID, QuestResult: d.QuestResult, ResultLove: d.ResultLove,
			BestLove: d.BestLove, BeforeBestLove: d.BeforeBestLove, AddStylePoint: d.AddStylePoint,
			MusicID: d.MusicID, RewardList: d.RewardList, PlayReport: d.PlayReport,
			MastaryLevelBefore: d.MastaryLevelBefore, MastaryLevelAfter: d.MastaryLevelAfter,
			MastaryLevelExperience:            d.MastaryLevelExperience,
			MastaryLevelTotalExperienceBefore: d.MastaryLevelTotalExperienceBefore,
			FirstClearFlag:                    d.FirstClearFlag, FirstCompleteClearFlag: d.FirstCompleteClearFlag,
		}, nil
	case questTypeGradeChallenge:
		var d dto.GradeChallengeGetResultResponse
		if err := json.Unmarshal([]byte(live.Result), &d); err != nil {
			return dto.QuestGetResultResponse{}, err
		}
		level, exp, err := s.musicMasteryOf(u, live.MusicID)
		if err != nil {
			return dto.QuestGetResultResponse{}, err
		}
		return dto.QuestGetResultResponse{
			QuestLiveType: d.QuestLiveType, StageID: d.QuestStageID, QuestResult: d.QuestResult, ResultLove: d.ResultLove,
			BestLove: d.ResultLove + max(d.AddHighScore, 0), MusicID: live.MusicID, RewardList: []dto.QuestReward{}, PlayReport: d.PlayReport,
			MastaryLevelBefore: int64(level), MastaryLevelAfter: int64(level), MastaryLevelTotalExperienceBefore: exp,
		}, nil
	case questTypeLearning:
		var d dto.MusicLearningGetResultResponse
		if err := json.Unmarshal([]byte(live.Result), &d); err != nil {
			return dto.QuestGetResultResponse{}, err
		}
		return dto.QuestGetResultResponse{
			QuestLiveType: d.QuestLiveType, StageID: d.StageID, QuestResult: d.IsClear, ResultLove: d.ResultLove,
			BestLove: d.BestLove, BeforeBestLove: d.BeforeBestLove, AddStylePoint: int64(d.StylePoint),
			MusicID: d.MusicID, RewardList: []dto.QuestReward{}, PlayReport: d.PlayReport,
			MastaryLevelBefore: int64(d.MastaryLevelBefore), MastaryLevelAfter: int64(d.MastaryLevelAfter),
			MastaryLevelExperience:            int64(d.MastaryLevelExperience),
			MastaryLevelTotalExperienceBefore: int64(d.MastaryLevelTotalExperienceBefore),
			FirstClearFlag:                    d.FirstClearFlag,
		}, nil
	}
	var out dto.QuestGetResultResponse
	if err := json.Unmarshal([]byte(live.Result), &out); err != nil {
		return dto.QuestGetResultResponse{}, err
	}
	return out, nil
}

// GetPlayReport is the play report of u's finished live, or else of u's
// best live of the stage the id names.
func (s *QuestService) GetPlayReport(u *userdata.User, req *dto.QuestLiveIDRequest) (dto.GetPlayReportResponse, error) {
	questType, stageID, ok := parseQuestLiveID(req.QuestLiveID)
	if !ok {
		return dto.GetPlayReportResponse{}, fmt.Errorf("bad quest live id %q: %w", req.QuestLiveID, ErrBadRequest)
	}
	out := dto.GetPlayReportResponse{QuestLiveType: int64(questType)}
	live, err := s.users.QuestLive(u.ID)
	if err != nil && !errors.Is(err, userdata.ErrNotFound) {
		return out, err
	}
	if live != nil && live.ID == req.QuestLiveID && live.Finished {
		out.PlayReport = live.PlayReport
		return out, nil
	}
	stages, err := s.users.QuestStages(u.ID, questType)
	if err != nil {
		return out, err
	}
	out.PlayReport = stages[stageID].BestPlayReport
	return out, nil
}

// SetRetire gives up u's live.
func (s *QuestService) SetRetire(u *userdata.User, req *dto.SetRetireRequest) (dto.SetRetireResponse, error) {
	live, err := s.live(u, req.QuestLiveID)
	if err != nil {
		return dto.SetRetireResponse{}, err
	}
	var refund int64
	if live.QuestType == questTypeGrade {
		if refund, err = s.gradeRetire(u); err != nil {
			return dto.SetRetireResponse{}, err
		}
	}
	if err := s.users.DeleteQuestLive(u.ID); err != nil {
		return dto.SetRetireResponse{}, err
	}
	return dto.SetRetireResponse{QuestLiveType: int64(live.QuestType), ReturnResource: refund}, nil
}

// SkipQuest clears a fully starred standard or daily stage skip_count
// times without playing: each pays a clear's drops and style points and
// costs what a clear does.
func (s *QuestService) SkipQuest(u *userdata.User, req *dto.SkipQuestRequest) (dto.SkipQuestResponse, error) {
	now := time.Now()
	st, stages, err := s.openStage(u, req.QuestLiveType, req.StageID, now)
	if err != nil {
		return dto.SkipQuestResponse{}, err
	}
	if st.Type == questTypeRaid {
		return s.raidSkip(u, st, req, now)
	}
	if st.Type == questTypeDream || st.Type == questTypeGrade || st.Type == questTypeGrandPrix || (st.learning != nil && st.learning.SkipRestrictedType != learningSkipAllowed) {
		return dto.SkipQuestResponse{}, fmt.Errorf("stage %d of quest type %d cannot be skipped: %w", st.ID, st.Type, ErrBadRequest)
	}
	rec := stages[st.ID]
	if rec.ClearStatus < st.starMax() {
		return dto.SkipQuestResponse{}, fmt.Errorf("stage %d is not cleared with every star: %w", st.ID, ErrBadRequest)
	}
	if req.SkipCount < 1 || req.SkipCount > questMaxSkipCount {
		return dto.SkipQuestResponse{}, fmt.Errorf("bad skip count %d: %w", req.SkipCount, ErrBadRequest)
	}
	cost, cur, err := s.questCost(u, st, req.SkipCount, now)
	if err != nil {
		return dto.SkipQuestResponse{}, err
	}
	out := dto.SkipQuestResponse{
		QuestLiveType:        req.QuestLiveType,
		QuestLiveID:          questLiveID(st.Type, st.ID),
		UserStamina:          staminaDTO(cur),
		SkipRewardList:       []dto.SkipRewardList{},
		TotalSkipRewardList:  []dto.QuestReward{},
		RaidStamina:          dto.RaidStamina{StaminaRecoveredTime: now.In(gameDayZone)},
		EventPointRewardList: []dto.EventPointReward{},
		AppliedCampaignTypes: []int{},
	}
	g := &userdata.Grant{}
	for range req.SkipCount {
		rewards := drops(st)
		out.SkipRewardList = append(out.SkipRewardList, dto.SkipRewardList{RewardList: rewards})
		for _, r := range rewards {
			i := slices.IndexFunc(out.TotalSkipRewardList, func(t dto.QuestReward) bool {
				return t.ItemID == r.ItemID && t.RewardType == r.RewardType
			})
			if i < 0 {
				out.TotalSkipRewardList = append(out.TotalSkipRewardList, r)
			} else {
				out.TotalSkipRewardList[i].ItemNum += r.ItemNum
			}
		}
		out.AddStylePoint += int64(st.GainStylePoint)
		s.grantDrops(g, rewards, st.GainStylePoint, fmt.Sprintf("stage %d skip", st.ID))
	}
	if err := s.skipMastery(u, st, req.SkipCount, now, &out, g); err != nil {
		return dto.SkipQuestResponse{}, err
	}
	rec.QuestType, rec.StageID = st.Type, st.ID
	rec.PlayCount += int(req.SkipCount)
	if err := s.users.FinishQuest(u.ID, nil, rec, cost, g); err != nil {
		return dto.SkipQuestResponse{}, err
	}
	if err := s.countClear(u, st, req.SkipCount); err != nil {
		return dto.SkipQuestResponse{}, err
	}
	return out, nil
}

// GetQuestClearStatusList lists the standard stages that drop item
// items_id, with their stars.
func (s *QuestService) GetQuestClearStatusList(u *userdata.User, req *dto.GetQuestClearStatusListRequest) (dto.GetQuestClearStatusListResponse, error) {
	out := dto.GetQuestClearStatusListResponse{QuestClearStatusList: []dto.QuestClearStatusInfo{}}
	if !slices.Contains(standardFixedDrops, req.ItemsID) && !slices.Contains(standardRandomDrops, req.ItemsID) {
		return out, nil
	}
	stages, err := s.users.QuestStages(u.ID, questTypeStandard)
	if err != nil {
		return out, err
	}
	now := time.Now()
	for _, a := range s.areas(now) {
		for _, st := range s.store.AreaStages(a.ID) {
			out.QuestClearStatusList = append(out.QuestClearStatusList, dto.QuestClearStatusInfo{
				StagesID: st.ID, QuestLiveType: questTypeStandard, IsLock: !s.stageOpen(st, stages, now), StarNum: stages[st.ID].ClearStatus,
			})
		}
	}
	return out, nil
}

// RecoveryStamina recovers stamina with SIsCa (recovery_count times, each
// +100 at that day's price) or with charge tickets (each its effect
// value) and daily live tickets (each +50), up to 999; what would go past
// it is lost.
func (s *QuestService) RecoveryStamina(u *userdata.User, req *dto.RecoveryStaminaRequest) (dto.RecoveryStaminaResponse, error) {
	now := time.Now()
	cur, err := currentStamina(s.users, u, now)
	if err != nil {
		return dto.RecoveryStaminaResponse{}, err
	}
	var gain, jewel int64
	var daily *userdata.DailyTicket
	items := map[int]int64{}
	next := cur.Stamina
	switch req.UseRecoveryType {
	case useRecoveryJewel:
		n := int64(1)
		if req.RecoveryCount != nil {
			n = *req.RecoveryCount
		}
		if n < 1 || int64(cur.JewelRecoveryCount)+n > staminaJewelMaxTimes {
			return dto.RecoveryStaminaResponse{}, fmt.Errorf("%d SIsCa recoveries after %d today: %w", n, cur.JewelRecoveryCount, ErrBadRequest)
		}
		for i := range int(n) {
			jewel += staminaJewelPrice(cur.JewelRecoveryCount + i + 1)
		}
		gain = staminaJewelEffect * n
		next.JewelRecoveryCount += int(n)
	case useRecoveryItem:
		var tickets int64
		for _, it := range req.UseItemList {
			if it.ItemID == dailyTicketItemID && it.ItemNum > 0 {
				tickets += it.ItemNum
				continue
			}
			rec, ok := s.store.Items.Get(it.ItemID)
			if !ok || rec.ItemCategory != staminaItemCategory || it.ItemNum < 1 {
				return dto.RecoveryStaminaResponse{}, fmt.Errorf("item %d x%d cannot recover stamina: %w", it.ItemID, it.ItemNum, ErrBadRequest)
			}
			items[it.ItemID] += it.ItemNum
			gain += int64(rec.EffectValue) * it.ItemNum
		}
		if tickets > 0 {
			t, err := currentDailyTicket(s.users, u, now)
			if err != nil {
				return dto.RecoveryStaminaResponse{}, err
			}
			if t.Num < tickets {
				return dto.RecoveryStaminaResponse{}, fmt.Errorf("%d daily tickets to recover stamina, u has %d: %w", tickets, t.Num, ErrBadRequest)
			}
			t.Num -= tickets
			daily = &t
			gain += dailyTicketStamina * tickets
		}
		if gain == 0 {
			return dto.RecoveryStaminaResponse{}, fmt.Errorf("no recovery items: %w", ErrBadRequest)
		}
	default:
		return dto.RecoveryStaminaResponse{}, fmt.Errorf("bad recovery type %d: %w", req.UseRecoveryType, ErrBadRequest)
	}
	if cur.Now >= staminaLimit {
		return dto.RecoveryStaminaResponse{}, fmt.Errorf("stamina is already %d: %w", cur.Now, ErrBadRequest)
	}
	if next.UpdatedAt.IsZero() {
		next.UpdatedAt = now
	}
	next.Now = min(cur.Now+gain, staminaLimit)
	err = s.users.RecoverStamina(u.ID, next, jewel, items, daily)
	if errors.Is(err, userdata.ErrNotEnough) {
		return dto.RecoveryStaminaResponse{}, fmt.Errorf("stamina recovery: %v: %w", err, ErrBadRequest)
	}
	if err != nil {
		return dto.RecoveryStaminaResponse{}, err
	}
	return dto.RecoveryStaminaResponse{UserStamina: staminaDTO(staminaState{next, cur.Max})}, nil
}
