package handler

import (
	"net/http"

	"link-like-lovelive/internal/gamedata"
	"link-like-lovelive/internal/service"
	"link-like-lovelive/internal/userdata"
)

// registerCard ports CardController.
func registerCard(mux *http.ServeMux, store *gamedata.Store, users userdata.Store, fan *service.FanLevelService) {
	s := service.NewCardService(store, users, fan)
	mux.HandleFunc("POST /v1/user/card/get_list", postAs(userRequired, s.GetList))
	mux.HandleFunc("POST /v1/user/card/check_style_level_up", postAs(userRequired, s.CheckStyleLevelUp))
	mux.HandleFunc("POST /v1/user/card/style_level_up", postAs(userRequired, s.StyleLevelUp))
	mux.HandleFunc("POST /v1/user/card/get_detail", postAs(userRequired, s.GetDetail))
	mux.HandleFunc("POST /v1/user/card/evolution", postAs(userRequired, s.Evolution))
	mux.HandleFunc("POST /v1/user/card/rhythm_game_skill_level_up", postAs(userRequired, s.RhythmGameSkillLevelUp))
	mux.HandleFunc("POST /v1/user/deck/notify_auto_deck", noBodyAs(userRequired, s.NotifyAutoDeck))
}
