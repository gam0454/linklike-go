package service

import (
	"errors"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"link-like-lovelive/internal/dto"
	"link-like-lovelive/internal/gamedata"
	"link-like-lovelive/internal/userdata"
)

func newBoxEventTest(t *testing.T) (*BoxEventService, *userdata.SQLiteStore, *userdata.User) {
	t.Helper()
	users, err := userdata.OpenSQLite(filepath.Join(t.TempDir(), "user.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { users.Close() })
	u, err := users.CreateUser(&userdata.NewUser{User: userdata.User{PlayerID: "ME", DeviceSpecificID: "d1"}})
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	store := &gamedata.Store{
		Items: gamedata.NewOrderedMap[int, *gamedata.ItemsRecord](),
		BoxEventSeries: map[int]*gamedata.BoxEventSeriesRecord{
			7: {ID: 7, BoxDropOdds: 10000, SpecialRewardCountTargetBoxDatasID: "72,73", AddBoxProgressCount: 10, AddBoxDatasID: 73,
				StartTime: now.Add(-time.Hour), EndTime: now.Add(time.Hour)},
			8: {ID: 8, BoxDropOdds: 10000, StartTime: now.Add(-2 * time.Hour), EndTime: now.Add(-time.Hour)},
		},
		BoxDatas: map[int][]gamedata.BoxDatasRecord{7: {
			{ID: 71, BoxEventSeriesID: 7, Odds: 1, AddBoxProgressValue: 4},
			{ID: 72, BoxEventSeriesID: 7, Odds: 1, AddBoxProgressValue: 6},
			{ID: 73, BoxEventSeriesID: 7, Odds: 0, AddBoxProgressValue: -10},
		}},
		BoxItemDatas: map[int][]gamedata.BoxItemDatasRecord{
			71: {{ID: 711, BoxDatasID: 71, ItemType: 1, ItemID: 500, ItemNum: 2, Odds: 1}},
			72: {{ID: 721, BoxDatasID: 72, ItemType: 1, ItemID: 501, ItemNum: 1, RewardLimitNum: 1, Odds: 1000},
				{ID: 722, BoxDatasID: 72, ItemType: 1, ItemID: 500, ItemNum: 1, Odds: 1}},
			73: {{ID: 731, BoxDatasID: 73, ItemType: 1, ItemID: 502, ItemNum: 3, Odds: 1}},
		},
		SpecialRewardProgress: map[int][]gamedata.SpecialRewardProgressDatasRecord{7: {
			{ID: 1, BoxEventSeriesID: 7, SpecialRewardItemType: 1, SpecialRewardItemID: 500, SpecialRewardItemIDNum: 10, SpecialRewardProgressCount: 1, OrderID: 1},
			{ID: 2, BoxEventSeriesID: 7, SpecialRewardItemType: 1, SpecialRewardItemID: 500, SpecialRewardItemIDNum: 20, SpecialRewardProgressCount: 2, OrderID: 2, IsLoop: 1},
		}},
	}
	for _, id := range []int{500, 501, 502} {
		store.Items.Put(id, &gamedata.ItemsRecord{ID: id})
	}
	return NewBoxEventService(store, users), users, u
}

func TestBoxEventDrops(t *testing.T) {
	s, users, u := newBoxEventTest(t)
	// Draws: always drop (0 < 10000); box weights [1,1]: 1 picks box 72;
	// item weights [1000,1]: 0 picks the limited item first.
	rolls := []int{0, 1, 0, 0, 1, 0, 0}
	s.rng = func(n int) int { r := rolls[0]; rolls = rolls[1:]; return r % n }

	if r, err := s.SetDropBox(u, &dto.BoxEventSeriesRequest{BoxEventSeriesID: 7}); err != nil || len(r.ReceivedBoxItemDatas) != 0 {
		t.Fatal("drew without a live:", r, err)
	}
	if _, err := s.SetDropBox(u, &dto.BoxEventSeriesRequest{BoxEventSeriesID: 8}); !errors.Is(err, ErrBadRequest) {
		t.Fatal("ended event:", err)
	}
	if err := addBoxDropChances(s.store, users, u, time.Now()); err != nil {
		t.Fatal(err)
	}
	if err := addBoxDropChances(s.store, users, u, time.Now()); err != nil {
		t.Fatal(err)
	}
	r, err := s.SetDropBox(u, &dto.BoxEventSeriesRequest{BoxEventSeriesID: 7})
	if err != nil {
		t.Fatal(err)
	}
	// Box 72 twice: the limited item 721, then 722 (721 is used up); 12
	// progress opens bonus box 73 (-10).
	want := []dto.BoxEventDropItemData{{BoxDatasID: 72, BoxItemDatasID: 721}, {BoxDatasID: 72, BoxItemDatasID: 722}, {BoxDatasID: 73, BoxItemDatasID: 731}}
	if !slices.Equal(r.ReceivedBoxItemDatas, want) || r.AdditionalBoxProgressPoint != 2 || r.SpecialRewardProgressPoint != 3 || r.NowDropBoxCount != 2 {
		t.Fatal(r)
	}
	if again, _ := s.SetDropBox(u, &dto.BoxEventSeriesRequest{BoxEventSeriesID: 7}); len(again.ReceivedBoxItemDatas) != 0 {
		t.Fatal("drew twice for the same lives", again)
	}
	top, err := s.GetTopInfo(u, 7)
	if err != nil || len(top.LimitRewardReceivedCount) != 1 || top.LimitRewardReceivedCount[0] != (dto.LimitRewardReceivedCount{ID: 721, Count: 1}) || top.SpecialRewardProgressPoint != 3 {
		t.Fatal(top, err)
	}

	// 3 counted boxes: reward 1 (1), then loop reward 2 (every 2) once.
	sp, err := s.SetSpecialReward(u, &dto.BoxEventSeriesRequest{BoxEventSeriesID: 7})
	if err != nil || !slices.Equal(sp.ReceivedSpecialRewardIDs, []int{1, 2}) {
		t.Fatal(sp, err)
	}
	if sp, _ := s.SetSpecialReward(u, &dto.BoxEventSeriesRequest{BoxEventSeriesID: 7}); !slices.Equal(sp.ReceivedSpecialRewardIDs, []int{1, 2}) {
		t.Fatal("received twice", sp)
	}
	items, _ := users.Items(u.ID)
	got := map[int]int{}
	for _, it := range items {
		got[it.ItemID] += it.Num
	}
	if got[500] != 31 || got[501] != 1 || got[502] != 3 {
		t.Fatal(got)
	}
}

func TestBoxEventSpecialLoop(t *testing.T) {
	s, _, _ := newBoxEventTest(t)
	e := s.store.BoxEventSeries[7]
	for point, want := range map[int][]int{0: nil, 1: {1}, 2: {1}, 3: {1, 2}, 7: {1, 2, 2, 2}} {
		if got := s.reachedSpecialRewards(e, point); !slices.Equal(got, want) {
			t.Errorf("point %d: %v, want %v", point, got, want)
		}
	}
}
