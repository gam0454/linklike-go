package handler

import (
	"net/http"

	"link-like-lovelive/internal/service"
	"link-like-lovelive/internal/userdata"
)

// registerTutorial ports TutorialController.
func registerTutorial(mux *http.ServeMux, users userdata.Store) {
	s := service.NewTutorialService(users)
	mux.HandleFunc("POST /v1/tutorial/set_step", postAs(userRequired, s.SetStep))
}
