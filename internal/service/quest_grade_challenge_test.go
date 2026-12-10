package service

import (
	"errors"
	"testing"
	"time"

	"link-like-lovelive/internal/dto"
	"link-like-lovelive/internal/gamedata"
	"link-like-lovelive/internal/userdata"
)

// Season 50 runs now with stages 501 and 502 (music 7); 501 has a clear
// reward and a 100 high score reward; total score rewards at 150 and 1000.
func gcTest(t *testing.T) (*QuestService, userdata.Store, *userdata.User, string) {
	t.Helper()
	q, users, u, deckID := questTest(t)
	store := q.store
	now := time.Now()
	store.GradeChalSeasons = map[int]*gamedata.GradeChalSeasonRecord{
		50: {ID: 50, StartTime: now.Add(-time.Hour), EndTime: now.Add(time.Hour)},
		51: {ID: 51, StartTime: now.Add(-3 * time.Hour), EndTime: now.Add(-2 * time.Hour)},
	}
	s1 := &gamedata.GradeChalQuestStagesRecord{ID: 501, GradeChalSeasonID: 50, OrderID: 1, QuestMusicsType: questMusicsThemeNoLearning, QuestMusicsDetail: 7}
	s2 := &gamedata.GradeChalQuestStagesRecord{ID: 502, GradeChalSeasonID: 50, OrderID: 2, QuestMusicsType: questMusicsThemeNoLearning, QuestMusicsDetail: 7}
	s3 := &gamedata.GradeChalQuestStagesRecord{ID: 511, GradeChalSeasonID: 51, OrderID: 1, QuestMusicsType: questMusicsThemeNoLearning, QuestMusicsDetail: 7}
	store.GradeChalStages = map[int]*gamedata.GradeChalQuestStagesRecord{501: s1, 502: s2, 511: s3}
	store.GradeChalSeasonStages = map[int][]*gamedata.GradeChalQuestStagesRecord{50: {s1, s2}, 51: {s3}}
	store.GradeChalStageRewards = map[int][]gamedata.GradeChalQuestStagesRewardsRecord{501: {
		{ID: 5011, GradeChalQuestStagesID: 501, OrderID: 1, ConditionsType: gcConditionClear},
		{ID: 5012, GradeChalQuestStagesID: 501, OrderID: 2, ConditionsType: gcConditionHighScore, ConditionsValue: 100},
	}}
	store.GradeChalStageRewardData = map[int64][]gamedata.GradeChalRewardDataRecord{
		5011: {{RewardID: 5011, RewardType: 1, RewardItemID: 3001002, RewardNum: 1}},
		5012: {{RewardID: 5012, RewardType: 1, RewardItemID: 3001002, RewardNum: 10}},
	}
	store.GradeChalTotalScoreRewards = map[int][]gamedata.GradeChalTotalScoreRewardsRecord{50: {
		{ID: 61, GradeChalSeasonID: 50, TotalScore: 150},
		{ID: 62, GradeChalSeasonID: 50, TotalScore: 1000},
	}}
	store.GradeChalTotalScoreRewardData = map[int64][]gamedata.GradeChalRewardDataRecord{
		61: {{RewardID: 61, RewardType: 1, RewardItemID: 3001002, RewardNum: 100}},
	}
	store.Items.Put(3001002, &gamedata.ItemsRecord{ID: 3001002})
	return q, users, u, deckID
}

func gcPlay(t *testing.T, q *QuestService, u *userdata.User, deckID string, stage int, score int64) dto.GradeChallengeGetResultResponse {
	t.Helper()
	info, err := q.SetLiveSetting(u, &dto.SetLiveSettingRequest{StageID: stage, QuestLiveType: questTypeGradeChallenge, DeckID: deckID})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := q.SetStart(u, &dto.SetStartRequest{QuestLiveID: info.QuestLiveID}); err != nil {
		t.Fatal(err)
	}
	if _, err := q.SetFinish(u, &dto.SetFinishRequest{QuestLiveID: info.QuestLiveID, Score: &score}); err != nil {
		t.Fatal(err)
	}
	res, err := q.GetGradeChallengeResult(u, &dto.GradeChallengeGetResultRequest{QuestLiveID: info.QuestLiveID})
	if err != nil {
		t.Fatal(err)
	}
	if gen, err := q.GetResult(u, &dto.QuestLiveIDRequest{QuestLiveID: info.QuestLiveID}); err != nil || gen.StageID != stage || gen.ResultLove != score {
		t.Fatal(gen, err)
	}
	return res
}

func countItem(t *testing.T, users userdata.Store, u *userdata.User, id int) int {
	t.Helper()
	items, err := users.Items(u.ID)
	if err != nil {
		t.Fatal(err)
	}
	n := 0
	for _, it := range items {
		if it.ItemID == id {
			n += it.Num
		}
	}
	return n
}

func TestGradeChallenge(t *testing.T) {
	q, users, u, deckID := gcTest(t)

	top, err := q.GetQuestTop(u)
	if err != nil || top.GradeChallengeStatus != liveStatusAvailable || top.GradeChallengeSeasonID != 50 || top.GradeChallengeSeasonStartDatetime == nil {
		t.Fatal(top.GradeChallengeStatus, top.GradeChallengeSeasonID, err)
	}
	if _, err := q.SetLiveSetting(u, &dto.SetLiveSettingRequest{StageID: 511, QuestLiveType: questTypeGradeChallenge, DeckID: deckID}); !errors.Is(err, ErrBadRequest) {
		t.Fatal("played an ended season:", err)
	}

	r := gcPlay(t, q, u, deckID, 501, 60)
	if !r.QuestResult || r.AddHighScore != 60 || r.TotalHighScore != 60 || len(r.RewardList) != 1 || r.RewardList[0].GradeChalQuestStagesRewardsID != 5011 {
		t.Fatal(r)
	}
	r = gcPlay(t, q, u, deckID, 501, 40)
	if r.AddHighScore != 0 || r.TotalHighScore != 60 || len(r.RewardList) != 0 {
		t.Fatal("a lower score:", r)
	}
	r = gcPlay(t, q, u, deckID, 501, 120)
	if r.AddHighScore != 60 || len(r.RewardList) != 1 || r.RewardList[0].GradeChalQuestStagesRewardsID != 5012 {
		t.Fatal(r)
	}
	r = gcPlay(t, q, u, deckID, 502, 50) // total 170 reaches reward 61
	if r.TotalHighScore != 170 {
		t.Fatal(r)
	}
	if n := countItem(t, users, u, 3001002); n != 111 {
		t.Fatal("items:", n)
	}

	list, err := q.GetGradeChallengeQuestList(u, &dto.GradeChallengeGetQuestListRequest{GradeChalSeasonID: 50})
	if err != nil || len(list.StageList) != 2 || list.StageList[0].HighScore != 120 || !list.StageList[0].RewardList[1].IsReceived ||
		list.ReceivedTotalScoreRewardsID != 61 || len(list.StageList[0].MusicList) == 0 {
		t.Fatal(list, err)
	}

	other, err := users.CreateUser(&userdata.NewUser{User: userdata.User{PlayerID: "GC2", DeviceSpecificID: "gc2", Name: "two"}})
	if err != nil {
		t.Fatal(err)
	}
	live := &userdata.QuestLive{ID: "gc2-live", QuestType: questTypeGradeChallenge, StageID: 502, MusicID: 7}
	if err := users.SetQuestLive(other.ID, live); err != nil {
		t.Fatal(err)
	}
	if err := users.FinishQuest(other.ID, live, userdata.QuestStage{QuestType: questTypeGradeChallenge, StageID: 502, BestLove: 170, ClearStatus: 1}, userdata.QuestCost{}, nil); err != nil {
		t.Fatal(err)
	}
	// Season totals: both 170, a tie.
	rank, err := q.GetGradeChallengeRankingList(u, &dto.GradeChallengeGetRankingListRequest{GradeChalSeasonID: 50})
	if err != nil || len(rank.Rankings) != 2 || rank.Rankings[0].Rank != 1 || rank.Rankings[1].Rank != 1 || rank.Rankings[0].PlayerID != u.PlayerID {
		t.Fatal(rank, err)
	}
	stage := 501
	rank1, err := q.GetGradeChallengeRankingList(u, &dto.GradeChallengeGetRankingListRequest{GradeChalSeasonID: 50, GradeChalQuestStagesID: &stage})
	if err != nil || len(rank1.Rankings) != 1 || rank1.Rankings[0].PlayerID != u.PlayerID || rank1.Rankings[0].HighScore != 120 || rank1.Rankings[0].Rank != 1 {
		t.Fatal(rank1, err)
	}
}
