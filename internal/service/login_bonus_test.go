package service

import (
	"database/sql"
	"path/filepath"
	"testing"
	"time"

	"link-like-lovelive/internal/dto"
	"link-like-lovelive/internal/enums"
	"link-like-lovelive/internal/gamedata"
	"link-like-lovelive/internal/userdata"
)

// A regular bonus looping over 3 days (SIsCa), an event of 2 days (a
// sticker, then an item) and a closed event.
func loginBonusTest(t *testing.T) (*LoginBonusService, userdata.Store, *userdata.User, *sql.DB, *gamedata.Store) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "user.db")
	users, err := userdata.OpenSQLite(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { users.Close() })
	u, err := users.CreateUser(&userdata.NewUser{User: userdata.User{PlayerID: "PLAYER_A", DeviceSpecificID: "dev-a"}})
	if err != nil {
		t.Fatal(err)
	}
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	past, future := time.Now().Add(-time.Hour), time.Now().Add(time.Hour)
	store := &gamedata.Store{
		LoginBonuses: []gamedata.LoginBonusesRecord{{ID: 101, Name: "定常", LoginBonusRewardSeriesID: 101, IsLoop: 1, StartTime: past, EndTime: future}},
		EventLoginBonuses: []gamedata.EventLoginBonusesRecord{
			{ID: 201, Name: "イベント", LoginBonusRewardSeriesID: 201, StartTime: past, EndTime: future},
			{ID: 202, Name: "終了", LoginBonusRewardSeriesID: 201, StartTime: past.Add(-time.Hour), EndTime: past},
		},
		LoginBonusRewards: map[int][]gamedata.LoginBonusRewardDatasRecord{
			101: {
				{ID: 1, DayCount: 1, RewardType: 3, RewardID: freeSiscaItemID, RewardNum: 50, LifeTimeDay: 30, RewardTextID: 1},
				{ID: 2, DayCount: 2, RewardType: 3, RewardID: freeSiscaItemID, RewardNum: 50, LifeTimeDay: 30, RewardTextID: 2},
				{ID: 3, DayCount: 3, RewardType: 3, RewardID: freeSiscaItemID, RewardNum: 100, LifeTimeDay: 30, RewardTextID: 3},
			},
			201: {
				{ID: 4, DayCount: 1, RewardType: 6, RewardID: 90000002, RewardNum: 1, LifeTimeDay: 365, RewardTextID: 4},
				{ID: 5, DayCount: 2, RewardType: 1, RewardID: 7, RewardNum: 3, LifeTimeDay: 365, RewardTextID: 5},
			},
		},
		PresentTexts: map[int]string{1: "ログインボーナス1日目のプレゼントです。", 4: "イベント1日目"},
	}
	store.Items = gamedata.NewOrderedMap[int, *gamedata.ItemsRecord]()
	store.Items.Put(7, &gamedata.ItemsRecord{ID: 7})
	store.Stickers = gamedata.NewOrderedMap[int, *gamedata.StickersRecord]()
	store.Stickers.Put(90000002, &gamedata.StickersRecord{ID: 90000002})
	return NewLoginBonusService(store, users), users, u, db, store
}

// nextGameDay makes every login bonus look last received yesterday.
func nextGameDay(t *testing.T, db *sql.DB) {
	t.Helper()
	if _, err := db.Exec(`UPDATE user_login_bonuses SET last_day = '2000-01-01'`); err != nil {
		t.Fatal(err)
	}
}

func dayFlags(p dto.LoginBonusPeriod) []string {
	var out []string
	for _, d := range p.Datas {
		f := "-"
		if d.IsGet {
			f = "g"
		}
		if d.IsNowGet {
			f = "N"
		}
		out = append(out, f)
	}
	return out
}

func TestLoginBonus(t *testing.T) {
	s, users, u, db, _ := loginBonusTest(t)
	if has, err := s.HasLoginBonus(u); err != nil || !has {
		t.Fatalf("has = %v, %v", has, err)
	}
	got, err := s.GetLoginBonus(u)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.LoginBonusList) != 1 || len(got.EventLoginBonusList) != 1 ||
		fmtFlags(dayFlags(got.LoginBonusList[0])) != "N--" || fmtFlags(dayFlags(got.EventLoginBonusList[0])) != "N-" ||
		got.LoginBonusList[0].Datas[0].Rewards[0].Name != "ログインボーナス1日目のプレゼントです。" || got.LoginBonusList[0].Datas[0].FileName != "1002001" {
		t.Fatalf("day 1 = %+v", got)
	}
	presents, err := users.Presents(u.ID, 0, 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(presents) != 2 || presents[0].ReceiptLimitTime == nil {
		t.Fatalf("presents = %+v", presents)
	}
	// Again the same day: nothing more.
	if has, _ := s.HasLoginBonus(u); has {
		t.Fatal("has after getting it")
	}
	if again, _ := s.GetLoginBonus(u); fmtFlags(dayFlags(again.LoginBonusList[0])) != "N--" {
		t.Fatalf("again = %+v", again)
	}
	if n, _ := users.PresentCount(u.ID); n != 2 {
		t.Fatalf("presents = %d", n)
	}
	// Day 2: the event ends today, then is gone; the regular one loops.
	nextGameDay(t, db)
	got, _ = s.GetLoginBonus(u)
	if fmtFlags(dayFlags(got.LoginBonusList[0])) != "gN-" || fmtFlags(dayFlags(got.EventLoginBonusList[0])) != "gN" {
		t.Fatalf("day 2 = %+v", got)
	}
	nextGameDay(t, db)
	got, _ = s.GetLoginBonus(u)
	if fmtFlags(dayFlags(got.LoginBonusList[0])) != "ggN" || len(got.EventLoginBonusList) != 0 {
		t.Fatalf("day 3 = %+v", got)
	}
	nextGameDay(t, db)
	got, _ = s.GetLoginBonus(u)
	if fmtFlags(dayFlags(got.LoginBonusList[0])) != "N--" {
		t.Fatalf("day 4 = %+v", got)
	}
	if n, _ := users.PresentCount(u.ID); n != 6 {
		t.Fatalf("presents = %d, want 6", n)
	}
}

func fmtFlags(f []string) string {
	out := ""
	for _, s := range f {
		out += s
	}
	return out
}

func TestPresentSticker(t *testing.T) {
	s, users, u, _, store := loginBonusTest(t)
	if _, err := s.GetLoginBonus(u); err != nil {
		t.Fatal(err)
	}
	presents, _ := users.Presents(u.ID, 0, 10)
	box := NewPresentBoxService(store, users)
	for _, p := range presents {
		if p.ItemType != int(enums.ItemTypeSticker) {
			continue
		}
		got, err := box.SetItem(u, &dto.PresentBoxSetItemRequest{DPresentBoxesID: p.ID})
		if err != nil {
			t.Fatal(err)
		}
		if got.Result != enums.ReceiptStatusSuccess {
			t.Fatalf("sticker = %+v", got)
		}
	}
	if st, _ := users.Stickers(u.ID); len(st) != 1 {
		t.Fatalf("stickers = %+v", st)
	}
}
