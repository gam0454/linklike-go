package handler

import (
	"net/http"

	"link-like-lovelive/internal/service"
)

// registerProfile serves /v1/profile/*.
func registerProfile(mux *http.ServeMux, profiles *service.ProfileService) {
	mux.HandleFunc("POST /v1/profile/get_info", postAs(userRequired, profiles.GetInfo))
	mux.HandleFunc("POST /v1/profile/get_fan_level_info", postAs(userRequired, profiles.GetFanLevelInfo))
	mux.HandleFunc("POST /v1/profile/get_fan_level_ranking", postAs(userRequired, profiles.GetFanLevelRanking))
	mux.HandleFunc("POST /v1/profile/get_my_design_card_list", noBodyAs(userRequired, profiles.GetMyDesignCardList))
	mux.HandleFunc("POST /v1/profile/get_my_design_icon_list", noBodyAs(userRequired, profiles.GetMyDesignIconList))
	mux.HandleFunc("POST /v1/profile/set_my_design_card", postAs(userRequired, profiles.SetMyDesignCard))
	mux.HandleFunc("POST /v1/profile/set_my_design_icon", postAs(userRequired, profiles.SetMyDesignIcon))
	mux.HandleFunc("POST /v1/profile/set_name", postAs(userRequired, profiles.SetName))
	mux.HandleFunc("POST /v1/profile/set_comment", postAs(userRequired, profiles.SetComment))
	mux.HandleFunc("POST /v1/profile/get_profile_card", noBodyAs(userRequired, profiles.GetProfileCard))
	mux.HandleFunc("POST /v1/profile/get_profile_icon", noBodyAs(userRequired, profiles.GetProfileIcon))
	mux.HandleFunc("POST /v1/profile/get_my_design_icon", postAs(userRequired, profiles.GetMyDesignIcon))
	mux.HandleFunc("POST /v1/profile/set_profile_card", postAs(userRequired, profiles.SetProfileCard))
	mux.HandleFunc("POST /v1/profile/set_profile_icon", postAs(userRequired, profiles.SetProfileIcon))
	mux.HandleFunc("POST /v1/profile/set_my_design_name", postAs(userRequired, profiles.SetMyDesignName))
	mux.HandleFunc("POST /v1/profile/delete_my_design", postAs(userRequired, profiles.DeleteMyDesign))
	mux.HandleFunc("POST /v1/profile/set_birthday", postAs(userRequired, profiles.SetBirthday))
	mux.HandleFunc("POST /v1/profile/get_mute_list", noBodyAs(userRequired, profiles.GetMuteList))
	mux.HandleFunc("POST /v1/profile/set_mute", postAs(userRequired, profiles.SetMute))
	mux.HandleFunc("POST /v1/profile/set_mute_cancel", postAs(userRequired, profiles.SetMuteCancel))
	mux.HandleFunc("POST /v1/profile/set_report", postAs(userRequired, profiles.SetReport))
	mux.HandleFunc("POST /v1/profile/use_fanlevel_point_stocks", postAs(userRequired, profiles.UseFanLevelPointStocks))
}
