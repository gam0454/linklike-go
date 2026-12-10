package dto

import "link-like-lovelive/internal/enums"

// Exchange shops (交換所): /v1/petal_exchange, /v1/gp_prize_exchange,
// /v1/item_exchange, /v1/sticker_exchange and /v1/select_ticket_exchange.

type PetalExchangeGetListResponse struct {
	PetalCoinNum               int64                        `json:"petal_coin_num"`
	CharacterPetalExchangeList []CharacterPetalExchangeInfo `json:"character_petal_exchange_list"`
}

type CharacterPetalExchangeInfo struct {
	CharacterID            int                      `json:"character_id"`
	LimitBreakExchangeList []LimitBreakExchangeInfo `json:"limit_break_exchange_list"`
}

type LimitBreakExchangeInfo struct {
	CardSeriesID    int   `json:"card_series_id"`
	CardDatasID     int   `json:"card_datas_id"`
	TotalNum        int64 `json:"total_num"`
	LimitBreakTimes int64 `json:"limit_break_times"`
	ItemNum         int64 `json:"item_num"`
}

type PetalExchangeSetPurchaseRequest struct {
	CardSeriesID int   `json:"card_series_id"`
	Num          int64 `json:"num"`
}

type PetalExchangeSetPurchaseResponse struct {
	Result bool `json:"result"`
}

type GpPrizeExchangeGetListResponse struct {
	UserTicketList      []UserTicketInfo      `json:"user_ticket_list"`
	GpPrizeExchangeList []GpPrizeExchangeInfo `json:"gp_prize_exchange_list"`
}

type UserTicketInfo struct {
	ItemID  int   `json:"item_id"`
	UserNum int64 `json:"user_num"`
}

type GpPrizeExchangeInfo struct {
	GpPrizeExchangesID   int   `json:"gp_prize_exchanges_id"`
	IsHaving             bool  `json:"is_having"`
	RemainingExchangeNum int64 `json:"remaining_exchange_num"`
}

type GpPrizeExchangeSetPurchaseRequest struct {
	GpPrizeExchangesID int `json:"gp_prize_exchanges_id"`
}

type GpPrizeExchangeSetPurchaseResponse struct {
	GpPrizeTicketID int   `json:"gp_prize_ticket_id"`
	UserTicketNum   int64 `json:"user_ticket_num"`
}

type ItemExchangeGetListRequest struct {
	CategoryListID int `json:"category_list_id,omitempty"`
}

type ItemExchangeGetListResponse struct {
	ItemExchangeList                []ItemExchangeInfo `json:"item_exchange_list"`
	IsConvertibleLimitBreakMaterial bool               `json:"is_convertible_limit_break_material"`
}

type ItemExchangeInfo struct {
	ItemExchangesID      int   `json:"item_exchanges_id"`
	UserProductItemNum   int64 `json:"user_product_item_num"`
	UserMaterialItemNum  int64 `json:"user_material_item_num"`
	RemainingExchangeNum int64 `json:"remaining_exchange_num"`
	IsLock               bool  `json:"is_lock"`
}

type ItemExchangeSetPurchaseRequest struct {
	ItemExchangesID int   `json:"item_exchanges_id"`
	Num             int64 `json:"num"`
}

type ItemExchangeSetPurchaseResponse struct {
	UserProductItemNum  int64 `json:"user_product_item_num"`
	UserMaterialItemNum int64 `json:"user_material_item_num"`
}

type ItemExchangeGetLimitBreakMaterialConvertListResponse struct {
	ConvertLimitBreakMaterialList []ItemExchangeConvertLimitBreakMaterialInfo `json:"convert_limit_break_material_list"`
}

type ItemExchangeConvertLimitBreakMaterialInfo struct {
	Rarity                enums.Rarity `json:"rarity"`
	LimitBreakMaterialNum int64        `json:"limit_break_material_num"`
}

type ItemExchangeSetLimitBreakMaterialConvertResponse struct {
	GetItemList []ItemExchangeGetItemInfo `json:"get_item_list"`
}

type ItemExchangeGetItemInfo struct {
	ItemID int   `json:"item_id"`
	GetNum int64 `json:"get_num"`
}

type StickerExchangeGetListResponse struct {
	StickerPointNum     int64                 `json:"sticker_point_num"`
	StickerExchangeList []StickerExchangeInfo `json:"sticker_exchange_list"`
}

type StickerExchangeInfo struct {
	StickerExchangesID int  `json:"sticker_exchanges_id"`
	IsHaving           bool `json:"is_having"`
}

type StickerExchangeSetPurchaseRequest struct {
	StickerExchangesID int `json:"sticker_exchanges_id"`
}

type StickerExchangeSetPurchaseResponse struct {
	StickerPointNum int64 `json:"sticker_point_num"`
}

type SelectTicketExchangeGetListResponse struct {
	SelectTicketExchangeList []SelectTicketExchangeInfo `json:"select_ticket_exchange_list"`
}

type SelectTicketExchangeInfo struct {
	SelectTicketSeriesID int   `json:"select_ticket_series_id"`
	UserSelectTicketNum  int64 `json:"user_select_ticket_num"`
}
