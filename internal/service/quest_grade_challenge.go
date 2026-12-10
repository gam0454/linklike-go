package service

import (
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"time"

	"link-like-lovelive/internal/dto"
	"link-like-lovelive/internal/enums"
	"link-like-lovelive/internal/gamedata"
	"link-like-lovelive/internal/userdata"
)

// questTypeGradeChallenge is the client's QuestTypeGradeChallenge.
const questTypeGradeChallenge = 10

// Grade Challenge stage reward conditions (ConditionsType).
const (
	gcConditionClear     = 1 // a cleared live
	gcConditionHighScore = 2 // a high score of ConditionsValue
)

// gcRankingListSize is how many players a ranking lists.
const gcRankingListSize = 100

// gcStageOf is Grade Challenge stage id with its season.
func (s *QuestService) gcStageOf(id int) (*gamedata.GradeChalQuestStagesRecord, *gamedata.GradeChalSeasonRecord, error) {
	st, ok := s.store.GradeChalStages[id]
	if !ok {
		return nil, nil, fmt.Errorf("no grade challenge stage %d: %w", id, ErrBadRequest)
	}
	se, ok := s.store.GradeChalSeasons[st.GradeChalSeasonID]
	if !ok {
		return nil, nil, fmt.Errorf("grade challenge stage %d has no season %d: %w", id, st.GradeChalSeasonID, ErrBadRequest)
	}
	return st, se, nil
}

// gcQuestStage is Grade Challenge stage id. It costs nothing; a live with
// any love clears it.
func (s *QuestService) gcQuestStage(id int) (*questStage, error) {
	st, _, err := s.gcStageOf(id)
	if err != nil {
		return nil, err
	}
	return &questStage{
		Type: questTypeGradeChallenge, ID: st.ID, MusicsType: st.QuestMusicsType, MusicsDetail: st.QuestMusicsDetail,
		Scores: []int64{1},
	}, nil
}

// gcStageOpen tells whether stage id's season runs at now.
func (s *QuestService) gcStageOpen(id int, now time.Time) bool {
	_, se, err := s.gcStageOf(id)
	return err == nil && released(se.StartTime, se.EndTime, now)
}

// currentGradeChallenge is the season running at now, nil if none.
func (s *QuestService) currentGradeChallenge(now time.Time) *gamedata.GradeChalSeasonRecord {
	for _, se := range s.store.GradeChalSeasons {
		if released(se.StartTime, se.EndTime, now) {
			return se
		}
	}
	return nil
}

// gcQuestTop fills quest_top's Grade Challenge fields: the running season,
// if any (else all zero, as the official server sends).
func (s *QuestService) gcQuestTop(out *dto.GetQuestTopResponse, now time.Time) {
	se := s.currentGradeChallenge(now)
	if se == nil {
		out.GradeChallengeStatus = liveStatusNoEntry
		return
	}
	start, end := se.StartTime, se.EndTime
	out.GradeChallengeStatus = liveStatusAvailable
	out.GradeChallengeSeasonID = se.ID
	out.GradeChallengeSeasonStartDatetime, out.GradeChallengeSeasonEndDatetime = &start, &end
}

// gcRewardMet tells whether stage reward r is earned with record rec.
func gcRewardMet(r *gamedata.GradeChalQuestStagesRewardsRecord, rec userdata.QuestStage) bool {
	switch r.ConditionsType {
	case gcConditionClear:
		return rec.ClearStatus > 0
	case gcConditionHighScore:
		return rec.BestLove >= int64(r.ConditionsValue)
	}
	return false
}

// gcTotal is the sum of u's high scores of season se's stages.
func (s *QuestService) gcTotal(se int, stages map[int]userdata.QuestStage) int64 {
	var total int64
	for _, st := range s.store.GradeChalSeasonStages[se] {
		total += stages[st.ID].BestLove
	}
	return total
}

// gcGrant adds reward data rows to g.
func (s *QuestService) gcGrant(g *userdata.Grant, rows []gamedata.GradeChalRewardDataRecord, what string) {
	for _, d := range rows {
		addReward(s.store, g, d.RewardType, d.RewardItemID, d.RewardNum, what)
	}
}

// gcFinish ends u's Grade Challenge live: the stage's high score is kept,
// and the stage rewards and season total score rewards it newly earns go
// straight to u.
func (s *QuestService) gcFinish(u *userdata.User, live *userdata.QuestLive, love int64, playReport string) (dto.SetFinishResponse, error) {
	st, se, err := s.gcStageOf(live.StageID)
	if err != nil {
		return dto.SetFinishResponse{}, err
	}
	stages, err := s.users.QuestStages(u.ID, questTypeGradeChallenge)
	if err != nil {
		return dto.SetFinishResponse{}, err
	}
	before := stages[st.ID]
	rec := before
	rec.QuestType, rec.StageID = questTypeGradeChallenge, st.ID
	rec.PlayCount++
	cleared := love > 0
	if cleared {
		rec.ClearStatus = 1
	}
	if love > rec.BestLove {
		rec.BestLove, rec.BestLoveMusicID, rec.BestPlayReport = love, live.MusicID, playReport
	}
	totalBefore := s.gcTotal(se.ID, stages)
	stages[st.ID] = rec
	totalAfter := s.gcTotal(se.ID, stages)

	g := &userdata.Grant{}
	result := dto.GradeChallengeGetResultResponse{
		QuestLiveType:  questTypeGradeChallenge,
		QuestStageID:   st.ID,
		QuestResult:    cleared,
		ResultLove:     love,
		AddHighScore:   rec.BestLove - before.BestLove,
		TotalHighScore: totalAfter,
		RewardList:     []dto.GradeChallengeStageRewardInfo{},
		PlayReport:     playReport,
	}
	for i := range s.store.GradeChalStageRewards[st.ID] {
		r := &s.store.GradeChalStageRewards[st.ID][i]
		if gcRewardMet(r, rec) && !gcRewardMet(r, before) {
			s.gcGrant(g, s.store.GradeChalStageRewardData[r.ID], fmt.Sprintf("grade challenge stage reward %d", r.ID))
			result.RewardList = append(result.RewardList, dto.GradeChallengeStageRewardInfo{GradeChalQuestStagesRewardsID: r.ID, IsReceived: true})
		}
	}
	for _, r := range s.store.GradeChalTotalScoreRewards[se.ID] {
		if r.TotalScore > totalBefore && r.TotalScore <= totalAfter {
			s.gcGrant(g, s.store.GradeChalTotalScoreRewardData[int64(r.ID)], fmt.Sprintf("grade challenge total score reward %d", r.ID))
		}
	}
	body, err := json.Marshal(result)
	if err != nil {
		return dto.SetFinishResponse{}, err
	}
	live.Result, live.PlayReport = string(body), playReport
	err = s.users.FinishQuest(u.ID, live, rec, userdata.QuestCost{}, g)
	if errors.Is(err, userdata.ErrNotFound) {
		return dto.SetFinishResponse{}, fmt.Errorf("quest live %q is already finished: %w", live.ID, ErrBadRequest)
	}
	if err != nil {
		return dto.SetFinishResponse{}, err
	}
	return dto.SetFinishResponse{QuestLiveType: questTypeGradeChallenge, QuestResult: cleared, AppliedCampaignTypes: []int{}}, nil
}

func (s *QuestService) gcSeason(api string, id int) (*gamedata.GradeChalSeasonRecord, error) {
	se, ok := s.store.GradeChalSeasons[id]
	if !ok {
		return nil, fmt.Errorf("%s: no grade challenge season %d: %w", api, id, ErrBadRequest)
	}
	return se, nil
}

// GetGradeChallengeQuestList is grade_challenge/get_quest_list: the
// stages of season req.GradeChalSeasonID with u's high scores, which stage
// rewards u got, and the last total score reward u reached. Season grade
// points are not kept (0).
func (s *QuestService) GetGradeChallengeQuestList(u *userdata.User, req *dto.GradeChallengeGetQuestListRequest) (dto.GradeChallengeGetQuestListResponse, error) {
	se, err := s.gcSeason("grade_challenge/get_quest_list", req.GradeChalSeasonID)
	if err != nil {
		return dto.GradeChallengeGetQuestListResponse{}, err
	}
	stages, err := s.users.QuestStages(u.ID, questTypeGradeChallenge)
	if err != nil {
		return dto.GradeChallengeGetQuestListResponse{}, err
	}
	now := time.Now()
	out := dto.GradeChallengeGetQuestListResponse{StageList: []dto.GradeChallengeStageInfo{}}
	for _, st := range s.store.GradeChalSeasonStages[se.ID] {
		rec := stages[st.ID]
		qs, err := s.gcQuestStage(st.ID)
		if err != nil {
			return out, err
		}
		musics, err := s.musicsOf(u, qs, now)
		if err != nil {
			return out, err
		}
		info := dto.GradeChallengeStageInfo{QuestStageID: st.ID, HighScore: rec.BestLove, RewardList: []dto.GradeChallengeStageRewardInfo{}, MusicList: musics}
		for i := range s.store.GradeChalStageRewards[st.ID] {
			r := &s.store.GradeChalStageRewards[st.ID][i]
			info.RewardList = append(info.RewardList, dto.GradeChallengeStageRewardInfo{GradeChalQuestStagesRewardsID: r.ID, IsReceived: gcRewardMet(r, rec)})
		}
		out.StageList = append(out.StageList, info)
	}
	total := s.gcTotal(se.ID, stages)
	for _, r := range s.store.GradeChalTotalScoreRewards[se.ID] {
		if r.TotalScore <= total {
			out.ReceivedTotalScoreRewardsID = r.ID
		}
	}
	return out, nil
}

// GetGradeChallengeRankingList is grade_challenge/get_ranking_list: the
// players with the best high score of stage req.GradeChalQuestStagesID,
// or with no stage the best season total, best first.
func (s *QuestService) GetGradeChallengeRankingList(u *userdata.User, req *dto.GradeChallengeGetRankingListRequest) (dto.GradeChallengeGetRankingListResponse, error) {
	se, err := s.gcSeason("grade_challenge/get_ranking_list", req.GradeChalSeasonID)
	if err != nil {
		return dto.GradeChallengeGetRankingListResponse{}, err
	}
	var ids []int
	for _, st := range s.store.GradeChalSeasonStages[se.ID] {
		if req.GradeChalQuestStagesID == nil || *req.GradeChalQuestStagesID == st.ID {
			ids = append(ids, st.ID)
		}
	}
	if req.GradeChalQuestStagesID != nil && len(ids) == 0 {
		return dto.GradeChallengeGetRankingListResponse{}, fmt.Errorf("grade_challenge/get_ranking_list: stage %d is not in season %d: %w", *req.GradeChalQuestStagesID, se.ID, ErrBadRequest)
	}
	bests, err := s.users.QuestStageBests(questTypeGradeChallenge, ids)
	if err != nil {
		return dto.GradeChallengeGetRankingListResponse{}, err
	}
	type entry struct {
		user   userdata.User
		score  int64
		report string
	}
	byUser := map[int64]*entry{}
	for _, b := range bests {
		e := byUser[b.User.ID]
		if e == nil {
			e = &entry{user: b.User}
			byUser[b.User.ID] = e
		}
		e.score += b.BestLove
		if req.GradeChalQuestStagesID != nil {
			e.report = b.PlayReport
		}
	}
	entries := make([]*entry, 0, len(byUser))
	for _, e := range byUser {
		if e.score > 0 {
			entries = append(entries, e)
		}
	}
	sort.Slice(entries, func(i, j int) bool {
		if entries[i].score != entries[j].score {
			return entries[i].score > entries[j].score
		}
		return entries[i].user.ID < entries[j].user.ID
	})
	profiles := NewProfileService(s.store, s.users, s.fan)
	out := dto.GradeChallengeGetRankingListResponse{Rankings: []dto.GradeChallengeRanking{}}
	for i, e := range entries {
		if i == gcRankingListSize {
			break
		}
		rank := i + 1
		if i > 0 && entries[i-1].score == e.score {
			rank = out.Rankings[i-1].Rank
		}
		icon, err := profiles.chosenParts(&e.user, enums.DesignTypeIcon)
		if err != nil {
			return out, err
		}
		muted := false
		if e.user.ID != u.ID {
			if muted, _, err = s.users.MuteAndReport(u.ID, e.user.ID); err != nil {
				return out, err
			}
		}
		out.Rankings = append(out.Rankings, dto.GradeChallengeRanking{
			PlayerID: e.user.PlayerID, Name: e.user.Name, UserType: enums.UserTypeRegisterd, ProfileIconPartsInfo: icon,
			Rank: rank, HighScore: e.score, IsMutePlayer: muted, PlayReport: e.report,
		})
	}
	return out, nil
}

// GetGradeChallengeResult is grade_challenge/get_result: the result of u's
// finished Grade Challenge live.
func (s *QuestService) GetGradeChallengeResult(u *userdata.User, req *dto.GradeChallengeGetResultRequest) (dto.GradeChallengeGetResultResponse, error) {
	live, err := s.finishedLive(u, req.QuestLiveID)
	if err != nil {
		return dto.GradeChallengeGetResultResponse{}, err
	}
	if live.QuestType != questTypeGradeChallenge {
		return dto.GradeChallengeGetResultResponse{}, fmt.Errorf("quest live %q is not a grade challenge live: %w", live.ID, ErrBadRequest)
	}
	var out dto.GradeChallengeGetResultResponse
	err = json.Unmarshal([]byte(live.Result), &out)
	return out, err
}
