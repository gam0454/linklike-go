package dto

import (
	"time"

	"link-like-lovelive/internal/enums"
)

// Shops: /v1/shop, /v1/sisca_store, /v1/item_store, /v1/jewel_shop and
// /v1/gift_shop.

type ShopGetListResponse struct {
	ShopList                        []ShopInfo `json:"shop_list"`
	IsConvertibleLimitBreakMaterial bool       `json:"is_convertible_limit_break_material"`
}

type ShopInfo struct {
	ShopType        enums.ShopType `json:"shop_type"`
	Name            string         `json:"name"`
	OrderID         int            `json:"order_id"`
	IsMaintenance   bool           `json:"is_maintenance"`
	IsExistProducts bool           `json:"is_exist_products"`
}

type ShopCheckPurchaseRequest struct {
	ShopType  enums.ShopType `json:"shop_type"`
	ProductID string         `json:"product_id"`
}

type SiscaInfo struct {
	Free int `json:"free"`
	Paid int `json:"paid"`
}

type UserItemInfo struct {
	UserItemID    string     `json:"user_item_id"`
	ItemID        int        `json:"item_id"`
	ItemNum       int        `json:"item_num"`
	LimitDateTime *time.Time `json:"limit_date_time,omitempty"` // left out when none, as the official server does
}

type SiscaStoreGetListResponse struct {
	ItemList []SiscaStoreItemInfo `json:"item_list"`
}

type SiscaStoreItemInfo struct {
	SiscaStoreDatasID int   `json:"sisca_store_datas_id"`
	OwnNum            int64 `json:"own_num"`
	BuyableNum        int64 `json:"buyable_num"`
	IsNewItem         bool  `json:"is_new_item"`
	IsSale            bool  `json:"is_sale"`
}

type SiscaStoreSetPurchaseRequest struct {
	SiscaStoreDatasID int   `json:"sisca_store_datas_id"`
	PurchaseNum       int64 `json:"purchase_num"`
}

type SiscaStoreSetPurchaseResponse struct {
	SiscaInfo    SiscaInfo    `json:"sisca_info"`
	UserItemInfo UserItemInfo `json:"user_item_info"`
}

type ItemStoreGetListResponse struct {
	BundleID      string      `json:"bundle_id"`
	ItemStoreList []ItemStore `json:"item_store_list"`
}

type ItemStore struct {
	ItemStoreID      int             `json:"item_store_id"`
	Name             string          `json:"name"`
	Description      string          `json:"description"`
	ProductID        string          `json:"product_id"`
	Tier             int64           `json:"tier"`
	Price            int64           `json:"price"`
	LimitNum         int64           `json:"limit_num"`
	BuyableNum       int64           `json:"buyable_num"`
	StartTime        time.Time       `json:"start_time"`
	EndTime          time.Time       `json:"end_time"`
	NewFlag          bool            `json:"new_flag"`
	IsVisibleEndTime bool            `json:"is_visible_end_time"`
	ItemList         []ItemStoreData `json:"item_list"`
}

type ItemStoreData struct {
	ItemType             enums.ItemType          `json:"item_type"`
	ItemID               int                     `json:"item_id"`
	Num                  int64                   `json:"num"`
	ViewType             enums.ItemStoreViewType `json:"view_type"`
	SelectTicketSeriesID int                     `json:"select_ticket_series_id"`
}

type JewelShopGetBirthdayResponse struct {
	Birthday                     JewelShopGetBirthdayResponseBirthday `json:"birthday"`
	HasSiscaChargePendingReceipt bool                                 `json:"has_sisca_charge_pending_receipt"`
	HasItemStorePendingReceipt   bool                                 `json:"has_item_store_pending_receipt"`
}

type JewelShopGetBirthdayResponseBirthday struct {
	Birthday     time.Time `json:"birthday"`
	Age          int64     `json:"age"`
	Buyable      bool      `json:"buyable"`
	TotalAmounts int64     `json:"total_amounts"`
	Balance      int64     `json:"balance"`
}

type JewelShopSetBirthdayRequest struct {
	Birthday FlexTime `json:"birthday"`
}

type JewelShopSetBirthdayResponse struct {
	Result bool `json:"result"`
}

type JewelShopGetListResponse struct {
	BundleID          string              `json:"bundle_id"`
	JewelShopItemInfo []JewelShopItemInfo `json:"jewel_shop_item_info"`
}

type JewelShopItemInfo struct {
	PaymentItemsID   int       `json:"payment_items_id"`
	Name             string    `json:"name"`
	ProductID        string    `json:"product_id"`
	Tier             int64     `json:"tier"`
	Price            int64     `json:"price"`
	ItemNum          int64     `json:"item_num"`
	PaidJewel        int64     `json:"paid_jewel"`
	FreeJewel        int64     `json:"free_jewel"`
	ItemID           int       `json:"item_id"`
	LimitNum         int64     `json:"limit_num"`
	BuyableNum       int64     `json:"buyable_num"`
	StartTime        time.Time `json:"start_time"`
	EndTime          time.Time `json:"end_time"`
	NewFlag          bool      `json:"new_flag"`
	IsVisibleEndTime bool      `json:"is_visible_end_time"`
}

type JewelShopGetMembershipListResponse struct {
	BundleID       string               `json:"bundle_id"`
	MembershipList []MembershipListInfo `json:"membership_list"`
}

type MembershipListInfo struct {
	MembershipsID int                 `json:"memberships_id"`
	Name          string              `json:"name"`
	Description   string              `json:"description"`
	BundleID      string              `json:"bundle_id"`
	ProductID     string              `json:"product_id"`
	Tier          int64               `json:"tier"`
	Price         int64               `json:"price"`
	StartTime     time.Time           `json:"start_time"`
	EndTime       time.Time           `json:"end_time"`
	UpdateCount   int64               `json:"update_count"`
	ExpireTime    *time.Time          `json:"expire_time"`
	ContractState enums.ContractState `json:"contract_state"`
}

type JewelShopSetPurchaseRequest struct {
	ProductID string          `json:"product_id"`
	Receipt   string          `json:"receipt"`
	ShopType  *enums.ShopType `json:"shop_type,omitempty"`
}

type JewelShopSetPurchaseResponse struct {
	Result           *bool                  `json:"result,omitempty"`
	PaymentItemsID   int                    `json:"payment_items_id"`
	Name             string                 `json:"name"`
	ProductID        string                 `json:"product_id"`
	Tier             int64                  `json:"tier"`
	PaidJewel        int64                  `json:"paid_jewel"`
	FreeJewel        int64                  `json:"free_jewel"`
	MembershipStatus enums.MembershipStatus `json:"membership_status"`
}

type GiftShopSetPurchaseRequest struct {
	ShopItemID int   `json:"shop_item_id"`
	Number     int64 `json:"number"`
}

type GiftShopSetPurchaseResponse struct {
	SiscaInfo    SiscaInfo    `json:"sisca_info"`
	UserItemInfo UserItemInfo `json:"user_item_info"`
}
