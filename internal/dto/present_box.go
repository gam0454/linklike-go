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

type PresentBoxSetItemRequest struct {
	DPresentBoxesID string `json:"d_present_boxes_id"`
}

type GradeUpData struct {
	BeforeGradeNum int `json:"before_grade_num"`
	AfterGradeNum  int `json:"after_grade_num"`
}

// PresentBoxSetItemResponse: result is the client's RECEIPTSTATUS
// (enums.ReceiptStatus).
type PresentBoxSetItemResponse struct {
	Result                   enums.ReceiptStatus `json:"result"`
	ReceiptSuccessItem       *PresentItem        `json:"receipt_success_item"`
	ReceiptFailedItem        *PresentItem        `json:"receipt_failed_item"`
	GradeUpData              *GradeUpData        `json:"grade_up_data"`
	IsNotReceivedGradeReward bool                `json:"is_not_received_grade_reward"`
}

// PresentBoxSetItemAllRequest: the client (TecoApiRepository) sends only
// page; is_receive_with_expire stays null.
type PresentBoxSetItemAllRequest struct {
	Page                int   `json:"page"`
	IsReceiveWithExpire *bool `json:"is_receive_with_expire"`
}

type PresentBoxSetItemAllResponse struct {
	Result                   enums.ReceiptStatus `json:"result"`
	ReceiptSuccessItems      []PresentItem       `json:"receipt_success_items"`
	ReceiptFailedItems       []PresentItem       `json:"receipt_failed_items"`
	ReceiptExcludeItems      []PresentItem       `json:"receipt_exclude_items"`
	GradeUpData              *GradeUpData        `json:"grade_up_data"`
	IsNotReceivedGradeReward bool                `json:"is_not_received_grade_reward"`
}

type PresentBoxGetHistoryRequest struct {
	Page int `json:"page"`
}

// PresentBoxGetHistoryResponse is paged like PresentBoxGetListResponse.
type PresentBoxGetHistoryResponse struct {
	TotalCount int           `json:"total_count"`
	Page       int           `json:"page"`
	Items      []PresentItem `json:"items,omitempty"`
}

type PresentBoxItemDetailRequest struct {
	DPresentBoxesID string `json:"d_present_boxes_id"`
}

// PresentBoxItemDetailResponse: num is EmitDefaultValue = False.
type PresentBoxItemDetailResponse struct {
	Item PresentItem `json:"item"`
	Num  int         `json:"num,omitempty"`
}
