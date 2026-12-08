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
}
