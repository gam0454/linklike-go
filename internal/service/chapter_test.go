package service

import (
	"errors"
	"path/filepath"
	"testing"
	"time"

	"link-like-lovelive/internal/dto"
	"link-like-lovelive/internal/gamedata"
	"link-like-lovelive/internal/userdata"
)

func TestChapterHome(t *testing.T) {
	users, err := userdata.OpenSQLite(filepath.Join(t.TempDir(), "user.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer users.Close()
	u, err := users.CreateUser(&userdata.NewUser{User: userdata.User{PlayerID: "P", DeviceSpecificID: "d", Name: "A"}})
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	chapters := gamedata.NewOrderedMap[int, *gamedata.ChaptersRecord]()
	chapters.Put(1, &gamedata.ChaptersRecord{ID: 1, StartTime: now.AddDate(0, -2, 0), EndTime: now.AddDate(0, -1, 0)})
	chapters.Put(2, &gamedata.ChaptersRecord{ID: 2, StartTime: now.AddDate(0, -1, 0), EndTime: now.AddDate(0, 0, -1)})
	chapters.Put(3, &gamedata.ChaptersRecord{ID: 3, StartTime: now.AddDate(0, 1, 0), EndTime: now.AddDate(0, 2, 0)})
	store := &gamedata.Store{
		Chapters: chapters,
		ChapterCategories: []gamedata.ChapterMissionCategorysRecord{
			{ID: 1, CategoryID: 1, LimitPoint: 3000},
			{ID: 2, CategoryID: 2, LimitPoint: 0},
		},
		ChapterRanks: []gamedata.ChapterRanksRecord{{ID: 1}, {ID: 2, RequirePoint: 2000}, {ID: 3, RequirePoint: 4000}},
	}
	s := NewChapterService(store, users)

	// No chapter running: the latest started one (2), rank 1 with no points.
	got, err := s.Home(u)
	if err != nil {
		t.Fatal(err)
	}
	if got.ChapterID != 2 || got.RankInfo.CurrentRank != 1 || got.RankInfo.IsMaxRank || len(got.CategoryList) != 2 {
		t.Fatalf("fresh home = %+v", got)
	}

	if err := users.AddChapterPoint(u.ID, 2, 1, 3000); err != nil {
		t.Fatal(err)
	}
	if err := users.AddChapterPoint(u.ID, 2, 2, 600); err != nil {
		t.Fatal(err)
	}
	if err := users.AddChapterPoint(u.ID, 2, 2, 600); err != nil {
		t.Fatal(err)
	}
	if err := users.AddChapterPoint(u.ID, 1, 1, 99); err != nil { // other chapter
		t.Fatal(err)
	}
	got, err = s.Home(u)
	if err != nil {
		t.Fatal(err)
	}
	c := got.CategoryList
	if got.RankInfo.CurrentPoint != 4200 || got.RankInfo.CurrentRank != 3 || !got.RankInfo.IsMaxRank ||
		c[0].CurrentPoint != 3000 || !c[0].IsCapped || c[0].MaxPoint != 3000 ||
		c[1].CurrentPoint != 1200 || c[1].IsCapped {
		t.Fatalf("home = %+v", got)
	}
}

func TestChapterMissionsAndRewards(t *testing.T) {
	users, err := userdata.OpenSQLite(filepath.Join(t.TempDir(), "user.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer users.Close()
	u, err := users.CreateUser(&userdata.NewUser{
		User: userdata.User{PlayerID: "P", DeviceSpecificID: "d", Name: "A"},
		// 500 is of the chapter's series, 600 is not.
		Cards: []userdata.Card{{CardDatasID: 500, StyleLevel: 1, LimitBreakTimes: 2, SkillLevel: 3}, {CardDatasID: 600, StyleLevel: 1, LimitBreakTimes: 4}},
	})
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	chapters := gamedata.NewOrderedMap[int, *gamedata.ChaptersRecord]()
	chapters.Put(7, &gamedata.ChaptersRecord{ID: 7, StartTime: now.AddDate(0, 0, -1), EndTime: now.AddDate(0, 0, 10), MissionGroup: 2})
	cards := gamedata.NewOrderedMap[int, *gamedata.CardDatasRecord]()
	cards.Put(500, &gamedata.CardDatasRecord{ID: 500, CardSeriesID: 50})
	cards.Put(600, &gamedata.CardDatasRecord{ID: 600, CardSeriesID: 60})
	gachas := gamedata.NewOrderedMap[int, *gamedata.GachaSeriesRecord]()
	gachas.Put(9, &gamedata.GachaSeriesRecord{ID: 9, PickUpCardSeriesID1: 50})
	store := &gamedata.Store{
		Chapters:    chapters,
		CardDatas:   cards,
		GachaSeries: gachas,
		ChapterCategories: []gamedata.ChapterMissionCategorysRecord{
			{ID: 1, CategoryID: 1, LimitPoint: 1000},
			{ID: 4, CategoryID: 4},
		},
		ChapterMissions: []gamedata.ChapterMissionsRecord{
			{ID: 1101, ChapterMissionCategorysID: 1, MissionConditionType: 301, MissionConditionNum: 1, RewardSeasonPoint: 800},
			{ID: 1301, ChapterMissionCategorysID: 1, MissionConditionType: 303, MissionConditionNum: 2, RewardSeasonPoint: 400, SortOrder: 1},
			{ID: 1302, ChapterMissionCategorysID: 1, MissionConditionType: 303, MissionConditionNum: 3, RewardSeasonPoint: 400, SortOrder: 2},
			{ID: 3101, ChapterMissionCategorysID: 4, MissionConditionType: 15, MissionConditionNum: 100, RewardSeasonPoint: 200, MissionGroup: 2},
			{ID: 3181, ChapterMissionCategorysID: 4, MissionConditionType: 15, MissionConditionNum: 50, RewardSeasonPoint: 200, MissionGroup: 3},
			{ID: 4101, ChapterMissionCategorysID: 4, MissionConditionType: 91, MissionConditionNum: 1, RewardSeasonPoint: 500},
		},
		ChapterPortals: []gamedata.ChapterPortalDatasRecord{{ID: 1, ChapterID: 7, FeaturedGachaSeriesID: 9}},
		ChapterPointRewards: map[int][]gamedata.ChapterPointRewardsRecord{
			7: {{ID: 71, ChapterID: 7, ChapterPoint: 500}, {ID: 72, ChapterID: 7, ChapterPoint: 1500}, {ID: 73, ChapterID: 7, ChapterPoint: 5000}},
		},
		ChapterPointRewardDetails: map[int][]gamedata.ChapterPointRewardDetailsRecord{
			71: {{ID: 711, ChapterPointRewardsID: 71, RewardType: 3, RewardItemID: 1002001, RewardNum: 100, LifeTimeDay: 30}},
			72: {{ID: 721, ChapterPointRewardsID: 72, RewardType: 3, RewardItemID: 1002001, RewardNum: 200, LifeTimeDay: 30}},
		},
	}
	s := NewChapterService(store, users)

	cat, err := s.CategoryInfo(u, &dto.ChapterCategoryRequest{CategoryID: 1})
	if err != nil || len(cat.MissionList) != 3 {
		t.Fatal(cat, err)
	}
	m := cat.MissionList
	if !m[0].IsAchieved || !m[1].IsAchieved || m[2].IsAchieved || m[2].AchievedNum != 2 {
		t.Fatal("card missions", m)
	}
	if _, err := s.ReceiveMissionPoint(u, &dto.ChapterReceiveRequest{MissionID: 1302}); !errors.Is(err, ErrBadRequest) {
		t.Fatal("unachieved received:", err)
	}
	if r, err := s.ReceiveMissionPoint(u, &dto.ChapterReceiveRequest{MissionID: 1101}); err != nil || r.UpdatedCategory.CurrentPoint != 800 {
		t.Fatal(r, err)
	}
	if _, err := s.ReceiveMissionPoint(u, &dto.ChapterReceiveRequest{MissionID: 1101}); !errors.Is(err, ErrBadRequest) {
		t.Fatal("received twice:", err)
	}
	// Capped at the category's 1000.
	if r, err := s.ReceiveMissionPoint(u, &dto.ChapterReceiveRequest{MissionID: 1301}); err != nil || r.UpdatedCategory.CurrentPoint != 1000 || !r.UpdatedCategory.IsCapped {
		t.Fatal(r, err)
	}

	// Play Pt and login days are counted as they happen; 3181 is another
	// chapter's mission group.
	if _, err := s.CategoryInfo(u, &dto.ChapterCategoryRequest{CategoryID: 9}); !errors.Is(err, ErrBadRequest) {
		t.Fatal("unknown category:", err)
	}
	for range 2 {
		if err := addChapterProgress(store, users, u, chapterConditionUsePlayPoint, 60); err != nil {
			t.Fatal(err)
		}
		if err := countChapterLogin(store, users, u, now); err != nil {
			t.Fatal(err)
		}
	}
	cat, _ = s.CategoryInfo(u, &dto.ChapterCategoryRequest{CategoryID: 4})
	if len(cat.MissionList) != 2 || cat.MissionList[0].MissionID != 3101 || cat.MissionList[0].AchievedNum != 100 || !cat.MissionList[0].IsAchieved ||
		cat.MissionList[1].AchievedNum != 1 {
		t.Fatal("counted missions", cat.MissionList)
	}
	if _, err := s.ReceiveMissionPoint(u, &dto.ChapterReceiveRequest{MissionID: 3181}); !errors.Is(err, ErrBadRequest) {
		t.Fatal("other group's mission received:", err)
	}
	s.ReceiveMissionPoint(u, &dto.ChapterReceiveRequest{MissionID: 3101})
	s.ReceiveMissionPoint(u, &dto.ChapterReceiveRequest{MissionID: 4101})

	// 1700 points: rewards 71 and 72 reached.
	list, err := s.GetPointRewards(u, &dto.ChapterGetPointRewardsListRequest{ChapterID: 7})
	if err != nil || len(list.PointReward) != 3 || list.PointReward[0].Status != chapterRewardAchieved || list.PointReward[1].Status != chapterRewardAchieved || list.PointReward[2].Status != chapterRewardLocked {
		t.Fatal(list, err)
	}
	if _, err := s.ClaimPointReward(u, &dto.ChapterClaimPointRewardRequest{ChapterID: 7, ChapterPointRewardID: 73}); !errors.Is(err, ErrBadRequest) {
		t.Fatal("locked reward claimed:", err)
	}
	if list, err = s.ClaimPointReward(u, &dto.ChapterClaimPointRewardRequest{ChapterID: 7, ChapterPointRewardID: 71}); err != nil || list.PointReward[0].Status != chapterRewardReceived {
		t.Fatal(list, err)
	}
	if list, err = s.ClaimPointRewards(u, &dto.ChapterGetPointRewardsRequest{ChapterID: 7}); err != nil || list.PointReward[1].Status != chapterRewardReceived || list.PointReward[2].Status != chapterRewardLocked {
		t.Fatal(list, err)
	}
	presents, err := users.Presents(u.ID, 0, 10)
	if err != nil || len(presents) != 2 || presents[0].Comment != chapterPresentComment || presents[0].ReceiptLimitTime == nil {
		t.Fatal(presents, err)
	}
}
