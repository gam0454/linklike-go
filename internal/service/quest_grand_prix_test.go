package service

import (
	"errors"
	"maps"
	"testing"
	"time"

	"link-like-lovelive/internal/dto"
	"link-like-lovelive/internal/enums"
	"link-like-lovelive/internal/gamedata"
	"link-like-lovelive/internal/userdata"
)

// Grand prix 900 began three days ago: series 9001 (A, no daily limit)
// with stages 90011 (rank 1) and 90012 (rank 2, the day after 90011 is
// cleared), and series 9002 (B, one live a day) with stage 90021. Music 7
// has one singer (x3.00).
func gpTest(t *testing.T) (*QuestService, userdata.Store, *userdata.User, string) {
	t.Helper()
	q, users, u, deckID := questTest(t)
	store := q.store
	now := time.Now()
	start, end := now.Add(-72*time.Hour), now.Add(48*time.Hour)
	m7, _ := store.Musics.Get(7)
	m7.SingerCharacterID = "1022"
	store.GrandPrix = gamedata.NewOrderedMap[int, *gamedata.GrandPrixRecord]()
	store.GrandPrix.Put(900, &gamedata.GrandPrixRecord{ID: 900, GrandPrixType: 1, InfoStartTime: start, InfoEndTime: end.Add(24 * time.Hour), StartTime: start, EndTime: end})
	store.GrandPrixQuestSeries = map[int][]gamedata.GrandPrixQuestSeriesRecord{900: {
		{ID: 9001, GrandPrixesID: 900, OrderID: 1, StartTime: start, EndTime: end},
		{ID: 9002, GrandPrixesID: 900, OrderID: 2, PlayLimitCount: 1, RetireLimitCount: 1, StartTime: start, EndTime: end},
	}}
	store.GrandPrixQuestStages = gamedata.NewOrderedMap[int, *gamedata.GrandPrixQuestStagesRecord]()
	for _, st := range []*gamedata.GrandPrixQuestStagesRecord{
		{ID: 90011, GrandPrixSeriesID: 9001, OrderID: 1, QuestRank: 1, Score1: 10, Score2: 20, Score3: 30, StylePoint: 500,
			ScoreBonusValue0: 10000, ScoreBonusValue1: 10000, ScoreBonusValue2: 10000, ScoreBonusValue3: 10000},
		{ID: 90012, GrandPrixSeriesID: 9001, OrderID: 2, QuestRank: 2, Score1: 10, Score2: 20, Score3: 30,
			ScoreBonusValue0: 10000, ScoreBonusValue1: 10500, ScoreBonusValue2: 10750, ScoreBonusValue3: 11000},
		{ID: 90021, GrandPrixSeriesID: 9002, OrderID: 1, QuestRank: 1, Score1: 10, Score2: 20, Score3: 30,
			ScoreBonusValue0: 10000, ScoreBonusValue1: 10000, ScoreBonusValue2: 10000, ScoreBonusValue3: 10000},
	} {
		st.QuestMusicsType, st.QuestMusicsDetail = questMusicsThemeNoLearning, 7
		store.GrandPrixQuestStages.Put(st.ID, st)
	}
	store.GrandPrixReleaseConditions = map[int][]gamedata.GrandPrixReleaseConditionRecord{
		90012: {{ConditionsType: gpReleaseStageClear, ConditionsValue: 90011, StartTime: start, EndTime: end}},
	}
	store.GrandPrixDailyPoints = []gamedata.GrandPrixDailyPointsRecord{
		{MinRank: 1, MaxRank: 10, BasePoint: 2910000, AdditionalPoint: 10000, CalculationType: gpDailyPointsByRank},
	}
	store.GrandPrixRewards = map[int][]gamedata.GrandPrixRewardsRecord{900: {
		{ID: 1, GrandPrixesID: 900, GrandPrixRewardType: gpRewardPersonal, MinTargetNum: 1, MaxTargetNum: 1},
		{ID: 2, GrandPrixesID: 900, GrandPrixRewardType: gpRewardPersonal, MinTargetNum: 2, MaxTargetNum: 10},
	}}
	store.GrandPrixRewardDatas = map[int][]gamedata.GrandPrixRewardDatasRecord{
		1: {{ID: 11, GrandPrixRewardsID: 1, RewardType: 1, RewardItemID: 3001002, RewardNum: 3, LifeTimeDay: 30, RewardTextID: 5}},
		2: {{ID: 21, GrandPrixRewardsID: 2, RewardType: 1, RewardItemID: 3001002, RewardNum: 1}},
	}
	store.PresentTexts = map[int]string{5: "1位のプライズです。"}
	return q, users, u, deckID
}

// gpPlay plays a counted (or rehearsal) live of stage with score.
func gpPlay(t *testing.T, q *QuestService, u *userdata.User, deckID string, stage int, score int64, rehearsal bool) dto.GrandPrixGetResultResponse {
	t.Helper()
	info, err := q.SetLiveSetting(u, &dto.SetLiveSettingRequest{StageID: stage, QuestLiveType: questTypeGrandPrix, DeckID: deckID, IsRehearsal: rehearsal})
	if err != nil {
		t.Fatal(err)
	}
	if info.GrandPrixID != 900 || info.GrandPrixIsRehearsal != rehearsal {
		t.Fatalf("live info = %+v", info)
	}
	if _, err := q.SetStart(u, &dto.SetStartRequest{QuestLiveID: info.QuestLiveID}); err != nil {
		t.Fatal(err)
	}
	if _, err := q.SetFinish(u, &dto.SetFinishRequest{QuestLiveID: info.QuestLiveID, Score: &score}); err != nil {
		t.Fatal(err)
	}
	res, err := q.GetGrandPrixResult(u, &dto.GrandPrixGetResultRequest{QuestLiveID: info.QuestLiveID})
	if err != nil {
		t.Fatal(err)
	}
	return res
}

func bonusValue(list []dto.GrandPrixPointBonus, typ enums.GrandPrixPointBonusType) int {
	for _, b := range list {
		if b.TargetType == typ {
			return b.BonusValue
		}
	}
	return -1
}

func TestQuestGrandPrix(t *testing.T) {
	q, users, u, deckID := gpTest(t)
	top, err := q.GetQuestTop(u)
	if err != nil {
		t.Fatal(err)
	}
	if !top.GrandPrixOpen || top.GrandPrixID != 900 || top.GrandPrixStatus != int(enums.GrandPrixStatusOpen) {
		t.Fatalf("quest top = %+v", top)
	}
	list, err := q.GetGrandPrixStageList(u, &dto.GrandPrixGetStageListRequest{QuestID: 9001})
	if err != nil {
		t.Fatal(err)
	}
	if len(list.StageList) != 2 || list.StageList[0].IsLock || !list.StageList[1].IsLock || list.StageList[0].PlayCountBonusValue != 10000 {
		t.Fatalf("stages = %+v", list.StageList)
	}

	// 100000 × x1.00 (rank) × x3.00 (one singer) ÷ 1000 = 300.
	res := gpPlay(t, q, u, deckID, 90011, 100000, false)
	if !res.QuestResult || res.DailyScore != 300 || res.BeforeHighScore != 0 || !res.FirstClearFlag || res.AddStylePoint != 500 ||
		bonusValue(res.PointBonusList, enums.GrandPrixPointBonusTypeSingerCount) != 30000 ||
		bonusValue(res.PointBonusList, enums.GrandPrixPointBonusTypePlayCount) != 10000 {
		t.Fatalf("result = %+v", res)
	}
	if r, err := q.GetResult(u, &dto.QuestLiveIDRequest{QuestLiveID: "6_90011"}); err != nil || r.StageID != 90011 || !r.QuestResult {
		t.Fatalf("quest result = %+v, %v", r, err)
	}
	// A rehearsal neither counts nor records.
	if res := gpPlay(t, q, u, deckID, 90011, 200000, true); !res.IsRehearsal || res.DailyScore != 600 {
		t.Fatalf("rehearsal = %+v", res)
	}
	// Rank 2 opens the next game day only.
	if _, err := q.GetLiveSetting(u, &dto.GetLiveSettingRequest{StageID: 90012, QuestLiveType: questTypeGrandPrix}); !errors.Is(err, ErrBadRequest) {
		t.Fatalf("rank 2 on the clear day: %v", err)
	}
	// Series B allows one live a day; rehearsals are not limited.
	gpPlay(t, q, u, deckID, 90021, 50000, false)
	if _, err := q.SetLiveSetting(u, &dto.SetLiveSettingRequest{StageID: 90021, QuestLiveType: questTypeGrandPrix, DeckID: deckID}); !errors.Is(err, ErrBadRequest) {
		t.Fatalf("second live of series B: %v", err)
	}
	gpPlay(t, q, u, deckID, 90021, 50000, true)

	sel, err := q.GetGrandPrixStageSelect(u, &dto.GrandPrixIDRequest{GrandPrixID: 900})
	if err != nil {
		t.Fatal(err)
	}
	// Today: 300 (A) + 150 (B); rank 1 of 1 would score 3,000,000.
	if sel.DailyTotalPoint != 450 || len(sel.Stages) != 2 || sel.Stages[0].DailyPoint != 300 || sel.Stages[0].PlayCount != 1 ||
		sel.Stages[1].PlayableCount != 0 || sel.PredicatedRankingScoreInfo.RankingScore != 3000000 || sel.StageRankingInfoList[0].Rank != 1 {
		t.Fatalf("stage select = %+v", sel)
	}

	// Two days ago u played; yesterday not: 3,000,000 then 90% of it.
	twoDaysAgo := gameDayOf(time.Now().Add(-48 * time.Hour))
	live := &userdata.QuestLive{ID: "6_90011", QuestType: questTypeGrandPrix, StageID: 90011, MusicID: 7}
	if err := users.SetQuestLive(u.ID, live); err != nil {
		t.Fatal(err)
	}
	if err := users.FinishGrandPrixQuest(u.ID, live, &userdata.GrandPrixQuestPlay{SeriesID: 9001, StageID: 90011, Day: twoDaysAgo, Stars: 3, Point: 10, At: time.Now()}, nil); err != nil {
		t.Fatal(err)
	}
	info, err := q.GetGrandPrixTopInfo(u, &dto.GrandPrixIDRequest{GrandPrixID: 900})
	if err != nil {
		t.Fatal(err)
	}
	if info.PersonalTotalPoint != 5700000 || info.PersonalRanking != 1 || len(info.GetPoints) != 2 ||
		info.GetPoints[1].GetPointType != enums.GrandPrixGetPointTypeGuarantee || len(info.PersonalRewards) != 2 {
		t.Fatalf("top info = %+v", info)
	}
	rank, err := q.GetGrandPrixRankingList(u, &dto.GrandPrixGetRankingListRequest{GrandPrixID: 900, RankingType: gpRankingToday})
	if err != nil || rank.MyRank != 1 || len(rank.PointRankings) != 1 || rank.PointRankings[0].Point != 450 {
		t.Fatalf("ranking = %+v, %v", rank, err)
	}
	// Stage 90011 was cleared on an earlier day now: rank 2 is open.
	list, _ = q.GetGrandPrixStageList(u, &dto.GrandPrixGetStageListRequest{QuestID: 9001})
	if list.StageList[1].IsLock {
		t.Fatalf("rank 2 still locked: %+v", list.StageList)
	}

	// Once it ends, rank 1's rewards go to the present box, once.
	gp, _ := q.store.GrandPrix.Get(900)
	gp.EndTime = time.Now().Add(-time.Minute)
	for range 2 {
		if _, err := q.GetGrandPrixTopInfo(u, &dto.GrandPrixIDRequest{GrandPrixID: 900}); err != nil {
			t.Fatal(err)
		}
	}
	presents, err := users.Presents(u.ID, 0, 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(presents) != 1 || presents[0].ItemID != 3001002 || presents[0].Num != 3 || presents[0].Comment != "1位のプライズです。" ||
		presents[0].LifeTimeDays == nil || *presents[0].LifeTimeDays != 30 {
		t.Fatalf("presents = %+v", presents)
	}
}

func TestGrandPrixRates(t *testing.T) {
	for n, want := range map[int]int{1: 10000, 3: 10000, 4: 9500, 5: 9200, 6: 8900, 18: 5300, 19: 5000, 30: 5000} {
		if got := gpPlayCountRate(n); got != want {
			t.Errorf("play count %d: %d, want %d", n, got, want)
		}
	}
	q := &QuestService{store: &gamedata.Store{GrandPrixDailyPoints: []gamedata.GrandPrixDailyPointsRecord{
		{MinRank: 1, MaxRank: 10, BasePoint: 2910000, AdditionalPoint: 10000, CalculationType: gpDailyPointsByRank},
		{MinRank: 11, MaxRank: 100, BasePoint: 2455000, AdditionalPoint: 5000, CalculationType: gpDailyPointsByRank},
		{MinRank: 5001, MaxRank: 10000, BasePoint: 50000, AdditionalPoint: 90, CalculationType: gpDailyPointsByRatio},
	}}}
	for _, c := range []struct {
		rank, players int
		want          int64
	}{{1, 1, 3000000}, {10, 20, 2910000}, {11, 20, 2900000}, {0, 5, 0}, {1000, 1000, 50000}} {
		if got := q.rankingScore(c.rank, c.players); got != c.want {
			t.Errorf("rank %d of %d: %d, want %d", c.rank, c.players, got, c.want)
		}
	}
}

// The ranking score floor and safety points follow when a grand prix was
// held, even when it is replayed now.
func TestGrandPrixRulesByTerm(t *testing.T) {
	q, _, _, _ := gpTest(t)
	for _, c := range []struct {
		held   time.Time
		rate   int64
		safety bool
	}{
		{time.Date(2025, 3, 11, 12, 0, 0, 0, gameDayZone), 0, true},
		{time.Date(2025, 4, 11, 12, 0, 0, 0, gameDayZone), 75, false},
		{time.Date(2025, 6, 15, 12, 0, 0, 0, gameDayZone), 75, false},
		{time.Date(2025, 7, 10, 12, 0, 0, 0, gameDayZone), 90, false},
	} {
		gp := &gamedata.GrandPrixRecord{ID: 901, StartTime: c.held, EndTime: c.held.Add(5 * 24 * time.Hour)}
		q.store.GrandPrix.Put(901, gp)
		q.store.GrandPrixShifts = nil
		if err := q.store.ReplayGrandPrix(901, time.Now()); err != nil {
			t.Fatal(err)
		}
		g := &gpState{gp: gp}
		if got := q.gpGuaranteeRate(g); got != c.rate || q.safetyPoints(gp) != c.safety || gp.StartTime.Equal(c.held) {
			t.Fatalf("held %v: rate %d, safety %v, start %v", c.held, got, q.safetyPoints(gp), gp.StartTime)
		}
	}
}

// Safety points: a finished day's series best is at least 80% of the
// player's best play of the series so far, also on a day not played.
func TestGrandPrixSafetyPoints(t *testing.T) {
	gp := &gamedata.GrandPrixRecord{ID: 1, EndTime: time.Now().Add(time.Hour)}
	g := &gpState{gp: gp, now: time.Now(), today: "2024-01-05", safety: true, days: []userdata.GrandPrixQuestDay{
		{UserID: 1, SeriesID: 1, Day: "2024-01-01", BestPoint: 1000},
		{UserID: 1, SeriesID: 2, Day: "2024-01-01", BestPoint: 500},
		{UserID: 1, SeriesID: 1, Day: "2024-01-02", BestPoint: 300},
		{UserID: 1, SeriesID: 1, Day: "2024-01-04", BestPoint: 900},
		{UserID: 2, SeriesID: 1, Day: "2024-01-02", BestPoint: 100},
		{UserID: 1, SeriesID: 1, Day: "2024-01-05", BestPoint: 10},
	}}
	for _, c := range []struct {
		day    string
		series int
		want   map[int64]int64
	}{
		{"2024-01-01", 0, map[int64]int64{1: 1500}},
		{"2024-01-02", 0, map[int64]int64{1: 800 + 400, 2: 100}},
		{"2024-01-03", 1, map[int64]int64{1: 800, 2: 80}},
		{"2024-01-04", 0, map[int64]int64{1: 900 + 400, 2: 80}},
		{"2024-01-05", 0, map[int64]int64{1: 10}}, // today: not finished
	} {
		if got := g.totals(c.day, c.series); !maps.Equal(got, c.want) {
			t.Fatalf("%s series %d: %v, want %v", c.day, c.series, got, c.want)
		}
	}
	g.safety = false
	if got := g.totals("2024-01-03", 0); len(got) != 0 {
		t.Fatalf("without safety points: %v", got)
	}
}
