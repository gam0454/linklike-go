package handler

import (
	"net/http"

	"link-like-lovelive/internal/gamedata"
	"link-like-lovelive/internal/service"
	"link-like-lovelive/internal/userdata"
)

func registerOutQuestLive(mux *http.ServeMux, store *gamedata.Store, users userdata.Store, fan *service.FanLevelService) {
	s := service.NewOutQuestLiveService(store, users)
	mux.HandleFunc("POST /v1/out_quest_live/get_stamina_recovery_info", noBodyAs(userRequired, s.GetStaminaRecoveryInfo))

	q := service.NewQuestService(store, users, fan)
	mux.HandleFunc("POST /v1/out_quest_live/get_quest_top", noBodyAs(userRequired, q.GetQuestTop))
	mux.HandleFunc("POST /v1/out_quest_live/get_quest_list", noBodyAs(userRequired, q.GetQuestList))
	mux.HandleFunc("POST /v1/out_quest_live/get_quest_clear_status_list", postAs(userRequired, q.GetQuestClearStatusList))
	mux.HandleFunc("POST /v1/out_quest_live/standard/get_area_select", noBodyAs(userRequired, q.GetAreaSelect))
	mux.HandleFunc("POST /v1/out_quest_live/standard/set_area_select_view_hist", noBodyAs(userRequired, q.SetAreaSelectViewHist))
	mux.HandleFunc("POST /v1/out_quest_live/standard/get_stage_select", postAs(userRequired, q.GetStageSelect))
	mux.HandleFunc("POST /v1/out_quest_live/standard/get_stage_data", postAs(userRequired, q.GetStageData))
	mux.HandleFunc("POST /v1/out_quest_live/get_live_setting", postAs(userRequired, q.GetLiveSetting))
	mux.HandleFunc("POST /v1/out_quest_live/set_live_setting", postAs(userRequired, q.SetLiveSetting))
	mux.HandleFunc("POST /v1/out_quest_live/get_result", postAs(userRequired, q.GetResult))
	mux.HandleFunc("POST /v1/out_quest_live/get_play_report", postAs(userRequired, q.GetPlayReport))
	mux.HandleFunc("POST /v1/out_quest_live/recovery_stamina", postAs(userRequired, q.RecoveryStamina))
	mux.HandleFunc("POST /v1/in_quest_live/get_live_info", postAs(userRequired, q.GetLiveInfo))
	mux.HandleFunc("POST /v1/in_quest_live/set_start", postAs(userRequired, q.SetStart))
	mux.HandleFunc("POST /v1/in_quest_live/set_finish", postAs(userRequired, q.SetFinish))
	mux.HandleFunc("POST /v1/in_quest_live/set_retire", postAs(userRequired, q.SetRetire))
	mux.HandleFunc("POST /v1/in_quest_live/skip_quest", postAs(userRequired, q.SkipQuest))
}
