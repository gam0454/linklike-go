package handler

import (
	"net/http"

	"link-like-lovelive/internal/httpx"
)

// registerWebview ports WebviewController.
func registerWebview(mux *http.ServeMux) {
	mux.HandleFunc("GET /v1/webview/school_idol_connect_post/get_theme_list", func(w http.ResponseWriter, r *http.Request) {
		httpx.WriteJSON(w, r, []any{})
	})
}
