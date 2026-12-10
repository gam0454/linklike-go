package handler

import (
	"log"
	"net/http"

	"link-like-lovelive/internal/gamedata"
	"link-like-lovelive/internal/httpx"
	"link-like-lovelive/internal/service"
	"link-like-lovelive/internal/userdata"
)

// registerHome ports HomeController, which returned a raw String body (not
// re-encoded by Jackson), hence WriteString instead of WriteJSON.
func registerHome(mux *http.ServeMux, store *gamedata.Store, users userdata.Store, profiles *service.ProfileService) {
	settings := service.NewHomeSettingService(store, users, profiles)
	mux.HandleFunc("POST /v1/home/get_custom_setting", noBodyAs(userRequired, settings.GetCustomSetting))
	mux.HandleFunc("POST /v1/home/notify_wallpaper_setting", postAs(userRequired, settings.NotifyWallpaperSetting))
	loginBonus := service.NewLoginBonusService(store, users)
	mux.HandleFunc("POST /v1/home/get_login_bonus", noBodyAs(userRequired, loginBonus.GetLoginBonus))
	mux.HandleFunc("POST /v1/home/get_wallpaper_setting", noBodyAs(userRequired, settings.GetWallpaperSetting))
	mux.HandleFunc("POST /v1/home/set_wallpaper_setting", postAs(userRequired, settings.SetWallpaperSetting))
	mux.HandleFunc("POST /v1/home/set_current_wallpaper_setting", postAs(userRequired, settings.SetCurrentWallpaperSetting))
	mux.HandleFunc("POST /v1/home/set_clock_setting", postAs(userRequired, settings.SetClockSetting))
	mux.HandleFunc("POST /v1/home/set_show_retire", noBodyAs(userRequired, settings.SetShowRetire))
	s := service.NewHomeService(profiles, loginBonus)
	mux.HandleFunc("POST /v1/home/get_home", func(w http.ResponseWriter, r *http.Request) {
		u := userFrom(r)
		if u == nil {
			writeNoUser(w, r)
			return
		}
		body, err := s.GetHome(u)
		if err != nil {
			log.Printf("error handling %s: %v", r.URL.Path, err)
			httpx.WriteError(w, r, http.StatusInternalServerError)
			return
		}
		httpx.WriteString(w, r, body)
	})
}
