package handler

import (
	"net/http"

	"link-like-lovelive/internal/gamedata"
	"link-like-lovelive/internal/service"
	"link-like-lovelive/internal/userdata"
)

func registerChapter(mux *http.ServeMux, store *gamedata.Store, users userdata.Store) {
	s := service.NewChapterService(store, users)
	mux.HandleFunc("POST /v1/chapter/home", noBodyAs(userRequired, s.Home))
	mux.HandleFunc("POST /v1/chapter/category_info", postAs(userRequired, s.CategoryInfo))
	mux.HandleFunc("POST /v1/chapter/receive_mission_point", postAs(userRequired, s.ReceiveMissionPoint))
	mux.HandleFunc("POST /v1/chapter/get_point_rewards", postAs(userRequired, s.GetPointRewards))
	mux.HandleFunc("POST /v1/chapter/claim_point_reward", postAs(userRequired, s.ClaimPointReward))
	mux.HandleFunc("POST /v1/chapter/claim_point_rewards", postAs(userRequired, s.ClaimPointRewards))
}
