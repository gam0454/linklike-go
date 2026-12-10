package handler

import (
	"encoding/json"
	"io"
	"net/http"

	"link-like-lovelive/internal/dto"
	"link-like-lovelive/internal/gamedata"
	"link-like-lovelive/internal/httpx"
	"link-like-lovelive/internal/service"
	"link-like-lovelive/internal/userdata"
)

// registerUser ports UserController.
func registerUser(mux *http.ServeMux, store *gamedata.Store, sessions *service.SessionService, users userdata.Store) {
	s := service.NewUserService(store, sessions, users)
	mux.HandleFunc("POST /v1/user/login", postAs(userOptional, s.Login))
	mux.HandleFunc("POST /v1/user/set_simple_tutorial_finish", postAs(userRequired, s.SetSimpleTutorialFinish))
	mux.HandleFunc("POST /v1/user/set_contents_release_effect_history", postAs(userRequired, s.SetContentsReleaseEffectHistory))
	mux.HandleFunc("POST /v1/user/jewel/get_history", noBodyAs(userRequired, s.JewelGetHistory))
	mux.HandleFunc("PUT /v1/user/push/device", func(w http.ResponseWriter, r *http.Request) {
		// @RequestBody String (required) returning null: 200 with an empty body.
		body, err := io.ReadAll(r.Body)
		if err != nil || len(body) == 0 {
			httpx.WriteError(w, r, http.StatusBadRequest)
			return
		}
		w.WriteHeader(http.StatusOK)
	})
	mux.HandleFunc("POST /v1/user/push/devices", func(w http.ResponseWriter, r *http.Request) {
		var req dto.UserPushDevicesPostRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			httpx.WriteError(w, r, http.StatusBadRequest)
			return
		}
		str, _ := s.PushDevices(&req)
		httpx.WriteString(w, r, str)
	})
}
