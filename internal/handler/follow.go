package handler

import (
	"net/http"

	"link-like-lovelive/internal/gamedata"
	"link-like-lovelive/internal/service"
	"link-like-lovelive/internal/userdata"
)

// registerFollow ports FollowController.
func registerFollow(mux *http.ServeMux, store *gamedata.Store, users userdata.Store, profiles *service.ProfileService) {
	s := service.NewFollowService(store, users, profiles)
	mux.HandleFunc("POST /v1/follow/set_friend_card", postAs(userRequired, s.SetFriendCard))
	mux.HandleFunc("POST /v1/follow/live_chat_group_list", noBody(s.LiveChatGroupList))
	mux.HandleFunc("POST /v1/follow/get_list", noBodyAs(userRequired, s.GetList))
	mux.HandleFunc("POST /v1/follow/get_follower_list", postAs(userRequired, s.GetFollowerList))
	mux.HandleFunc("POST /v1/follow/recommend_list", noBodyAs(userRequired, s.RecommendList))
	mux.HandleFunc("POST /v1/follow/search_id", postAs(userRequired, s.SearchID))
	mux.HandleFunc("POST /v1/follow/set_follow", postAs(userRequired, s.SetFollow))
}

// registerFriend serves /v1/friend/*.
func registerFriend(mux *http.ServeMux, users userdata.Store, profiles *service.ProfileService) {
	s := service.NewFriendService(users, profiles)
	mux.HandleFunc("POST /v1/friend/get_list", postAs(userRequired, s.GetList))
	mux.HandleFunc("POST /v1/friend/get_request_list", noBodyAs(userRequired, s.GetRequestList))
	mux.HandleFunc("POST /v1/friend/search_name", postAs(userRequired, s.SearchName))
	mux.HandleFunc("POST /v1/friend/search_player_id", postAs(userRequired, s.SearchPlayerID))
	mux.HandleFunc("POST /v1/friend/search_recommend", noBodyAs(userRequired, s.SearchRecommend))
	mux.HandleFunc("POST /v1/friend/set_request", postAs(userRequired, s.SetRequest))
	mux.HandleFunc("POST /v1/friend/set_approval_request", postAs(userRequired, s.SetApprovalRequest))
	mux.HandleFunc("POST /v1/friend/set_approval_request_all", postAs(userRequired, s.SetApprovalRequestAll))
	mux.HandleFunc("POST /v1/friend/set_refuse_request_all", postAs(userRequired, s.SetRefuseRequestAll))
	mux.HandleFunc("POST /v1/friend/set_request_cancel", postAs(userRequired, s.SetRequestCancel))
	mux.HandleFunc("POST /v1/friend/set_break_off", postAs(userRequired, s.SetBreakOff))
	mux.HandleFunc("POST /v1/friend/update_request_view_history", noBodyAs(userRequired, s.UpdateRequestViewHistory))
}
