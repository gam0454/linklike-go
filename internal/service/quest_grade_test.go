package service

import (
	"errors"
	"testing"
	"time"

	"link-like-lovelive/internal/dto"
	"link-like-lovelive/internal/gamedata"
	"link-like-lovelive/internal/userdata"
)

// Board of series 10311: start 1 -> nothing 2 (1 AP) -> live 3 -> add
// effect 4 -> goal 7, and a live Pt. bonus square 6 off the start.
func gradeTest(t *testing.T) (*QuestService, userdata.Store, *userdata.User, string) {
	t.Helper()
	q, users, u, deckID := questTest(t)
	store := q.store
	past, end := time.Now().Add(-time.Hour), time.Now().AddDate(10, 0, 0)
	store.GradeSeasons = gamedata.NewOrderedMap[int, *gamedata.GradeQuestSeasonRecord]()
	store.GradeSeasons.Put(1031, &gamedata.GradeQuestSeasonRecord{ID: 1031, OrderID: 1, Generation: 103, StartTime: past, EndTime: end})
	store.GradeSeasonConditions = map[int][]gamedata.GradeQuestSeasonReleaseCondRecord{1031: {{StartTime: past, EndTime: end}}}
	store.GradeSeries = gamedata.NewOrderedMap[int, *gamedata.GradeQuestSeriesRecord]()
	store.GradeSeries.Put(10311, &gamedata.GradeQuestSeriesRecord{ID: 10311, GradeQuestSeasonID: 1031, OrderID: 1, DefaultActionPoint: 15,
		DefaultGradeAddSkillsID: "51000001", LivePointBonusLimit: 300, StartTime: past, EndTime: end})
	store.GradeSeries.Put(10312, &gamedata.GradeQuestSeriesRecord{ID: 10312, GradeQuestSeasonID: 1031, OrderID: 2, DefaultActionPoint: 15, StartTime: past, EndTime: end})
	store.GradeSeriesConditions = map[int][]gamedata.GradeQuestSeriesReleaseCondRecord{
		10312: {{ConditionsType: 1, ConditionsValue: 10311, StartTime: past, EndTime: end}},
	}
	store.GradeSquares = map[int][]gamedata.GradeQuestSquareRecord{10311: {
		{ID: 1, GradeQuestSeriesID: 10311, SquareID: 1},
		{ID: 2, GradeQuestSeriesID: 10311, SquareID: 2, OpenGradeQuestSquareIDs: "1"},
		{ID: 3, GradeQuestSeriesID: 10311, SquareID: 3, OpenGradeQuestSquareIDs: "2"},
		{ID: 4, GradeQuestSeriesID: 10311, SquareID: 4, OpenGradeQuestSquareIDs: "3"},
		{ID: 6, GradeQuestSeriesID: 10311, SquareID: 6, OpenGradeQuestSquareIDs: "1"},
		{ID: 7, GradeQuestSeriesID: 10311, SquareID: 7, OpenGradeQuestSquareIDs: "4"},
	}}
	store.GradeSquareDatas = gamedata.NewOrderedMap[int, *gamedata.GradeQuestSquareDatasRecord]()
	for _, d := range []*gamedata.GradeQuestSquareDatasRecord{
		{ID: 1, SquareType: squareStart},
		{ID: 2, SquareType: squareNothing, MinActionPoint: 1, MaxActionPoint: 1},
		{ID: 3, SquareType: squareLive, TargetID: 53, MinActionPoint: 1, MaxActionPoint: 3},
		{ID: 4, SquareType: squareGoodEffect, TargetID: 1},
		{ID: 6, Name: "103期 獲得ライブPt. +5%", SquareType: squareLivePointBonus, TargetID: 103001, MinActionPoint: 1, MaxActionPoint: 1},
		{ID: 7, SquareType: squareGoal, TargetID: 57, MinActionPoint: 1, MaxActionPoint: 5},
	} {
		store.GradeSquareDatas.Put(d.ID, d)
	}
	store.GradeStages = gamedata.NewOrderedMap[int, *gamedata.GradeQuestStagesRecord]()
	store.GradeStages.Put(53, &gamedata.GradeQuestStagesRecord{ID: 53, QuestMusicsType: questMusicsThemeNoLearning, QuestMusicsDetail: 7, LivePoint: 100})
	store.GradeStages.Put(57, &gamedata.GradeQuestStagesRecord{ID: 57, QuestMusicsType: questMusicsThemeNoLearning, QuestMusicsDetail: 7, LivePoint: 120})
	store.GradeMissions = map[int][]gamedata.GradeQuestRewardsRecord{10311: {
		{ID: 1, GradeQuestSeriesID: 10311, ConditionsType: missionMainRate, ConditionsValue: 30, ConditionsValue2: 2},
		{ID: 2, GradeQuestSeriesID: 10311, ConditionsType: missionAP, ConditionsValue: 5, ConditionsValue2: 2},
		{ID: 3, GradeQuestSeriesID: 10311, ConditionsType: missionAcquired, ConditionsValue: 0, ConditionsValue2: 3},
	}}
	store.GradeMissionRewards = map[int][]gamedata.GradeQuestRewardsDatasRecord{
		1: {{RewardType: 8, RewardItemID: 1005001, RewardNum: 60}},
		2: {{RewardType: 8, RewardItemID: 1005001, RewardNum: 60}, {RewardType: 1, RewardItemID: 3001002, RewardNum: 2}},
		3: {{RewardType: 8, RewardItemID: 1005001, RewardNum: 60}},
	}
	store.GradeLivePointBonuses = map[int][]gamedata.GradeQuestLivePointBonusRecord{}
	store.GradeSteps = map[int]gamedata.GradeDatasRecord{
		1: {GradeNum: 1, GradeID: 1, GradeTier: 1},
		2: {GradeNum: 2, GradeID: 1, GradeTier: 2, RequireGradePoints: 100, GradeLiveBonus: 10},
	}
	store.GradeRewards = gamedata.NewOrderedMap[int, *gamedata.GradeRewardsRecord]()
	store.GradeRewards.Put(100002, &gamedata.GradeRewardsRecord{ID: 100002, GradeNum: 2})
	store.GradeRewardDatas = map[int][]gamedata.GradeRewardDatasRecord{100002: {{RewardType: 1, RewardItemID: 3001002, RewardNum: 5}}}
	store.GradeAddSkills = map[int64]*gamedata.GradeAddSkillsRecord{}
	for _, id := range []int64{41000001, 41000002, 41000003, 41000004, 51000001} {
		store.GradeAddSkills[id] = &gamedata.GradeAddSkillsRecord{ID: id}
	}
	return q, users, u, deckID
}

func TestGradeQuest(t *testing.T) {
	q, users, u, deckID := gradeTest(t)
	list, err := q.GetGradeQuestList(u)
	if err != nil || len(list.QuestSeasonList) != 1 || list.QuestSeasonList[0].IsLock || len(list.QuestSeasonList[0].QuestSeriesList) != 2 ||
		list.QuestSeasonList[0].QuestSeriesList[0].IsLock || !list.QuestSeasonList[0].QuestSeriesList[1].IsLock {
		t.Fatal(list, err)
	}
	if _, err := q.SetGradeQuestStart(u, &dto.GradeSeriesRequest{GradeQuestSeriesID: 10312}); !errors.Is(err, ErrBadRequest) {
		t.Fatalf("locked series: %v", err)
	}
	start, err := q.SetGradeQuestStart(u, &dto.GradeSeriesRequest{GradeQuestSeriesID: 10311})
	if err != nil || start.ActionPoint != 15 || start.CurrentSquareID != 1 || len(start.ActiveAddSkillIDList) != 1 || len(start.RewardList) != 3 {
		t.Fatal(start, err)
	}
	status := map[int]int{}
	for _, sq := range start.QuestSquareList {
		status[sq.GradeQuestSquareID] = sq.Status
	}
	if status[1] != squareActive || status[2] != squareInactiveMove || status[6] != squareInactiveMove || status[3] != squareInactive {
		t.Fatalf("squares = %+v", start.QuestSquareList)
	}

	// Squares open next to open ones, for their AP.
	if _, err := q.SetGradeQuestAction(u, &dto.GradeSquareRequest{GradeQuestSquareID: 3}); !errors.Is(err, ErrBadRequest) {
		t.Fatalf("unreachable square: %v", err)
	}
	if a, err := q.SetGradeQuestAction(u, &dto.GradeSquareRequest{GradeQuestSquareID: 2}); err != nil || a.ActionPoint != 14 || a.SquareType != squareNothing {
		t.Fatal(a, err)
	}
	if a, err := q.SetGradeQuestAction(u, &dto.GradeSquareRequest{GradeQuestSquareID: 6}); err != nil || a.ActionPoint != 13 {
		t.Fatal(a, err)
	}

	play := func(square, ap int, score int64) dto.GradeGetResultResponse {
		t.Helper()
		info, err := q.SetLiveSetting(u, &dto.SetLiveSettingRequest{StageID: square, QuestLiveType: questTypeGrade, DeckID: deckID, ResourceValue: ap})
		if err != nil {
			t.Fatal(err)
		}
		if info.QuestLiveID != questLiveID(questTypeGrade, square) || len(info.GradeAddSkillList) == 0 || info.GradeRetryCount > gradeRetryMax {
			t.Fatalf("info = %+v", info)
		}
		if _, err := q.SetFinish(u, &dto.SetFinishRequest{QuestLiveID: info.QuestLiveID, Score: &score}); err != nil {
			t.Fatal(err)
		}
		res, err := q.GetGradeResult(u, &dto.GradeGetResultRequest{QuestLiveID: info.QuestLiveID})
		if err != nil {
			t.Fatal(err)
		}
		return res
	}
	if _, err := q.SetLiveSetting(u, &dto.SetLiveSettingRequest{StageID: 3, QuestLiveType: questTypeGrade, DeckID: deckID, ResourceValue: 4}); !errors.Is(err, ErrBadRequest) {
		t.Fatalf("AP past the square's max: %v", err)
	}
	// live Pt. = √LOVE × AP: 100 × 2.
	if res := play(3, 2, 10000); res.AddLivePoint != 200 || res.ActionPoint != 11 || res.GoalClearData != nil {
		t.Fatalf("result = %+v", res)
	}
	a, err := q.SetGradeQuestAction(u, &dto.GradeSquareRequest{GradeQuestSquareID: 4})
	if err != nil || len(a.AddSkillIDList) != gradeLotSize {
		t.Fatal(a, err)
	}
	if _, err := q.SetGradeQuestAddSkill(u, &dto.GradeSetQuestAddSkillRequest{GradeQuestSquareID: 4, GradeAddSkillsID: 51000001}); !errors.Is(err, ErrBadRequest) {
		t.Fatalf("skill not offered: %v", err)
	}
	if _, err := q.SetGradeQuestAddSkill(u, &dto.GradeSetQuestAddSkillRequest{GradeQuestSquareID: 4, GradeAddSkillsID: a.AddSkillIDList[0]}); err != nil {
		t.Fatal(err)
	}

	// A retired live spends no AP.
	info, err := q.SetLiveSetting(u, &dto.SetLiveSettingRequest{StageID: 7, QuestLiveType: questTypeGrade, DeckID: deckID, ResourceValue: 3})
	if err != nil {
		t.Fatal(err)
	}
	if r, err := q.SetRetire(u, &dto.SetRetireRequest{QuestLiveID: info.QuestLiveID}); err != nil || r.ReturnResource != 3 {
		t.Fatal(r, err)
	}
	// 40 of 120: a third of the main live.
	if res := play(7, 1, 1600); res.AddLivePoint != 40 || res.GoalClearData != nil {
		t.Fatalf("result = %+v", res)
	}
	// Reaching 120 clears: missions 1 (30%) and 2 (5 AP left) pay; 3 (no
	// add effect got) does not. 120 Grade Pt. reach Grade 2.
	res := play(7, 1, 6400)
	gc := res.GoalClearData
	if gc == nil || len(gc.ClearGradeQuestRewardsIDList) != 2 || gc.GradeUpData == nil || gc.GradeUpData.AfterGradeNum != 2 || !gc.IsNotReceivedGradeReward {
		t.Fatalf("goal = %+v", gc)
	}
	if n, _ := itemCount(users, u, 3001002); n != 2 {
		t.Fatalf("mission items = %d", n)
	}
	top, err := q.GetQuestTop(u)
	if err != nil || top.GradeDetail.GradeNum != 2 || top.GradeDetail.TotalGradePoint != 120 || !top.GradeDetail.IsNotReceivedGradeReward ||
		top.GradeDetail.GradeRewards[0].RewardStatus != gradeRewardAchieved {
		t.Fatal(top.GradeDetail, err)
	}
	// The run is over; the series is cleared and opens the next; the bonus
	// square's +5% is kept.
	list, _ = q.GetGradeQuestList(u)
	if s := list.QuestSeasonList[0].QuestSeriesList; s[0].ClearStatus != gradeClearCleared || s[0].PlayStatus != gradePlayNone || s[1].IsLock {
		t.Fatalf("series = %+v", s)
	}
	if b := list.PointBonusList; len(b) != 2 || b[0].BonusValue != 10 || b[1].BonusValue != 5 || b[1].TargetNum != 103 {
		t.Fatalf("bonuses = %+v", b)
	}
	if _, err := q.SetGradeQuestAction(u, &dto.GradeSquareRequest{GradeQuestSquareID: 2}); !errors.Is(err, ErrBadRequest) {
		t.Fatalf("action after the run: %v", err)
	}

	// The grade prize.
	r, err := q.SetGradeReward(u)
	if err != nil || r.GradeRewards[0].RewardStatus != gradeRewardReceivedSts {
		t.Fatal(r, err)
	}
	if n, _ := itemCount(users, u, 3001002); n != 7 {
		t.Fatalf("items after the prize = %d", n)
	}

	// A give up pays missions it achieves; mission 3 needs a clear.
	if _, err := q.SetGradeQuestStart(u, &dto.GradeSeriesRequest{GradeQuestSeriesID: 10311}); err != nil {
		t.Fatal(err)
	}
	if ret, err := q.SetGradeQuestRetire(u, &dto.GradeSeriesRequest{GradeQuestSeriesID: 10311}); err != nil || len(ret.ClearGradeQuestRewardsIDList) != 0 || ret.GradeUpData != nil {
		t.Fatal(ret, err)
	}
	// Dream conditions see the Grade.
	if n, _ := q.userGradeNum(u); n != 2 {
		t.Fatalf("grade = %d", n)
	}
}
