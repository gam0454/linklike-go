package service

import (
	"testing"
	"time"

	"link-like-lovelive/internal/dto"
	"link-like-lovelive/internal/enums"
	"link-like-lovelive/internal/gamedata"
	"link-like-lovelive/internal/userdata"
)

// Raid event 900 began a day ago with 2 plays (and 1 more an hour ago,
// another in an hour): series 9001 with stages 90011 (rank 1, level 10)
// and 90012 (rank 2, after 90011 is cleared). The whole rewards come at
// 100 points of all players, the personal ones at 200 of the player's.
func raidTest(t *testing.T) (*QuestService, userdata.Store, *userdata.User, string) {
	t.Helper()
	q, users, u, deckID := questTest(t)
	store := q.store
	now := time.Now()
	start, end := now.Add(-24*time.Hour), now.Add(48*time.Hour)
	store.RaidEvents = gamedata.NewOrderedMap[int, *gamedata.RaidEventsRecord]()
	store.RaidEvents.Put(900, &gamedata.RaidEventsRecord{ID: 900, DropNumUp: 200, InfoStartTime: start, InfoEndTime: end.Add(24 * time.Hour), StartTime: start, EndTime: end})
	store.RaidQuestSeries = map[int][]gamedata.RaidQuestSeriesRecord{900: {{ID: 9001, RaidEventID: 900, StartTime: start, EndTime: end}}}
	store.RaidQuestStages = gamedata.NewOrderedMap[int, *gamedata.RaidQuestStagesRecord]()
	for _, st := range []*gamedata.RaidQuestStagesRecord{
		{ID: 90011, RaidQuestSeriesID: 9001, OrderID: 1, QuestRank: 1, QuestLevel: 10, Score1: 10, Score2: 20, Score3: 30, StylePoint: 500},
		{ID: 90012, RaidQuestSeriesID: 9001, OrderID: 2, QuestRank: 2, QuestLevel: 20, Score1: 10, Score2: 20, Score3: 30},
	} {
		st.QuestMusicsType, st.QuestMusicsDetail = questMusicsThemeNoLearning, 7
		store.RaidQuestStages.Put(st.ID, st)
	}
	store.RaidReleaseConditions = map[int][]gamedata.RaidQuestReleaseConditionRecord{
		90012: {{ConditionsType: raidReleaseStageClear, ConditionsValue: 90011, StartTime: start, EndTime: end}},
	}
	store.RaidDropRateUps = []gamedata.RaidQuestDropRateUpRecord{{ID: 101, Flame: raidDropRateUpPiece}, {ID: 201, Flame: raidDropRateUpCharm}}
	store.RaidResources = map[int]*gamedata.RaidResourceRecord{900: {ID: 1, RaidEventID: 900, DefaultNum: 2, Limit: 99, AddLimit: 2}}
	store.RaidResourceAddDates = map[int][]gamedata.RaidResourceAddDateRecord{1: {
		{RaidResourceID: 1, AddNum: 1, AddTime: now.Add(-time.Hour)},
		{RaidResourceID: 1, AddNum: 1, AddTime: now.Add(time.Hour)},
	}}
	store.RaidResourceRecoveries = map[int][]gamedata.RaidResourceRecoveryDatasRecord{1: {
		{RaidResourceID: 1, Order: 1, RequireItemType: 3, RequireItemID: freeSiscaItemID, RequireItemNum: 50},
		{RaidResourceID: 1, Order: 2, RequireItemType: 3, RequireItemID: freeSiscaItemID, RequireItemNum: 75},
	}}
	store.RaidRewards = map[int][]gamedata.RaidRewardsRecord{900: {
		{ID: 1, RaidEventID: 900, RewardType: raidRewardWhole, RequirePointAmount: 100},
		{ID: 2, RaidEventID: 900, RewardType: raidRewardPersonal, RequirePointAmount: 200},
		{ID: 3, RaidEventID: 900, RewardType: raidRewardPersonal, RequirePointAmount: 100000},
	}}
	store.RaidRewardDatas = map[int][]gamedata.RaidRewardDatasRecord{
		1: {{ID: 11, RaidRewardsID: 1, RewardType: 3, RewardItemID: freeSiscaItemID, RewardNum: 30}},
		2: {{ID: 21, RaidRewardsID: 2, RewardType: 1, RewardItemID: 3001002, RewardNum: 2}},
		3: {{ID: 31, RaidRewardsID: 3, RewardType: 1, RewardItemID: 3001002, RewardNum: 9}},
	}
	for _, id := range []int{petalCoinItemID, 3006001, 3006002, 3006003, 3006012, 3006013, 3006213, 3006214} {
		store.Items.Put(id, &gamedata.ItemsRecord{ID: id})
	}
	return q, users, u, deckID
}

// raidPlay plays a live of stage with score.
func raidPlay(t *testing.T, q *QuestService, u *userdata.User, deckID string, stage int, score int64) dto.RaidEventGetResultResponse {
	t.Helper()
	info, err := q.SetLiveSetting(u, &dto.SetLiveSettingRequest{StageID: stage, QuestLiveType: questTypeRaid, DeckID: deckID})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := q.SetStart(u, &dto.SetStartRequest{QuestLiveID: info.QuestLiveID}); err != nil {
		t.Fatal(err)
	}
	if _, err := q.SetFinish(u, &dto.SetFinishRequest{QuestLiveID: info.QuestLiveID, Score: &score}); err != nil {
		t.Fatal(err)
	}
	res, err := q.GetRaidEventResult(u, &dto.RaidEventGetResultRequest{QuestLiveID: info.QuestLiveID})
	if err != nil {
		t.Fatal(err)
	}
	return res
}

func rewardNum(list []dto.QuestReward, itemID int, typ int64) int64 {
	var n int64
	for _, r := range list {
		if r.ItemID == itemID && r.RewardType == typ {
			n += r.ItemNum
		}
	}
	return n
}

func TestQuestRaidEvent(t *testing.T) {
	q, users, u, deckID := raidTest(t)
	top, err := q.GetQuestTop(u)
	if err != nil {
		t.Fatal(err)
	}
	if top.RaidEventID != 900 || top.RaidEventStatus != int(enums.RaidEventStatusOpen) || top.RaidEventStartDatetime == nil {
		t.Fatalf("quest top = %+v", top)
	}
	info, err := q.GetRaidEventTopInfo(u, &dto.RaidEventIDRequest{RaidEventID: 900})
	if err != nil {
		t.Fatal(err)
	}
	// 2 at the start and 1 an hour ago; the next one in an hour.
	if info.Status != enums.RaidEventStatusOpen || info.RaidStamina.StaminaNow != 3 || info.RaidStamina.StaminaRecoveredTime.Before(time.Now()) ||
		len(info.Stages) != 1 || info.Stages[0].LockStatus != enums.RaidEventQuestLockStatusOpen ||
		info.PieceRaidQuestDropRateUpID != 101 || info.CharmRaidQuestDropRateUpID != 201 || info.IsNotReceivedPointReward {
		t.Fatalf("top info = %+v", info)
	}
	list, err := q.GetRaidEventStageList(u, &dto.RaidEventGetStageListRequest{QuestSeriesID: 9001})
	if err != nil {
		t.Fatal(err)
	}
	if len(list.StageList) != 2 || list.StageList[0].IsLock || !list.StageList[1].IsLock {
		t.Fatalf("stages = %+v", list.StageList)
	}
	if _, err := q.SetLiveSetting(u, &dto.SetLiveSettingRequest{StageID: 90012, QuestLiveType: questTypeRaid, DeckID: deckID}); err == nil {
		t.Fatal("locked stage 90012 was played")
	}

	// A failed live costs nothing and gives no points.
	if res := raidPlay(t, q, u, deckID, 90011, 5); res.QuestResult || res.AddPoint != 0 {
		t.Fatalf("failed result = %+v", res)
	}
	// 3 stars on level 10: 10 × 20 × 3 = 600 points; the first clear and
	// three stars pay 100 SIsCa each; the drops are doubled (DropNumUp 200).
	res := raidPlay(t, q, u, deckID, 90011, 30)
	if !res.QuestResult || res.AddPoint != 600 || res.PersonalTotalPoint != 600 || !res.FirstClearFlag || !res.FirstCompleteClearFlag ||
		res.AddStylePoint != 500 || res.RaidEventID != 900 ||
		rewardNum(res.RewardList, freeSiscaItemID, raidRewardFirstClear) != 100 || rewardNum(res.RewardList, freeSiscaItemID, raidRewardGet3Stars) != 100 ||
		rewardNum(res.RewardList, petalCoinItemID, raidRewardNormal) != 100 || rewardNum(res.RewardList, 3006012, raidRewardRare) != 2 ||
		len(res.EventPointRewardList) != 1 || res.EventPointRewardList[0].ItemID != 3001002 {
		t.Fatalf("result = %+v", res)
	}
	if r, err := q.GetResult(u, &dto.QuestLiveIDRequest{QuestLiveID: "9_90011"}); err != nil || r.StageID != 90011 || !r.QuestResult {
		t.Fatalf("quest result = %+v, %v", r, err)
	}
	if n, _ := itemCount(users, u, 3001002); n != 2 {
		t.Fatalf("personal reward items = %d", n)
	}

	info, err = q.GetRaidEventTopInfo(u, &dto.RaidEventIDRequest{RaidEventID: 900})
	if err != nil {
		t.Fatal(err)
	}
	if info.RaidStamina.StaminaNow != 2 || info.TotalPoint != 600 || info.PersonalTotalPoint != 600 || info.Stages[0].QuestTotalPoint != 600 ||
		!info.IsNotReceivedPointReward || info.PointRewards[0].RewardStatus != enums.RaidEventRewardStatusAchievedNotReceived ||
		info.PersonalPointRewards[0].RewardStatus != enums.RaidEventRewardStatusAchievedReceived ||
		info.PersonalPointRewards[1].RewardStatus != enums.RaidEventRewardStatusUnachieved {
		t.Fatalf("top info = %+v", info)
	}

	// The whole reward is claimed once.
	before, _ := users.UserByPlayerID(u.PlayerID)
	set, err := q.SetRaidEventReward(u, &dto.RaidEventSetRewardRequest{RaidEventID: 900, TotalPoint: 600})
	if err != nil {
		t.Fatal(err)
	}
	after, _ := users.UserByPlayerID(u.PlayerID)
	if set.PointRewards[0].RewardStatus != enums.RaidEventRewardStatusAchievedReceived || after.JewelFree != before.JewelFree+30 {
		t.Fatalf("set reward = %+v, SIsCa %d -> %d", set, before.JewelFree, after.JewelFree)
	}
	if _, err := q.SetRaidEventReward(u, &dto.RaidEventSetRewardRequest{RaidEventID: 900}); err != nil {
		t.Fatal(err)
	}
	if again, _ := users.UserByPlayerID(u.PlayerID); again.JewelFree != after.JewelFree {
		t.Fatalf("whole reward paid twice: %d -> %d", after.JewelFree, again.JewelFree)
	}

	// Stage 90012 opens; a skip of 90011 counts 80% of its best (24: 2
	// stars, 400 points) and spends a play.
	list, _ = q.GetRaidEventStageList(u, &dto.RaidEventGetStageListRequest{QuestSeriesID: 9001})
	if list.StageList[1].IsLock || list.StageList[0].HighScore != 30 {
		t.Fatalf("stages = %+v", list.StageList)
	}
	skip, err := q.SkipQuest(u, &dto.SkipQuestRequest{QuestLiveType: questTypeRaid, StageID: 90011, SkipCount: 2})
	if err != nil {
		t.Fatal(err)
	}
	if skip.AddOnceEventPoint != 400 || skip.EventPersonalTotalPoint != 1400 || skip.RaidStamina.StaminaNow != 0 || len(skip.SkipRewardList) != 2 {
		t.Fatalf("skip = %+v", skip)
	}
	if _, err := q.SkipQuest(u, &dto.SkipQuestRequest{QuestLiveType: questTypeRaid, StageID: 90011, SkipCount: 1}); err == nil {
		t.Fatal("skipped without plays")
	}
	if _, err := q.SetLiveSetting(u, &dto.SetLiveSettingRequest{StageID: 90011, QuestLiveType: questTypeRaid, DeckID: deckID}); err == nil {
		t.Fatal("played without plays")
	}

	// Plays are bought with SIsCa at the day's prices (50, then 75), two a
	// day.
	setJewel := func(n int64) {
		got, _ := users.UserByPlayerID(u.PlayerID)
		got.JewelFree, got.JewelPaidApple, got.JewelPaidGoogle = n, 0, 0
		if err := users.UpdateUser(got); err != nil {
			t.Fatal(err)
		}
	}
	setJewel(100)
	if _, err := q.RecoveryRaidEventStamina(u, &dto.RaidEventRecoveryStaminaRequest{RaidEventID: 900, RecoveryCount: 2}); err == nil {
		t.Fatal("recovered 2 plays (125 SIsCa) with 100 SIsCa")
	}
	setJewel(200)
	rec, err := q.RecoveryRaidEventStamina(u, &dto.RaidEventRecoveryStaminaRequest{RaidEventID: 900, RecoveryCount: 2})
	if err != nil {
		t.Fatal(err)
	}
	if rec.RaidStamina.StaminaNow != 2 || rec.JewelStRecoveryCount != 2 {
		t.Fatalf("recovery = %+v", rec)
	}
	if got, _ := users.UserByPlayerID(u.PlayerID); got.JewelFree != 75 {
		t.Fatalf("SIsCa = %d", got.JewelFree)
	}
	if _, err := q.RecoveryRaidEventStamina(u, &dto.RaidEventRecoveryStaminaRequest{RaidEventID: 900, RecoveryCount: 1}); err == nil {
		t.Fatal("recovered past the daily limit")
	}
	if ri, err := q.GetRaidEventStaminaRecoveryInfo(u, &dto.RaidEventIDRequest{RaidEventID: 900}); err != nil || ri.RaidStamina.StaminaNow != 2 || ri.JewelStRecoveryCount != 2 {
		t.Fatalf("recovery info = %+v, %v", ri, err)
	}

	// Stage data: skippable, its one-time rewards received.
	data, err := q.GetRaidEventStageData(u, &dto.RaidEventGetStageDataRequest{QuestStageID: 90011})
	if err != nil {
		t.Fatal(err)
	}
	if !data.IsSkip || data.ClearStatus != 3 || data.BestLoveMusicID != 7 || !data.StageRewardList[0].IsReceived || len(data.MusicList) != 1 {
		t.Fatalf("stage data = %+v", data)
	}

	// Join message and dreams.
	if _, err := q.SetRaidEventJoinMessage(u, &dto.RaidEventSetJoinMessageRequest{RaidEventID: 900, Message: "よろしく"}); err != nil {
		t.Fatal(err)
	}
	if _, err := q.SetRaidEventUserDream(u, &dto.RaidEventSetUserDreamRequest{RaidID: 900, PlayerName: "P", Message: "夢"}); err != nil {
		t.Fatal(err)
	}
	dreams, err := q.GetRaidEventUserDreams(u, &dto.RaidEventGetDreamRequest{RaidID: 900})
	if err != nil {
		t.Fatal(err)
	}
	if len(dreams.Dream) != 1 || len(dreams.Dream[0].Candidates) != 1 || dreams.Dream[0].Candidates[0].Message != "夢" || dreams.Dream[0].Candidates[0].UserID != u.PlayerID {
		t.Fatalf("dreams = %+v", dreams)
	}
	info, _ = q.GetRaidEventTopInfo(u, &dto.RaidEventIDRequest{RaidEventID: 900})
	if !info.IsJoin || info.JoinMessage != "よろしく" {
		t.Fatalf("top info = %+v", info)
	}
}

func TestReplayRaidEvent(t *testing.T) {
	start := time.Date(2026, 2, 20, 3, 0, 0, 0, time.UTC)
	s := &gamedata.Store{
		RaidEvents:      gamedata.NewOrderedMap[int, *gamedata.RaidEventsRecord](),
		RaidQuestSeries: map[int][]gamedata.RaidQuestSeriesRecord{900: {{ID: 9001, RaidEventID: 900, StartTime: start, EndTime: start.Add(24 * time.Hour)}}},
		RaidQuestStages: gamedata.NewOrderedMap[int, *gamedata.RaidQuestStagesRecord](),
		RaidReleaseConditions: map[int][]gamedata.RaidQuestReleaseConditionRecord{
			90011: {{StartTime: start, EndTime: start.Add(24 * time.Hour)}},
		},
		RaidResources:        map[int]*gamedata.RaidResourceRecord{900: {ID: 1}},
		RaidResourceAddDates: map[int][]gamedata.RaidResourceAddDateRecord{1: {{AddTime: start.Add(4 * time.Hour)}}},
	}
	s.RaidEvents.Put(900, &gamedata.RaidEventsRecord{ID: 900, InfoStartTime: start, InfoEndTime: start.Add(48 * time.Hour), StartTime: start, EndTime: start.Add(24 * time.Hour)})
	s.RaidQuestStages.Put(90011, &gamedata.RaidQuestStagesRecord{ID: 90011, RaidQuestSeriesID: 9001})
	now := time.Date(2026, 12, 10, 1, 0, 0, 0, time.UTC)
	if err := s.ReplayRaidEvent(900, now); err != nil {
		t.Fatal(err)
	}
	ev, _ := s.RaidEvents.Get(900)
	want := time.Date(2026, 12, 9, 3, 0, 0, 0, time.UTC)
	if !ev.StartTime.Equal(want) || !ev.EndTime.Equal(want.Add(24*time.Hour)) ||
		!s.RaidQuestSeries[900][0].StartTime.Equal(want) ||
		!s.RaidReleaseConditions[90011][0].StartTime.Equal(want) ||
		!s.RaidResourceAddDates[1][0].AddTime.Equal(want.Add(4*time.Hour)) {
		t.Fatalf("replayed = %+v", ev)
	}
}
