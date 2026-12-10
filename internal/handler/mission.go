package handler

import (
	"net/http"

	"link-like-lovelive/internal/gamedata"
	"link-like-lovelive/internal/service"
	"link-like-lovelive/internal/userdata"
)

func registerMission(mux *http.ServeMux, store *gamedata.Store, users userdata.Store) {
	s := service.NewMissionService(store, users)
	mux.HandleFunc("POST /v1/mission/get_list", noBodyAs(userRequired, s.GetList))
	mux.HandleFunc("POST /v1/mission/receive_common_mission_reward", noBodyAs(userRequired, s.ReceiveCommonMissionReward))
	mux.HandleFunc("POST /v1/beginner_mission/get_list", noBodyAs(userRequired, s.GetBeginnerList))
	mux.HandleFunc("POST /v1/beginner_mission/set_reward", postAs(userRequired, s.SetBeginnerReward))
	mux.HandleFunc("POST /v1/beginner_mission/set_reward_all", postAs(userRequired, s.SetBeginnerRewardAll))
	mux.HandleFunc("POST /v1/beginner_mission/set_banner_reward", postAs(userRequired, s.SetBeginnerBannerReward))
	mux.HandleFunc("POST /v1/step_up_beginner_mission/get_list", noBodyAs(userRequired, s.GetStepUpBeginnerList))
	mux.HandleFunc("POST /v1/step_up_beginner_mission/set_reward", postAs(userRequired, s.SetStepUpBeginnerReward))
}
