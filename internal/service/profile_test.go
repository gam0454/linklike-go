package service

import (
	"errors"
	"path/filepath"
	"testing"
	"time"

	"link-like-lovelive/internal/dto"
	"link-like-lovelive/internal/enums"
	"link-like-lovelive/internal/userdata"
)

func TestSetComment(t *testing.T) {
	users, err := userdata.OpenSQLite(filepath.Join(t.TempDir(), "user.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer users.Close()
	u, err := users.CreateUser(&userdata.NewUser{User: userdata.User{PlayerID: "P", DeviceSpecificID: "d", Comment: "old"}})
	if err != nil {
		t.Fatal(err)
	}
	store := fanTestStore()
	s := NewProfileService(store, users, NewFanLevelService(store, users))

	for _, c := range []string{"よろしくお願いします！", ""} {
		if r, err := s.SetComment(u, &dto.ProfileSetCommentRequest{Comment: c}); err != nil || !r.Result {
			t.Fatal(r, err)
		}
		got, err := users.UserByPlayerID("P")
		if err != nil {
			t.Fatal(err)
		}
		if got.Comment != c {
			t.Fatalf("comment = %q, want %q", got.Comment, c)
		}
	}
}

func newProfileTest(t *testing.T) (*ProfileService, *userdata.SQLiteStore, *userdata.User, *userdata.User) {
	t.Helper()
	users, err := userdata.OpenSQLite(filepath.Join(t.TempDir(), "user.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { users.Close() })
	me, err := users.CreateUser(&userdata.NewUser{User: userdata.User{PlayerID: "ME", DeviceSpecificID: "d1", Name: "me"}})
	if err != nil {
		t.Fatal(err)
	}
	other, err := users.CreateUser(&userdata.NewUser{User: userdata.User{PlayerID: "OTHER", DeviceSpecificID: "d2", Name: "other"}})
	if err != nil {
		t.Fatal(err)
	}
	store := fanTestStore()
	return NewProfileService(store, users, NewFanLevelService(store, users)), users, me, other
}

func TestProfileDesigns(t *testing.T) {
	s, _, u, _ := newProfileTest(t)
	for _, parts := range []string{`{"a":1}`, `{"b":2}`} {
		if _, err := s.SetMyDesignCard(u, &dto.ProfileSetMyDesignCardRequest{ProfileCardPartsInfo: parts, MyDesignName: parts}); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := s.SetMyDesignIcon(u, &dto.ProfileSetMyDesignIconRequest{ProfileIconPartsInfo: `{"i":1}`}); err != nil {
		t.Fatal(err)
	}
	cards, _ := s.GetMyDesignCardList(u)
	icons, _ := s.GetMyDesignIconList(u)
	first, second, icon := cards.MyDesignList[0].DProfileMyDesignsID, cards.MyDesignList[1].DProfileMyDesignsID, icons.MyDesignList[0].DProfileMyDesignsID

	// Nothing chosen: no parts, and the oldest design is in use.
	if r, _ := s.GetProfileCard(u); r.ProfileCardPartsInfo != emptyPartsInfo {
		t.Fatalf("card parts = %q", r.ProfileCardPartsInfo)
	}
	if !cards.MyDesignList[0].IsSetting || cards.MyDesignList[1].IsSetting {
		t.Fatal("oldest design not in use", cards.MyDesignList)
	}
	// An icon design is not a card.
	if _, err := s.SetProfileCard(u, &dto.ProfileSetProfileCardRequest{DProfileMyDesignsID: icon}); !errors.Is(err, ErrBadRequest) {
		t.Fatal("icon set as card:", err)
	}
	if _, err := s.SetProfileCard(u, &dto.ProfileSetProfileCardRequest{DProfileMyDesignsID: second}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.SetProfileIcon(u, &dto.ProfileSetProfileIconRequest{DProfileMyDesignsID: icon}); err != nil {
		t.Fatal(err)
	}
	if r, _ := s.GetProfileCard(u); r.ProfileCardPartsInfo != `{"b":2}` {
		t.Fatalf("card parts = %q", r.ProfileCardPartsInfo)
	}
	if r, _ := s.GetProfileIcon(u); r.ProfileIconPartsInfo != `{"i":1}` {
		t.Fatalf("icon parts = %q", r.ProfileIconPartsInfo)
	}
	if r, err := s.GetMyDesignIcon(u, &dto.ProfileGetMyDesignIconRequest{DProfileMyDesignsID: icon}); err != nil || r.ProfileIconPartsInfo != `{"i":1}` {
		t.Fatal(r, err)
	}
	cards, _ = s.GetMyDesignCardList(u)
	if cards.MyDesignList[0].IsSetting || !cards.MyDesignList[1].IsSetting {
		t.Fatal("chosen design not in use", cards.MyDesignList)
	}

	if _, err := s.SetMyDesignName(u, &dto.ProfileSetMyDesignNameRequest{DProfileMyDesignsID: first, MyDesignName: "renamed"}); err != nil {
		t.Fatal(err)
	}
	cards, _ = s.GetMyDesignCardList(u)
	if cards.MyDesignList[0].MyDesignName != "renamed" || cards.MyDesignList[0].MyDesignPartsInfo != `{"a":1}` {
		t.Fatal("rename", cards.MyDesignList[0])
	}

	// Deleting the profile card falls back to the oldest design.
	if _, err := s.DeleteMyDesign(u, &dto.ProfileDeleteMyDesignRequest{DProfileMyDesignsID: second}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.DeleteMyDesign(u, &dto.ProfileDeleteMyDesignRequest{DProfileMyDesignsID: second}); !errors.Is(err, ErrBadRequest) {
		t.Fatal("deleted twice:", err)
	}
	if r, _ := s.GetProfileCard(u); r.ProfileCardPartsInfo != emptyPartsInfo {
		t.Fatalf("card parts after delete = %q", r.ProfileCardPartsInfo)
	}
	cards, _ = s.GetMyDesignCardList(u)
	if len(cards.MyDesignList) != 1 || !cards.MyDesignList[0].IsSetting {
		t.Fatal("after delete", cards.MyDesignList)
	}
	if r, _ := s.GetProfileIcon(u); r.ProfileIconPartsInfo != `{"i":1}` {
		t.Fatal("icon lost on card delete")
	}
}

func TestProfileMuteAndReport(t *testing.T) {
	s, users, me, other := newProfileTest(t)
	if _, err := s.SetMute(me, &dto.ProfileSetMuteRequest{PlayerID: "ME"}); !errors.Is(err, ErrBadRequest) {
		t.Fatal("muted self:", err)
	}
	if _, err := s.SetMute(me, &dto.ProfileSetMuteRequest{PlayerID: "NOBODY"}); !errors.Is(err, ErrBadRequest) {
		t.Fatal("muted unknown:", err)
	}
	for range 2 {
		if r, err := s.SetMute(me, &dto.ProfileSetMuteRequest{PlayerID: "OTHER"}); err != nil || !r.Result {
			t.Fatal(r, err)
		}
	}
	l, err := s.GetMuteList(me)
	if err != nil || len(l.MuteList) != 1 || l.MuteList[0] != (dto.Mute{PlayerID: "OTHER", PlayerName: "other"}) {
		t.Fatal(l, err)
	}
	if _, err := s.SetReport(me, &dto.ProfileSetReportRequest{PlayerID: "OTHER", ReportType: 3}); !errors.Is(err, ErrBadRequest) {
		t.Fatal("bad report type:", err)
	}
	if _, err := s.SetReport(me, &dto.ProfileSetReportRequest{PlayerID: "OTHER", ReportType: enums.ReportTypeCheating}); err != nil {
		t.Fatal(err)
	}
	if muted, reported, err := users.MuteAndReport(me.ID, other.ID); err != nil || !muted || !reported {
		t.Fatal(muted, reported, err)
	}
	if muted, reported, _ := users.MuteAndReport(other.ID, me.ID); muted || reported {
		t.Fatal("mute is one-way")
	}
	if _, err := s.SetMuteCancel(me, &dto.ProfileSetMuteCancelRequest{PlayerID: "OTHER"}); err != nil {
		t.Fatal(err)
	}
	if l, _ := s.GetMuteList(me); len(l.MuteList) != 0 {
		t.Fatal("still muted", l)
	}
}

func TestProfileSetBirthday(t *testing.T) {
	s, users, u, _ := newProfileTest(t)
	if _, err := s.SetBirthday(u, &dto.ProfileSetBirthdayRequest{Birthday: dto.FlexTime{Time: time.Now().Add(48 * time.Hour)}}); !errors.Is(err, ErrBadRequest) {
		t.Fatal("future birthday:", err)
	}
	in := time.Date(2000, 5, 22, 15, 4, 0, 0, time.FixedZone("JST", 9*3600))
	if _, err := s.SetBirthday(u, &dto.ProfileSetBirthdayRequest{Birthday: dto.FlexTime{Time: in}}); err != nil {
		t.Fatal(err)
	}
	b, err := users.Birthday(u.ID)
	if err != nil || b == nil || !b.Equal(time.Date(2000, 5, 22, 0, 0, 0, 0, time.UTC)) {
		t.Fatal(b, err)
	}
}

func TestUseFanLevelPointStocks(t *testing.T) {
	s, _, u, _ := newProfileTest(t)
	id := s.fan.Characters()[0]
	if _, err := s.UseFanLevelPointStocks(u, &dto.ProfileUseFanLevelPointStocksRequest{UseStockList: []dto.UseFanLevelPointStock{{CharactersID: id, UseStock: 1}}}); !errors.Is(err, ErrBadRequest) {
		t.Fatal("used an empty stock:", err)
	}
	r, err := s.UseFanLevelPointStocks(u, &dto.ProfileUseFanLevelPointStocksRequest{UseStockList: []dto.UseFanLevelPointStock{{CharactersID: id}}})
	if err != nil || len(r.SeasonFanLevelInfoList) != len(s.fan.Characters()) {
		t.Fatal(r, err)
	}
}
