package dto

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
