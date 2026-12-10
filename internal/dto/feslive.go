package dto

import "link-like-lovelive/internal/enums"

// FesliveInfo is one Fes×LIVE in /v1/feslive/get_list.
type FesliveInfo struct {
	LiveID             string                     `json:"live_id"`
	FeslivesNo         int                        `json:"feslives_no"`
	Name               string                     `json:"name"`
	Status             enums.LiveHoldType         `json:"status"`
	OpenTime           string                     `json:"open_time"`
	ScheduledStartTime string                     `json:"scheduled_start_time"`
	StartTime          string                     `json:"start_time"`
	ExtraStartTime     string                     `json:"extra_start_time"`
	EndTime            string                     `json:"end_time"`
	CloseTime          string                     `json:"close_time"`
	StreamingType      enums.FesliveStreamingType `json:"streaming_type"`
}

type FesliveGetListResponse struct {
	FesliveInfo []FesliveInfo `json:"feslive_info"`
}

// FesliveLiveRequest carries the live_id every per-live Fes×LIVE call sends;
// their other fields are not read while no live is on air.
type FesliveLiveRequest struct {
	LiveID string `json:"live_id"`
}

type FesliveSetPrizeRequest struct {
	LiveID       string `json:"live_id"`
	PresentBoxID string `json:"present_box_id"`
}

type FesliveGetGiftShopListRequest struct {
	MFeslivesID string `json:"m_feslives_id"`
}
