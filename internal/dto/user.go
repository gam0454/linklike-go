package dto

import (
	"link-like-lovelive/internal/enums"
)

type UserLoginRequest struct {
	PlayerID         string `json:"player_id"`
	DeviceSpecificID string `json:"device_specific_id"`
	Version          int    `json:"version"`
}

type UserPushDevicesPostRequest struct {
	Service *enums.ServiceEnum `json:"service"`
	Token   string             `json:"token"`
}

type TutorialsStatusInfo struct {
	TutorialID int  `json:"tutorial_id"`
	IsComplete bool `json:"is_complete"`
}

type UserLoginResponse struct {
	Type                    enums.UserType        `json:"type"`
	SessionToken            string                `json:"session_token"`
	IsTutorial              bool                  `json:"is_tutorial"`
	IsTermUpdate            bool                  `json:"is_term_update"`
	IsLoginBonusReceive     bool                  `json:"is_login_bonus_receive"`
	PushDeviceToken         string                `json:"push_device_token"`
	SiscaProductIDList      []string              `json:"sisca_product_id_list"`
	MembershipProductIDList []string              `json:"membership_product_id_list"`
	ItemStoreProductIDList  []string              `json:"item_store_product_id_list"`
	TutorialsStatusList     []TutorialsStatusInfo `json:"tutorials_status_list"`
}
