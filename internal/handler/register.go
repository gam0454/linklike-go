package handler

import (
	"net/http"

	"link-like-lovelive/internal/service"
	"link-like-lovelive/internal/userdata"
)

// registerRegister ports RegisterController.
func registerRegister(mux *http.ServeMux, sessions *service.SessionService, users userdata.Store) {
	s := service.NewRegisterService(sessions, users)
	mux.HandleFunc("POST /v1/register/set_new_user", postAs(userOptional, s.SetNewUser))
	mux.HandleFunc("POST /v1/register/get_terms", noBody(s.GetTerms))
	mux.HandleFunc("POST /v1/register/approve_terms", postAs(userOptional, s.ApproveTerms))
	mux.HandleFunc("POST /v1/register/set_user_data", postAs(userRequired, s.SetUserData))
	mux.HandleFunc("POST /v1/register/set_approve_terms", noBodyAs(userRequired, s.SetApproveTerms))
}
