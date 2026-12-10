package handler

import (
	"net/http"

	"link-like-lovelive/internal/gamedata"
	"link-like-lovelive/internal/service"
	"link-like-lovelive/internal/userdata"
)

// registerActivityRecord ports ActivityRecordController.
func registerActivityRecord(mux *http.ServeMux, store *gamedata.Store, users userdata.Store) {
	s := service.NewActivityRecordService(store, users)
	mux.HandleFunc("POST /v1/activity_record/get_top", noBodyAs(userOptional, s.GetTop))
	mux.HandleFunc("POST /v1/activity_record/play_adv_data", postAs(userOptional, s.PlayAdvData))
	mux.HandleFunc("POST /v1/activity_record/notify_month_displayed", postAs(userRequired, s.NotifyMonthDisplayed))
	mux.HandleFunc("POST /v1/activity_record/set_watchable_status", postAs(userRequired, s.SetWatchableStatus))
}
