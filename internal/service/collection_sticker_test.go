package service

import (
	"path/filepath"
	"testing"

	"link-like-lovelive/internal/gamedata"
	"link-like-lovelive/internal/userdata"
)

func TestStickerListShowsUnowned(t *testing.T) {
	users, err := userdata.OpenSQLite(filepath.Join(t.TempDir(), "user.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer users.Close()
	u, err := users.CreateUser(&userdata.NewUser{
		User:  userdata.User{PlayerID: "ME", DeviceSpecificID: "d1", Name: "Me"},
		Cards: []userdata.Card{{CardDatasID: 10213010, LimitBreakTimes: 1}},
	})
	if err != nil {
		t.Fatal(err)
	}
	store := &gamedata.Store{
		Stickers:  gamedata.NewOrderedMap[int, *gamedata.StickersRecord](),
		CardDatas: gamedata.NewOrderedMap[int, *gamedata.CardDatasRecord](),
	}
	store.CardDatas.Put(10213010, &gamedata.CardDatasRecord{ID: 10213010, CardSeriesID: 1021301})
	for _, st := range []*gamedata.StickersRecord{
		{ID: 5, Priority: 3, RequirementType: stickerReqMissionCount, RequirementDetail: "MISSION_COUNT", RequirementValue: 10},
		{ID: 1, Priority: 2, RequirementType: stickerReqLimitBreak, RequirementDetail: "MAX_LIMIT_BREAK_STYLE_COUNT", RequirementValue: 1021301},
		{ID: 2, Priority: 2, RequirementType: stickerReqLimitBreak, RequirementDetail: "1_LIMIT_BREAK_COUNT", RequirementValue: 1021301},
		{ID: 3, Priority: 1, RequirementType: stickerReqSerial, RequirementDetail: "SERIAL", RequirementValue: 230329001},
		{ID: 4, Priority: 9, IsVisibleOnlyPossess: 1},
		{ID: 6, Priority: 0, IsVisibleOnlyPossess: 1, RequirementType: 1, RequirementDetail: "LOGIN_COUNT", RequirementValue: 7},
	} {
		store.Stickers.Put(st.ID, st)
	}
	if err := users.AddSticker(u.ID, 6); err != nil {
		t.Fatal(err)
	}
	s := NewCollectionService(store, users)
	res, err := s.GetStickerList(u)
	if err != nil {
		t.Fatal(err)
	}
	type row struct {
		id            int
		num, progress int64
		owned         bool
	}
	var got []row
	for _, st := range res.StickerInfoList {
		got = append(got, row{st.StickersID, st.RequirementNum, st.RequirementProgress, st.IsOwned})
		if st.IsOwned != (st.CreateTime != nil) {
			t.Errorf("sticker %d: owned %v but create_time %v", st.StickersID, st.IsOwned, st.CreateTime)
		}
	}
	// Hidden 4 is left out; owned 6 is shown with its requirement met;
	// the rest by priority then id: serial and limit break need 1, the
	// card is broken once (not fully), no mission cleared.
	want := []row{{6, 7, 7, true}, {3, 1, 0, false}, {1, 1, 0, false}, {2, 1, 1, false}, {5, 10, 0, false}}
	if len(got) != len(want) {
		t.Fatalf("got %+v, want %+v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("got %+v, want %+v", got, want)
		}
	}
}

func TestLoginDaysCountOncePerGameDay(t *testing.T) {
	users, err := userdata.OpenSQLite(filepath.Join(t.TempDir(), "user.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer users.Close()
	u, err := users.CreateUser(&userdata.NewUser{User: userdata.User{PlayerID: "ME", DeviceSpecificID: "d1", Name: "Me"}})
	if err != nil {
		t.Fatal(err)
	}
	for i, day := range []string{"2026-12-01", "2026-12-01", "2026-12-02", "2026-12-02", "2026-12-05"} {
		added, err := users.AddLoginDay(u.ID, day)
		if err != nil || added != (i%2 == 0) {
			t.Fatalf("day %d (%s): added %v, %v", i, day, added, err)
		}
	}
	if n, err := users.LoginDays(u.ID); err != nil || n != 3 {
		t.Fatalf("login days = %d, %v; want 3", n, err)
	}

	store := &gamedata.Store{Stickers: gamedata.NewOrderedMap[int, *gamedata.StickersRecord](), CardDatas: gamedata.NewOrderedMap[int, *gamedata.CardDatasRecord]()}
	store.Stickers.Put(1, &gamedata.StickersRecord{ID: 1, RequirementType: stickerReqLoginCount, RequirementDetail: "LOGIN_COUNT", RequirementValue: 7})
	store.Stickers.Put(2, &gamedata.StickersRecord{ID: 2, RequirementType: stickerReqLoginCount, RequirementDetail: "LOGIN_COUNT", RequirementValue: 2})
	res, err := NewCollectionService(store, users).GetStickerList(u)
	if err != nil {
		t.Fatal(err)
	}
	if p := []int64{res.StickerInfoList[0].RequirementProgress, res.StickerInfoList[1].RequirementProgress}; p[0] != 3 || p[1] != 2 {
		t.Fatalf("progress = %v, want [3 2] (capped at the requirement)", p)
	}
}
