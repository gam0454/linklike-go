package dto

import (
	"link-like-lovelive/internal/enums"
)

type RegisterApproveTermsRequest struct {
	PlatformType *enums.PlatformType `json:"platform_type"`
}

type RegisterSetNewUserRequest struct {
	PlatformType *enums.PlatformType `json:"platform_type"`
	Name         string              `json:"name"`
}

type RegisterSetUserDataRequest struct {
	Name string `json:"name"`
}

type RegisterApproveTermsResponse struct {
	Type             enums.ApproveTermsType `json:"type"`
	PlayerID         string                 `json:"player_id"`
	DeviceSpecificID string                 `json:"device_specific_id"`
	SessionToken     string                 `json:"session_token"`
}

type RegisterGetTermsResponse struct {
	Terms string `json:"terms"`
}

type RegisterSetNewUserResponse struct {
	PlayerID         string `json:"player_id"`
	DeviceSpecificID string `json:"device_specific_id"`
	SessionToken     string `json:"session_token"`
}

type RegisterSetUserDataResponse struct {
	Result bool `json:"result"`
}
