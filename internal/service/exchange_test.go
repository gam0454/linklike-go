package service

import (
	"errors"
	"path/filepath"
	"testing"
	"time"

	"link-like-lovelive/internal/dto"
	"link-like-lovelive/internal/gamedata"
	"link-like-lovelive/internal/userdata"
)

// The user owns card 100 (series 1, character 1031, limit break 0) and
// card 200 (series 2, character 1021, limit break 4), both rarity 3, with
// materials 501 and 502 (30 of 502), 10 petal coins, 10 of item 7, 10 GP
// PRIZE tickets, 25 sticker points and a select ticket 3003021.
func exchangeTest(t *testing.T) (*ExchangeService, userdata.Store, *userdata.User) {
	t.Helper()
	users, err := userdata.OpenSQLite(filepath.Join(t.TempDir(), "user.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { users.Close() })
	u, err := users.CreateUser(&userdata.NewUser{
		User: userdata.User{PlayerID: "PLAYER_A", DeviceSpecificID: "dev-a"},
		Cards: []userdata.Card{
			{ID: "card-a", CardDatasID: 100, StyleLevel: 1},
			{ID: "card-b", CardDatasID: 200, StyleLevel: 1, LimitBreakTimes: cardMaxLimitBreakTimes},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	past, future := time.Now().Add(-time.Hour), time.Now().Add(time.Hour)
	store := &gamedata.Store{}
	store.CardDatas = gamedata.NewOrderedMap[int, *gamedata.CardDatasRecord]()
	store.CardDatas.Put(100, &gamedata.CardDatasRecord{ID: 100, CardSeriesID: 1, CharactersID: 1031, Rarity: 3})
	store.CardDatas.Put(200, &gamedata.CardDatasRecord{ID: 200, CardSeriesID: 2, CharactersID: 1021, Rarity: 3})
	store.CardDatas.Put(300, &gamedata.CardDatasRecord{ID: 300, CardSeriesID: 3, CharactersID: 1021, Rarity: 4})
	store.LimitBreakMaterials = map[int]gamedata.LimitBreakMaterialRateRecord{
		1: {CardSeriesID: 1, LimitBreakMaterialID: 501, LimitBreakMaterialQuantity: 1},
		2: {CardSeriesID: 2, LimitBreakMaterialID: 502, LimitBreakMaterialQuantity: 1},
		3: {CardSeriesID: 3, LimitBreakMaterialID: 503, LimitBreakMaterialQuantity: 1},
	}
	store.Items = gamedata.NewOrderedMap[int, *gamedata.ItemsRecord]()
	for _, id := range []int{7, 8, 3012002} {
		store.Items.Put(id, &gamedata.ItemsRecord{ID: id})
	}
	store.PetalExchangeRates = []gamedata.PetalExchangeRatesRecord{
		{ID: 31, Rarity: 3, Price: 1, ExchangeLimitLower: 1, ExchangeLimitUpper: 2},
		{ID: 32, Rarity: 3, Price: 2, ExchangeLimitLower: 3, ExchangeLimitUpper: 9999},
	}
	store.ItemExchanges = []gamedata.ItemExchangesRecord{
		{ID: 1, CategoryListID: 10, ProductItemType: 1, ProductItemID: 8, ProductItemNum: 1, MaterialItemType: 1, MaterialItemID: 7, MaterialItemNum: 2,
			LimitNum: 2, ResetType: exchangeResetMonth, OrderID: 1, StartTime: past, EndTime: future},
		{ID: 2, CategoryListID: 10, ProductItemType: 1, ProductItemID: 8, ProductItemNum: 1, MaterialItemType: 1, MaterialItemID: 7, MaterialItemNum: 1,
			LimitNum: 5, ResetType: exchangeResetNone, OrderID: 2, StartTime: past, EndTime: future, UnlockConditions: 1, UnlockConditionValue: 1},
		{ID: 3, CategoryListID: 10, ProductItemType: 1, ProductItemID: 8, ProductItemNum: 1, MaterialItemType: 1, MaterialItemID: 7, MaterialItemNum: 1,
			OrderID: 3, StartTime: past.Add(-time.Hour), EndTime: past},
		{ID: 4, CategoryListID: 20, ProductItemType: 1, ProductItemID: 8, ProductItemNum: 1, MaterialItemType: 1, MaterialItemID: 7, MaterialItemNum: 1,
			OrderID: 4, StartTime: past, EndTime: future},
	}
	store.GpPrizeExchanges = []gamedata.GpPrizeExchangesRecord{
		{ID: 1, ProductItemType: 2, ProductItemID: 300, ProductItemNum: 1, MaterialItemType: 1, MaterialItemID: 3011001, MaterialItemNum: 5,
			OrderID: 1, StartTime: past, EndTime: future},
	}
	store.Stickers = gamedata.NewOrderedMap[int, *gamedata.StickersRecord]()
	store.Stickers.Put(90000002, &gamedata.StickersRecord{ID: 90000002})
	store.StickerExchanges = []gamedata.StickerExchangesRecord{
		{ID: 1, ProductStickerID: 90000002, ProductStickerNum: 1, MaterialItemType: 3, MaterialItemID: 3009001, MaterialItemNum: 20,
			LimitNum: 1, OrderID: 1, StartTime: past, EndTime: future},
	}
	store.LimitBreakMaterialConverts = []gamedata.LimitBreakMaterialConvertRateRecord{
		{ID: 1, LimitBreakMaterialRarity: 3, LimitBreakMaterialNum: 25, ProductItemType: 1, ProductItemID: 3012002, ProductItemNum: 1},
	}
	store.SelectTickets = gamedata.NewOrderedMap[int, *gamedata.SelectTicketSeriesRecord]()
	store.SelectTickets.Put(1020003, &gamedata.SelectTicketSeriesRecord{ID: 1020003, ExchangeTicketID: 3003021, StartTime: past, EndTime: future})
	store.SelectTickets.Put(1020004, &gamedata.SelectTicketSeriesRecord{ID: 1020004, ExchangeTicketID: 3003022, StartTime: past, EndTime: future})
	for i, it := range []userdata.Item{
		{ItemID: petalCoinItemID, Num: 10}, {ItemID: 7, Num: 10}, {ItemID: 502, Num: 30},
		{ItemID: 3011001, Num: 10}, {ItemID: 3009001, Num: 25}, {ItemID: 3003021, Num: 1},
	} {
		it.ID = string(rune('a' + i))
		if err := users.AddItem(u.ID, &it); err != nil {
			t.Fatal(err)
		}
	}
	return NewExchangeService(store, users), users, u
}

func count(t *testing.T, s *ExchangeService, u *userdata.User, itemID int) int64 {
	t.Helper()
	n, err := itemCount(s.users, u, itemID)
	if err != nil {
		t.Fatal(err)
	}
	return n
}

func TestPetalExchange(t *testing.T) {
	s, _, u := exchangeTest(t)
	list, err := s.PetalGetList(u)
	if err != nil {
		t.Fatal(err)
	}
	if list.PetalCoinNum != 10 || len(list.CharacterPetalExchangeList) != 2 || list.CharacterPetalExchangeList[0].CharacterID != 1031 ||
		list.CharacterPetalExchangeList[1].LimitBreakExchangeList[0].LimitBreakTimes != 4 ||
		list.CharacterPetalExchangeList[1].LimitBreakExchangeList[0].ItemNum != 30 {
		t.Fatalf("list = %+v", list)
	}
	// 1 + 1 + 2 petal coins.
	if _, err := s.PetalSetPurchase(u, &dto.PetalExchangeSetPurchaseRequest{CardSeriesID: 1, Num: 3}); err != nil {
		t.Fatal(err)
	}
	if n := count(t, s, u, petalCoinItemID); n != 6 {
		t.Fatalf("petal coins = %d, want 6", n)
	}
	// Then 2 each: 4 coins buy 2, not 4.
	if _, err := s.PetalSetPurchase(u, &dto.PetalExchangeSetPurchaseRequest{CardSeriesID: 1, Num: 4}); !errors.Is(err, ErrBadRequest) {
		t.Fatalf("too few coins: %v", err)
	}
	if _, err := s.PetalSetPurchase(u, &dto.PetalExchangeSetPurchaseRequest{CardSeriesID: 3, Num: 1}); !errors.Is(err, ErrBadRequest) {
		t.Fatalf("card not owned: %v", err)
	}
	if _, err := s.PetalSetPurchase(u, &dto.PetalExchangeSetPurchaseRequest{CardSeriesID: 2, Num: 1}); !errors.Is(err, ErrBadRequest) {
		t.Fatalf("fully limit broken card: %v", err)
	}
	list, err = s.PetalGetList(u)
	if err != nil {
		t.Fatal(err)
	}
	if e := list.CharacterPetalExchangeList[0].LimitBreakExchangeList[0]; e.TotalNum != 3 || e.ItemNum != 3 || list.PetalCoinNum != 6 {
		t.Fatalf("after = %+v", list)
	}
}

func TestItemExchange(t *testing.T) {
	s, _, u := exchangeTest(t)
	list, err := s.ItemGetList(u, &dto.ItemExchangeGetListRequest{CategoryListID: 10})
	if err != nil {
		t.Fatal(err)
	}
	if len(list.ItemExchangeList) != 2 || list.ItemExchangeList[0].RemainingExchangeNum != 2 || list.ItemExchangeList[0].IsLock ||
		list.ItemExchangeList[1].RemainingExchangeNum != 0 || !list.ItemExchangeList[1].IsLock ||
		list.ItemExchangeList[0].UserMaterialItemNum != 10 || !list.IsConvertibleLimitBreakMaterial {
		t.Fatalf("list = %+v", list)
	}
	if all, _ := s.ItemGetList(u, &dto.ItemExchangeGetListRequest{}); len(all.ItemExchangeList) != 3 {
		t.Fatalf("all open = %+v", all.ItemExchangeList)
	}
	if _, err := s.ItemSetPurchase(u, &dto.ItemExchangeSetPurchaseRequest{ItemExchangesID: 2, Num: 1}); !errors.Is(err, ErrBadRequest) {
		t.Fatalf("locked: %v", err)
	}
	if _, err := s.ItemSetPurchase(u, &dto.ItemExchangeSetPurchaseRequest{ItemExchangesID: 3, Num: 1}); !errors.Is(err, ErrBadRequest) {
		t.Fatalf("closed: %v", err)
	}
	if _, err := s.ItemSetPurchase(u, &dto.ItemExchangeSetPurchaseRequest{ItemExchangesID: 1, Num: 3}); !errors.Is(err, ErrBadRequest) {
		t.Fatalf("past the limit: %v", err)
	}
	got, err := s.ItemSetPurchase(u, &dto.ItemExchangeSetPurchaseRequest{ItemExchangesID: 1, Num: 2})
	if err != nil {
		t.Fatal(err)
	}
	if got.UserProductItemNum != 2 || got.UserMaterialItemNum != 6 {
		t.Fatalf("purchase = %+v", got)
	}
	if _, err := s.ItemSetPurchase(u, &dto.ItemExchangeSetPurchaseRequest{ItemExchangesID: 1, Num: 1}); !errors.Is(err, ErrBadRequest) {
		t.Fatalf("limit reached: %v", err)
	}
	if got, err = s.ItemSetPurchase(u, &dto.ItemExchangeSetPurchaseRequest{ItemExchangesID: 2, Num: 6}); err != nil {
		t.Fatalf("unlocked, no limit: %v", err)
	}
	if got.UserProductItemNum != 8 || got.UserMaterialItemNum != 0 {
		t.Fatalf("purchase = %+v", got)
	}
	list, _ = s.ItemGetList(u, &dto.ItemExchangeGetListRequest{CategoryListID: 10})
	if list.ItemExchangeList[0].RemainingExchangeNum != 0 || list.ItemExchangeList[1].IsLock {
		t.Fatalf("after = %+v", list)
	}
}

func TestLimitBreakMaterialConvert(t *testing.T) {
	s, _, u := exchangeTest(t)
	list, err := s.ItemGetLimitBreakMaterialConvertList(u)
	if err != nil {
		t.Fatal(err)
	}
	// Only card 200 is fully limit broken.
	if len(list.ConvertLimitBreakMaterialList) != 1 || list.ConvertLimitBreakMaterialList[0].Rarity != 3 ||
		list.ConvertLimitBreakMaterialList[0].LimitBreakMaterialNum != 30 {
		t.Fatalf("list = %+v", list)
	}
	got, err := s.ItemSetLimitBreakMaterialConvert(u)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.GetItemList) != 1 || got.GetItemList[0].ItemID != 3012002 || got.GetItemList[0].GetNum != 1 {
		t.Fatalf("convert = %+v", got)
	}
	if n := count(t, s, u, 502); n != 5 {
		t.Fatalf("material left = %d, want 5", n)
	}
	if _, err := s.ItemSetLimitBreakMaterialConvert(u); !errors.Is(err, ErrBadRequest) {
		t.Fatalf("nothing left: %v", err)
	}
}

func TestGpPrizeExchange(t *testing.T) {
	s, users, u := exchangeTest(t)
	got, err := s.GpPrizeSetPurchase(u, &dto.GpPrizeExchangeSetPurchaseRequest{GpPrizeExchangesID: 1})
	if err != nil {
		t.Fatal(err)
	}
	if got.GpPrizeTicketID != 3011001 || got.UserTicketNum != 5 {
		t.Fatalf("purchase = %+v", got)
	}
	cards, _ := users.Cards(u.ID)
	if len(cards) != 3 {
		t.Fatalf("cards = %+v", cards)
	}
	list, err := s.GpPrizeGetList(u)
	if err != nil {
		t.Fatal(err)
	}
	if len(list.UserTicketList) != 1 || list.UserTicketList[0].UserNum != 5 || !list.GpPrizeExchangeList[0].IsHaving ||
		list.GpPrizeExchangeList[0].RemainingExchangeNum != 0 {
		t.Fatalf("list = %+v", list)
	}
	// Owned now: its limit break material instead.
	if _, err := s.GpPrizeSetPurchase(u, &dto.GpPrizeExchangeSetPurchaseRequest{GpPrizeExchangesID: 1}); err != nil {
		t.Fatal(err)
	}
	if n := count(t, s, u, 503); n != 1 {
		t.Fatalf("material = %d, want 1", n)
	}
	if _, err := s.GpPrizeSetPurchase(u, &dto.GpPrizeExchangeSetPurchaseRequest{GpPrizeExchangesID: 1}); !errors.Is(err, ErrBadRequest) {
		t.Fatalf("no tickets: %v", err)
	}
}

func TestStickerExchange(t *testing.T) {
	s, users, u := exchangeTest(t)
	got, err := s.StickerSetPurchase(u, &dto.StickerExchangeSetPurchaseRequest{StickerExchangesID: 1})
	if err != nil {
		t.Fatal(err)
	}
	if got.StickerPointNum != 5 {
		t.Fatalf("purchase = %+v", got)
	}
	if st, _ := users.Stickers(u.ID); len(st) != 1 {
		t.Fatalf("stickers = %+v", st)
	}
	list, err := s.StickerGetList(u)
	if err != nil {
		t.Fatal(err)
	}
	if list.StickerPointNum != 5 || len(list.StickerExchangeList) != 1 || !list.StickerExchangeList[0].IsHaving {
		t.Fatalf("list = %+v", list)
	}
	if _, err := s.StickerSetPurchase(u, &dto.StickerExchangeSetPurchaseRequest{StickerExchangesID: 1}); !errors.Is(err, ErrBadRequest) {
		t.Fatalf("owned: %v", err)
	}
}

func TestSelectTicketExchangeList(t *testing.T) {
	s, _, u := exchangeTest(t)
	list, err := s.SelectTicketGetList(u)
	if err != nil {
		t.Fatal(err)
	}
	if len(list.SelectTicketExchangeList) != 1 || list.SelectTicketExchangeList[0].SelectTicketSeriesID != 1020003 ||
		list.SelectTicketExchangeList[0].UserSelectTicketNum != 1 {
		t.Fatalf("list = %+v", list)
	}
}

func TestExchangePeriod(t *testing.T) {
	// 2026-12-07 03:00 JST is still game day 2026-12-06 (a Sunday).
	at := time.Date(2026, 12, 6, 18, 0, 0, 0, time.UTC)
	for typ, want := range map[int]string{
		exchangeResetNone: "", exchangeResetDay: "2026-12-06", exchangeResetWeek: "2026-W49",
		exchangeResetMonth: "2026-12", exchangeResetYear: "2026", 5: "",
	} {
		if got := exchangePeriod(typ, at); got != want {
			t.Errorf("period %d = %q, want %q", typ, got, want)
		}
	}
}
