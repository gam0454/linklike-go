package service

import (
	"path/filepath"
	"testing"
	"time"

	"link-like-lovelive/internal/dto"
	"link-like-lovelive/internal/enums"
	"link-like-lovelive/internal/gamedata"
	"link-like-lovelive/internal/userdata"
)

func TestActivityRecordWatchRewards(t *testing.T) {
	users, err := userdata.OpenSQLite(filepath.Join(t.TempDir(), "user.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer users.Close()
	u, err := users.CreateUser(&userdata.NewUser{User: userdata.User{PlayerID: "ME", DeviceSpecificID: "d1", Name: "Me"}})
	if err != nil {
		t.Fatal(err)
	}
	store := fanTestStore() // season 99 is current, 50 is past
	store.AdvSeries = gamedata.NewOrderedMap[int, *gamedata.AdvSeriesRecord]()
	store.AdvDatas = gamedata.NewOrderedMap[int, *gamedata.AdvDatasRecord]()
	store.PresentTexts = map[int]string{30200001: "first watch"}
	addSeries := func(id, season int, advs ...*gamedata.AdvDatasRecord) {
		se := &gamedata.AdvSeriesRecord{ID: id, SeasonsID: season, Advs: gamedata.NewOrderedMap[int, *gamedata.AdvDatasRecord]()}
		for _, a := range advs {
			a.AdvSeriesID = id
			se.Advs.Put(a.ID, a)
			store.AdvDatas.Put(a.ID, a)
		}
		store.AdvSeries.Put(id, se)
	}
	adv := func(id int, persistent enums.IsPersistentReward) *gamedata.AdvDatasRecord {
		return &gamedata.AdvDatasRecord{ID: id, RewardType: "3,6", WatchRewardID: []int{1002001, 95000001}, WatchRewardNum: []int{200, 1},
			RewardTextID: []int{30200001, 30200001}, IsPersistentReward: persistent}
	}
	addSeries(1, 50, adv(101, enums.IsPersistentRewardFalse), adv(102, enums.IsPersistentRewardTrue)) // past season
	addSeries(2, 99, adv(201, enums.IsPersistentRewardFalse))                                         // current season
	s := NewActivityRecordService(store, users)

	rewards := func(top dto.GetTopResponse) map[int]int {
		out := map[int]int{}
		for _, m := range top.ActivityRecordMonthlyInfoList {
			for _, a := range m.AdvInfoList {
				out[a.AdvDataID] = len(a.WatchRewardList)
			}
		}
		return out
	}
	top, err := s.GetTop(u)
	if err != nil {
		t.Fatal(err)
	}
	if got := rewards(top); got[101] != 0 || got[102] != 2 || got[201] != 2 {
		t.Fatalf("reward counts = %v, want 101:0 102:2 201:2", got)
	}

	// First watch: the rewards, as presents for 30 days.
	before := time.Now()
	res, err := s.PlayAdvData(u, &dto.PlayAdvDataRequest{AdvDataID: 102})
	if err != nil || len(res.WatchRewardList) != 2 || res.WatchRewardList[1] != (dto.WatchReward{WatchRewardType: enums.ItemTypeSticker, WatchRewardID: 95000001, WatchRewardNum: 1}) {
		t.Fatalf("first watch = %+v, %v", res, err)
	}
	ps, err := users.Presents(u.ID, 0, 10)
	if err != nil || len(ps) != 2 {
		t.Fatalf("presents = %+v, %v", ps, err)
	}
	for _, p := range ps {
		if p.Comment != "first watch" || p.ReceiptLimitTime == nil || p.ReceiptLimitTime.Before(before.AddDate(0, 0, 30).Add(-time.Second)) {
			t.Fatalf("present = %+v", p)
		}
	}
	// Watching again gives nothing.
	if res, err := s.PlayAdvData(u, &dto.PlayAdvDataRequest{AdvDataID: 102}); err != nil || len(res.WatchRewardList) != 0 {
		t.Fatalf("second watch = %+v, %v", res, err)
	}
	// A story without rewards counts as watched but gives nothing.
	if res, err := s.PlayAdvData(u, &dto.PlayAdvDataRequest{AdvDataID: 101}); err != nil || len(res.WatchRewardList) != 0 {
		t.Fatalf("watch of 101 = %+v, %v", res, err)
	}
	if ps, _ := users.Presents(u.ID, 0, 10); len(ps) != 2 {
		t.Fatalf("presents after rewatch = %d, want 2", len(ps))
	}

	top, _ = s.GetTop(u)
	m := top.ActivityRecordMonthlyInfoList[0]
	if m.IsMonthlyNotWatched || m.AdvInfoList[0].IsNotWatched || m.AdvInfoList[1].IsNotWatched || len(m.AdvInfoList[1].WatchRewardList) != 2 {
		t.Fatalf("series 1 after watching = %+v", m)
	}
	if !top.ActivityRecordMonthlyInfoList[1].IsMonthlyNotWatched {
		t.Fatal("series 2 should still be not watched")
	}

	// Without a user: nothing watched, nothing given.
	if top, err := s.GetTop(nil); err != nil || !top.ActivityRecordMonthlyInfoList[0].AdvInfoList[0].IsNotWatched {
		t.Fatalf("anonymous get_top = %+v, %v", top, err)
	}
	if res, err := s.PlayAdvData(nil, &dto.PlayAdvDataRequest{AdvDataID: 201}); err != nil || len(res.WatchRewardList) != 0 {
		t.Fatalf("anonymous watch = %+v, %v", res, err)
	}
}
