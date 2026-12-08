package service

import (
	"database/sql"
	"path/filepath"
	"testing"

	_ "modernc.org/sqlite"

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
	if _, err := db.Exec(`INSERT INTO user_missions VALUES (1, 94001, 3, 1), (1, 94002, 2, 0)`); err != nil {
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
	if _, err := db.Exec(`INSERT INTO user_missions VALUES (1, 900101, 1, 1), (1, 900102, 5, 0), (1, 900203, 2, 0)`); err != nil {
		t.Fatal(err)
	}
	if err := users.ReceiveMissionBanner(u.ID, 91); err != nil {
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
