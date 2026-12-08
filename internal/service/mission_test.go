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
