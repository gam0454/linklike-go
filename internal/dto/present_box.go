package dto

import (
	"time"

	"link-like-lovelive/internal/enums"
)

type PresentBoxGetListRequest struct {
	Page int `json:"page"`
}

// PresentBoxGetListResponse: total_count is how many presents there are
// from this page on (0 past the last page); items is EmitDefaultValue = False (left out when null).
type PresentBoxGetListResponse struct {
	TotalCount int           `json:"total_count"`
	Page       int           `json:"page"`
	Items      []PresentItem `json:"items,omitempty"`
}

type PresentExchangeItem struct {
	ItemType         enums.ItemType     `json:"item_type"`
	ItemID           int                `json:"item_id"`
	Name             string             `json:"name"`
	Comment          string             `json:"comment"`
	Num              int                `json:"num"`
	GetTime          time.Time          `json:"get_time"`
	ReceiptLimitTime *time.Time         `json:"receipt_limit_time"`
	ReceiptedTime    *time.Time         `json:"receipted_time"`
	LifeTimeType     enums.LifeTimeType `json:"life_time_type"`
	LifeTimeDays     *int               `json:"life_time_days"`
	LifeTimeDate     *time.Time         `json:"life_time_date"`
}

type PresentItem struct {
	DPresentBoxesID  string               `json:"d_present_boxes_id"`
	ItemType         enums.ItemType       `json:"item_type"`
	ItemID           int                  `json:"item_id"`
	LiveID           string               `json:"live_id"`
	Name             string               `json:"name"`
	Comment          string               `json:"comment"`
	Num              int                  `json:"num"`
	GetTime          time.Time            `json:"get_time"`
	ReceiptLimitTime *time.Time           `json:"receipt_limit_time"`
	ReceiptedTime    *time.Time           `json:"receipted_time"`
	LifeTimeType     enums.LifeTimeType   `json:"life_time_type"`
	LifeTimeDays     *int                 `json:"life_time_days"`
	LifeTimeDate     *time.Time           `json:"life_time_date"`
	ExchangeItemData *PresentExchangeItem `json:"exchange_item_data"`
	ErrorCode        string               `json:"error_code"`
	ErrorMessage     string               `json:"error_message"`
	ErrorTitle       string               `json:"error_title"`
}
