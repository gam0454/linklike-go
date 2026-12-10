package service

import (
	"database/sql"
	"errors"
	"path/filepath"
	"testing"
	"time"

	_ "modernc.org/sqlite"

	"link-like-lovelive/internal/dto"
	"link-like-lovelive/internal/enums"
	"link-like-lovelive/internal/gamedata"
	"link-like-lovelive/internal/userdata"
)

func TestStepUpBeginnerList(t *testing.T) {
	path := filepath.Join(t.TempDir(), "user.db")
	users, err := userdata.OpenSQLite(path)
	if err != nil {
		t.Fatal(err)
	}
	defer users.Close()
	u, err := users.CreateUser(&userdata.NewUser{User: userdata.User{PlayerID: "PLAYER_A", DeviceSpecificID: "dev-a"}})
	if err != nil {
		t.Fatal(err)
	}
	store := &gamedata.Store{Missions: gamedata.NewOrderedMap[int, *gamedata.MissionsRecord]()}
	store.Missions.Put(94002, &gamedata.MissionsRecord{ID: 94002, MissionType: 94, MissionConditionNum: 5, SortOrder: 2})
	store.Missions.Put(94001, &gamedata.MissionsRecord{ID: 94001, MissionType: 94, MissionConditionNum: 1, SortOrder: 1})
	store.Missions.Put(10010001, &gamedata.MissionsRecord{ID: 10010001, MissionType: 1, MissionConditionNum: 3, SortOrder: 1})

	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.Exec(`INSERT INTO user_missions (user_id, mission_id, achieved_num, received) VALUES (1, 94001, 3, 1), (1, 94002, 2, 0)`); err != nil {
		t.Fatal(err)
	}

	got, err := NewMissionService(store, users).GetStepUpBeginnerList(u)
	if err != nil {
		t.Fatal(err)
	}
	l := got.StepUpMissionList
	if len(l) != 2 || l[0].MissionID != 94001 || l[0].AchievedNum != 1 || !l[0].IsAchieved || !l[0].IsReceived ||
		l[1].MissionID != 94002 || l[1].AchievedNum != 2 || l[1].IsAchieved || l[1].IsReceived {
		t.Fatalf("list = %+v", l)
	}
}

func TestBeginnerList(t *testing.T) {
	path := filepath.Join(t.TempDir(), "user.db")
	users, err := userdata.OpenSQLite(path)
	if err != nil {
		t.Fatal(err)
	}
	defer users.Close()
	u, err := users.CreateUser(&userdata.NewUser{User: userdata.User{PlayerID: "PLAYER_A", DeviceSpecificID: "dev-a"}})
	if err != nil {
		t.Fatal(err)
	}
	store := &gamedata.Store{Missions: gamedata.NewOrderedMap[int, *gamedata.MissionsRecord]()}
	store.Missions.Put(900102, &gamedata.MissionsRecord{ID: 900102, MissionType: 91, MissionConditionNum: 1, SortOrder: 2})
	store.Missions.Put(900101, &gamedata.MissionsRecord{ID: 900101, MissionType: 91, MissionConditionNum: 1, SortOrder: 1})
	store.Missions.Put(900203, &gamedata.MissionsRecord{ID: 900203, MissionType: 92, MissionConditionNum: 3, SortOrder: 1})
	store.Missions.Put(900301, &gamedata.MissionsRecord{ID: 900301, MissionType: 93, MissionConditionNum: 1, SortOrder: 1})
	store.Missions.Put(94001, &gamedata.MissionsRecord{ID: 94001, MissionType: 94, MissionConditionNum: 1, SortOrder: 1})

	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.Exec(`INSERT INTO user_missions (user_id, mission_id, achieved_num, received) VALUES (1, 900101, 1, 1), (1, 900102, 5, 0), (1, 900203, 2, 0)`); err != nil {
		t.Fatal(err)
	}
	if err := users.ReceiveMissionBanner(u.ID, 91, nil); err != nil {
		t.Fatal(err)
	}

	got, err := NewMissionService(store, users).GetBeginnerList(u)
	if err != nil {
		t.Fatal(err)
	}
	c := got.MissionCategoryList
	if len(c) != 3 || c[0].MissionType != 91 || !c[0].IsReceived || c[1].MissionType != 92 || c[1].IsReceived || c[2].MissionType != 93 {
		t.Fatalf("categories = %+v", c)
	}
	l := c[0].MissionList
	if len(l) != 2 || l[0].MissionID != 900101 || l[0].Status != 2 ||
		l[1].MissionID != 900102 || l[1].AchievedNum != 1 || l[1].Status != 1 {
		t.Fatalf("story missions = %+v", l)
	}
	if l := c[1].MissionList; len(l) != 1 || l[0].AchievedNum != 2 || l[0].Status != 0 {
		t.Fatalf("stage missions = %+v", l)
	}
	if l := c[2].MissionList; len(l) != 1 || l[0].AchievedNum != 0 || l[0].Status != 0 {
		t.Fatalf("custom missions = %+v", l)
	}
}

func TestMissionGetList(t *testing.T) {
	path := filepath.Join(t.TempDir(), "user.db")
	users, err := userdata.OpenSQLite(path)
	if err != nil {
		t.Fatal(err)
	}
	defer users.Close()
	u, err := users.CreateUser(&userdata.NewUser{
		User:  userdata.User{PlayerID: "PLAYER_A", DeviceSpecificID: "dev-a"},
		Cards: []userdata.Card{{CardDatasID: 100, StyleLevel: 30}, {CardDatasID: 200, StyleLevel: 10}},
	})
	if err != nil {
		t.Fatal(err)
	}
	store := fanTestStore()
	store.CardDatas = gamedata.NewOrderedMap[int, *gamedata.CardDatasRecord]()
	store.CardDatas.Put(100, &gamedata.CardDatasRecord{ID: 100, CharactersID: 1021})
	store.CardDatas.Put(200, &gamedata.CardDatasRecord{ID: 200, CharactersID: 1022})
	end := time.Now().AddDate(1, 0, 0)
	store.Missions = gamedata.NewOrderedMap[int, *gamedata.MissionsRecord]()
	for _, m := range []*gamedata.MissionsRecord{
		{ID: 10010001, MissionType: 1, MissionConditionNum: 3, SortOrder: 1},
		{ID: 10010002, MissionType: 1, MissionConditionNum: 5, SortOrder: 2},
		{ID: 20010001, MissionType: 2, MissionConditionNum: 50, NextMissionsID: 20010002, SortOrder: 1},
		{ID: 20010002, MissionType: 2, MissionConditionNum: 100, OpenType: 1, SortOrder: 1},
		{ID: 30302101, MissionType: 3, MissionConditionType: 30, MissionConditionNum: 300, MissionConditionDetail: 1021, SortOrder: 1},
		{ID: 30200001, MissionType: 3, MissionConditionType: 20, MissionConditionNum: 20, SortOrder: 2},
	} {
		m.EndTime = end
		store.Missions.Put(m.ID, m)
	}
	store.MissionRewards = map[int][]gamedata.MissionRewardsRecord{
		10010001: {{MissionsID: 10010001, RewardCategory: 1, RewardNum: 1}},
		20010001: {{MissionsID: 20010001, RewardCategory: 1, RewardNum: 2}},
	}
	store.MissionAchieveRewards = map[int][]gamedata.MissionAchieveRewardsRecord{
		2: {
			{MissionType: 2, AchieveMarkNum: 2, RewardType: 3, ItemsID: 1002001, RewardNum: 50},
			{MissionType: 2, AchieveMarkNum: 5, RewardType: 1, ItemsID: 3006301, RewardNum: 1},
		},
	}

	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	day := missionPeriod(enums.MissionTypeDaily, time.Now())
	week := missionPeriod(enums.MissionTypeWeekly, time.Now())
	if _, err := db.Exec(`INSERT INTO user_missions VALUES (1, 10010001, 3, 0, ?1), (1, 10010002, 9, 0, ?1), (1, 20010001, 50, 0, ?2), (1, 20010002, 60, 0, ?2)`, day, week); err != nil {
		t.Fatal(err)
	}

	got, err := NewMissionService(store, users).GetList(u)
	if err != nil {
		t.Fatal(err)
	}
	g := got.MissionList
	if len(g) != 3 || g[0].StartDate != nil || g[1].EndDate != nil {
		t.Fatalf("groups = %+v", g)
	}
	// Both daily missions, capped at their condition.
	if l := g[0].MissionList; len(l) != 2 || l[0].AchievedNum != 3 || !l[0].IsAchieved || l[1].AchievedNum != 5 {
		t.Fatalf("daily = %+v", l)
	}
	// The achieved first chain step stays listed, followed by the next one.
	if l := g[1].MissionList; len(l) != 2 || l[0].MissionID != 20010001 || !l[0].IsAchieved || l[1].MissionID != 20010002 || l[1].AchievedNum != 60 || l[1].IsAchieved {
		t.Fatalf("weekly = %+v", l)
	}
	// Two marks from the achieved chain step reach the first step (2) but not the second (+3).
	a := g[1].AchieveRewardList
	if len(a) != 2 || a[0].TargetNum != 3 || a[0].AchievedNum != 0 || a[0].IsAchieved ||
		a[1].TargetNum != 2 || a[1].AchievedNum != 2 || !a[1].IsAchieved || a[1].RewardList[0].ItemID != 1002001 {
		t.Fatalf("weekly achieve = %+v", a)
	}
	// Main missions measured on owned cards.
	if l := g[2].MissionList; len(l) != 2 || l[0].AchievedNum != 30 || l[1].AchievedNum != 2 {
		t.Fatalf("main = %+v", l)
	}
}

func TestNotifyAutoDeck(t *testing.T) {
	users, err := userdata.OpenSQLite(filepath.Join(t.TempDir(), "user.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer users.Close()
	u, err := users.CreateUser(&userdata.NewUser{User: userdata.User{PlayerID: "PLAYER_A", DeviceSpecificID: "dev-a"}})
	if err != nil {
		t.Fatal(err)
	}
	store := fanTestStore()
	store.Missions = gamedata.NewOrderedMap[int, *gamedata.MissionsRecord]()
	store.Missions.Put(94009, &gamedata.MissionsRecord{ID: 94009, MissionType: 94, MissionConditionType: 113, MissionConditionNum: 1})
	store.Missions.Put(94001, &gamedata.MissionsRecord{ID: 94001, MissionType: 94, MissionConditionType: 1, MissionConditionNum: 1})
	s := NewCardService(store, users, NewFanLevelService(store, users))
	for range 2 {
		if _, err := s.NotifyAutoDeck(u); err != nil {
			t.Fatal(err)
		}
	}
	got, err := users.Missions(u.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got[94009].AchievedNum != 1 || got[94001].AchievedNum != 0 {
		t.Fatalf("missions = %+v", got)
	}
}

func TestSetStepUpBeginnerReward(t *testing.T) {
	path := filepath.Join(t.TempDir(), "user.db")
	users, err := userdata.OpenSQLite(path)
	if err != nil {
		t.Fatal(err)
	}
	defer users.Close()
	u, err := users.CreateUser(&userdata.NewUser{User: userdata.User{PlayerID: "PLAYER_A", DeviceSpecificID: "dev-a"}})
	if err != nil {
		t.Fatal(err)
	}
	store := fanTestStore()
	store.Missions = gamedata.NewOrderedMap[int, *gamedata.MissionsRecord]()
	store.Missions.Put(94001, &gamedata.MissionsRecord{ID: 94001, MissionType: 94, MissionConditionNum: 1})
	store.Missions.Put(94002, &gamedata.MissionsRecord{ID: 94002, MissionType: 94, MissionConditionNum: 5})
	store.Missions.Put(10010001, &gamedata.MissionsRecord{ID: 10010001, MissionType: 1, MissionConditionNum: 1})
	store.Items = gamedata.NewOrderedMap[int, *gamedata.ItemsRecord]()
	store.Items.Put(3004000, &gamedata.ItemsRecord{ID: 3004000})
	store.Items.Put(3006001, &gamedata.ItemsRecord{ID: 3006001})
	store.MissionRewards = map[int][]gamedata.MissionRewardsRecord{94001: {
		{MissionsID: 94001, RewardCategory: 2, RewardType: 3, ItemsID: 3004000, RewardNum: 50000},
		{MissionsID: 94001, RewardCategory: 2, RewardType: 1, ItemsID: 3006001, RewardNum: 50},
	}}
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.Exec(`INSERT INTO user_missions (user_id, mission_id, achieved_num, received) VALUES (1, 94001, 1, 0), (1, 94002, 2, 0), (1, 10010001, 1, 0)`); err != nil {
		t.Fatal(err)
	}
	s := NewMissionService(store, users)
	set := func(id int) (dto.StepUpBeginnerMissionSetRewardResponse, error) {
		return s.SetStepUpBeginnerReward(u, &dto.StepUpBeginnerMissionSetRewardRequest{MissionID: id})
	}

	// Not achieved, wrong type, unknown.
	for _, id := range []int{94002, 10010001, 1} {
		if _, err := set(id); !errors.Is(err, ErrBadRequest) {
			t.Fatalf("mission %d: %v", id, err)
		}
	}
	r, err := set(94001)
	if err != nil {
		t.Fatal(err)
	}
	if l := r.ReceivedRewardList; len(l) != 2 || l[0].RewardItemID != 3004000 || l[0].RewardNum != 50000 || l[1].RewardType != 1 {
		t.Fatalf("rewards = %+v", l)
	}
	if n, _ := itemCount(users, u, 3004000); n != 50000 {
		t.Fatalf("style pt = %d", n)
	}
	if m, _ := users.Missions(u.ID); !m[94001].Received {
		t.Fatalf("missions = %+v", m)
	}
	if _, err := set(94001); !errors.Is(err, ErrBadRequest) {
		t.Fatalf("twice: %v", err)
	}
}

func TestMissionPeriod(t *testing.T) {
	jst := time.FixedZone("JST", 9*60*60)
	for _, c := range []struct {
		at        time.Time
		day, week string
	}{
		{time.Date(2026, 12, 9, 12, 0, 0, 0, jst), "2026-12-09", "W2026-12-07"},  // Wednesday
		{time.Date(2026, 12, 7, 3, 59, 0, 0, jst), "2026-12-06", "W2026-11-30"},  // Monday before 04:00
		{time.Date(2026, 12, 7, 4, 0, 0, 0, jst), "2026-12-07", "W2026-12-07"},   // Monday 04:00
		{time.Date(2026, 12, 13, 23, 0, 0, 0, jst), "2026-12-13", "W2026-12-07"}, // Sunday
	} {
		if d := missionPeriod(enums.MissionTypeDaily, c.at); d != c.day {
			t.Errorf("%v: day %q, want %q", c.at, d, c.day)
		}
		if w := missionPeriod(enums.MissionTypeWeekly, c.at); w != c.week {
			t.Errorf("%v: week %q, want %q", c.at, w, c.week)
		}
	}
	if p := missionPeriod(enums.MissionTypeMain, time.Now()); p != "" {
		t.Errorf("main period %q", p)
	}
}

func TestMissionRewardsToPresentBox(t *testing.T) {
	path := filepath.Join(t.TempDir(), "user.db")
	users, err := userdata.OpenSQLite(path)
	if err != nil {
		t.Fatal(err)
	}
	defer users.Close()
	u, err := users.CreateUser(&userdata.NewUser{User: userdata.User{PlayerID: "PLAYER_A", DeviceSpecificID: "dev-a"}})
	if err != nil {
		t.Fatal(err)
	}
	store := fanTestStore()
	end := time.Now().AddDate(1, 0, 0)
	store.Missions = gamedata.NewOrderedMap[int, *gamedata.MissionsRecord]()
	for _, m := range []*gamedata.MissionsRecord{
		{ID: 10010001, MissionType: 1, MissionConditionType: 113, MissionConditionNum: 2},
		{ID: 30010001, MissionType: 3, MissionConditionType: 113, MissionConditionNum: 1},
	} {
		m.EndTime = end
		store.Missions.Put(m.ID, m)
	}
	store.MissionRewards = map[int][]gamedata.MissionRewardsRecord{
		10010001: {{MissionsID: 10010001, RewardCategory: 1, RewardNum: 3}},
		30010001: {{MissionsID: 30010001, RewardCategory: 2, RewardType: 3, ItemsID: 1002001, RewardNum: 200}},
	}
	store.MissionAchieveRewards = map[int][]gamedata.MissionAchieveRewardsRecord{
		1: {{ID: 1, MissionType: 1, AchieveMarkNum: 3, RewardType: 1, ItemsID: 3004000, RewardNum: 10}},
	}
	presents := func() []userdata.Present {
		p, err := users.Presents(u.ID, 0, 50)
		if err != nil {
			t.Fatal(err)
		}
		return p
	}
	count := func() {
		if err := countMission(store, users, u, enums.MissionConditionType(113)); err != nil {
			t.Fatal(err)
		}
	}

	// The main mission is achieved at once; its item goes to the box, with no limit.
	count()
	if p := presents(); len(p) != 1 || p[0].ItemID != 1002001 || p[0].Num != 200 || p[0].ReceiptLimitTime != nil || p[0].Comment != missionPresentComment {
		t.Fatalf("presents = %+v", p)
	}
	// The daily mission's 3 marks reach the daily mark reward, once.
	count()
	count()
	p := presents()
	if len(p) != 2 {
		t.Fatalf("presents = %+v", p)
	}
	var mark userdata.Present
	for _, x := range p {
		if x.ItemID == 3004000 {
			mark = x
		}
	}
	if mark.Num != 10 || mark.ReceiptLimitTime == nil || mark.Comment != dailyMissionPresentComment {
		t.Fatalf("mark present = %+v", mark)
	}
	if _, err := NewMissionService(store, users).GetList(u); err != nil || len(presents()) != 2 {
		t.Fatalf("presents after get_list = %d, %v", len(presents()), err)
	}

	// The next day the daily mission starts over and can pay out again.
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.Exec(`UPDATE user_missions SET period = 'old' WHERE mission_id = 10010001`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`UPDATE user_mission_achieve_rewards SET period = 'old'`); err != nil {
		t.Fatal(err)
	}
	got, err := NewMissionService(store, users).GetList(u)
	if err != nil {
		t.Fatal(err)
	}
	if l := got.MissionList[0].MissionList; len(l) != 1 || l[0].AchievedNum != 0 || l[0].IsAchieved {
		t.Fatalf("daily after reset = %+v", l)
	}
	count()
	count()
	if p := presents(); len(p) != 3 {
		t.Fatalf("presents after reset = %+v", p)
	}
	if m, _ := users.Missions(u.ID); m[10010001].AchievedNum != 2 || !m[10010001].Received || m[10010001].Period == "old" {
		t.Fatalf("daily progress = %+v", m[10010001])
	}
}

func TestBeginnerRewards(t *testing.T) {
	path := filepath.Join(t.TempDir(), "user.db")
	users, err := userdata.OpenSQLite(path)
	if err != nil {
		t.Fatal(err)
	}
	defer users.Close()
	u, err := users.CreateUser(&userdata.NewUser{User: userdata.User{PlayerID: "PLAYER_A", DeviceSpecificID: "dev-a"}})
	if err != nil {
		t.Fatal(err)
	}
	store := &gamedata.Store{Missions: gamedata.NewOrderedMap[int, *gamedata.MissionsRecord]()}
	store.Items = gamedata.NewOrderedMap[int, *gamedata.ItemsRecord]()
	store.Items.Put(2003072, &gamedata.ItemsRecord{ID: 2003072})
	store.Missions.Put(900101, &gamedata.MissionsRecord{ID: 900101, MissionType: 91, MissionConditionNum: 1, SortOrder: 1})
	store.Missions.Put(900102, &gamedata.MissionsRecord{ID: 900102, MissionType: 91, MissionConditionNum: 1, SortOrder: 2})
	store.Missions.Put(900103, &gamedata.MissionsRecord{ID: 900103, MissionType: 91, MissionConditionNum: 2, SortOrder: 3})
	store.MissionRewards = map[int][]gamedata.MissionRewardsRecord{
		900101: {{MissionsID: 900101, RewardCategory: int(enums.MissionRewardTypeItems), RewardType: 3, ItemsID: freeSiscaItemID, RewardNum: 100}},
		900102: {{MissionsID: 900102, RewardCategory: int(enums.MissionRewardTypeItems), RewardType: 1, ItemsID: 2003072, RewardNum: 25}},
		900103: {{MissionsID: 900103, RewardCategory: int(enums.MissionRewardTypeItems), RewardType: 3, ItemsID: freeSiscaItemID, RewardNum: 100}},
	}
	store.BeginnerBannerRewards = map[int][]gamedata.BeginnerMissionBannerRewardsRecord{91: {{ID: 1001, MissionType: 91, ItemType: 3, ItemID: freeSiscaItemID, Num: 1000}}}
	s := NewMissionService(store, users)
	for _, id := range []int{900101, 900102, 900103} {
		if err := users.AddMissionProgress(u.ID, id, 1, ""); err != nil {
			t.Fatal(err)
		}
	}
	jewel := func() int64 {
		t.Helper()
		after, err := users.UserByPlayerID(u.PlayerID)
		if err != nil {
			t.Fatal(err)
		}
		return after.JewelFree
	}

	if _, err := s.SetBeginnerReward(u, &dto.BeginnerMissionSetRewardRequest{MissionID: 900103}); !errors.Is(err, ErrBadRequest) {
		t.Fatalf("not achieved: %v", err)
	}
	if _, err := s.SetBeginnerReward(u, &dto.BeginnerMissionSetRewardRequest{MissionID: 900101}); err != nil {
		t.Fatal(err)
	}
	if j := jewel(); j != 100 {
		t.Fatalf("SIsCa = %d, want 100", j)
	}
	all, err := s.SetBeginnerRewardAll(u, &dto.BeginnerMissionSetRewardAllRequest{MissionType: 91})
	if err != nil {
		t.Fatal(err)
	}
	if len(all.MissionIDList) != 1 || all.MissionIDList[0] != 900102 {
		t.Fatalf("all = %+v", all)
	}
	if n, _ := itemCount(users, u, 2003072); n != 25 {
		t.Fatalf("item = %d, want 25", n)
	}
	if _, err := s.SetBeginnerBannerReward(u, &dto.BeginnerMissionSetBannerRewardRequest{MissionType: 91}); !errors.Is(err, ErrBadRequest) {
		t.Fatalf("tab not done: %v", err)
	}
	if err := users.AddMissionProgress(u.ID, 900103, 1, ""); err != nil {
		t.Fatal(err)
	}
	if all, err = s.SetBeginnerRewardAll(u, &dto.BeginnerMissionSetRewardAllRequest{MissionType: 91}); err != nil || len(all.MissionIDList) != 1 {
		t.Fatalf("all = %+v, %v", all, err)
	}
	if _, err := s.SetBeginnerBannerReward(u, &dto.BeginnerMissionSetBannerRewardRequest{MissionType: 91}); err != nil {
		t.Fatal(err)
	}
	if j := jewel(); j != 1200 {
		t.Fatalf("SIsCa = %d, want 1200", j)
	}
	if _, err := s.SetBeginnerBannerReward(u, &dto.BeginnerMissionSetBannerRewardRequest{MissionType: 91}); !errors.Is(err, ErrBadRequest) {
		t.Fatalf("banner twice: %v", err)
	}
	list, err := s.GetBeginnerList(u)
	if err != nil {
		t.Fatal(err)
	}
	if c := list.MissionCategoryList[0]; !c.IsReceived || c.MissionList[2].Status != enums.BeginnerMissionStatusCompleted {
		t.Fatalf("list = %+v", c)
	}
}

func TestMissionProgressDetailAndRaise(t *testing.T) {
	users, err := userdata.OpenSQLite(filepath.Join(t.TempDir(), "user.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer users.Close()
	u, err := users.CreateUser(&userdata.NewUser{User: userdata.User{PlayerID: "PLAYER_A", DeviceSpecificID: "dev-a"}})
	if err != nil {
		t.Fatal(err)
	}
	store := &gamedata.Store{Missions: gamedata.NewOrderedMap[int, *gamedata.MissionsRecord]()}
	store.Missions.Put(900101, &gamedata.MissionsRecord{ID: 900101, MissionType: 91, MissionConditionType: 70, MissionConditionDetail: 10300101, MissionConditionNum: 1})
	store.Missions.Put(900102, &gamedata.MissionsRecord{ID: 900102, MissionType: 91, MissionConditionType: 70, MissionConditionDetail: 10300102, MissionConditionNum: 1})
	store.Missions.Put(900210, &gamedata.MissionsRecord{ID: 900210, MissionType: 92, MissionConditionType: 31, MissionConditionNum: 10})
	if err := addMissionProgressOf(store, users, u, enums.MissionConditionWatchStoryPart, 10300102, 1); err != nil {
		t.Fatal(err)
	}
	for _, lv := range []int64{6, 4, 12} {
		if err := raiseMissionProgress(store, users, u, enums.MissionConditionMaxStyleLevel, lv); err != nil {
			t.Fatal(err)
		}
	}
	p, err := users.Missions(u.ID)
	if err != nil {
		t.Fatal(err)
	}
	if p[900101].AchievedNum != 0 || p[900102].AchievedNum != 1 || p[900210].AchievedNum != 12 {
		t.Fatalf("progress = %+v", p)
	}
}
