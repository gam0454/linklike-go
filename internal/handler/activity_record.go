package handler

import (
	"net/http"
	"sync/atomic"

	"link-like-lovelive/internal/gamedata"
	"link-like-lovelive/internal/service"
	"link-like-lovelive/internal/userdata"
)

// registerActivityRecord ports ActivityRecordController.
// japanese is the switch that turns the activity record translation off.
func registerActivityRecord(mux *http.ServeMux, store *gamedata.Store, users userdata.Store, japanese *atomic.Bool) {
	s := service.NewActivityRecordService(store, users)
	s.SetJapanese(japanese)
	mux.HandleFunc("POST /v1/activity_record/get_top", noBodyAs(userOptional, s.GetTop))
	mux.HandleFunc("POST /v1/activity_record/play_adv_data", postAs(userOptional, s.PlayAdvData))
	mux.HandleFunc("POST /v1/activity_record/notify_month_displayed", postAs(userRequired, s.NotifyMonthDisplayed))
	mux.HandleFunc("POST /v1/activity_record/set_watchable_status", postAs(userRequired, s.SetWatchableStatus))
}
