package service

import (
	"encoding/json"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"link-like-lovelive/internal/dto"
	"link-like-lovelive/internal/gamedata"
	"link-like-lovelive/internal/userdata"
)

// SIsCa store: 1 a story key (3 stories need 1 each) for 100 paid SIsCa,
// 2 an item for 10 SIsCa, 2 a month, 3 a message card without a limit.
// The user has 100 free and 150 paid SIsCa and 1 key.
func shopTest(t *testing.T) (*ShopService, userdata.Store, *userdata.User) {
	t.Helper()
	users, err := userdata.OpenSQLite(filepath.Join(t.TempDir(), "user.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { users.Close() })
	u, err := users.CreateUser(&userdata.NewUser{User: userdata.User{PlayerID: "PLAYER_A", DeviceSpecificID: "dev-a", JewelFree: 100, JewelPaidApple: 150}})
	if err != nil {
		t.Fatal(err)
	}
	if err := users.AddItem(u.ID, &userdata.Item{ID: "key", ItemID: 1006001, Num: 1}); err != nil {
		t.Fatal(err)
	}
	past, future := time.Now().Add(-time.Hour), time.Now().Add(time.Hour)
	store := &gamedata.Store{}
	store.Items = gamedata.NewOrderedMap[int, *gamedata.ItemsRecord]()
	for _, id := range []int{1006001, 7, 2004002} {
		store.Items.Put(id, &gamedata.ItemsRecord{ID: id})
	}
	store.AdvDatas = gamedata.NewOrderedMap[int, *gamedata.AdvDatasRecord]()
	for id := 1; id <= 3; id++ {
		store.AdvDatas.Put(id, &gamedata.AdvDatasRecord{ID: id, AdvUnlockItemID: 1006001, AdvUnlockItemNum: 1})
	}
	store.Shops = []gamedata.ShopsRecord{{ID: 9001, ShopType: 10, Name: "SIsCaストア", OrderID: 1}, {ID: 3001, ShopType: 4, Name: "ペタルコイン交換所", OrderID: 2}}
	store.SIsCaStore = []gamedata.SIsCaStoreDatasRecord{
		{ID: 1, ItemType: 3, ItemID: 1006001, ItemNum: 1, Price: 100, IsPaidSIsCaOnly: 1, ResetType: exchangeResetAdvUnlockItem, OrderID: 1, StartTime: past, EndTime: future},
		{ID: 2, ItemType: 1, ItemID: 7, ItemNum: 2, Price: 10, LimitNum: 2, ResetType: exchangeResetMonth, OrderID: 2, StartTime: past, EndTime: future},
		{ID: 3, ItemType: 9, ItemID: 2004002, ItemNum: 1, Price: 80, OrderID: 3, StartTime: past, EndTime: future},
		{ID: 4, ItemType: 1, ItemID: 7, ItemNum: 1, Price: 1, OrderID: 4, StartTime: past.Add(-time.Hour), EndTime: past},
	}
	return NewShopService(store, users), users, u
}

func TestShopGetList(t *testing.T) {
	s, _, u := shopTest(t)
	list, err := s.GetList(u)
	if err != nil {
		t.Fatal(err)
	}
	if len(list.ShopList) != 2 || list.ShopList[0].ShopType != 10 || !list.ShopList[0].IsExistProducts || list.IsConvertibleLimitBreakMaterial {
		t.Fatalf("list = %+v", list)
	}
}

func TestSiscaStore(t *testing.T) {
	s, _, u := shopTest(t)
	list, err := s.SiscaStoreGetList(u)
	if err != nil {
		t.Fatal(err)
	}
	if len(list.ItemList) != 3 || list.ItemList[0].OwnNum != 1 || list.ItemList[0].BuyableNum != 2 ||
		list.ItemList[1].BuyableNum != 2 || list.ItemList[2].BuyableNum != unlimitedBuyable || !list.ItemList[0].IsSale {
		t.Fatalf("list = %+v", list)
	}
	// Paid SIsCa only: 150 pays for one key.
	if _, err := s.SiscaStoreSetPurchase(u, &dto.SiscaStoreSetPurchaseRequest{SiscaStoreDatasID: 1, PurchaseNum: 2}); !errors.Is(err, ErrBadRequest) {
		t.Fatalf("too little paid SIsCa: %v", err)
	}
	got, err := s.SiscaStoreSetPurchase(u, &dto.SiscaStoreSetPurchaseRequest{SiscaStoreDatasID: 1, PurchaseNum: 1})
	if err != nil {
		t.Fatal(err)
	}
	if got.SiscaInfo.Free != 100 || got.SiscaInfo.Paid != 50 || got.UserItemInfo.ItemID != 1006001 || got.UserItemInfo.ItemNum != 2 || got.UserItemInfo.UserItemID != "key" {
		t.Fatalf("purchase = %+v", got)
	}
	if _, err := s.SiscaStoreSetPurchase(u, &dto.SiscaStoreSetPurchaseRequest{SiscaStoreDatasID: 1, PurchaseNum: 2}); !errors.Is(err, ErrBadRequest) {
		t.Fatalf("one key left to buy: %v", err)
	}
	// Free SIsCa first.
	if _, err := s.SiscaStoreSetPurchase(u, &dto.SiscaStoreSetPurchaseRequest{SiscaStoreDatasID: 2, PurchaseNum: 3}); !errors.Is(err, ErrBadRequest) {
		t.Fatalf("past the limit: %v", err)
	}
	if got, err = s.SiscaStoreSetPurchase(u, &dto.SiscaStoreSetPurchaseRequest{SiscaStoreDatasID: 2, PurchaseNum: 2}); err != nil {
		t.Fatal(err)
	}
	if got.SiscaInfo.Free != 80 || got.SiscaInfo.Paid != 50 || got.UserItemInfo.ItemNum != 4 {
		t.Fatalf("purchase = %+v", got)
	}
	if got, err = s.SiscaStoreSetPurchase(u, &dto.SiscaStoreSetPurchaseRequest{SiscaStoreDatasID: 3, PurchaseNum: 1}); err != nil {
		t.Fatal(err)
	}
	if got.SiscaInfo.Free != 0 || got.SiscaInfo.Paid != 50 || got.UserItemInfo.ItemID != 2004002 || got.UserItemInfo.ItemNum != 1 {
		t.Fatalf("message card = %+v", got)
	}
	if _, err := s.SiscaStoreSetPurchase(u, &dto.SiscaStoreSetPurchaseRequest{SiscaStoreDatasID: 4, PurchaseNum: 1}); !errors.Is(err, ErrBadRequest) {
		t.Fatalf("not on sale: %v", err)
	}
	list, _ = s.SiscaStoreGetList(u)
	if list.ItemList[0].BuyableNum != 1 || list.ItemList[1].BuyableNum != 0 {
		t.Fatalf("after = %+v", list)
	}
}

func TestJewelShopBirthday(t *testing.T) {
	s, _, u := shopTest(t)
	b, err := s.JewelShopGetBirthday(u)
	if err != nil {
		t.Fatal(err)
	}
	if !b.Birthday.Birthday.IsZero() || b.Birthday.Buyable {
		t.Fatalf("unset = %+v", b)
	}
	var req dto.JewelShopSetBirthdayRequest
	born := time.Now().AddDate(-17, 0, -1)
	if err := json.Unmarshal([]byte(`{"birthday":"`+born.Format("2006-01-02")+`T00:00:00"}`), &req); err != nil {
		t.Fatal(err)
	}
	if _, err := s.JewelShopSetBirthday(u, &req); err != nil {
		t.Fatal(err)
	}
	if b, err = s.JewelShopGetBirthday(u); err != nil {
		t.Fatal(err)
	}
	if b.Birthday.Age != 17 || !b.Birthday.Buyable || b.Birthday.Balance != purchaseLimitUnder20 || b.Birthday.Birthday.Format(time.DateOnly) != born.Format(time.DateOnly) {
		t.Fatalf("set = %+v", b)
	}
	if _, err := s.JewelShopSetPurchase(u, &dto.JewelShopSetPurchaseRequest{ProductID: "x"}); !errors.Is(err, ErrBadRequest) {
		t.Fatalf("no products: %v", err)
	}
}

func TestAgeAt(t *testing.T) {
	born := time.Date(2008, 12, 11, 0, 0, 0, 0, time.UTC)
	if a := ageAt(born, time.Date(2026, 12, 10, 14, 0, 0, 0, time.UTC)); a != 17 {
		t.Fatalf("day before = %d", a)
	}
	// 2026-12-10 15:00 UTC is 12-11 in Japan.
	if a := ageAt(born, time.Date(2026, 12, 10, 15, 0, 0, 0, time.UTC)); a != 18 {
		t.Fatalf("birthday = %d", a)
	}
}
