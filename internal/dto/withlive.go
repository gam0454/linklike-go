package dto

import "link-like-lovelive/internal/enums"

// WithliveInfo is one broadcast in /v1/withlive/get_list.
type WithliveInfo struct {
	LiveID             string             `json:"live_id"`
	WithlivesNo        int                `json:"withlives_no"`
	Name               string             `json:"name"`
	Status             enums.LiveHoldType `json:"status"`
	OpenTime           string             `json:"open_time"`
	ScheduledStartTime string             `json:"scheduled_start_time"`
	StartTime          string             `json:"start_time"`
	ExtraStartTime     string             `json:"extra_start_time"`
	EndTime            string             `json:"end_time"`
	CloseTime          string             `json:"close_time"`
}

type WithliveGetListResponse struct {
	WithliveInfo []WithliveInfo `json:"withlive_info"`
}

// WithliveLiveRequest carries the live_id every per-live withlive call sends
// (enter, comment, gift, message_card, result_ranking, enquetes/answer and
// connect_token); their other fields are ignored while no live is on air.
type WithliveLiveRequest struct {
	LiveID string `json:"live_id"`
}

type WithliveSetStarRequest struct {
	PresentBoxID string `json:"present_box_id"`
	SetStarJSON  string `json:"set_star_json"`
}

type WithliveGetGiftShopListRequest struct {
	MWithlivesID string `json:"m_withlives_id"`
}
