package handler

import (
	"net/http"

	"link-like-lovelive/internal/service"
	"link-like-lovelive/internal/userdata"
)

// registerAccount ports AccountController.
func registerAccount(mux *http.ServeMux, users userdata.Store) {
	s := service.NewAccountService(users)
	// Optional: a device taking over an account has no account of its own yet
	// (or only the throwaway one its title-screen tap created).
	mux.HandleFunc("POST /v1/account/connect", postAs(userOptional, s.Connect))
	mux.HandleFunc("POST /v1/account/set_connect_data", postAs(userRequired, s.SetConnectData))
}
