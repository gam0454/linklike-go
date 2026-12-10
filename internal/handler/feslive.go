package handler

import (
	"net/http"

	"link-like-lovelive/internal/service"
)

// registerFeslive serves IFesliveApi. The methods follow the client: the
// calls taking query parameters are GET, the others POST.
func registerFeslive(mux *http.ServeMux) {
	s := service.NewFesliveService()
	mux.HandleFunc("POST /v1/feslive/get_list", noBody(s.GetList))
	for _, api := range []string{"enter", "lobby", "comment", "lobby_comment", "circle_chat/comment", "gift", "lobby_gift",
		"message_card", "lobby_message_card", "clap", "enquete", "penlight_color", "set_camera", "set_flower_stand",
		"connect_token", "grand_prix_ranking", "out_quest_live_ranking"} {
		mux.HandleFunc("POST /v1/feslive/"+api, post(s.Live(api)))
	}
	for _, api := range []string{"live_info", "live_subinfo", "lobby_info", "lobby_subinfo", "live_announcement",
		"lobby_announcement", "gift_pt_rankings", "prize"} {
		mux.HandleFunc("GET /v1/feslive/"+api, func(w http.ResponseWriter, r *http.Request) {
			writeServiceError(w, r, s.LiveQuery(api, r.URL.Query().Get("live_id")))
		})
	}
	mux.HandleFunc("POST /v1/feslive/set_prize", post(s.SetPrize))
	mux.HandleFunc("POST /v1/feslive/get_gift_shop_list", post(s.GetGiftShopList))
}
