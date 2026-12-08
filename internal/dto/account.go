package dto

import (
	"link-like-lovelive/internal/enums"
)

type ConnectRequest struct {
	Provider     *enums.Provider     `json:"provider"`
	PlayerID     string              `json:"player_id"`
	IDToken      string              `json:"id_token"`
	PlatformType *enums.PlatformType `json:"platform_type"`
}

type ConnectResponse struct {
	PlayerID         string `json:"player_id"`
	DeviceSpecificID string `json:"device_specific_id"`
	SessionToken     string `json:"session_token"`
	PlayerName       string `json:"player_name"`
	PlayerLevel      int64  `json:"player_level"`
}

// SetConnectDataRequest sets the transfer password (provider 1 = Authcode,
// id_token = the password) used later by account/connect.
type SetConnectDataRequest struct {
	Provider *enums.Provider `json:"provider"`
	IDToken  string          `json:"id_token"`
}

// SetConnectDataResponse: the real body is unknown; {"result":true} follows
// the other setter endpoints (set_user_data, tutorial/set_step).
type SetConnectDataResponse struct {
	Result bool `json:"result"`
}
