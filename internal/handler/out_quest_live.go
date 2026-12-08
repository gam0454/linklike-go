package handler

import (
	"net/http"

	"link-like-lovelive/internal/service"
)

func registerOutQuestLive(mux *http.ServeMux) {
	s := service.NewOutQuestLiveService()
	mux.HandleFunc("POST /v1/out_quest_live/get_stamina_recovery_info", noBodyAs(userRequired, s.GetStaminaRecoveryInfo))
}
