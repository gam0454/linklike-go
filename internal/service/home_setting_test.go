package service

import (
	"path/filepath"
	"testing"

	"link-like-lovelive/internal/dto"
	"link-like-lovelive/internal/gamedata"
	"link-like-lovelive/internal/userdata"
)

func TestNotifyWallpaperSetting(t *testing.T) {
	users, err := userdata.OpenSQLite(filepath.Join(t.TempDir(), "user.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer users.Close()
	u, err := users.CreateUser(&userdata.NewUser{User: userdata.User{PlayerID: "P", DeviceSpecificID: "d"}})
	if err != nil {
		t.Fatal(err)
	}
	store := &gamedata.Store{Missions: gamedata.NewOrderedMap[int, *gamedata.MissionsRecord]()}
	for id, cond := range map[int]int{900301: 120, 900302: 121, 900303: 122} {
		store.Missions.Put(id, &gamedata.MissionsRecord{ID: id, MissionType: 93, MissionConditionType: cond, MissionConditionNum: 1})
	}
	s := NewHomeSettingService(store, users, nil)
	clock := func(disp bool, typ int) string {
		if disp {
			return `{"_IsDispOn": true, "_TypeId": ` + string(rune('0'+typ)) + `, "_CollorId": 0}`
		}
		return `{"_IsDispOn": false, "_TypeId": ` + string(rune('0'+typ)) + `, "_CollorId": 0}`
	}

	// Clock hidden and unchanged, no wallpaper: nothing counts.
	if _, err := s.NotifyWallpaperSetting(u, &dto.NotifyWallpaperSettingRequest{BeforeClockSettingInfo: clock(false, 0), AfterClockSettingInfo: clock(false, 0)}); err != nil {
		t.Fatal(err)
	}
	if m, _ := users.Missions(u.ID); len(m) != 0 {
		t.Fatalf("progress = %+v", m)
	}
	// Clock shown with a new design, twice: each mission stops at its goal.
	for range 2 {
		if _, err := s.NotifyWallpaperSetting(u, &dto.NotifyWallpaperSettingRequest{BeforeClockSettingInfo: clock(false, 0), AfterClockSettingInfo: clock(true, 1)}); err != nil {
			t.Fatal(err)
		}
	}
	m, _ := users.Missions(u.ID)
	if m[900302].AchievedNum != 1 || m[900303].AchievedNum != 1 || m[900301].AchievedNum != 0 {
		t.Fatalf("progress = %+v", m)
	}
	if _, err := s.NotifyWallpaperSetting(u, &dto.NotifyWallpaperSettingRequest{WallpaperSimpleSettingInfo: "x"}); err != nil {
		t.Fatal(err)
	}
	if m, _ := users.Missions(u.ID); m[900301].AchievedNum != 1 {
		t.Fatalf("wallpaper progress = %+v", m)
	}
}
