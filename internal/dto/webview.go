package dto

import "time"

type WebviewLiveLoginRequest struct {
	PlayerID string `json:"player_id"`
	Password string `json:"password"`
}

type WebviewLiveLoginResponse struct {
	SessionToken string `json:"session_token"`
}

// WebviewLiveRequest is the body of webview/live/enter and
// webview/live/live_info.
type WebviewLiveRequest struct {
	LiveID           string  `json:"live_id"`
	OffsetTimelineID *string `json:"offset_timeline_id,omitempty"`
}

type WebviewLiveInfo struct {
	Title         string     `json:"title"`
	Description   string     `json:"description"`
	StartTime     *time.Time `json:"start_time"`
	EndTime       *time.Time `json:"end_time"`
	VideoURL      *string    `json:"video_url,omitempty"`
	LobbyImageURL *string    `json:"lobby_image_url,omitempty"`
}

// WebviewLiveResponse is the response of webview/live/enter and
// webview/live/live_info.
type WebviewLiveResponse struct {
	Timelines       []LiveTimeline  `json:"timelines"`
	LiveInfo        WebviewLiveInfo `json:"live_info"`
	PollingInterval int             `json:"polling_interval"`
}
