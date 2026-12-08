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
	mux.HandleFunc("POST /v1/rhythm_game_deck/set_deck_name", postAs(userRequired, s.SetDeckName))
	mux.HandleFunc("POST /v1/rhythm_game/set_music", postAs(userRequired, s.SetMusic))
	mux.HandleFunc("POST /v1/rhythm_game/receive_class_mission", postAs(userRequired, s.ReceiveClassMission))
	mux.HandleFunc("POST /v1/rhythm_game/receive_total_mission", noBodyAs(userRequired, s.ReceiveTotalMission))
	mux.HandleFunc("POST /v1/rhythm_game_grand_prix/top", postAs(userRequired, s.GrandPrixTop))
	mux.HandleFunc("POST /v1/rhythm_game_grand_prix/set_deck", postAs(userRequired, s.GrandPrixSetDeck))
	mux.HandleFunc("POST /v1/rhythm_game_grand_prix/set_center", postAs(userRequired, s.GrandPrixSetCenter))
	mux.HandleFunc("POST /v1/rhythm_game_grand_prix/set_position", postAs(userRequired, s.GrandPrixSetPosition))
	mux.HandleFunc("POST /v1/rhythm_game_grand_prix/set_reset", postAs(userRequired, s.GrandPrixSetReset))
	mux.HandleFunc("POST /v1/rhythm_game_grand_prix/set_start_live", postAs(userRequired, s.GrandPrixSetStartLive))
	mux.HandleFunc("POST /v1/rhythm_game_grand_prix/set_finish_live", postAs(userRequired, s.GrandPrixSetFinishLive))
	mux.HandleFunc("POST /v1/rhythm_game_grand_prix/set_retire_live", noBodyAs(userRequired, s.GrandPrixSetRetireLive))
}
