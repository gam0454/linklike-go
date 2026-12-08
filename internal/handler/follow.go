package handler

import (
	"net/http"

	"link-like-lovelive/internal/gamedata"
	"link-like-lovelive/internal/service"
	"link-like-lovelive/internal/userdata"
)

// registerFollow ports FollowController.
func registerFollow(mux *http.ServeMux, store *gamedata.Store, users userdata.Store) {
	s := service.NewFollowService(store, users)
	mux.HandleFunc("POST /v1/follow/set_friend_card", postAs(userRequired, s.SetFriendCard))
	mux.HandleFunc("POST /v1/follow/live_chat_group_list", noBody(s.LiveChatGroupList))
}
