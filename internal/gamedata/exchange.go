package gamedata

import (
	"slices"
	"time"
)

// ItemExchangesRecord is itemexchanges.tsv: an item exchange (アイテム交換所)
// of category list CategoryListID, buying ProductItemNum of ProductItemID
// for MaterialItemNum of MaterialItemID, LimitNum times per ResetType
// period (an enums.ExchangeResetType; 0 has no limit). UnlockConditions 1
// locks it until exchange UnlockConditionValue was bought.
type ItemExchangesRecord struct {
	ID                     int
	ItemExchangeCategoryID int
	ProductItemType        int
	ProductItemID          int
	ProductItemNum         int
	MaterialItemType       int
	MaterialItemID         int
	MaterialItemNum        int
	LimitNum               int
	ResetType              int
	IsVisibleEndTime       int
	OrderID                int
	StartTime              time.Time
	EndTime                time.Time
	DisplayName            string
	CategoryListID         int
	ItemGroup              string
	UnlockConditions       int
	UnlockConditionValue   int
	DisplayConditions      int
	DisplayConditionValue  int
}

// GpPrizeExchangesRecord is gpprizeexchanges.tsv: a GP PRIZE exchange,
// buying ProductItemNum of ProductItemID (a card) for MaterialItemNum GP
// PRIZE tickets (MaterialItemID).
type GpPrizeExchangesRecord struct {
	ID               int
	ProductItemType  int
	ProductItemID    int
	ProductItemNum   int
	MaterialItemType int
	MaterialItemID   int
	MaterialItemNum  int
	LimitNum         int
	ResetType        int
	OrderID          int
	StartTime        time.Time
	EndTime          time.Time
}

// StickerExchangesRecord is stickerexchanges.tsv: a sticker bought for
// MaterialItemNum sticker points (MaterialItemID).
type StickerExchangesRecord struct {
	ID                int
	ProductStickerID  int
	ProductStickerNum int
	MaterialItemType  int
	MaterialItemID    int
	MaterialItemNum   int
	LimitNum          int
	ResetType         int
	IsVisibleEndTime  int
	OrderID           int
	StartTime         time.Time
	EndTime           time.Time
}

// PetalExchangeRatesRecord is petalexchangerates.tsv: the petal coins one
// limit break material of a card of Rarity costs while the series' petal
// purchases so far (plus one) are within ExchangeLimitLower to
// ExchangeLimitUpper.
type PetalExchangeRatesRecord struct {
	ID                 int
	Rarity             int
	Price              int
	ExchangeLimitLower int
	ExchangeLimitUpper int
}

// LimitBreakMaterialConvertRateRecord is limitbreakmaterialconvertrate.tsv:
// LimitBreakMaterialNum limit break materials of cards of
// LimitBreakMaterialRarity convert to ProductItemNum of ProductItemID.
type LimitBreakMaterialConvertRateRecord struct {
	ID                       int
	LimitBreakMaterialRarity int
	LimitBreakMaterialNum    int
	ProductItemType          int
	ProductItemID            int
	ProductItemNum           int
}

// openAt tells whether now is within start (inclusive) and end (exclusive).
func openAt(start, end, now time.Time) bool {
	return !now.Before(start) && now.Before(end)
}

// Open tells whether exchange r is open at now.
func (r *ItemExchangesRecord) Open(now time.Time) bool { return openAt(r.StartTime, r.EndTime, now) }

// Open tells whether exchange r is open at now.
func (r *GpPrizeExchangesRecord) Open(now time.Time) bool { return openAt(r.StartTime, r.EndTime, now) }

// Open tells whether exchange r is open at now.
func (r *StickerExchangesRecord) Open(now time.Time) bool {
	return openAt(r.StartTime, r.EndTime, now)
}

// loadExchanges reads the exchange shops, each in (OrderID, ID) order.
func (s *Store) loadExchanges(dir string) error {
	var err error
	if s.ItemExchanges, err = LoadMaster[ItemExchangesRecord](dir, "itemexchanges.tsv"); err != nil {
		return err
	}
	slices.SortStableFunc(s.ItemExchanges, func(a, b ItemExchangesRecord) int {
		return cmpOrder(a.OrderID, b.OrderID, a.ID, b.ID)
	})
	if s.GpPrizeExchanges, err = LoadMaster[GpPrizeExchangesRecord](dir, "gpprizeexchanges.tsv"); err != nil {
		return err
	}
	slices.SortStableFunc(s.GpPrizeExchanges, func(a, b GpPrizeExchangesRecord) int {
		return cmpOrder(a.OrderID, b.OrderID, a.ID, b.ID)
	})
	if s.StickerExchanges, err = LoadMaster[StickerExchangesRecord](dir, "stickerexchanges.tsv"); err != nil {
		return err
	}
	slices.SortStableFunc(s.StickerExchanges, func(a, b StickerExchangesRecord) int {
		return cmpOrder(a.OrderID, b.OrderID, a.ID, b.ID)
	})
	if s.PetalExchangeRates, err = LoadMaster[PetalExchangeRatesRecord](dir, "petalexchangerates.tsv"); err != nil {
		return err
	}
	if s.LimitBreakMaterialConverts, err = LoadMaster[LimitBreakMaterialConvertRateRecord](dir, "limitbreakmaterialconvertrate.tsv"); err != nil {
		return err
	}
	slices.SortStableFunc(s.LimitBreakMaterialConverts, func(a, b LimitBreakMaterialConvertRateRecord) int { return a.ID - b.ID })
	return nil
}

func cmpOrder(orderA, orderB, idA, idB int) int {
	if orderA != orderB {
		return orderA - orderB
	}
	return idA - idB
}

// ItemExchange is item exchange id, or nil.
func (s *Store) ItemExchange(id int) *ItemExchangesRecord {
	for i := range s.ItemExchanges {
		if s.ItemExchanges[i].ID == id {
			return &s.ItemExchanges[i]
		}
	}
	return nil
}

// PetalPrice is the petal coins the nth (from 1) petal purchase of a
// limit break material of a card of rarity costs; false if no rate covers
// it.
func (s *Store) PetalPrice(rarity int, nth int64) (int, bool) {
	for _, r := range s.PetalExchangeRates {
		if r.Rarity == rarity && nth >= int64(r.ExchangeLimitLower) && nth <= int64(r.ExchangeLimitUpper) {
			return r.Price, true
		}
	}
	return 0, false
}

// ShopsRecord is shops.tsv: a shop of the shop menu.
type ShopsRecord struct {
	ID       int
	ShopType int
	Name     string
	OrderID  int
}

// SIsCaStoreDatasRecord is siscastoredatas.tsv: ItemNum of ItemID (an
// enums.ItemType ItemType) sold for Price SIsCa (paid SIsCa only when
// IsPaidSIsCaOnly is 1), LimitNum times per ResetType period (an
// enums.ExchangeResetType; 6 limits it to the keys the stories still
// need).
type SIsCaStoreDatasRecord struct {
	ID               int
	DisplayName      string
	ItemType         int
	ItemID           int
	ItemNum          int
	Price            int
	IsPaidSIsCaOnly  int
	LimitNum         int
	ResetType        int
	OrderID          int
	StartTime        time.Time
	EndTime          time.Time
	IsVisibleEndTime int
}

// Open tells whether r is on sale at now.
func (r *SIsCaStoreDatasRecord) Open(now time.Time) bool { return openAt(r.StartTime, r.EndTime, now) }

// loadShops reads the shop menu and the SIsCa store, in (OrderID, ID)
// order.
func (s *Store) loadShops(dir string) error {
	var err error
	if s.Shops, err = LoadMaster[ShopsRecord](dir, "shops.tsv"); err != nil {
		return err
	}
	slices.SortStableFunc(s.Shops, func(a, b ShopsRecord) int { return cmpOrder(a.OrderID, b.OrderID, a.ID, b.ID) })
	if s.SIsCaStore, err = LoadMaster[SIsCaStoreDatasRecord](dir, "siscastoredatas.tsv"); err != nil {
		return err
	}
	slices.SortStableFunc(s.SIsCaStore, func(a, b SIsCaStoreDatasRecord) int { return cmpOrder(a.OrderID, b.OrderID, a.ID, b.ID) })
	return nil
}
