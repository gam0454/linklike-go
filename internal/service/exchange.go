package service

import (
	"cmp"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"time"

	"link-like-lovelive/internal/dto"
	"link-like-lovelive/internal/enums"
	"link-like-lovelive/internal/gamedata"
	"link-like-lovelive/internal/userdata"
	"link-like-lovelive/internal/util"
)

// Exchange shops as user_shop_exchanges counts them.
const (
	shopItem    = 1 // item exchange, by itemexchanges.tsv id
	shopGpPrize = 2 // GP PRIZE exchange, by gpprizeexchanges.tsv id
	shopSticker = 3 // sticker exchange, by stickerexchanges.tsv id
	shopPetal   = 4 // petal exchange, by card series (all time)
)

// exchangeMaxNum caps the num of one item or petal exchange.
const exchangeMaxNum = 9999

// Reset periods of an exchange limit (the client's eExchangeResetType).
const (
	exchangeResetNone  = 0
	exchangeResetDay   = 1
	exchangeResetWeek  = 2
	exchangeResetMonth = 3
	exchangeResetYear  = 4
)

// exchangePeriod is the key of the reset period of resetType at now: game
// days (from 04:00 JST) and their ISO week, month and year; ” for limits
// over all time.
func exchangePeriod(resetType int, now time.Time) string {
	day, _ := gameDay(now)
	d, err := time.Parse(time.DateOnly, day)
	if err != nil {
		return day
	}
	switch resetType {
	case exchangeResetDay:
		return day
	case exchangeResetWeek:
		y, w := d.ISOWeek()
		return fmt.Sprintf("%d-W%02d", y, w)
	case exchangeResetMonth:
		return d.Format("2006-01")
	case exchangeResetYear:
		return strconv.Itoa(d.Year())
	}
	return ""
}

// exchangeLimit is the limit of an exchange (0 when there is none: reset
// type 0 has none whatever its LimitNum).
func exchangeLimit(resetType, limitNum int) int64 {
	if resetType == exchangeResetNone {
		return 0
	}
	return int64(limitNum)
}

// remaining is how many more times an exchange with limit can be bought
// after count purchases (0 when it has no limit, as the client gets it).
func remaining(limit, count int64) int64 {
	if limit == 0 {
		return 0
	}
	return max(limit-count, 0)
}

// ExchangeService ports the exchange shops (交換所).
type ExchangeService struct {
	store *gamedata.Store
	users userdata.Store
	gacha *GachaService
}

func NewExchangeService(store *gamedata.Store, users userdata.Store) *ExchangeService {
	return &ExchangeService{store: store, users: users, gacha: NewGachaService(store, users)}
}

// itemCounts is how many of each item u holds (unexpired stacks).
func (s *ExchangeService) itemCounts(u *userdata.User) (map[int]int64, error) {
	return ownedItemCounts(s.users, u)
}

// ownedItemCounts is how many of each item u holds, unexpired.
func ownedItemCounts(users userdata.Store, u *userdata.User) (map[int]int64, error) {
	items, err := users.Items(u.ID)
	if err != nil {
		return nil, err
	}
	now := time.Now()
	out := map[int]int64{}
	for _, it := range items {
		if it.LimitDateTime == nil || it.LimitDateTime.After(now) {
			out[it.ItemID] += int64(it.Num)
		}
	}
	return out, nil
}

// purchase makes p, turning running out of items or past the limit into
// a bad request.
func (s *ExchangeService) purchase(u *userdata.User, p *userdata.ShopPurchase) error {
	err := s.users.ShopPurchase(u.ID, p)
	if errors.Is(err, userdata.ErrNotEnough) {
		return fmt.Errorf("%v: %w", err, ErrBadRequest)
	}
	return err
}

func checkExchangeNum(n int64) error {
	if n < 1 || n > exchangeMaxNum {
		return fmt.Errorf("bad exchange num %d: %w", n, ErrBadRequest)
	}
	return nil
}

// ownedCards is u's cards by card series (the first of a series).
func (s *ExchangeService) ownedCards(u *userdata.User) ([]userdata.Card, map[int]userdata.Card, error) {
	cards, err := s.users.Cards(u.ID)
	if err != nil {
		return nil, nil, err
	}
	bySeries := map[int]userdata.Card{}
	var order []userdata.Card
	for _, c := range cards {
		card := s.store.CardData(c.CardDatasID)
		if card == nil {
			continue
		}
		if _, seen := bySeries[card.CardSeriesID]; !seen {
			bySeries[card.CardSeriesID] = c
			order = append(order, c)
		}
	}
	return order, bySeries, nil
}

// PetalGetList lists the limit break materials u can buy with petal
// coins: one per owned card (with a limit break material), grouped by
// character in the order u got their first card, each by card series,
// with how many were bought with petals so far and how many u holds.
func (s *ExchangeService) PetalGetList(u *userdata.User) (dto.PetalExchangeGetListResponse, error) {
	items, err := s.itemCounts(u)
	if err != nil {
		return dto.PetalExchangeGetListResponse{}, err
	}
	cards, _, err := s.ownedCards(u)
	if err != nil {
		return dto.PetalExchangeGetListResponse{}, err
	}
	counts, err := s.users.ShopExchangeCounts(u.ID, shopPetal)
	if err != nil {
		return dto.PetalExchangeGetListResponse{}, err
	}
	out := dto.PetalExchangeGetListResponse{PetalCoinNum: items[petalCoinItemID], CharacterPetalExchangeList: []dto.CharacterPetalExchangeInfo{}}
	at := map[int]int{}
	for _, c := range cards {
		card := s.store.CardData(c.CardDatasID)
		m, ok := s.store.LimitBreakMaterials[card.CardSeriesID]
		if !ok {
			continue
		}
		i, seen := at[card.CharactersID]
		if !seen {
			i = len(out.CharacterPetalExchangeList)
			at[card.CharactersID] = i
			out.CharacterPetalExchangeList = append(out.CharacterPetalExchangeList, dto.CharacterPetalExchangeInfo{CharacterID: card.CharactersID})
		}
		ch := &out.CharacterPetalExchangeList[i]
		ch.LimitBreakExchangeList = append(ch.LimitBreakExchangeList, dto.LimitBreakExchangeInfo{
			CardSeriesID:    card.CardSeriesID,
			CardDatasID:     c.CardDatasID,
			TotalNum:        counts[userdata.ShopExchangeKey{ExchangeID: card.CardSeriesID}],
			LimitBreakTimes: int64(c.LimitBreakTimes),
			ItemNum:         items[m.LimitBreakMaterialID],
		})
	}
	for i := range out.CharacterPetalExchangeList {
		slices.SortStableFunc(out.CharacterPetalExchangeList[i].LimitBreakExchangeList, func(a, b dto.LimitBreakExchangeInfo) int {
			return cmp.Compare(a.CardSeriesID, b.CardSeriesID)
		})
	}
	return out, nil
}

// PetalSetPurchase buys num limit break materials of an owned card's
// series with petal coins, each priced by the card's rarity and how many
// the series had bought before it (petalexchangerates.tsv). A card that
// is already fully limit broken (♪5) cannot be bought for.
func (s *ExchangeService) PetalSetPurchase(u *userdata.User, req *dto.PetalExchangeSetPurchaseRequest) (dto.PetalExchangeSetPurchaseResponse, error) {
	if err := checkExchangeNum(req.Num); err != nil {
		return dto.PetalExchangeSetPurchaseResponse{}, err
	}
	_, owned, err := s.ownedCards(u)
	if err != nil {
		return dto.PetalExchangeSetPurchaseResponse{}, err
	}
	c, ok := owned[req.CardSeriesID]
	if !ok {
		return dto.PetalExchangeSetPurchaseResponse{}, fmt.Errorf("card series %d is not owned: %w", req.CardSeriesID, ErrBadRequest)
	}
	if c.LimitBreakTimes >= cardMaxLimitBreakTimes {
		return dto.PetalExchangeSetPurchaseResponse{}, fmt.Errorf("card series %d is fully limit broken: %w", req.CardSeriesID, ErrBadRequest)
	}
	m, ok := s.store.LimitBreakMaterials[req.CardSeriesID]
	if !ok {
		return dto.PetalExchangeSetPurchaseResponse{}, fmt.Errorf("card series %d has no limit break material: %w", req.CardSeriesID, ErrBadRequest)
	}
	counts, err := s.users.ShopExchangeCounts(u.ID, shopPetal)
	if err != nil {
		return dto.PetalExchangeSetPurchaseResponse{}, err
	}
	bought := counts[userdata.ShopExchangeKey{ExchangeID: req.CardSeriesID}]
	rarity := s.store.CardData(c.CardDatasID).Rarity
	var price int64
	for n := bought + 1; n <= bought+req.Num; n++ {
		p, ok := s.store.PetalPrice(rarity, n)
		if !ok {
			return dto.PetalExchangeSetPurchaseResponse{}, fmt.Errorf("no petal price for rarity %d purchase %d: %w", rarity, n, ErrBadRequest)
		}
		price += int64(p)
	}
	err = s.purchase(u, &userdata.ShopPurchase{
		Shop: shopPetal, ExchangeID: req.CardSeriesID, Num: req.Num,
		Spend: map[int]int64{petalCoinItemID: price},
		Grant: &userdata.Grant{Items: []userdata.Item{{ID: util.NewUUID(), ItemID: m.LimitBreakMaterialID, Num: int(req.Num)}}},
	})
	if err != nil {
		return dto.PetalExchangeSetPurchaseResponse{}, err
	}
	return dto.PetalExchangeSetPurchaseResponse{Result: true}, nil
}

// GpPrizeGetList lists the open GP PRIZE exchanges with u's GP PRIZE
// tickets: whether u has the card's series and how many more times each
// can be bought.
func (s *ExchangeService) GpPrizeGetList(u *userdata.User) (dto.GpPrizeExchangeGetListResponse, error) {
	now := time.Now()
	items, err := s.itemCounts(u)
	if err != nil {
		return dto.GpPrizeExchangeGetListResponse{}, err
	}
	_, owned, err := s.ownedCards(u)
	if err != nil {
		return dto.GpPrizeExchangeGetListResponse{}, err
	}
	counts, err := s.users.ShopExchangeCounts(u.ID, shopGpPrize)
	if err != nil {
		return dto.GpPrizeExchangeGetListResponse{}, err
	}
	out := dto.GpPrizeExchangeGetListResponse{UserTicketList: []dto.UserTicketInfo{}, GpPrizeExchangeList: []dto.GpPrizeExchangeInfo{}}
	tickets := map[int]bool{}
	for i := range s.store.GpPrizeExchanges {
		r := &s.store.GpPrizeExchanges[i]
		if !r.Open(now) {
			continue
		}
		if !tickets[r.MaterialItemID] {
			tickets[r.MaterialItemID] = true
			out.UserTicketList = append(out.UserTicketList, dto.UserTicketInfo{ItemID: r.MaterialItemID, UserNum: items[r.MaterialItemID]})
		}
		having := false
		if card := s.store.CardData(r.ProductItemID); card != nil && r.ProductItemType == int(enums.ItemTypeCard) {
			_, having = owned[card.CardSeriesID]
		}
		limit := exchangeLimit(r.ResetType, r.LimitNum)
		out.GpPrizeExchangeList = append(out.GpPrizeExchangeList, dto.GpPrizeExchangeInfo{
			GpPrizeExchangesID:   r.ID,
			IsHaving:             having,
			RemainingExchangeNum: remaining(limit, counts[userdata.ShopExchangeKey{ExchangeID: r.ID, Period: exchangePeriod(r.ResetType, now)}]),
		})
	}
	return out, nil
}

// GpPrizeSetPurchase buys an open GP PRIZE exchange with GP PRIZE
// tickets: a card u does not have is added, one u has gives its limit
// break material (as a gacha exchange does).
func (s *ExchangeService) GpPrizeSetPurchase(u *userdata.User, req *dto.GpPrizeExchangeSetPurchaseRequest) (dto.GpPrizeExchangeSetPurchaseResponse, error) {
	now := time.Now()
	i := slices.IndexFunc(s.store.GpPrizeExchanges, func(r gamedata.GpPrizeExchangesRecord) bool { return r.ID == req.GpPrizeExchangesID })
	if i < 0 || !s.store.GpPrizeExchanges[i].Open(now) {
		return dto.GpPrizeExchangeSetPurchaseResponse{}, fmt.Errorf("GP PRIZE exchange %d is not open: %w", req.GpPrizeExchangesID, ErrBadRequest)
	}
	r := &s.store.GpPrizeExchanges[i]
	g, _, err := s.gacha.exchangeGrant(u, r.ProductItemType, r.ProductItemID, r.ProductItemNum)
	if err != nil {
		return dto.GpPrizeExchangeSetPurchaseResponse{}, err
	}
	err = s.purchase(u, &userdata.ShopPurchase{
		Shop: shopGpPrize, ExchangeID: r.ID, Period: exchangePeriod(r.ResetType, now), Num: 1,
		Limit: exchangeLimit(r.ResetType, r.LimitNum),
		Spend: map[int]int64{r.MaterialItemID: int64(r.MaterialItemNum)},
		Grant: g,
	})
	if err != nil {
		return dto.GpPrizeExchangeSetPurchaseResponse{}, err
	}
	left, err := itemCount(s.users, u, r.MaterialItemID)
	if err != nil {
		return dto.GpPrizeExchangeSetPurchaseResponse{}, err
	}
	return dto.GpPrizeExchangeSetPurchaseResponse{GpPrizeTicketID: r.MaterialItemID, UserTicketNum: left}, nil
}

// itemExchangeState is what u bought of the item exchanges: in each
// exchange's current period, and ever.
type itemExchangeState struct {
	counts map[userdata.ShopExchangeKey]int64
	ever   map[int]int64
}

func (s *ExchangeService) itemExchangeState(u *userdata.User) (itemExchangeState, error) {
	counts, err := s.users.ShopExchangeCounts(u.ID, shopItem)
	if err != nil {
		return itemExchangeState{}, err
	}
	st := itemExchangeState{counts: counts, ever: map[int]int64{}}
	for k, n := range counts {
		st.ever[k.ExchangeID] += n
	}
	return st, nil
}

func (st itemExchangeState) bought(r *gamedata.ItemExchangesRecord, now time.Time) int64 {
	return st.counts[userdata.ShopExchangeKey{ExchangeID: r.ID, Period: exchangePeriod(r.ResetType, now)}]
}

// locked tells whether r waits for another exchange to be bought first
// (unlock condition 1).
func (st itemExchangeState) locked(r *gamedata.ItemExchangesRecord) bool {
	return r.UnlockConditions == 1 && st.ever[r.UnlockConditionValue] == 0
}

// ItemGetList lists the open item exchanges of category list
// category_list_id (all open ones when it is not sent), in order, with u's
// counts of their product and material, how many more times each can be
// bought this period and whether it is locked; and whether u has limit
// break materials to convert.
func (s *ExchangeService) ItemGetList(u *userdata.User, req *dto.ItemExchangeGetListRequest) (dto.ItemExchangeGetListResponse, error) {
	now := time.Now()
	items, err := s.itemCounts(u)
	if err != nil {
		return dto.ItemExchangeGetListResponse{}, err
	}
	st, err := s.itemExchangeState(u)
	if err != nil {
		return dto.ItemExchangeGetListResponse{}, err
	}
	out := dto.ItemExchangeGetListResponse{ItemExchangeList: []dto.ItemExchangeInfo{}}
	for i := range s.store.ItemExchanges {
		r := &s.store.ItemExchanges[i]
		if !r.Open(now) || (req.CategoryListID != 0 && r.CategoryListID != req.CategoryListID) {
			continue
		}
		out.ItemExchangeList = append(out.ItemExchangeList, dto.ItemExchangeInfo{
			ItemExchangesID:      r.ID,
			UserProductItemNum:   items[r.ProductItemID],
			UserMaterialItemNum:  items[r.MaterialItemID],
			RemainingExchangeNum: remaining(exchangeLimit(r.ResetType, r.LimitNum), st.bought(r, now)),
			IsLock:               st.locked(r),
		})
	}
	conv, err := s.convertible(u, items)
	if err != nil {
		return dto.ItemExchangeGetListResponse{}, err
	}
	for _, c := range conv {
		if c.units > 0 {
			out.IsConvertibleLimitBreakMaterial = true
		}
	}
	return out, nil
}

// ItemSetPurchase buys an open, unlocked item exchange num times within
// its limit, spending its material; with u's counts of the product and
// material after.
func (s *ExchangeService) ItemSetPurchase(u *userdata.User, req *dto.ItemExchangeSetPurchaseRequest) (dto.ItemExchangeSetPurchaseResponse, error) {
	now := time.Now()
	if err := checkExchangeNum(req.Num); err != nil {
		return dto.ItemExchangeSetPurchaseResponse{}, err
	}
	r := s.store.ItemExchange(req.ItemExchangesID)
	if r == nil || !r.Open(now) {
		return dto.ItemExchangeSetPurchaseResponse{}, fmt.Errorf("item exchange %d is not open: %w", req.ItemExchangesID, ErrBadRequest)
	}
	st, err := s.itemExchangeState(u)
	if err != nil {
		return dto.ItemExchangeSetPurchaseResponse{}, err
	}
	if st.locked(r) {
		return dto.ItemExchangeSetPurchaseResponse{}, fmt.Errorf("item exchange %d is locked until %d is bought: %w", r.ID, r.UnlockConditionValue, ErrBadRequest)
	}
	g := &userdata.Grant{}
	addReward(s.store, g, r.ProductItemType, r.ProductItemID, int(req.Num)*r.ProductItemNum, fmt.Sprintf("item exchange %d", r.ID))
	if len(g.Items) == 0 && g.JewelFree == 0 {
		return dto.ItemExchangeSetPurchaseResponse{}, fmt.Errorf("item exchange %d: product %d (type %d) cannot be granted: %w", r.ID, r.ProductItemID, r.ProductItemType, ErrBadRequest)
	}
	err = s.purchase(u, &userdata.ShopPurchase{
		Shop: shopItem, ExchangeID: r.ID, Period: exchangePeriod(r.ResetType, now), Num: req.Num,
		Limit: exchangeLimit(r.ResetType, r.LimitNum),
		Spend: map[int]int64{r.MaterialItemID: req.Num * int64(r.MaterialItemNum)},
		Grant: g,
	})
	if err != nil {
		return dto.ItemExchangeSetPurchaseResponse{}, err
	}
	items, err := s.itemCounts(u)
	if err != nil {
		return dto.ItemExchangeSetPurchaseResponse{}, err
	}
	return dto.ItemExchangeSetPurchaseResponse{UserProductItemNum: items[r.ProductItemID], UserMaterialItemNum: items[r.MaterialItemID]}, nil
}

// materialConvert is the limit break materials of a rarity u can convert:
// how many of each material, their sum, and how many conversions of rate
// they make.
type materialConvert struct {
	rate      *gamedata.LimitBreakMaterialConvertRateRecord
	materials map[int]int64
	total     int64
	units     int64
}

// convertible is the limit break materials u can convert
// (limitbreakmaterialconvertrate.tsv), by rarity in rate order: those of
// the card series whose card u has limit broken all the way.
func (s *ExchangeService) convertible(u *userdata.User, items map[int]int64) ([]materialConvert, error) {
	cards, _, err := s.ownedCards(u)
	if err != nil {
		return nil, err
	}
	byRarity := map[int]*materialConvert{}
	for i := range s.store.LimitBreakMaterialConverts {
		r := &s.store.LimitBreakMaterialConverts[i]
		if _, dup := byRarity[r.LimitBreakMaterialRarity]; !dup && r.LimitBreakMaterialNum > 0 {
			byRarity[r.LimitBreakMaterialRarity] = &materialConvert{rate: r, materials: map[int]int64{}}
		}
	}
	for _, c := range cards {
		if c.LimitBreakTimes < cardMaxLimitBreakTimes {
			continue
		}
		card := s.store.CardData(c.CardDatasID)
		m, ok := s.store.LimitBreakMaterials[card.CardSeriesID]
		mc := byRarity[card.Rarity]
		if !ok || mc == nil || items[m.LimitBreakMaterialID] <= 0 {
			continue
		}
		if _, seen := mc.materials[m.LimitBreakMaterialID]; !seen {
			mc.materials[m.LimitBreakMaterialID] = items[m.LimitBreakMaterialID]
			mc.total += items[m.LimitBreakMaterialID]
		}
	}
	var out []materialConvert
	for i := range s.store.LimitBreakMaterialConverts {
		r := &s.store.LimitBreakMaterialConverts[i]
		if mc := byRarity[r.LimitBreakMaterialRarity]; mc != nil && mc.rate == r {
			mc.units = mc.total / int64(r.LimitBreakMaterialNum)
			out = append(out, *mc)
		}
	}
	return out, nil
}

// ItemGetLimitBreakMaterialConvertList is how many limit break materials
// of fully limit broken cards u holds, by rarity (those with any).
func (s *ExchangeService) ItemGetLimitBreakMaterialConvertList(u *userdata.User) (dto.ItemExchangeGetLimitBreakMaterialConvertListResponse, error) {
	items, err := s.itemCounts(u)
	if err != nil {
		return dto.ItemExchangeGetLimitBreakMaterialConvertListResponse{}, err
	}
	conv, err := s.convertible(u, items)
	if err != nil {
		return dto.ItemExchangeGetLimitBreakMaterialConvertListResponse{}, err
	}
	out := dto.ItemExchangeGetLimitBreakMaterialConvertListResponse{ConvertLimitBreakMaterialList: []dto.ItemExchangeConvertLimitBreakMaterialInfo{}}
	for _, c := range conv {
		if c.total > 0 {
			out.ConvertLimitBreakMaterialList = append(out.ConvertLimitBreakMaterialList, dto.ItemExchangeConvertLimitBreakMaterialInfo{
				Rarity: enums.Rarity(c.rate.LimitBreakMaterialRarity), LimitBreakMaterialNum: c.total,
			})
		}
	}
	return out, nil
}

// ItemSetLimitBreakMaterialConvert converts the limit break materials of
// fully limit broken cards: each LimitBreakMaterialNum of a rarity (taken
// from the materials in item id order) become its product; with what u
// got.
func (s *ExchangeService) ItemSetLimitBreakMaterialConvert(u *userdata.User) (dto.ItemExchangeSetLimitBreakMaterialConvertResponse, error) {
	items, err := s.itemCounts(u)
	if err != nil {
		return dto.ItemExchangeSetLimitBreakMaterialConvertResponse{}, err
	}
	conv, err := s.convertible(u, items)
	if err != nil {
		return dto.ItemExchangeSetLimitBreakMaterialConvertResponse{}, err
	}
	spend, got := map[int]int64{}, map[int]int64{}
	var order []int
	g := &userdata.Grant{}
	for _, c := range conv {
		if c.units == 0 {
			continue
		}
		need := c.units * int64(c.rate.LimitBreakMaterialNum)
		for _, id := range slices.Sorted(maps.Keys(c.materials)) {
			take := min(need, c.materials[id])
			spend[id] += take
			need -= take
		}
		n := c.units * int64(c.rate.ProductItemNum)
		addReward(s.store, g, c.rate.ProductItemType, c.rate.ProductItemID, int(n), fmt.Sprintf("limit break material convert %d", c.rate.ID))
		if _, seen := got[c.rate.ProductItemID]; !seen {
			order = append(order, c.rate.ProductItemID)
		}
		got[c.rate.ProductItemID] += n
	}
	if len(order) == 0 {
		return dto.ItemExchangeSetLimitBreakMaterialConvertResponse{}, fmt.Errorf("no limit break materials to convert: %w", ErrBadRequest)
	}
	if err := s.purchase(u, &userdata.ShopPurchase{Spend: spend, Grant: g}); err != nil {
		return dto.ItemExchangeSetLimitBreakMaterialConvertResponse{}, err
	}
	out := dto.ItemExchangeSetLimitBreakMaterialConvertResponse{GetItemList: []dto.ItemExchangeGetItemInfo{}}
	for _, id := range order {
		out.GetItemList = append(out.GetItemList, dto.ItemExchangeGetItemInfo{ItemID: id, GetNum: got[id]})
	}
	return out, nil
}

// stickerPointItemID is the sticker exchange's points (the material of
// its exchanges), for when none is open.
const stickerPointItemID = 3009001

// stickerPoint is the item the open sticker exchanges cost.
func (s *ExchangeService) stickerPoint(now time.Time) int {
	for i := range s.store.StickerExchanges {
		if r := &s.store.StickerExchanges[i]; r.Open(now) {
			return r.MaterialItemID
		}
	}
	return stickerPointItemID
}

// StickerGetList lists the open sticker exchanges with u's sticker points
// and whether u has each sticker.
func (s *ExchangeService) StickerGetList(u *userdata.User) (dto.StickerExchangeGetListResponse, error) {
	now := time.Now()
	stickers, err := s.users.Stickers(u.ID)
	if err != nil {
		return dto.StickerExchangeGetListResponse{}, err
	}
	pt, err := itemCount(s.users, u, s.stickerPoint(now))
	if err != nil {
		return dto.StickerExchangeGetListResponse{}, err
	}
	out := dto.StickerExchangeGetListResponse{StickerPointNum: pt, StickerExchangeList: []dto.StickerExchangeInfo{}}
	for i := range s.store.StickerExchanges {
		r := &s.store.StickerExchanges[i]
		if !r.Open(now) {
			continue
		}
		_, having := stickers[r.ProductStickerID]
		out.StickerExchangeList = append(out.StickerExchangeList, dto.StickerExchangeInfo{StickerExchangesID: r.ID, IsHaving: having})
	}
	return out, nil
}

// StickerSetPurchase buys an open sticker exchange u does not have the
// sticker of, within its limit, with sticker points; with u's points
// after.
func (s *ExchangeService) StickerSetPurchase(u *userdata.User, req *dto.StickerExchangeSetPurchaseRequest) (dto.StickerExchangeSetPurchaseResponse, error) {
	now := time.Now()
	i := slices.IndexFunc(s.store.StickerExchanges, func(r gamedata.StickerExchangesRecord) bool { return r.ID == req.StickerExchangesID })
	if i < 0 || !s.store.StickerExchanges[i].Open(now) {
		return dto.StickerExchangeSetPurchaseResponse{}, fmt.Errorf("sticker exchange %d is not open: %w", req.StickerExchangesID, ErrBadRequest)
	}
	r := &s.store.StickerExchanges[i]
	if _, ok := s.store.Stickers.Get(r.ProductStickerID); !ok {
		return dto.StickerExchangeSetPurchaseResponse{}, fmt.Errorf("sticker exchange %d: no sticker %d: %w", r.ID, r.ProductStickerID, ErrBadRequest)
	}
	stickers, err := s.users.Stickers(u.ID)
	if err != nil {
		return dto.StickerExchangeSetPurchaseResponse{}, err
	}
	if _, having := stickers[r.ProductStickerID]; having {
		return dto.StickerExchangeSetPurchaseResponse{}, fmt.Errorf("sticker %d is owned already: %w", r.ProductStickerID, ErrBadRequest)
	}
	err = s.purchase(u, &userdata.ShopPurchase{
		Shop: shopSticker, ExchangeID: r.ID, Period: exchangePeriod(r.ResetType, now), Num: 1,
		Limit: exchangeLimit(r.ResetType, r.LimitNum),
		Spend: map[int]int64{r.MaterialItemID: int64(r.MaterialItemNum)},
		Grant: &userdata.Grant{Stickers: []int{r.ProductStickerID}},
	})
	if err != nil {
		return dto.StickerExchangeSetPurchaseResponse{}, err
	}
	pt, err := itemCount(s.users, u, r.MaterialItemID)
	if err != nil {
		return dto.StickerExchangeSetPurchaseResponse{}, err
	}
	return dto.StickerExchangeSetPurchaseResponse{StickerPointNum: pt}, nil
}

// SelectTicketGetList lists the open select ticket series u holds tickets
// of, by order id, with how many.
func (s *ExchangeService) SelectTicketGetList(u *userdata.User) (dto.SelectTicketExchangeGetListResponse, error) {
	now := time.Now()
	items, err := s.itemCounts(u)
	if err != nil {
		return dto.SelectTicketExchangeGetListResponse{}, err
	}
	series := slices.Clone(s.store.SelectTickets.Values())
	slices.SortStableFunc(series, func(a, b *gamedata.SelectTicketSeriesRecord) int { return cmp.Compare(a.OrderID, b.OrderID) })
	out := dto.SelectTicketExchangeGetListResponse{SelectTicketExchangeList: []dto.SelectTicketExchangeInfo{}}
	for _, t := range series {
		if now.Before(t.StartTime) || !now.Before(t.EndTime) || items[t.ExchangeTicketID] <= 0 {
			continue
		}
		out.SelectTicketExchangeList = append(out.SelectTicketExchangeList, dto.SelectTicketExchangeInfo{
			SelectTicketSeriesID: t.ID, UserSelectTicketNum: items[t.ExchangeTicketID],
		})
	}
	return out, nil
}
