package service

import (
	"fmt"
	"log"
	"time"

	"link-like-lovelive/internal/dto"
	"link-like-lovelive/internal/enums"
	"link-like-lovelive/internal/gamedata"
	"link-like-lovelive/internal/userdata"
	"link-like-lovelive/internal/util"
)

// shopSisca is the SIsCa store in user_shop_exchanges (by
// siscastoredatas.tsv id).
const shopSisca = 5

// Reset types of a SIsCa store product that limit it to what the stories
// (6) or musics (7) still need (the client's eExchangeResetType).
const (
	exchangeResetAdvUnlockItem   = 6
	exchangeResetMusicUnlockItem = 7
)

// unlimitedBuyable is buyable_num for a product without a limit.
const unlimitedBuyable = -1

// ShopService ports the shop menu, the SIsCa store and the real money
// shops (SIsCa, item store, memberships), which sell nothing here.
type ShopService struct {
	store    *gamedata.Store
	users    userdata.Store
	exchange *ExchangeService
}

func NewShopService(store *gamedata.Store, users userdata.Store) *ShopService {
	return &ShopService{store: store, users: users, exchange: NewExchangeService(store, users)}
}

// GetList is the shop menu (shops.tsv, by order id), none in maintenance,
// and whether u has limit break materials to convert.
func (s *ShopService) GetList(u *userdata.User) (dto.ShopGetListResponse, error) {
	items, err := s.exchange.itemCounts(u)
	if err != nil {
		return dto.ShopGetListResponse{}, err
	}
	conv, err := s.exchange.convertible(u, items)
	if err != nil {
		return dto.ShopGetListResponse{}, err
	}
	out := dto.ShopGetListResponse{ShopList: []dto.ShopInfo{}}
	for _, c := range conv {
		out.IsConvertibleLimitBreakMaterial = out.IsConvertibleLimitBreakMaterial || c.units > 0
	}
	for _, r := range s.store.Shops {
		out.ShopList = append(out.ShopList, dto.ShopInfo{
			ShopType: enums.ShopType(r.ShopType), Name: r.Name, OrderID: r.OrderID, IsExistProducts: true,
		})
	}
	return out, nil
}

// CheckPurchase lets every purchase go ahead (there is nothing to wait
// for); it has no response body.
func (s *ShopService) CheckPurchase(u *userdata.User, req *dto.ShopCheckPurchaseRequest) (*dto.Empty, error) {
	return nil, nil
}

// storyKeysNeeded is how many of itemID the stories (advdatas.tsv) u has
// not unlocked yet take to unlock.
func (s *ShopService) storyKeysNeeded(u *userdata.User, itemID int) (int64, error) {
	unlocked, err := s.users.UnlockedAdvs(u.ID)
	if err != nil {
		return 0, err
	}
	var n int64
	for _, adv := range s.store.AdvDatas.Values() {
		if adv.AdvUnlockItemID == itemID && !unlocked[adv.ID] {
			n += int64(adv.AdvUnlockItemNum)
		}
	}
	return n, nil
}

// siscaBuyable is how many more of SIsCa store product r u can buy now
// (unlimitedBuyable without a limit): a story key as many as the stories
// need beyond those u holds, others their limit less what u bought this
// period.
func (s *ShopService) siscaBuyable(u *userdata.User, r *gamedata.SIsCaStoreDatasRecord, owned int64, counts map[userdata.ShopExchangeKey]int64, now time.Time) (int64, error) {
	switch r.ResetType {
	case exchangeResetAdvUnlockItem:
		need, err := s.storyKeysNeeded(u, r.ItemID)
		return max(need-owned, 0), err
	case exchangeResetMusicUnlockItem:
		return unlimitedBuyable, nil
	}
	limit := exchangeLimit(r.ResetType, r.LimitNum)
	if limit == 0 {
		return unlimitedBuyable, nil
	}
	return remaining(limit, counts[userdata.ShopExchangeKey{ExchangeID: r.ID, Period: exchangePeriod(r.ResetType, now)}]), nil
}

// SiscaStoreGetList lists the SIsCa store products on sale (by order id)
// with how many u holds and can still buy.
func (s *ShopService) SiscaStoreGetList(u *userdata.User) (dto.SiscaStoreGetListResponse, error) {
	now := time.Now()
	items, err := s.exchange.itemCounts(u)
	if err != nil {
		return dto.SiscaStoreGetListResponse{}, err
	}
	counts, err := s.users.ShopExchangeCounts(u.ID, shopSisca)
	if err != nil {
		return dto.SiscaStoreGetListResponse{}, err
	}
	out := dto.SiscaStoreGetListResponse{ItemList: []dto.SiscaStoreItemInfo{}}
	for i := range s.store.SIsCaStore {
		r := &s.store.SIsCaStore[i]
		if !r.Open(now) {
			continue
		}
		owned := items[r.ItemID]
		buyable, err := s.siscaBuyable(u, r, owned, counts, now)
		if err != nil {
			return dto.SiscaStoreGetListResponse{}, err
		}
		out.ItemList = append(out.ItemList, dto.SiscaStoreItemInfo{
			SiscaStoreDatasID: r.ID,
			OwnNum:            owned,
			BuyableNum:        buyable,
			IsSale:            true,
		})
	}
	return out, nil
}

// storeGrant is num of item itemID (an enums.ItemType itemType) as a
// grant: items, app resources and message cards are item stacks.
func (s *ShopService) storeGrant(itemType, itemID, num int, what string) *userdata.Grant {
	g := &userdata.Grant{}
	if enums.ItemType(itemType) == enums.ItemTypeMessageCard {
		if _, ok := s.store.Items.Get(itemID); ok {
			g.Items = append(g.Items, userdata.Item{ID: util.NewUUID(), ItemID: itemID, Num: num})
		} else {
			log.Printf("%s: message card %d is not in items.tsv; not granted", what, itemID)
		}
		return g
	}
	addReward(s.store, g, itemType, itemID, num, what)
	return g
}

// SiscaStoreSetPurchase buys purchase_num of a SIsCa store product on sale
// within what u can still buy, for its price in SIsCa (paid SIsCa only if
// it says so); with u's SIsCa and the item after.
func (s *ShopService) SiscaStoreSetPurchase(u *userdata.User, req *dto.SiscaStoreSetPurchaseRequest) (dto.SiscaStoreSetPurchaseResponse, error) {
	now := time.Now()
	if err := checkExchangeNum(req.PurchaseNum); err != nil {
		return dto.SiscaStoreSetPurchaseResponse{}, err
	}
	var r *gamedata.SIsCaStoreDatasRecord
	for i := range s.store.SIsCaStore {
		if s.store.SIsCaStore[i].ID == req.SiscaStoreDatasID {
			r = &s.store.SIsCaStore[i]
		}
	}
	if r == nil || !r.Open(now) {
		return dto.SiscaStoreSetPurchaseResponse{}, fmt.Errorf("SIsCa store product %d is not on sale: %w", req.SiscaStoreDatasID, ErrBadRequest)
	}
	owned, err := itemCount(s.users, u, r.ItemID)
	if err != nil {
		return dto.SiscaStoreSetPurchaseResponse{}, err
	}
	counts, err := s.users.ShopExchangeCounts(u.ID, shopSisca)
	if err != nil {
		return dto.SiscaStoreSetPurchaseResponse{}, err
	}
	b, err := s.siscaBuyable(u, r, owned, counts, now)
	if err != nil {
		return dto.SiscaStoreSetPurchaseResponse{}, err
	}
	if b != unlimitedBuyable && req.PurchaseNum > b {
		return dto.SiscaStoreSetPurchaseResponse{}, fmt.Errorf("SIsCa store product %d: %d more at most, not %d: %w", r.ID, b, req.PurchaseNum, ErrBadRequest)
	}
	g := s.storeGrant(r.ItemType, r.ItemID, int(req.PurchaseNum)*r.ItemNum, fmt.Sprintf("SIsCa store product %d", r.ID))
	if len(g.Items) == 0 && g.JewelFree == 0 {
		return dto.SiscaStoreSetPurchaseResponse{}, fmt.Errorf("SIsCa store product %d: item %d (type %d) cannot be granted: %w", r.ID, r.ItemID, r.ItemType, ErrBadRequest)
	}
	p := &userdata.ShopPurchase{
		Shop: shopSisca, ExchangeID: r.ID, Period: exchangePeriod(r.ResetType, now), Num: req.PurchaseNum,
		Grant: g,
	}
	if r.ResetType != exchangeResetAdvUnlockItem && r.ResetType != exchangeResetMusicUnlockItem {
		p.Limit = exchangeLimit(r.ResetType, r.LimitNum)
	}
	price := req.PurchaseNum * int64(r.Price)
	if r.IsPaidSIsCaOnly == 1 {
		p.PaidJewel = price
	} else {
		p.Jewel = price
	}
	if err := s.exchange.purchase(u, p); err != nil {
		return dto.SiscaStoreSetPurchaseResponse{}, err
	}
	after, err := s.users.UserByPlayerID(u.PlayerID)
	if err != nil {
		return dto.SiscaStoreSetPurchaseResponse{}, err
	}
	info, err := s.userItemInfo(u, r.ItemID)
	if err != nil {
		return dto.SiscaStoreSetPurchaseResponse{}, err
	}
	return dto.SiscaStoreSetPurchaseResponse{SiscaInfo: siscaInfo(after), UserItemInfo: info}, nil
}

func siscaInfo(u *userdata.User) dto.SiscaInfo {
	return dto.SiscaInfo{Free: int(u.JewelFree), Paid: int(u.JewelPaidApple + u.JewelPaidGoogle)}
}

// userItemInfo is u's stack of itemID without a deadline (where store
// purchases go).
func (s *ShopService) userItemInfo(u *userdata.User, itemID int) (dto.UserItemInfo, error) {
	items, err := s.users.Items(u.ID)
	if err != nil {
		return dto.UserItemInfo{}, err
	}
	for _, it := range items {
		if it.ItemID == itemID && it.LimitDateTime == nil {
			return dto.UserItemInfo{UserItemID: it.ID, ItemID: itemID, ItemNum: it.Num}, nil
		}
	}
	return dto.UserItemInfo{ItemID: itemID}, nil
}

// errNoProducts refuses a real money purchase: no products are sold.
func errNoProducts(what string) error {
	return fmt.Errorf("%s: no products are sold: %w", what, ErrBadRequest)
}

// ItemStoreGetList lists no item store products (none are sold).
func (s *ShopService) ItemStoreGetList(u *userdata.User) (dto.ItemStoreGetListResponse, error) {
	return dto.ItemStoreGetListResponse{ItemStoreList: []dto.ItemStore{}}, nil
}

// JewelShopGetList lists no SIsCa products (none are sold).
func (s *ShopService) JewelShopGetList(u *userdata.User) (dto.JewelShopGetListResponse, error) {
	return dto.JewelShopGetListResponse{JewelShopItemInfo: []dto.JewelShopItemInfo{}}, nil
}

// JewelShopGetMembershipList lists no memberships (none are sold).
func (s *ShopService) JewelShopGetMembershipList(u *userdata.User) (dto.JewelShopGetMembershipListResponse, error) {
	return dto.JewelShopGetMembershipListResponse{MembershipList: []dto.MembershipListInfo{}}, nil
}

// JewelShopSetPurchase refuses: no SIsCa products are sold.
func (s *ShopService) JewelShopSetPurchase(u *userdata.User, req *dto.JewelShopSetPurchaseRequest) (dto.JewelShopSetPurchaseResponse, error) {
	return dto.JewelShopSetPurchaseResponse{}, errNoProducts(fmt.Sprintf("SIsCa product %q", req.ProductID))
}

// JewelShopSetMembershipPurchase refuses: no memberships are sold.
func (s *ShopService) JewelShopSetMembershipPurchase(u *userdata.User, req *dto.JewelShopSetPurchaseRequest) (dto.JewelShopSetPurchaseResponse, error) {
	return dto.JewelShopSetPurchaseResponse{}, errNoProducts(fmt.Sprintf("membership %q", req.ProductID))
}

// GiftShopSetPurchase refuses: shopitems.tsv sells nothing.
func (s *ShopService) GiftShopSetPurchase(u *userdata.User, req *dto.GiftShopSetPurchaseRequest) (dto.GiftShopSetPurchaseResponse, error) {
	return dto.GiftShopSetPurchaseResponse{}, errNoProducts(fmt.Sprintf("gift shop item %d", req.ShopItemID))
}

// Monthly purchase limits of minors (JPY) by age: under 16, under 20.
const (
	purchaseLimitUnder16 = 5000
	purchaseLimitUnder20 = 20000
)

// ageAt is the age of someone born on birthday (a date) at now (JST).
func ageAt(birthday, now time.Time) int64 {
	today := now.In(gameDayZone)
	age := today.Year() - birthday.Year()
	if today.Month() < birthday.Month() || (today.Month() == birthday.Month() && today.Day() < birthday.Day()) {
		age--
	}
	return int64(max(age, 0))
}

// JewelShopGetBirthday is the birthday u gave and what u may still spend
// this month: nothing was ever spent; minors have their monthly limit,
// adults none (-1). Before a birthday is set it is the zero time and u
// may not buy.
func (s *ShopService) JewelShopGetBirthday(u *userdata.User) (dto.JewelShopGetBirthdayResponse, error) {
	b, err := s.users.Birthday(u.ID)
	if err != nil {
		return dto.JewelShopGetBirthdayResponse{}, err
	}
	out := dto.JewelShopGetBirthdayResponse{}
	if b == nil {
		return out, nil
	}
	age := ageAt(*b, time.Now())
	out.Birthday = dto.JewelShopGetBirthdayResponseBirthday{Birthday: *b, Age: age, Buyable: true, Balance: unlimitedBuyable}
	switch {
	case age < 16:
		out.Birthday.Balance = purchaseLimitUnder16
	case age < 20:
		out.Birthday.Balance = purchaseLimitUnder20
	}
	return out, nil
}

// JewelShopSetBirthday saves u's birthday (its date).
func (s *ShopService) JewelShopSetBirthday(u *userdata.User, req *dto.JewelShopSetBirthdayRequest) (dto.JewelShopSetBirthdayResponse, error) {
	b := req.Birthday.Time
	if b.IsZero() || b.After(time.Now()) {
		return dto.JewelShopSetBirthdayResponse{}, fmt.Errorf("bad birthday %v: %w", b, ErrBadRequest)
	}
	day := time.Date(b.Year(), b.Month(), b.Day(), 0, 0, 0, 0, time.UTC)
	if err := s.users.SetBirthday(u.ID, day); err != nil {
		return dto.JewelShopSetBirthdayResponse{}, err
	}
	return dto.JewelShopSetBirthdayResponse{Result: true}, nil
}
