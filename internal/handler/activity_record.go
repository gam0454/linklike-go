package handler

import (
	"net/http"

	"link-like-lovelive/internal/gamedata"
	"link-like-lovelive/internal/service"
)

// registerActivityRecord ports ActivityRecordController.
func registerActivityRecord(mux *http.ServeMux, store *gamedata.Store) {
	s := service.NewActivityRecordService(store)
	mux.HandleFunc("POST /v1/activity_record/get_top", noBody(s.GetTop))
	mux.HandleFunc("POST /v1/activity_record/play_adv_data", post(s.PlayAdvData))
}
