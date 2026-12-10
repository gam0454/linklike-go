package handler

import (
	"net/http"

	"link-like-lovelive/internal/service"
)

// registerWithlive serves IWithliveApi.
func registerWithlive(mux *http.ServeMux) {
	s := service.NewWithliveService()
	mux.HandleFunc("POST /v1/withlive/get_list", noBody(s.GetList))
	for _, api := range []string{"enter", "comment", "gift", "message_card", "result_ranking", "enquetes/answer", "connect_token"} {
		mux.HandleFunc("POST /v1/withlive/"+api, post(s.Live(api)))
	}
	for _, api := range []string{"live_info", "live_subinfo", "gift_pt_rankings", "prize"} {
		mux.HandleFunc("GET /v1/withlive/"+api, func(w http.ResponseWriter, r *http.Request) {
			writeServiceError(w, r, s.LiveQuery(api, r.URL.Query().Get("live_id")))
		})
	}
	mux.HandleFunc("POST /v1/withlive/set_star", post(s.SetStar))
	mux.HandleFunc("POST /v1/withlive/get_gift_shop_list", post(s.GetGiftShopList))
}
