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
	mux.HandleFunc("POST /v1/card/get_display_data", postAs(userRequired, s.GetDisplayData))
	mux.HandleFunc("POST /v1/card/set_display_data", postAs(userRequired, s.SetDisplayData))
	mux.HandleFunc("POST /v1/user/card/check_style_level_up", postAs(userRequired, s.CheckStyleLevelUp))
	mux.HandleFunc("POST /v1/user/card/style_level_up", postAs(userRequired, s.StyleLevelUp))
	mux.HandleFunc("POST /v1/user/card/get_detail", postAs(userRequired, s.GetDetail))
	mux.HandleFunc("POST /v1/user/card/evolution", postAs(userRequired, s.Evolution))
	mux.HandleFunc("POST /v1/user/card/rhythm_game_skill_level_up", postAs(userRequired, s.RhythmGameSkillLevelUp))
	mux.HandleFunc("POST /v1/user/card/check_skill_level_up", postAs(userRequired, s.CheckSkillLevelUp))
	mux.HandleFunc("POST /v1/user/card/skill_level_up", postAs(userRequired, s.SkillLevelUp))
	mux.HandleFunc("POST /v1/user/card/check_limit_break", postAs(userRequired, s.CheckLimitBreak))
	mux.HandleFunc("POST /v1/user/card/limit_break", postAs(userRequired, s.LimitBreak))
	mux.HandleFunc("POST /v1/user/card/check_evolution", postAs(userRequired, s.CheckEvolution))
	mux.HandleFunc("POST /v1/user/card/get_detail_rental", postAs(userRequired, s.GetDetailRental))
	mux.HandleFunc("POST /v1/user/deck/notify_auto_deck", noBodyAs(userRequired, s.NotifyAutoDeck))

	d := service.NewDeckService(store, users, fan)
	mux.HandleFunc("POST /v1/user/deck/get_list", noBodyAs(userRequired, d.GetList))
	mux.HandleFunc("POST /v1/user/deck/get_card_list", postAs(userRequired, d.GetCardList))
	mux.HandleFunc("POST /v1/user/deck/modify_deck_list", postAs(userRequired, d.ModifyDeckList))
	mux.HandleFunc("POST /v1/user/deck/set_deck", postAs(userRequired, d.SetDeck))
	mux.HandleFunc("POST /v1/user/deck/set_copy_deck", postAs(userRequired, d.SetCopyDeck))
	mux.HandleFunc("POST /v1/user/deck/set_delete_deck", postAs(userRequired, d.SetDeleteDeck))
	mux.HandleFunc("POST /v1/user/deck/set_position", postAs(userRequired, d.SetPosition))
	mux.HandleFunc("POST /v1/user/deck/set_side_style", postAs(userRequired, d.SetSideStyle))
	mux.HandleFunc("POST /v1/user/deck/remove_side_style", postAs(userRequired, d.RemoveSideStyle))
}
