package handler

import (
	"net/http"

	"link-like-lovelive/internal/gamedata"
	"link-like-lovelive/internal/service"
	"link-like-lovelive/internal/userdata"
)

func registerChapter(mux *http.ServeMux, store *gamedata.Store, users userdata.Store) {
	s := service.NewChapterService(store, users)
	mux.HandleFunc("POST /v1/chapter/home", noBodyAs(userRequired, s.Home))
}
