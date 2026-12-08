package handler

import (
	"net/http"

	"link-like-lovelive/internal/gamedata"
	"link-like-lovelive/internal/service"
	"link-like-lovelive/internal/userdata"
)

// registerRhythmGame ports RhythmGameController.
func registerRhythmGame(mux *http.ServeMux, store *gamedata.Store, users userdata.Store, fan *service.FanLevelService) {
	s := service.NewRhythmGameService(store, users, fan)
	mux.HandleFunc("POST /v1/rhythm_game/home", noBodyAs(userRequired, s.Home))
	mux.HandleFunc("POST /v1/rhythm_game_live/set_start", postAs(userRequired, s.SetStart))
	mux.HandleFunc("POST /v1/rhythm_game_live/set_finish", postAs(userRequired, s.SetFinish))
	mux.HandleFunc("POST /v1/rhythm_game_live/set_retire", noBodyAs(userRequired, s.SetRetire))
	mux.HandleFunc("POST /v1/rhythm_game_deck/modify_deck_list", postAs(userRequired, s.ModifyDeckList))
	mux.HandleFunc("POST /v1/rhythm_game_deck/set_reset_deck", postAs(userRequired, s.SetResetDeck))
}
