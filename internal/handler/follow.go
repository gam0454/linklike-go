package handler

import (
	"net/http"

	"link-like-lovelive/internal/service"
)

// registerFollow ports FollowController.
func registerFollow(mux *http.ServeMux) {
	s := service.NewFollowService()
	mux.HandleFunc("POST /v1/follow/live_chat_group_list", noBody(s.LiveChatGroupList))
}
