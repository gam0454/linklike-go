package service

import (
	"errors"
	"fmt"
	"log"
	"time"

	"link-like-lovelive/internal/dto"
	"link-like-lovelive/internal/enums"
	"link-like-lovelive/internal/userdata"
	"link-like-lovelive/internal/util"
)

// missions.tsv mission_condition_type codes the rhythm game advances.
const (
	missionCondClearCount      = 901 // clear any song N times
	missionCondClearDifficulty = 902 // clear a song on difficulty >= detail
	missionCondScore           = 911 // score N or more in one play
	missionCondFullCombo       = 921 // full combo N times
	missionCondSkillUse        = 931 // use skills N times in one play
	missionCondCenterSkillUse  = 933 // use the center skill N times
	missionCondVoltageLevel    = 941 // reach voltage level N in one play
)

// SetFinish ends the live started with set_start and saves its result:
//
//   - clear: remain_mental > 0 (absent counts as cleared); full combo if no
//     note is Miss or Bad, all perfect if every note is Perfect or better;
//   - mastery: every play (cleared or not) that spent play points earns
//     the difficulty's gain_music_exp (musicscores.tsv) times the consumed
//     play points and the マスタリー習得度 campaign; the level follows
//     musiclevels.tsv;
//   - drops: the chart's drop series (musicdroprewards.tsv), see rollDrops;
//     スタイルPt. only if play points were spent or the live was cleared;
//   - best results: high score, technical score, max combo and clear lamp
//     only go up; their C/B/A/S grades follow musicscorerewards.tsv, and each
//     grade reached for the first time pays its reward (as items);
//   - class missions: total clears, total score, and the sum of high scores;
//   - stars: the sum of every song's high score and combo grades;
//   - step-up beginner missions advanced by the play;
//   - an auto play uses one of today's tickets.
//
// applied_campaign_types lists the running スクールアイドルショウ campaigns.
func (s *RhythmGameService) SetFinish(u *userdata.User, req *dto.RhythmGameLiveSetFinishRequest) (dto.RhythmGameLiveSetFinishResponse, error) {
	live, err := s.currentLive(u, false)
	if err != nil {
		return dto.RhythmGameLiveSetFinishResponse{}, err
	}
	return s.finish(u, live, req)
}

// currentLive is u's live in progress, which must be a grand prix live or
// not as grandPrix says.
func (s *RhythmGameService) currentLive(u *userdata.User, grandPrix bool) (*userdata.Live, error) {
	live, err := s.users.CurrentLive(u.ID)
	if errors.Is(err, userdata.ErrNotFound) {
		return nil, fmt.Errorf("no live in progress: %w", ErrBadRequest)
	}
	if err != nil {
		return nil, err
	}
	if (live.GrandPrixSeriesID != 0) != grandPrix {
		return nil, fmt.Errorf("the live in progress (grand prix stage %d) is not ended here: %w", live.GrandPrixSeriesID, ErrBadRequest)
	}
	return live, nil
}

// finish saves the result of live (see SetFinish).
func (s *RhythmGameService) finish(u *userdata.User, live *userdata.Live, req *dto.RhythmGameLiveSetFinishRequest) (dto.RhythmGameLiveSetFinishResponse, error) {
	var resp dto.RhythmGameLiveSetFinishResponse
	chart, ok := s.store.MusicScores.Get(live.MusicID)
	if !ok {
		return resp, fmt.Errorf("music %d has no chart: %w", live.MusicID, ErrBadRequest)
	}
	saved, err := s.users.RhythmGameMusics(u.ID)
	if err != nil {
		return resp, err
	}
	state, err := s.users.RhythmGameState(u.ID)
	if err != nil {
		return resp, err
	}
	classBefore, err := s.users.ClassMissions(u.ID)
	if err != nil {
		return resp, err
	}
	missionsBefore, err := s.users.Missions(u.ID)
	if err != nil {
		return resp, err
	}

	score := deref(req.Score)
	technical := int(deref(req.TechnicalScore))
	cleared := req.RemainMental == nil || *req.RemainMental > 0
	status, bestStreak := judge(req.NotesResultList, cleared)

	// The song's record before and after.
	// A song without a row is learned unless only played as a grand prix
	// theme song (set_start checks it is learned).
	before := userdata.RhythmGameMusic{MusicID: live.MusicID, MasteryLevel: 1, Learned: live.GrandPrixSeriesID == 0}
	var scoreBefore userdata.MusicScore
	if rec := saved[live.MusicID]; rec != nil {
		before = *rec
		for _, sc := range rec.Scores {
			if sc.Difficulty == live.Difficulty {
				scoreBefore = sc
			}
		}
	}
	scoreBefore.Difficulty = live.Difficulty
	now := time.Now()
	paid, stamina, err := s.playPoints(u, live, now)
	if err != nil {
		return resp, err
	}
	if live.GrandPrixSeriesID == 0 {
		paidLive := *live
		paidLive.StaminaMagnification = int(paid / rhythmGamePointsPerRate)
		live = &paidLive
	}
	dropCoef, masteryCoef := rhythmGameCoefficients(live)
	rates, applied := rhythmGameCampaigns(s.store, now)
	if live.GrandPrixSeriesID != 0 {
		rates, applied = nil, []enums.CampaignType{}
	}
	after := before
	after.Scores = nil
	if cleared || live.GrandPrixSeriesID == 0 { // a grand prix live keeps the old clear-only rule
		after.MasteryExp += int64(chart.GainMusicExp(live.Difficulty) * masteryCoef * campaignRate(rates, enums.CampaignTypeLearningLiveExpUp) / rhythmGameCampaignDenom)
	}
	after.MasteryLevel = s.store.MusicMasteryLevel(after.MasteryExp)
	after.HighScore = max(before.HighScore, score)
	if g := s.store.MusicScoreReward(chart.ScoreRewardSeriesID, 0); g != nil {
		after.HighScoreStatus = max(before.HighScoreStatus, g.Grade(after.HighScore))
	}

	scoreAfter := scoreBefore
	scoreAfter.TechnicalScore = max(scoreBefore.TechnicalScore, technical)
	scoreAfter.BestCombo = max(scoreBefore.BestCombo, bestStreak)
	scoreAfter.ClearLamp = max(scoreBefore.ClearLamp, int(status))
	if g := s.store.MusicScoreReward(chart.ScoreRewardSeriesID, live.Difficulty); g != nil {
		if notes := chart.MaxCombo(live.Difficulty); notes > 0 {
			scoreAfter.ComboStatus = max(scoreBefore.ComboStatus, g.Grade(int64(scoreAfter.BestCombo*100/notes)))
		}
	}

	// Rewards for every grade reached for the first time.
	var rewards []dto.RhythmGameReward
	var items []userdata.Item
	grant := func(rewardType, from, to int) {
		g := s.store.MusicScoreReward(chart.ScoreRewardSeriesID, rewardType)
		for grade := from + 1; g != nil && grade <= to; grade++ {
			d, ok := s.store.MusicScoreRewardDatas.Get(g.RewardID(grade))
			if !ok {
				continue
			}
			rewards = append(rewards, dto.RhythmGameReward{RewardType: enums.ItemType(d.RewardType), RewardItemID: d.RewardItemID, RewardNum: d.RewardNum})
			if _, ok := s.store.Items.Get(d.RewardItemID); ok {
				items = append(items, userdata.Item{ID: util.NewUUID(), ItemID: d.RewardItemID, Num: d.RewardNum})
			} else {
				log.Printf("score reward %d: item %d is not in items.tsv; not granted", d.ID, d.RewardItemID)
			}
		}
	}
	grant(0, before.HighScoreStatus, after.HighScoreStatus)
	grant(live.Difficulty, scoreBefore.ComboStatus, scoreAfter.ComboStatus)

	// Totals over every song, with this play's results.
	saved[live.MusicID] = &after
	var highScoreSum int64
	stars := 0
	for id, rec := range saved {
		highScoreSum += rec.HighScore
		stars += rec.HighScoreStatus
		for _, sc := range rec.Scores {
			if id == live.MusicID && sc.Difficulty == live.Difficulty {
				continue
			}
			stars += sc.ComboStatus
		}
	}
	stars += scoreAfter.ComboStatus

	classDelta := map[enums.RhythmGameConditionType]func(int64) int64{
		enums.RhythmGameConditionTypeTotalClear: func(p int64) int64 {
			if cleared {
				return p + 1
			}
			return p
		},
		enums.RhythmGameConditionTypeTotalScore:     func(p int64) int64 { return p + score },
		enums.RhythmGameConditionTypeTotalHighScore: func(int64) int64 { return highScoreSum },
	}
	var classAfter []userdata.ClassMission
	var classInfo []dto.ClassMissionProgressInfo
	for _, t := range enums.AllRhythmGameConditionTypes {
		c := classBefore[int(t)]
		c.ConditionType = int(t)
		p := classDelta[t](c.Progress)
		classInfo = append(classInfo, dto.ClassMissionProgressInfo{ConditionType: t, ProgressBefore: c.Progress, ProgressAfter: p})
		c.Progress = p
		classAfter = append(classAfter, c)
	}

	drops, dropItems := s.rollDrops(chart, live.Difficulty, req.EnableAuto, paid > 0 || cleared, dropCoef, rates, now)
	items = append(items, dropItems...)

	newState := *state
	newState.StarTotalCount = stars
	if req.EnableAuto {
		today, _ := gameDay(now)
		if newState.AutoPlayDay != today {
			newState.AutoPlayDay, newState.AutoPlayUsed = today, 0
		}
		if newState.AutoPlayUsed >= autoPlayTicketMax {
			return resp, fmt.Errorf("no auto play tickets left: %w", ErrBadRequest)
		}
		newState.AutoPlayUsed++
	}

	result := &userdata.LiveResult{
		Music:         after,
		Score:         scoreAfter,
		ClassMissions: classAfter,
		State:         newState,
		Missions:      s.stepUpProgress(missionsBefore, live, req, cleared, status, score),
		Items:         items,
		Stamina:       stamina,
	}
	if err := s.users.SaveLiveResult(u.ID, result); err != nil {
		return resp, err
	}
	if paid > 0 {
		if err := addChapterProgress(s.store, s.users, u, chapterConditionUsePlayPoint, paid); err != nil {
			return resp, err
		}
	}
	if err := addBoxDropChances(s.store, s.users, u, now); err != nil {
		return resp, err
	}

	// rewards stays nil (null) when no grade was reached: the official
	// results without a new grade send reward_list null.
	return dto.RhythmGameLiveSetFinishResponse{
		MusicMasteryLevelResult: dto.MusicMasteryLevelResultInfo{
			MusicID:               live.MusicID,
			MusicMasteryExpBefore: before.MasteryExp,
			MusicMasteryExpAfter:  after.MasteryExp,
			OwnStatus:             enums.MusicOwnStatusOwned,
		},
		DropRewardList: drops,
		MusicScoreMissionResult: dto.MusicScoreMissionInfo{
			HighScoreBefore:                  before.HighScore,
			HighScoreAfter:                   after.HighScore,
			HighScoreAchievementStatusBefore: enums.RhythmGameAchievementStatus(before.HighScoreStatus),
			HighScoreAchievementStatusAfter:  enums.RhythmGameAchievementStatus(after.HighScoreStatus),
			MaxComboBefore:                   scoreBefore.BestCombo,
			MaxComboAfter:                    scoreAfter.BestCombo,
			ComboAchievementStatusBefore:     enums.RhythmGameAchievementStatus(scoreBefore.ComboStatus),
			ComboAchievementStatusAfter:      enums.RhythmGameAchievementStatus(scoreAfter.ComboStatus),
			TechnicalScoreBefore:             scoreBefore.TechnicalScore,
			TechnicalScoreAfter:              scoreAfter.TechnicalScore,
			RewardList:                       rewards,
		},
		ClearStatus:              status,
		ClassMissionProgressList: classInfo,
		AutoPlayTicketInfo:       autoPlayTicket(&newState, now),
		RhythmGameStarTotalCount: stars,
		AppliedCampaignTypes:     applied,
	}, nil
}

// judge returns the clear status of a play and its longest combo. A combo
// continues through Good or better and breaks on Bad or Miss.
func judge(notes []dto.NotesResultInfo, cleared bool) (enums.RhythmGameLiveClearStatus, int) {
	streak, best := 0, 0
	fullCombo, allPerfect := len(notes) > 0, len(notes) > 0
	for _, n := range notes {
		if n.JudgementResult >= enums.NotesJudgementTypeGood {
			streak++
			best = max(best, streak)
		} else {
			streak = 0
			fullCombo = false
		}
		if n.JudgementResult < enums.NotesJudgementTypePerfect {
			allPerfect = false
		}
	}
	switch {
	case !cleared:
		return enums.RhythmGameLiveClearStatusNotClear, best
	case allPerfect:
		return enums.RhythmGameLiveClearStatusAllPerfect, best
	case fullCombo:
		return enums.RhythmGameLiveClearStatusFullCombo, best
	}
	return enums.RhythmGameLiveClearStatusClear, best
}

// stepUpProgress advances the step-up beginner missions this play counts
// for and returns the changed ones.
func (s *RhythmGameService) stepUpProgress(before map[int]userdata.Mission, live *userdata.Live, req *dto.RhythmGameLiveSetFinishRequest,
	cleared bool, status enums.RhythmGameLiveClearStatus, score int64) []userdata.Mission {
	var out []userdata.Mission
	for _, m := range s.store.MissionsOfType(int(enums.MissionTypeStepUpBeginnerMissionRhythmGame)) {
		cur := before[m.ID]
		cur.MissionID = m.ID
		n := cur.AchievedNum
		switch m.MissionConditionType {
		case missionCondClearCount:
			if cleared {
				n++
			}
		case missionCondClearDifficulty:
			if cleared && live.Difficulty >= m.MissionConditionDetail {
				n++
			}
		case missionCondScore:
			n = max(n, score)
		case missionCondFullCombo:
			if status >= enums.RhythmGameLiveClearStatusFullCombo {
				n++
			}
		case missionCondSkillUse:
			n = max(n, int64(req.PlayData.SkillUseCount))
		case missionCondCenterSkillUse:
			n += int64(req.PlayData.CenterSkillUseCount)
		case missionCondVoltageLevel:
			n = max(n, int64(req.PlayData.MaxVoltageLevel))
		}
		if n != cur.AchievedNum {
			cur.AchievedNum = n
			out = append(out, cur)
		}
	}
	return out
}

func deref[T any](p *T) T {
	var zero T
	if p == nil {
		return zero
	}
	return *p
}

// SetRetire abandons the live in progress: nothing is recorded (no scores,
// mastery, missions or rewards) and set_finish can no longer end it.
// Retiring with no live in progress is not an error.
func (s *RhythmGameService) SetRetire(u *userdata.User) (dto.Empty, error) {
	return dto.Empty{}, s.users.EndLive(u.ID)
}
