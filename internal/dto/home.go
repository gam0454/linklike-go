package dto

import (
	"time"

	"link-like-lovelive/internal/enums"
)

// NotifyWallpaperSettingRequest is the client's NotifyWallpaperSettingRequst.
// The setting strings are the client's own JSON; is_view_detail_wallpaper is
// nullable.
type NotifyWallpaperSettingRequest struct {
	WallpaperDetailSettingInfo string `json:"wallpaper_detail_setting_info"`
	WallpaperSimpleSettingInfo string `json:"wallpaper_simple_setting_info"`
	IsViewDetailWallpaper      *bool  `json:"is_view_detail_wallpaper"`
	BeforeClockSettingInfo     string `json:"before_clock_setting_info"`
	AfterClockSettingInfo      string `json:"after_clock_setting_info"`
}

type UserIconFrame struct {
	FrameID    int64     `json:"frame_id"`
	PickupTime time.Time `json:"pickup_time"`
}

// HomeGetCustomSettingResponse: user_icon_frame is EmitDefaultValue =
// False, and the official server leaves it out when the player has no frames.
type HomeGetCustomSettingResponse struct {
	StickerInfoList  []int           `json:"sticker_info_list"`
	UserCardDataList []int           `json:"user_card_data_list"`
	UserIconFrame    []UserIconFrame `json:"user_icon_frame,omitempty"`
	ProfileInfo      ProfileInfo     `json:"profile_info"`
}

type HomeGetLoginBonusResponse struct {
	LoginBonusList      []LoginBonusPeriod `json:"login_bonus_list"`
	EventLoginBonusList []LoginBonusPeriod `json:"event_login_bonus_list"`
}

type LoginBonusPeriod struct {
	LoginBonusID int          `json:"login_bonus_id"`
	Name         string       `json:"name"`
	FileName     string       `json:"file_name"`
	StartTime    time.Time    `json:"start_time"`
	EndTime      time.Time    `json:"end_time"`
	ShowOrder    int          `json:"show_order"`
	Datas        []LoginBonus `json:"datas"`
}

type LoginBonus struct {
	Count    int                `json:"count"`
	FileName string             `json:"file_name"`
	IsGet    bool               `json:"is_get"`
	IsNowGet bool               `json:"is_now_get"`
	Rewards  []LoginBonusReward `json:"rewards"`
}

type LoginBonusReward struct {
	Name       string          `json:"name,omitempty"`
	Amount     int             `json:"amount,omitempty"`
	RewardType *enums.ItemType `json:"reward_type,omitempty"`
	RewardID   int             `json:"reward_id,omitempty"`
}

type HomeGetWallpaperSettingResponse struct {
	CurrentHomeWallPaperSettingsID string             `json:"current_home_wall_paper_settings_id"`
	WallPaperSettingList           []WallpaperSetting `json:"wall_paper_setting_list"`
}

type WallpaperSetting struct {
	DHomeWallPaperSettingsID string `json:"d_home_wall_paper_settings_id"`
	WallpaperSettingInfo     string `json:"wallpaper_setting_info"`
}

type HomeSetWallpaperSettingRequest struct {
	DHomeWallPaperSettingsID string `json:"d_home_wall_paper_settings_id"`
	WallpaperSettingInfo     string `json:"wallpaper_setting_info"`
}

type HomeSetCurrentWallpaperSettingRequest struct {
	DHomeWallPaperSettingsID string `json:"d_home_wall_paper_settings_id"`
}

type HomeSetClockSettingRequest struct {
	DHomeClockSettingsID string `json:"d_home_clock_settings_id"`
	PositionX            int64  `json:"position_x"`
	PositionY            int64  `json:"position_y"`
	IsBtnDispOn          *bool  `json:"is_btn_disp_on"`
	IsDispOn             *bool  `json:"is_disp_on"`
	TypeID               int64  `json:"type_id"`
	CollorID             int64  `json:"collor_id"`
}

// HomeResultResponse is the body of the home setting APIs
// (HomeSet*SettingResponse, HomeSetShowRetireResponse).
type HomeResultResponse struct {
	Result bool `json:"result"`
}
