package handler

import (
	"fmt"
	"net/http"
	"strconv"

	"link-like-lovelive/internal/dto"
	"link-like-lovelive/internal/httpx"
	"link-like-lovelive/internal/service"
)

// registerWithstation serves IWithstationApi (the archive/get_with_station_*
// calls are in registerArchive).
func registerWithstation(mux *http.ServeMux, s *service.WithstationService) {
	mux.HandleFunc("GET /v1/withstation/withstation_info", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		var playTimeMS int64
		if v := q.Get("play_time_ms"); v != "" {
			n, err := strconv.ParseInt(v, 10, 64)
			if err != nil || n < 0 {
				writeServiceError(w, r, fmt.Errorf("withstation/withstation_info: play_time_ms %q: %w", v, service.ErrBadRequest))
				return
			}
			playTimeMS = n
		}
		resp, err := s.Info(q.Get("live_id"), playTimeMS)
		if err != nil {
			writeServiceError(w, r, err)
			return
		}
		httpx.WriteJSON(w, r, resp)
	})
	mux.HandleFunc("GET /v1/withstation/prize", func(w http.ResponseWriter, r *http.Request) {
		u := userFrom(r)
		if u == nil {
			writeNoUser(w, r)
			return
		}
		resp, err := s.Prize(u, r.URL.Query().Get("live_id"), r.URL.Query().Get("present_box_id"))
		if err != nil {
			writeServiceError(w, r, err)
			return
		}
		httpx.WriteJSON(w, r, resp)
	})
	mux.HandleFunc("POST /v1/withstation/set_star", postAs(userRequired, s.SetStar))
	for _, api := range []string{"comment", "gift", "message_card", "result_ranking"} {
		mux.HandleFunc("POST /v1/withstation/"+api, post(func(req *dto.WithstationLiveRequest) (struct{}, error) {
			return struct{}{}, s.NoInteraction(api, req.LiveID)
		}))
	}
	mux.HandleFunc("POST /v1/withstation/get_gift_shop_list", post(func(req *dto.WithstationGetGiftShopListRequest) (struct{}, error) {
		return struct{}{}, s.NoInteraction("get_gift_shop_list", req.MWithstationsID)
	}))
	for _, api := range []string{"live_info", "live_subinfo", "gift_pt_rankings"} {
		mux.HandleFunc("GET /v1/withstation/"+api, func(w http.ResponseWriter, r *http.Request) {
			writeServiceError(w, r, s.NoInteraction(api, r.URL.Query().Get("live_id")))
		})
	}
}
