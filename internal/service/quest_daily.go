package service

import (
	"errors"
	"fmt"
	"time"

	"link-like-lovelive/internal/dto"
	"link-like-lovelive/internal/gamedata"
	"link-like-lovelive/internal/userdata"
)

// Daily lives (デイリーライブ): each clear of a stage spends a daily ticket
// (挑戦回数, per the fan wiki: 3 a game day, refilled at 4:00; SIsCa buys 3
// more, up to 3 times a day). Tickets can also be turned into stamina, +50
// each, on the stamina recovery screen.
const (
	dailyTicketMax          = 3
	dailyTicketItemID       = 1004001 // デイリーライブ挑戦回数
	dailyTicketStamina      = 50
	dailyRecoveryPrice      = 40
	dailyRecoveryMaxPerDay  = 3
	dailyReleaseTicketBase  = 3010000 // + the series' DailyLiveQuestType
	dailyMaterialBase       = 3005000 // + type*10 + tier (初等 1, 中等 2, 高等 3)
	dailyQuestTypePerformer = 1
	dailyQuestTypeTrickster = 4
)

// dailyMaterialNums is how many of each tier (初等, 中等, 高等) of its
// training material a clear of a training series' stage gives, by rank.
// The fan wiki has which tiers drop from which rank (高等 from rank 2) but
// not how many; these numbers are a guess.
var dailyMaterialNums = [][3]int64{
	{3, 1, 0},
	{4, 2, 1},
	{5, 3, 1},
	{6, 4, 2},
	{8, 5, 3},
}

// currentDailyTicket is u's daily tickets at now: refilled to the max and
// with no SIsCa recovery yet on a new game day.
func currentDailyTicket(users userdata.Store, u *userdata.User, now time.Time) (userdata.DailyTicket, error) {
	today := gameDayOf(now)
	t, err := users.DailyTicket(u.ID)
	if err != nil {
		return userdata.DailyTicket{}, err
	}
	if t == nil {
		return userdata.DailyTicket{Day: today, Num: dailyTicketMax}, nil
	}
	out := *t
	if out.Day != today {
		out.Day, out.Num, out.RecoveryCount = today, max(out.Num, dailyTicketMax), 0
	}
	return out, nil
}

func dailyTicketDTO(t userdata.DailyTicket, now time.Time) dto.UserDailyTicketInfo {
	_, next := gameDay(now)
	return dto.UserDailyTicketInfo{Num: t.Num, Max: dailyTicketMax, NextResetTime: next}
}

func (s *QuestService) dailyTicketInfo(u *userdata.User, now time.Time) (dto.UserDailyTicketInfo, error) {
	t, err := currentDailyTicket(s.users, u, now)
	return dailyTicketDTO(t, now), err
}

// gameWeekday is the day of the week of the game day at t.
func gameWeekday(t time.Time) time.Weekday {
	return t.In(gameDayZone).Add(-gameDayStartHour * time.Hour).Weekday()
}

// dailySeriesOpen tells whether daily series seriesID is open at now.
func (s *QuestService) dailySeriesOpen(seriesID int, now time.Time) bool {
	if s.store.DailySeries == nil {
		return false
	}
	se, ok := s.store.DailySeries.Get(seriesID)
	return ok && !now.Before(se.StartTime) && now.Before(se.EndTime) && se.OpenOn(gameWeekday(now))
}

// dailyStageOpen tells whether daily stage st is open: its series is open
// today and the stage before it is cleared with every star (as the fan
// wiki has it).
func (s *QuestService) dailyStageOpen(st *gamedata.DailyQuestStagesRecord, stages map[int]userdata.QuestStage, now time.Time) bool {
	if !s.dailySeriesOpen(st.DailyQuestSeriesID, now) {
		return false
	}
	for _, c := range s.store.DailyReleaseConditions[st.ID] {
		if now.Before(c.StartTime) || !now.Before(c.EndTime) {
			return false
		}
		switch c.ConditionsType {
		case questReleaseAlways:
		case questReleaseStageClear:
			if stages[c.ConditionsValue].ClearStatus < questStarMax {
				return false
			}
		default:
			return false
		}
	}
	return true
}

// dailyKind is the DailyLiveQuestType of a daily series (its id's last two
// digits: 1-4 the training materials, 5 Style Pt.).
func dailyKind(seriesID int) int { return seriesID % 100 }

// dailyRewards is what a clear of daily stage st gives besides its style
// points: training materials for the training series.
func dailyRewards(st *gamedata.DailyQuestStagesRecord) []dto.StageReward {
	out := []dto.StageReward{}
	kind := dailyKind(st.DailyQuestSeriesID)
	if kind < dailyQuestTypePerformer || kind > dailyQuestTypeTrickster || st.QuestRank < 1 || st.QuestRank > len(dailyMaterialNums) {
		return out
	}
	for tier, n := range dailyMaterialNums[st.QuestRank-1] {
		if n > 0 {
			out = append(out, dto.StageReward{ItemID: dailyMaterialBase + kind*10 + tier + 1, RewardType: questRewardFixedDrop, ItemNum: n})
		}
	}
	return out
}

// dailyStage is daily stage stageID; ErrBadRequest if there is none.
func (s *QuestService) dailyStage(stageID int) (*gamedata.DailyQuestStagesRecord, error) {
	st, err := s.questStage(questTypeDaily, stageID)
	if err != nil {
		return nil, err
	}
	return st.daily, nil
}

// GetDailyStageSelect is the daily live top: u's tickets. Every series is
// open every day, so none is opened with a ticket.
func (s *QuestService) GetDailyStageSelect(u *userdata.User) (dto.DailyGetStageSelectResponse, error) {
	info, err := s.dailyTicketInfo(u, time.Now())
	return dto.DailyGetStageSelectResponse{UserDailyTicketInfo: info, TemporaryReleaseDailyQuestSeriesIDList: []int{}}, err
}

// GetDailyStageList lists the stages of daily series quest_id with their
// stars.
func (s *QuestService) GetDailyStageList(u *userdata.User, req *dto.DailyGetStageListRequest) (dto.DailyGetStageListResponse, error) {
	if s.store.DailySeries == nil {
		return dto.DailyGetStageListResponse{}, fmt.Errorf("no daily series %d: %w", req.QuestID, ErrBadRequest)
	}
	if _, ok := s.store.DailySeries.Get(req.QuestID); !ok {
		return dto.DailyGetStageListResponse{}, fmt.Errorf("no daily series %d: %w", req.QuestID, ErrBadRequest)
	}
	stages, err := s.users.QuestStages(u.ID, questTypeDaily)
	if err != nil {
		return dto.DailyGetStageListResponse{}, err
	}
	now := time.Now()
	info, err := s.dailyTicketInfo(u, now)
	if err != nil {
		return dto.DailyGetStageListResponse{}, err
	}
	list := []dto.QuestStage{}
	for _, st := range s.store.DailySeriesStages(req.QuestID) {
		list = append(list, dto.QuestStage{StageID: st.ID, ClearStatus: int64(stages[st.ID].ClearStatus), IsLock: !s.dailyStageOpen(st, stages, now)})
	}
	return dto.DailyGetStageListResponse{UserDailyTicketInfo: &info, StageList: list}, nil
}

// GetDailyStageData details daily stage stage_id: u's stars and best
// music, the rewards and the musics.
func (s *QuestService) GetDailyStageData(u *userdata.User, req *dto.DailyGetStageDataRequest) (dto.DailyGetStageDataResponse, error) {
	st, err := s.dailyStage(req.StageID)
	if err != nil {
		return dto.DailyGetStageDataResponse{}, err
	}
	stages, err := s.users.QuestStages(u.ID, questTypeDaily)
	if err != nil {
		return dto.DailyGetStageDataResponse{}, err
	}
	now := time.Now()
	info, err := s.dailyTicketInfo(u, now)
	if err != nil {
		return dto.DailyGetStageDataResponse{}, err
	}
	learned, err := s.musicsLearned(u)
	if err != nil {
		return dto.DailyGetStageDataResponse{}, err
	}
	rec := stages[st.ID]
	return dto.DailyGetStageDataResponse{
		StageID:             st.ID,
		ClearStatus:         int64(rec.ClearStatus),
		BestLoveMusicID:     rec.BestLoveMusicID,
		UserDailyTicketInfo: info,
		StageRewardList:     dailyRewards(st),
		MusicList:           s.stageMusics(st.QuestMusicsType, st.QuestMusicsDetail, learned, now),
	}, nil
}

// GetDailyReleaseTicket is u's tickets that open daily series
// daily_quest_series_id on a day it is closed (none for the Style Pt.
// series).
func (s *QuestService) GetDailyReleaseTicket(u *userdata.User, req *dto.DailySeriesCommonRequest) (dto.DailyGetReleaseTicketResponse, error) {
	kind := dailyKind(req.DailyQuestSeriesID)
	if kind < dailyQuestTypePerformer || kind > dailyQuestTypeTrickster {
		return dto.DailyGetReleaseTicketResponse{}, nil
	}
	id := dailyReleaseTicketBase + kind
	n, err := itemCount(s.users, u, id)
	return dto.DailyGetReleaseTicketResponse{ItemsID: id, ItemNum: int(n)}, err
}

// SetDailyRelease opens daily series daily_quest_series_id for today. Every
// series is open every day, so it only checks that it is.
func (s *QuestService) SetDailyRelease(u *userdata.User, req *dto.DailySeriesCommonRequest) (dto.DailySetReleaseResponse, error) {
	if !s.dailySeriesOpen(req.DailyQuestSeriesID, time.Now()) {
		return dto.DailySetReleaseResponse{}, fmt.Errorf("daily series %d cannot be opened: %w", req.DailyQuestSeriesID, ErrBadRequest)
	}
	return dto.DailySetReleaseResponse{Result: true}, nil
}

// GetDailyRecoveryChallengeCount is u's tickets and the SIsCa recoveries
// of them u bought today.
func (s *QuestService) GetDailyRecoveryChallengeCount(u *userdata.User) (dto.DailyGetRecoveryChallengeCountResponse, error) {
	t, err := currentDailyTicket(s.users, u, time.Now())
	return dto.DailyGetRecoveryChallengeCountResponse{
		ChallengeCount:   t.Num,
		RecoveryCount:    int64(t.RecoveryCount),
		MaxRecoveryCount: dailyRecoveryMaxPerDay,
		Price:            dailyRecoveryPrice,
	}, err
}

// DailyRecoveryChallengeCount buys recovery_count recoveries of u's daily
// tickets with SIsCa, each 3 tickets for 40.
func (s *QuestService) DailyRecoveryChallengeCount(u *userdata.User, req *dto.DailyRecoveryChallengeCountRequest) (dto.DailyRecoveryChallengeCountResponse, error) {
	t, err := currentDailyTicket(s.users, u, time.Now())
	if err != nil {
		return dto.DailyRecoveryChallengeCountResponse{}, err
	}
	n := req.RecoveryCount
	if n < 1 || int64(t.RecoveryCount)+n > dailyRecoveryMaxPerDay {
		return dto.DailyRecoveryChallengeCountResponse{}, fmt.Errorf("%d daily ticket recoveries after %d today: %w", n, t.RecoveryCount, ErrBadRequest)
	}
	t.RecoveryCount += int(n)
	t.Num += dailyTicketMax * n
	err = s.users.SetDailyTicket(u.ID, t, dailyRecoveryPrice*n)
	if errors.Is(err, userdata.ErrNotEnough) {
		return dto.DailyRecoveryChallengeCountResponse{}, fmt.Errorf("daily ticket recovery: %v: %w", err, ErrBadRequest)
	}
	if err != nil {
		return dto.DailyRecoveryChallengeCountResponse{}, err
	}
	return dto.DailyRecoveryChallengeCountResponse{ChallengeCount: t.Num}, nil
}
