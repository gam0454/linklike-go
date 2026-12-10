package handler

import (
	"fmt"
	"net/http"

	"link-like-lovelive/internal/gamedata"
	"link-like-lovelive/internal/httpx"
	"link-like-lovelive/internal/service"
	"link-like-lovelive/internal/userdata"
)

// registerWebview ports WebviewController and serves the live web page's
// /v1/webview/live/* calls.
func registerWebview(mux *http.ServeMux, store *gamedata.Store, users userdata.Store) {
	s := service.NewWebviewService(store, users)
	mux.HandleFunc("GET /v1/webview/school_idol_connect_post/get_theme_list", func(w http.ResponseWriter, r *http.Request) {
		httpx.WriteJSON(w, r, []any{})
	})
	// No memberships are sold, so none has perks to show.
	mux.HandleFunc("GET /v1/webview/shop/get_membership_perk_detail", func(w http.ResponseWriter, r *http.Request) {
		writeServiceError(w, r, fmt.Errorf("webview/shop/get_membership_perk_detail: no membership %q: %w",
			r.URL.Query().Get("membership_id"), service.ErrBadRequest))
	})
	mux.HandleFunc("POST /v1/webview/live/login", post(s.LiveLogin))
	mux.HandleFunc("POST /v1/webview/live/enter", post(s.LiveInfo))
	mux.HandleFunc("POST /v1/webview/live/live_info", post(s.LiveInfo))
}
