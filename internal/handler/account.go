package handler

import (
	"net/http"

	"link-like-lovelive/internal/gamedata"
	"link-like-lovelive/internal/service"
	"link-like-lovelive/internal/userdata"
)

// registerAccount ports AccountController.
func registerAccount(mux *http.ServeMux, store *gamedata.Store, users userdata.Store) {
	s := service.NewAccountService(store, users)
	// Optional: a device taking over an account has no account of its own yet
	// (or only the throwaway one its title-screen tap created).
	mux.HandleFunc("POST /v1/account/connect", postAs(userOptional, s.Connect))
	mux.HandleFunc("POST /v1/account/set_connect_data", postAs(userRequired, s.SetConnectData))
	mux.HandleFunc("POST /v1/account/get_connect_user", postAs(userOptional, s.GetConnectUser))
	mux.HandleFunc("POST /v1/account/get_connect_data", noBodyAs(userRequired, s.GetConnectData))
	mux.HandleFunc("POST /v1/account/delete_connect_data", postAs(userRequired, s.DeleteConnectData))
	mux.HandleFunc("POST /v1/account/delete", noBodyAs(userRequired, s.Delete))
}
