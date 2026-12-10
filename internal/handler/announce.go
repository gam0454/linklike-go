package handler

import (
	"net/http"

	"link-like-lovelive/internal/service"
)

// registerAnnounce serves the announcement, header ticker and serial code
// APIs (none exist on this server).
func registerAnnounce(mux *http.ServeMux) {
	var s service.AnnounceService
	mux.HandleFunc("POST /v1/announce/list", post(s.List))
	mux.HandleFunc("POST /v1/announce/detail", post(s.Detail))
	mux.HandleFunc("POST /v1/common/get_header_announs", noBody(s.HeaderAnnouns))
	mux.HandleFunc("POST /v1/serial_code/set_exchange", postAs(userRequired, s.SerialCodeSetExchange))
}
