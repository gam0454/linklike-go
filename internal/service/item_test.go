package service

import (
	"path/filepath"
	"testing"
	"time"

	_ "modernc.org/sqlite"

	"link-like-lovelive/internal/enums"
	"link-like-lovelive/internal/gamedata"
	"link-like-lovelive/internal/userdata"
)

func TestItemList(t *testing.T) {
	users, err := userdata.OpenSQLite(filepath.Join(t.TempDir(), "user.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer users.Close()
	u, err := users.CreateUser(&userdata.NewUser{User: userdata.User{PlayerID: "PLAYER_A", DeviceSpecificID: "dev-a"}})
	if err != nil {
		t.Fatal(err)
	}
	store := &gamedata.Store{Items: gamedata.NewOrderedMap[int, *gamedata.ItemsRecord]()}
	store.Items.Put(10, &gamedata.ItemsRecord{ID: 10, ItemType: 1, ItemCategory: 1, Rarity: 3})
	store.Items.Put(20, &gamedata.ItemsRecord{ID: 20, ItemType: 1, ItemCategory: 3, Rarity: 4})

	future, past := time.Now().Add(time.Hour).UTC().Truncate(time.Millisecond), time.Now().Add(-time.Hour)
	for _, it := range []*userdata.Item{
		{ID: "a", ItemID: 10, Num: 3},
		{ID: "b", ItemID: 10, Num: 2},                         // stacks onto "a"
		{ID: "c", ItemID: 20, Num: 1, LimitDateTime: &future}, // own stack
		{ID: "d", ItemID: 20, Num: 5, LimitDateTime: &past},   // expired: hidden
	} {
		if err := users.AddItem(u.ID, it); err != nil {
			t.Fatal(err)
		}
	}

	got, err := NewItemService(store, users).GetList(u)
	if err != nil {
		t.Fatal(err)
	}
	cats := got.ItemCategoryList
	if len(cats) != 4 || cats[0].ItemCategory != enums.ItemCategoryNotMentioned || len(cats[0].UserItemList) != 0 {
		t.Fatalf("categories = %+v", cats)
	}
	stage := cats[1].UserItemList
	if len(stage) != 1 || stage[0].UserItemID != "a" || stage[0].ItemNum != 5 || stage[0].Rarity != enums.RarityR || stage[0].LimitDateTime != nil {
		t.Fatalf("school idol stage items = %+v", stage)
	}
	etc := cats[3].UserItemList
	if len(etc) != 1 || etc[0].UserItemID != "c" || etc[0].LimitDateTime == nil || !etc[0].LimitDateTime.Equal(future) {
		t.Fatalf("etc items = %+v", etc)
	}
}
