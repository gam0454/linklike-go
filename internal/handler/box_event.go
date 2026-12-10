package handler

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"

	"link-like-lovelive/internal/dto"
	"link-like-lovelive/internal/gamedata"
	"link-like-lovelive/internal/httpx"
	"link-like-lovelive/internal/service"
	"link-like-lovelive/internal/userdata"
)

// registerBoxEvent serves /v1/box_event/*.
func registerBoxEvent(mux *http.ServeMux, store *gamedata.Store, users userdata.Store) {
	s := service.NewBoxEventService(store, users)
	// The client sends get_top_info's event in the query string; a JSON
	// body is taken too.
	top := func(w http.ResponseWriter, r *http.Request) {
		u := userFrom(r)
		if u == nil {
			writeNoUser(w, r)
			return
		}
		var req dto.BoxEventSeriesRequest
		if q := r.URL.Query().Get("box_event_series_id"); q != "" {
			id, err := strconv.Atoi(q)
			if err != nil {
				writeServiceError(w, r, fmt.Errorf("box_event/get_top_info: box_event_series_id %q: %w", q, service.ErrBadRequest))
				return
			}
			req.BoxEventSeriesID = id
		} else if r.Method == http.MethodPost {
			if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
				writeServiceError(w, r, fmt.Errorf("box_event/get_top_info: body: %v: %w", err, service.ErrBadRequest))
				return
			}
		}
		resp, err := s.GetTopInfo(u, req.BoxEventSeriesID)
		if err != nil {
			writeServiceError(w, r, err)
			return
		}
		httpx.WriteJSON(w, r, resp)
	}
	mux.HandleFunc("GET /v1/box_event/get_top_info", top)
	mux.HandleFunc("POST /v1/box_event/get_top_info", top)
	mux.HandleFunc("POST /v1/box_event/set_drop_box", postAs(userRequired, s.SetDropBox))
	mux.HandleFunc("POST /v1/box_event/set_special_reward", postAs(userRequired, s.SetSpecialReward))
}
