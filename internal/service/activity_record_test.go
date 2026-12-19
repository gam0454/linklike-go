package service

import (
	"errors"
	"fmt"
	"path/filepath"
	"sync/atomic"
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

func TestActivityRecordUnlock(t *testing.T) {
	users, err := userdata.OpenSQLite(filepath.Join(t.TempDir(), "user.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer users.Close()
	u, err := users.CreateUser(&userdata.NewUser{User: userdata.User{PlayerID: "ME", DeviceSpecificID: "d1", Name: "Me"}})
	if err != nil {
		t.Fatal(err)
	}
	const key = 1006001
	store := fanTestStore()
	store.AdvDatas = gamedata.NewOrderedMap[int, *gamedata.AdvDatasRecord]()
	se := &gamedata.AdvSeriesRecord{ID: 1, Advs: gamedata.NewOrderedMap[int, *gamedata.AdvDatasRecord]()}
	// Like series 102001: 1 needs a key, 2 a key after 1, 3 only 2.
	for _, a := range []*gamedata.AdvDatasRecord{
		{ID: 1, AdvSeriesID: 1, AdvUnlockItemID: key, AdvUnlockItemNum: 1},
		{ID: 2, AdvSeriesID: 1, AdvUnlockItemID: key, AdvUnlockItemNum: 1, AdvUnlockConditionValue: 1},
		{ID: 3, AdvSeriesID: 1, AdvUnlockConditionValue: 2},
		{ID: 4, AdvSeriesID: 1},
	} {
		se.Advs.Put(a.ID, a)
		store.AdvDatas.Put(a.ID, a)
	}
	store.AdvSeries = gamedata.NewOrderedMap[int, *gamedata.AdvSeriesRecord]()
	store.AdvSeries.Put(1, se)
	s := NewActivityRecordService(store, users)

	statuses := func() (out []enums.AdvWatchableStatus, keys []int64) {
		t.Helper()
		top, err := s.GetTop(u)
		if err != nil {
			t.Fatal(err)
		}
		for _, a := range top.ActivityRecordMonthlyInfoList[0].AdvInfoList {
			out = append(out, a.WatchableStatus)
			keys = append(keys, a.AdvUnlockItemNum)
		}
		return out, keys
	}
	const able, locked, partLocked = enums.AdvWatchableStatusAble, enums.AdvWatchableStatusLocked, enums.AdvWatchableStatusTargetPartLocked
	if got, keys := statuses(); fmt.Sprint(got) != fmt.Sprint([]enums.AdvWatchableStatus{locked, partLocked, partLocked, able}) || fmt.Sprint(keys) != "[0 0 0 0]" {
		t.Fatalf("new player = %v keys %v", got, keys)
	}
	unlock := func(id int) (dto.SetWatchableStatusResponse, error) {
		return s.SetWatchableStatus(u, &dto.SetWatchableStatusRequest{AdvDataID: id})
	}
	if _, err := unlock(1); !errors.Is(err, ErrBadRequest) {
		t.Fatalf("unlock without a key: %v", err)
	}
	if err := users.AddItem(u.ID, &userdata.Item{ID: "k", ItemID: key, Num: 3}); err != nil {
		t.Fatal(err)
	}
	if _, err := unlock(2); !errors.Is(err, ErrBadRequest) {
		t.Fatalf("unlock of part 2 before 1: %v", err)
	}
	if res, err := unlock(1); err != nil || res != (dto.SetWatchableStatusResponse{WatchableStatus: able, AdvUnlockItemNum: 2}) {
		t.Fatalf("unlock 1 = %+v, %v", res, err)
	}
	if res, err := unlock(1); err != nil || res != (dto.SetWatchableStatusResponse{WatchableStatus: able, AdvUnlockItemNum: 2}) {
		t.Fatalf("unlock 1 again = %+v, %v (should take nothing)", res, err)
	}
	if got, keys := statuses(); fmt.Sprint(got) != fmt.Sprint([]enums.AdvWatchableStatus{able, locked, partLocked, able}) || fmt.Sprint(keys) != "[2 2 0 0]" {
		t.Fatalf("after unlocking 1 = %v keys %v", got, keys)
	}
	if _, err := unlock(2); err != nil {
		t.Fatal(err)
	}
	if got, _ := statuses(); fmt.Sprint(got) != fmt.Sprint([]enums.AdvWatchableStatus{able, able, able, able}) {
		t.Fatalf("after unlocking 2 = %v", got)
	}
	if n, _ := itemCount(users, u, key); n != 1 {
		t.Fatalf("keys left = %d, want 1", n)
	}
}

// With the translation switched off, get_top sends the texts of masterdata/ja.
func TestActivityRecordJapanese(t *testing.T) {
	store := fanTestStore()
	store.AdvSeries = gamedata.NewOrderedMap[int, *gamedata.AdvSeriesRecord]()
	store.AdvDatas = gamedata.NewOrderedMap[int, *gamedata.AdvDatasRecord]()
	adv := &gamedata.AdvDatasRecord{ID: 101, AdvSeriesID: 1, Name: "ko title", SubTitleName: "ko sub", Description: "ko desc"}
	se := &gamedata.AdvSeriesRecord{ID: 1, Name: "ko month", Description: "ko story", Advs: gamedata.NewOrderedMap[int, *gamedata.AdvDatasRecord]()}
	se.Advs.Put(adv.ID, adv)
	store.AdvSeries.Put(se.ID, se)
	store.AdvDatas.Put(adv.ID, adv)
	s := NewActivityRecordService(store, nil)
	off := new(atomic.Bool)
	s.SetJapanese(off)

	texts := func() []string {
		top, err := s.GetTop(nil)
		if err != nil {
			t.Fatal(err)
		}
		m := top.ActivityRecordMonthlyInfoList[0]
		a := m.AdvInfoList[0]
		return []string{m.MonthlyTitle, m.MonthlyDescription, a.Title, a.Subtitle, a.Description}
	}
	want := func(got []string, w ...string) {
		t.Helper()
		if fmt.Sprint(got) != fmt.Sprint(w) {
			t.Errorf("got %q, want %q", got, w)
		}
	}
	off.Store(true) // no masterdata/ja: the store's own texts
	want(texts(), "ko month", "ko story", "ko title", "ko sub", "ko desc")

	store.AdvSeriesJa = gamedata.NewOrderedMap[int, *gamedata.AdvSeriesRecord]()
	store.AdvSeriesJa.Put(1, &gamedata.AdvSeriesRecord{ID: 1, Name: "ja month", Description: "ja story"})
	store.AdvDatasJa = gamedata.NewOrderedMap[int, *gamedata.AdvDatasRecord]()
	store.AdvDatasJa.Put(101, &gamedata.AdvDatasRecord{ID: 101, Name: "ja title", SubTitleName: "ja sub", Description: "ja desc"})
	want(texts(), "ja month", "ja story", "ja title", "ja sub", "ja desc")
	off.Store(false)
	want(texts(), "ko month", "ko story", "ko title", "ko sub", "ko desc")
}
