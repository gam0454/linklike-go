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
	mux.HandleFunc("POST /v1/out_quest_live/daily/get_stage_select", noBodyAs(userRequired, q.GetDailyStageSelect))
	mux.HandleFunc("POST /v1/out_quest_live/daily/get_stage_list", postAs(userRequired, q.GetDailyStageList))
	mux.HandleFunc("POST /v1/out_quest_live/daily/get_stage_data", postAs(userRequired, q.GetDailyStageData))
	mux.HandleFunc("POST /v1/out_quest_live/daily/get_release_ticket", postAs(userRequired, q.GetDailyReleaseTicket))
	mux.HandleFunc("POST /v1/out_quest_live/daily/set_release", postAs(userRequired, q.SetDailyRelease))
	mux.HandleFunc("POST /v1/out_quest_live/daily/get_recovery_challenge_count", noBodyAs(userRequired, q.GetDailyRecoveryChallengeCount))
	mux.HandleFunc("POST /v1/out_quest_live/daily/recovery_challenge_count", postAs(userRequired, q.DailyRecoveryChallengeCount))
	mux.HandleFunc("POST /v1/out_quest_live/dream/get_member_select", noBodyAs(userRequired, q.GetDreamMemberSelect))
	mux.HandleFunc("POST /v1/out_quest_live/dream/get_result", postAs(userRequired, q.GetDreamResult))
	mux.HandleFunc("POST /v1/out_quest_live/dream/notify_member_release_confirm", noBodyAs(userRequired, q.NotifyDreamMemberReleaseConfirm))
	mux.HandleFunc("POST /v1/out_quest_live/dream/set_card", postAs(userRequired, q.SetDreamCard))
	mux.HandleFunc("POST /v1/out_quest_live/grade/get_quest_list", noBodyAs(userRequired, q.GetGradeQuestList))
	mux.HandleFunc("POST /v1/out_quest_live/grade/set_quest_start", postAs(userRequired, q.SetGradeQuestStart))
	mux.HandleFunc("POST /v1/out_quest_live/grade/set_quest_action", postAs(userRequired, q.SetGradeQuestAction))
	mux.HandleFunc("POST /v1/out_quest_live/grade/set_quest_add_skill", postAs(userRequired, q.SetGradeQuestAddSkill))
	mux.HandleFunc("POST /v1/out_quest_live/grade/set_quest_retire", postAs(userRequired, q.SetGradeQuestRetire))
	mux.HandleFunc("POST /v1/out_quest_live/grade/get_stage_data", postAs(userRequired, q.GetGradeStageData))
	mux.HandleFunc("POST /v1/out_quest_live/grade/get_result", postAs(userRequired, q.GetGradeResult))
	mux.HandleFunc("POST /v1/out_quest_live/grade/set_reward", noBodyAs(userRequired, q.SetGradeReward))
	mux.HandleFunc("POST /v1/out_quest_live/grade/get_live_list", noBodyAs(userRequired, q.GetGradeLiveList))
	mux.HandleFunc("POST /v1/out_quest_live/grade/get_rank_list", postAs(userRequired, q.GetGradeRankList))
	mux.HandleFunc("POST /v1/out_quest_live/grade/get_stage_list", postAs(userRequired, q.GetGradeStageList))
	mux.HandleFunc("POST /v1/out_quest_live/grade/get_ranking_list", postAs(userRequired, q.GetGradeRankingList))
	mux.HandleFunc("POST /v1/out_quest_live/music_learning/get_music_select", noBodyAs(userRequired, q.GetMusicSelect))
	mux.HandleFunc("POST /v1/out_quest_live/music_learning/set_music", postAs(userRequired, q.SetLearningMusic))
	mux.HandleFunc("POST /v1/out_quest_live/music_learning/get_result", postAs(userRequired, q.GetLearningResult))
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
