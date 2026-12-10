package service

import (
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"testing"
	"time"

	"link-like-lovelive/internal/dto"
	"link-like-lovelive/internal/enums"
	"link-like-lovelive/internal/gamedata"
	"link-like-lovelive/internal/userdata"
)

func newWithstationTest(t *testing.T) (*WithstationService, *userdata.SQLiteStore, *userdata.User, *gamedata.Store) {
	t.Helper()
	users, err := userdata.OpenSQLite(filepath.Join(t.TempDir(), "user.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { users.Close() })
	u, err := users.CreateUser(&userdata.NewUser{User: userdata.User{PlayerID: "ME", DeviceSpecificID: "d1", Name: "Me"}})
	if err != nil {
		t.Fatal(err)
	}
	store := fanTestStore()
	store.Items = gamedata.NewOrderedMap[int, *gamedata.ItemsRecord]()
	station := func(id, start string, chars ...int) *gamedata.Withstation {
		w := &gamedata.Withstation{Info: dto.LiveInfoWithstation{LiveID: id, Name: "Show " + id, StartTime: start,
			TicketList: []dto.TicketInfo{}}}
		w.StartTime, _ = time.Parse(time.RFC3339, start)
		for i, c := range chars {
			w.Info.CharacterList = append(w.Info.CharacterList, dto.LiveInfoCharacterListInner{CharacterID: c})
			if w.Data == nil {
				w.Data = &dto.GetWithStationDataResponse{Title: "Show " + id, Timelines: []json.RawMessage{}}
			}
			w.Data.Characters = append(w.Data.Characters, dto.WithliveEnterResponseAllOfCharacters{CharacterID: c, Order: 5 + i})
		}
		return w
	}
	a := station("A", "2026-04-16T12:00:00Z", 1021)
	b := station("B", "2026-04-06T16:00:00Z", 1022)
	a.HasInfo, a.IsArchivePublished = true, true
	for i := range 150 {
		a.Timelines = append(a.Timelines, gamedata.WithstationTimeline{PlayTimeMS: int64(i * 5), Raw: json.RawMessage(fmt.Sprintf(`{"n":%d}`, i))})
	}
	store.Withstations = gamedata.NewWithstationStore(b, a)
	return NewWithstationService(store, users, NewFanLevelService(store, users)), users, u, store
}

func TestWithstationOpenAndSetStar(t *testing.T) {
	s, users, u, store := newWithstationTest(t)
	ids := func(l []dto.LiveInfoWithstation) (out []string) {
		for _, w := range l {
			out = append(out, w.LiveID)
		}
		return out
	}
	home, err := s.HomeList(u)
	if err != nil || fmt.Sprint(ids(home)) != "[A B]" {
		t.Fatalf("HomeList = %v, %v; want [A B]", ids(home), err)
	}

	data, err := s.GetData(u, &dto.GetWithStationDataRequest{WithstationID: "A"})
	if err != nil {
		t.Fatal(err)
	}
	if data.UserProfile.Name != "Me" || len(data.Characters) != 1 || data.Characters[0].Order != 5 || data.Characters[0].MemberFanLevel != 1 || !data.HasAdmission {
		t.Errorf("GetData = %+v", data)
	}
	if _, err := s.GetData(u, &dto.GetWithStationDataRequest{WithstationID: "A"}); err != nil {
		t.Fatal(err)
	}
	if home, _ := s.HomeList(u); fmt.Sprint(ids(home)) != "[B]" {
		t.Errorf("HomeList after opening A = %v, want [B]", ids(home))
	}
	stars := "star_count"
	list, err := s.GetList(u, &dto.GetWithStationListRequest{Sort: stars})
	if err != nil || len(list.WithStationList) != 2 || list.WithStationList[0].LiveID != "A" ||
		list.WithStationList[0].EarnedStarCount != 1 || list.WithStationList[1].EarnedStarCount != 0 {
		t.Errorf("GetList by stars = %+v, %v; want A (1 star) then B (0)", list.WithStationList, err)
	}
	box, err := users.Presents(u.ID, 0, 10)
	if err != nil || len(box) != 1 {
		t.Fatalf("presents = %+v, %v; want one prize", box, err)
	}
	p := box[0]
	if p.LiveID != "A" || p.ItemID != withstationPrizeItemID || p.Name != "【4/16】With×STATIONプライズ" || p.Comment != "「Show A」ご視聴ありがとうございました。" {
		t.Errorf("prize = %+v", p)
	}

	pb := NewPresentBoxService(store, users)
	f := false
	all, err := pb.SetItemAll(u, &dto.PresentBoxSetItemAllRequest{Page: 1, IsReceiveWithExpire: &f})
	if err != nil || len(all.ReceiptExcludeItems) != 1 || all.ReceiptExcludeItems[0].Name != "" || all.ReceiptExcludeItems[0].LiveID != "A" {
		t.Fatalf("SetItemAll = %+v, %v; want the prize excluded", all, err)
	}

	if _, err := s.Prize(u, "B", p.ID); !errors.Is(err, ErrBadRequest) {
		t.Errorf("Prize of another live: err = %v", err)
	}
	prize, err := s.Prize(u, "A", p.ID)
	if err != nil {
		t.Fatal(err)
	}
	if prize.StarInfo.StarNum != 1 || len(prize.Items) != 1 || prize.Items[0].ItemID != freeSiscaItemID || prize.Items[0].ItemType != enums.ItemTypeAppResource ||
		len(prize.Characters) != 1 || prize.Characters[0].CharacterID != 1021 || prize.SeasonID != 99 || !prize.Characters[0].SeasonFanLevelInfo.InSeason {
		t.Errorf("Prize = %+v", prize)
	}

	star := func(json string) error {
		_, err := s.SetStar(u, &dto.WithstationSetStarRequest{PresentBoxID: p.ID, SetStarJSON: json})
		return err
	}
	for _, bad := range []string{`{"set_star_info_list":[{"character_id":1022,"set_star_num":1}]}`,
		`{"set_star_info_list":[{"character_id":1021,"set_star_num":2}]}`, `{"set_star_info_list":[]}`, `nope`} {
		if err := star(bad); !errors.Is(err, ErrBadRequest) {
			t.Errorf("SetStar %s: err = %v, want ErrBadRequest", bad, err)
		}
	}
	if err := star(`{"set_star_info_list":[{"character_id":1021,"set_star_num":1}]}`); err != nil {
		t.Fatal(err)
	}
	if err := star(`{"set_star_info_list":[{"character_id":1021,"set_star_num":1}]}`); !errors.Is(err, ErrBadRequest) {
		t.Errorf("second SetStar: err = %v, want ErrBadRequest", err)
	}
	me, err := users.UserByPlayerID(u.PlayerID)
	if err != nil {
		t.Fatal(err)
	}
	if me.JewelFree != u.JewelFree+withstationPrizeSisca {
		t.Errorf("free SIsCa = %d, want %d", me.JewelFree, u.JewelFree+withstationPrizeSisca)
	}
	fans, _, err := s.fan.Levels(u)
	if err != nil {
		t.Fatal(err)
	}
	if f := fans[1021]; f.MemberExp != withstationExpPerStar || f.MemberLevel != 3 || f.SeasonExp != 0 {
		t.Errorf("fan of 1021 = %+v; want 1000 member exp (level 3), no season exp", f)
	}
	if n, _ := users.PresentCount(u.ID); n != 0 {
		t.Errorf("presents left = %d, want 0", n)
	}
}

func TestWithstationInfoWindow(t *testing.T) {
	s, _, _, _ := newWithstationTest(t)
	r, err := s.Info("A", 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Timelines) != 100 || r.PollingIntervalMS != 495 || !r.IsArchivePublished {
		t.Errorf("Info(0) = %d timelines, polling %d", len(r.Timelines), r.PollingIntervalMS)
	}
	r, _ = s.Info("A", 600)
	if len(r.Timelines) != 30 || string(r.Timelines[0]) != `{"n":120}` || r.PollingIntervalMS != withstationPollingMS {
		t.Errorf("Info(600) = %d timelines from %s, polling %d", len(r.Timelines), r.Timelines[0], r.PollingIntervalMS)
	}
	if r, _ = s.Info("B", 0); r.Timelines == nil || len(r.Timelines) != 0 {
		t.Errorf("Info(B) timelines = %v, want []", r.Timelines)
	}
	if _, err := s.Info("Z", 0); !errors.Is(err, ErrBadRequest) {
		t.Errorf("Info(Z): err = %v", err)
	}
}

func TestWithstationList(t *testing.T) {
	s, _, _, _ := newWithstationTest(t)
	asc := dto.OrderAsc
	for _, c := range []struct {
		req  dto.GetWithStationListRequest
		want string
	}{
		{dto.GetWithStationListRequest{}, "[A B]"},
		{dto.GetWithStationListRequest{Order: &asc}, "[B A]"},
		{dto.GetWithStationListRequest{Characters: []dto.GetArchiveListRequestCharactersInner{{CharacterID: 1022}}}, "[B]"},
		{dto.GetWithStationListRequest{Limit: 1, Offset: 1}, "[B]"},
	} {
		r, err := s.GetList(nil, &c.req)
		if err != nil {
			t.Fatal(err)
		}
		var got []string
		for _, w := range r.WithStationList {
			got = append(got, w.LiveID)
		}
		if fmt.Sprint(got) != c.want {
			t.Errorf("GetList(%+v) = %v, want %s", c.req, got, c.want)
		}
	}
}
