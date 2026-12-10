package service

import (
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"testing"
	"time"

	"link-like-lovelive/internal/dto"
	"link-like-lovelive/internal/gamedata"
	"link-like-lovelive/internal/userdata"
)

func TestPresentBoxGetList(t *testing.T) {
	users, err := userdata.OpenSQLite(filepath.Join(t.TempDir(), "user.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer users.Close()
	u, err := users.CreateUser(&userdata.NewUser{User: userdata.User{PlayerID: "PLAYER_A", DeviceSpecificID: "dev-a"}})
	if err != nil {
		t.Fatal(err)
	}
	store := fanTestStore()
	store.Items = gamedata.NewOrderedMap[int, *gamedata.ItemsRecord]()
	store.Items.Put(3004000, &gamedata.ItemsRecord{ID: 3004000, Name: "スタイルPt."})
	s := NewPresentBoxService(store, users)

	empty, err := s.GetList(u, &dto.PresentBoxGetListRequest{Page: 1})
	if err != nil || empty.TotalCount != 0 || empty.Items != nil {
		t.Fatalf("empty = %+v, %v", empty, err)
	}

	base := time.Now().Add(-time.Hour)
	past := time.Now().Add(-time.Minute)
	for i := range presentPageSize + 2 {
		p := &userdata.Present{ID: fmt.Sprint("p", i), ItemType: 3, ItemID: 3004000, Num: i + 1, Comment: "c", CreatedAt: base.Add(time.Duration(i) * time.Second)}
		if err := users.AddPresent(u.ID, p); err != nil {
			t.Fatal(err)
		}
	}
	// Past its receipt limit: not listed.
	if err := users.AddPresent(u.ID, &userdata.Present{ID: "old", ItemType: 3, ItemID: 3004000, Num: 1, ReceiptLimitTime: &past}); err != nil {
		t.Fatal(err)
	}

	p1, err := s.GetList(u, &dto.PresentBoxGetListRequest{Page: 1})
	if err != nil {
		t.Fatal(err)
	}
	if p1.TotalCount != presentPageSize+2 || len(p1.Items) != presentPageSize || p1.Items[0].DPresentBoxesID != fmt.Sprint("p", presentPageSize+1) || p1.Items[0].Name != "スタイルPt." {
		t.Fatalf("page 1: total %d, %d items, first %+v", p1.TotalCount, len(p1.Items), p1.Items[0])
	}
	p2, err := s.GetList(u, &dto.PresentBoxGetListRequest{Page: 2})
	if err != nil || len(p2.Items) != 2 || p2.Page != 2 || p2.TotalCount != 2 || p2.Items[1].DPresentBoxesID != "p0" {
		t.Fatalf("page 2 = %+v, %v", p2, err)
	}
	if p3, err := s.GetList(u, &dto.PresentBoxGetListRequest{Page: 3}); err != nil || p3.Items != nil || p3.TotalCount != 0 {
		t.Fatalf("page 3 = %+v, %v", p3, err)
	}
	if b, _ := json.Marshal(dto.PresentBoxGetListResponse{TotalCount: 1, Page: 3}); string(b) != `{"total_count":1,"page":3}` {
		t.Fatalf("past the last page = %s", b)
	}
	if _, err := s.GetList(u, &dto.PresentBoxGetListRequest{Page: 0}); !errors.Is(err, ErrBadRequest) {
		t.Fatalf("page 0: %v", err)
	}
}

func TestPresentBoxSetItem(t *testing.T) {
	users, err := userdata.OpenSQLite(filepath.Join(t.TempDir(), "user.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer users.Close()
	u, err := users.CreateUser(&userdata.NewUser{User: userdata.User{PlayerID: "PLAYER_A", DeviceSpecificID: "dev-a", JewelFree: 10}})
	if err != nil {
		t.Fatal(err)
	}
	store := fanTestStore()
	store.Items = gamedata.NewOrderedMap[int, *gamedata.ItemsRecord]()
	store.Items.Put(3004000, &gamedata.ItemsRecord{ID: 3004000})
	store.Items.Put(3001002, &gamedata.ItemsRecord{ID: 3001002})
	store.Items.Put(freeSiscaItemID, &gamedata.ItemsRecord{ID: freeSiscaItemID})
	store.CardDatas = gamedata.NewOrderedMap[int, *gamedata.CardDatasRecord]()
	store.CardDatas.Put(10213010, &gamedata.CardDatasRecord{ID: 10213010, CardSeriesID: 1021301, CharactersID: 1021})
	store.LimitBreakMaterials = map[int]gamedata.LimitBreakMaterialRateRecord{1021301: {CardSeriesID: 1021301, LimitBreakMaterialID: 501, LimitBreakMaterialQuantity: 1}}
	days := 7
	for _, p := range []userdata.Present{
		{ID: "pt", ItemType: 3, ItemID: 3004000, Num: 500},
		{ID: "ticket", ItemType: 3, ItemID: 3001002, Num: 2, LifeTimeType: 1, LifeTimeDays: &days},
		{ID: "sisca", ItemType: 3, ItemID: freeSiscaItemID, Num: 300},
		{ID: "card", ItemType: 2, ItemID: 10213010, Num: 1},
		{ID: "card2", ItemType: 2, ItemID: 10213010, Num: 1},
		{ID: "music", ItemType: 5, ItemID: 1001, Num: 1},
	} {
		if err := users.AddPresent(u.ID, &p); err != nil {
			t.Fatal(err)
		}
	}
	s := NewPresentBoxService(store, users)
	set := func(id string) (dto.PresentBoxSetItemResponse, error) {
		return s.SetItem(u, &dto.PresentBoxSetItemRequest{DPresentBoxesID: id})
	}

	r, err := set("pt")
	if err != nil || r.Result != 1 || r.ReceiptSuccessItem == nil || r.ReceiptSuccessItem.ReceiptedTime == nil || r.ReceiptFailedItem != nil {
		t.Fatalf("pt = %+v, %v", r, err)
	}
	if n, _ := itemCount(users, u, 3004000); n != 500 {
		t.Fatalf("style pt = %d", n)
	}
	if _, err := set("pt"); !errors.Is(err, ErrBadRequest) {
		t.Fatalf("twice: %v", err)
	}
	if r, err := set("ticket"); err != nil || r.Result != 1 {
		t.Fatalf("ticket = %+v, %v", r, err)
	}
	items, _ := users.Items(u.ID)
	for _, it := range items {
		if it.ItemID == 3001002 && (it.LimitDateTime == nil || it.LimitDateTime.Before(time.Now().AddDate(0, 0, 6))) {
			t.Fatalf("ticket limit = %v", it.LimitDateTime)
		}
	}
	if r, err := set("sisca"); err != nil || r.Result != 1 {
		t.Fatalf("sisca = %+v, %v", r, err)
	}
	if got, _ := users.UserByPlayerID("PLAYER_A"); got.JewelFree != 310 {
		t.Fatalf("jewel free = %d", got.JewelFree)
	}
	// A new card is added; one u has gives its limit break material.
	if r, err := set("card"); err != nil || r.Result != 1 {
		t.Fatalf("card = %+v, %v", r, err)
	}
	if r, err := set("card2"); err != nil || r.Result != 1 {
		t.Fatalf("card again = %+v, %v", r, err)
	}
	if cards, _ := users.Cards(u.ID); len(cards) != 1 {
		t.Fatalf("cards = %+v", cards)
	}
	if n, _ := itemCount(users, u, 501); n != 1 {
		t.Fatalf("material = %d", n)
	}
	// A music cannot be received yet: it stays in the box.
	r, err = set("music")
	if err != nil || r.Result != 0 || r.ReceiptFailedItem == nil || r.ReceiptSuccessItem != nil {
		t.Fatalf("music = %+v, %v", r, err)
	}
	if n, _ := users.PresentCount(u.ID); n != 1 {
		t.Fatalf("presents left = %d", n)
	}
}

func TestPresentBoxSetItemAll(t *testing.T) {
	users, err := userdata.OpenSQLite(filepath.Join(t.TempDir(), "user.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer users.Close()
	u, err := users.CreateUser(&userdata.NewUser{User: userdata.User{PlayerID: "PLAYER_A", DeviceSpecificID: "dev-a"}})
	if err != nil {
		t.Fatal(err)
	}
	store := fanTestStore()
	store.Items = gamedata.NewOrderedMap[int, *gamedata.ItemsRecord]()
	store.Items.Put(3004000, &gamedata.ItemsRecord{ID: 3004000})
	days := 3
	for _, p := range []userdata.Present{
		{ID: "a", ItemType: 3, ItemID: 3004000, Num: 100},
		{ID: "b", ItemType: 3, ItemID: 3004000, Num: 20, LifeTimeType: 1, LifeTimeDays: &days},
		{ID: "music", ItemType: 5, ItemID: 1001, Num: 1},
	} {
		if err := users.AddPresent(u.ID, &p); err != nil {
			t.Fatal(err)
		}
	}
	s := NewPresentBoxService(store, users)

	no := false
	r, err := s.SetItemAll(u, &dto.PresentBoxSetItemAllRequest{Page: 1, IsReceiveWithExpire: &no})
	if err != nil || r.Result != 1 || len(r.ReceiptSuccessItems) != 1 || len(r.ReceiptFailedItems) != 1 || len(r.ReceiptExcludeItems) != 1 {
		t.Fatalf("without expiring = %+v, %v", r, err)
	}
	r, err = s.SetItemAll(u, &dto.PresentBoxSetItemAllRequest{Page: 1})
	if err != nil || r.Result != 1 || len(r.ReceiptSuccessItems) != 1 || r.ReceiptSuccessItems[0].DPresentBoxesID != "b" {
		t.Fatalf("all = %+v, %v", r, err)
	}
	if n, _ := itemCount(users, u, 3004000); n != 120 {
		t.Fatalf("style pt = %d", n)
	}
	// Only the music is left, and it cannot be received.
	if r, err := s.SetItemAll(u, &dto.PresentBoxSetItemAllRequest{Page: 1}); err != nil || r.Result != 0 || len(r.ReceiptFailedItems) != 1 {
		t.Fatalf("music only = %+v, %v", r, err)
	}
}

func TestPresentBoxGetHistory(t *testing.T) {
	users, err := userdata.OpenSQLite(filepath.Join(t.TempDir(), "user.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer users.Close()
	u, err := users.CreateUser(&userdata.NewUser{User: userdata.User{PlayerID: "PLAYER_A", DeviceSpecificID: "dev-a"}})
	if err != nil {
		t.Fatal(err)
	}
	store := fanTestStore()
	store.Items = gamedata.NewOrderedMap[int, *gamedata.ItemsRecord]()
	store.Items.Put(3004000, &gamedata.ItemsRecord{ID: 3004000})
	for _, id := range []string{"a", "b", "c"} {
		if err := users.AddPresent(u.ID, &userdata.Present{ID: id, ItemType: 3, ItemID: 3004000, Num: 1}); err != nil {
			t.Fatal(err)
		}
	}
	s := NewPresentBoxService(store, users)
	if h, err := s.GetHistory(u, &dto.PresentBoxGetHistoryRequest{Page: 1}); err != nil || h.Items != nil || h.TotalCount != 0 {
		t.Fatalf("empty history = %+v, %v", h, err)
	}
	for _, id := range []string{"b", "a"} {
		if _, err := s.SetItem(u, &dto.PresentBoxSetItemRequest{DPresentBoxesID: id}); err != nil {
			t.Fatal(err)
		}
		time.Sleep(5 * time.Millisecond)
	}
	h, err := s.GetHistory(u, &dto.PresentBoxGetHistoryRequest{Page: 1})
	if err != nil || h.TotalCount != 2 || len(h.Items) != 2 || h.Items[0].DPresentBoxesID != "a" || h.Items[0].ReceiptedTime == nil {
		t.Fatalf("history = %+v, %v", h, err)
	}
	if h, err := s.GetHistory(u, &dto.PresentBoxGetHistoryRequest{Page: 2}); err != nil || h.Items != nil {
		t.Fatalf("page 2 = %+v, %v", h, err)
	}
	// The box keeps only c, which has no receipted time.
	l, _ := s.GetList(u, &dto.PresentBoxGetListRequest{Page: 1})
	if len(l.Items) != 1 || l.Items[0].DPresentBoxesID != "c" || l.Items[0].ReceiptedTime != nil {
		t.Fatalf("box = %+v", l)
	}
}

func TestPresentBoxItemDetail(t *testing.T) {
	users, err := userdata.OpenSQLite(filepath.Join(t.TempDir(), "user.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer users.Close()
	u, err := users.CreateUser(&userdata.NewUser{User: userdata.User{PlayerID: "PLAYER_A", DeviceSpecificID: "dev-a"}})
	if err != nil {
		t.Fatal(err)
	}
	if err := users.AddItem(u.ID, &userdata.Item{ID: "i", ItemID: 3004000, Num: 70}); err != nil {
		t.Fatal(err)
	}
	store := fanTestStore()
	store.Items = gamedata.NewOrderedMap[int, *gamedata.ItemsRecord]()
	store.Items.Put(3004000, &gamedata.ItemsRecord{ID: 3004000, Name: "スタイルPt."})
	if err := users.AddPresent(u.ID, &userdata.Present{ID: "p", ItemType: 3, ItemID: 3004000, Num: 5}); err != nil {
		t.Fatal(err)
	}
	s := NewPresentBoxService(store, users)
	d, err := s.ItemDetail(u, &dto.PresentBoxItemDetailRequest{DPresentBoxesID: "p"})
	if err != nil || d.Num != 70 || d.Item.Name != "スタイルPt." || d.Item.Num != 5 {
		t.Fatalf("detail = %+v, %v", d, err)
	}
	if _, err := s.SetItem(u, &dto.PresentBoxSetItemRequest{DPresentBoxesID: "p"}); err != nil {
		t.Fatal(err)
	}
	// Still found once received.
	if d, err := s.ItemDetail(u, &dto.PresentBoxItemDetailRequest{DPresentBoxesID: "p"}); err != nil || d.Num != 75 || d.Item.ReceiptedTime == nil {
		t.Fatalf("received detail = %+v, %v", d, err)
	}
	if _, err := s.ItemDetail(u, &dto.PresentBoxItemDetailRequest{DPresentBoxesID: "x"}); !errors.Is(err, ErrBadRequest) {
		t.Fatalf("unknown: %v", err)
	}
}
