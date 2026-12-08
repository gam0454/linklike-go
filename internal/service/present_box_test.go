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
