package handler

import (
	"log"
	"net/http"

	"link-like-lovelive/internal/httpx"
	"link-like-lovelive/internal/service"
)

// registerHome ports HomeController, which returned a raw String body (not
// re-encoded by Jackson), hence WriteString instead of WriteJSON.
func registerHome(mux *http.ServeMux, profiles *service.ProfileService) {
	s := service.NewHomeService(profiles)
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
