package handler

import (
	"fmt"
	"net/http"
	"strconv"

	"link-like-lovelive/internal/gamedata"
	"link-like-lovelive/internal/httpx"
	"link-like-lovelive/internal/service"
	"link-like-lovelive/internal/userdata"
)

// registerCircle serves /v1/circle/*.
func registerCircle(mux *http.ServeMux, store *gamedata.Store, users userdata.Store, profiles *service.ProfileService) {
	s := service.NewCircleService(store, users, profiles)
	// The client sends its chat log query in the query string; it is served
	// for both methods.
	chatLog := func(w http.ResponseWriter, r *http.Request) {
		u := userFrom(r)
		if u == nil {
			writeNoUser(w, r)
			return
		}
		q, err := circleChatLogQuery(r)
		if err != nil {
			writeServiceError(w, r, err)
			return
		}
		resp, err := s.GetChatLogList(u, q)
		if err != nil {
			writeServiceError(w, r, err)
			return
		}
		httpx.WriteJSON(w, r, resp)
	}
	mux.HandleFunc("GET /v1/circle/get_chat_log_list", chatLog)
	mux.HandleFunc("POST /v1/circle/get_chat_log_list", chatLog)
	mux.HandleFunc("POST /v1/circle/get_circle_top_info", noBodyAs(userRequired, s.GetCircleTopInfo))
	mux.HandleFunc("POST /v1/circle/get_detail", postAs(userRequired, s.GetDetail))
	mux.HandleFunc("POST /v1/circle/get_info", postAs(userRequired, s.GetInfo))
	mux.HandleFunc("POST /v1/circle/get_invite_and_join_info", postAs(userRequired, s.GetInviteAndJoinInfo))
	mux.HandleFunc("POST /v1/circle/get_invite_list", noBodyAs(userRequired, s.GetInviteList))
	mux.HandleFunc("POST /v1/circle/get_list", postAs(userRequired, s.GetList))
	mux.HandleFunc("POST /v1/circle/set_approve_invite", postAs(userRequired, s.SetApproveInvite))
	mux.HandleFunc("POST /v1/circle/set_approve_join", postAs(userRequired, s.SetApproveJoin))
	mux.HandleFunc("POST /v1/circle/set_cancel_invite", postAs(userRequired, s.SetCancelInvite))
	mux.HandleFunc("POST /v1/circle/set_cancel_join", postAs(userRequired, s.SetCancelJoin))
	mux.HandleFunc("POST /v1/circle/set_chat_message", postAs(userRequired, s.SetChatMessage))
	mux.HandleFunc("POST /v1/circle/set_create", postAs(userRequired, s.SetCreate))
	mux.HandleFunc("POST /v1/circle/set_dismissal", postAs(userRequired, s.SetDismissal))
	mux.HandleFunc("POST /v1/circle/set_dissolution", noBodyAs(userRequired, s.SetDissolution))
	mux.HandleFunc("POST /v1/circle/set_donation", postAs(userRequired, s.SetDonation))
	mux.HandleFunc("POST /v1/circle/set_expulsion", postAs(userRequired, s.SetExpulsion))
	mux.HandleFunc("POST /v1/circle/set_invite", postAs(userRequired, s.SetInvite))
	mux.HandleFunc("POST /v1/circle/set_item_request", postAs(userRequired, s.SetItemRequest))
	mux.HandleFunc("POST /v1/circle/set_join", postAs(userRequired, s.SetJoin))
	mux.HandleFunc("POST /v1/circle/set_out", noBodyAs(userRequired, s.SetOut))
	mux.HandleFunc("POST /v1/circle/set_position", postAs(userRequired, s.SetPosition))
	mux.HandleFunc("POST /v1/circle/set_reject_invite", postAs(userRequired, s.SetRejectInvite))
	mux.HandleFunc("POST /v1/circle/set_reject_join", postAs(userRequired, s.SetRejectJoin))
	mux.HandleFunc("POST /v1/circle/set_setting", postAs(userRequired, s.SetSetting))
	mux.HandleFunc("POST /v1/circle/set_transfer_leader", postAs(userRequired, s.SetTransferLeader))
}

// circleChatLogQuery reads diff_order_id, is_item_request and
// already_read_order_id (each optional) from r's query string.
func circleChatLogQuery(r *http.Request) (service.CircleChatLogQuery, error) {
	var q service.CircleChatLogQuery
	v := r.URL.Query()
	for _, p := range []struct {
		name string
		dst  *int64
	}{{"diff_order_id", &q.DiffOrderID}, {"already_read_order_id", &q.AlreadyReadOrderID}} {
		if s := v.Get(p.name); s != "" {
			n, err := strconv.ParseInt(s, 10, 64)
			if err != nil {
				return q, fmt.Errorf("circle/get_chat_log_list: %s %q: %w", p.name, s, service.ErrBadRequest)
			}
			*p.dst = n
		}
	}
	if s := v.Get("is_item_request"); s != "" {
		b, err := strconv.ParseBool(s)
		if err != nil {
			return q, fmt.Errorf("circle/get_chat_log_list: is_item_request %q: %w", s, service.ErrBadRequest)
		}
		q.IsItemRequest = b
	}
	return q, nil
}
