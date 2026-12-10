package handler

import (
	"fmt"
	"net/http"
	"strconv"

	"link-like-lovelive/internal/gamedata"
	"link-like-lovelive/internal/httpx"
	"link-like-lovelive/internal/service"
)

// registerArchive ports ArchiveController.
func registerArchive(mux *http.ServeMux, store *gamedata.Store, ws *service.WithstationService) {
	s := service.NewArchiveService(store, ws)
	mux.HandleFunc("POST /v1/archive/get_home", noBodyAs(userOptional, s.GetHome))
	mux.HandleFunc("POST /v1/archive/get_archive_list", post(s.GetArchiveList))
	mux.HandleFunc("POST /v1/archive/get_with_archive_data", post(s.GetWithArchiveData))
	mux.HandleFunc("GET /v1/archive/withlive_info", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		var unixtime int64
		if v := q.Get("timeline_unixtime"); v != "" {
			n, err := strconv.ParseInt(v, 10, 64)
			if err != nil {
				writeServiceError(w, r, fmt.Errorf("archive/withlive_info: timeline_unixtime %q: %w", v, service.ErrBadRequest))
				return
			}
			unixtime = n
		}
		resp, err := s.WithliveInfo(q.Get("live_id"), unixtime)
		if err != nil {
			writeServiceError(w, r, err)
			return
		}
		httpx.WriteJSON(w, r, resp)
	})
	mux.HandleFunc("POST /v1/archive/get_fes_archive_data", post(s.GetFesArchiveData))
	mux.HandleFunc("POST /v1/archive/get_fes_timeline_data", post(s.GetFesTimelineData))
	mux.HandleFunc("POST /v1/archive/set_fes_camera", post(s.SetFesCamera))
	mux.HandleFunc("POST /v1/archive/get_ranking_list", post(s.GetRankingList))
	mux.HandleFunc("POST /v1/archive/get_season_list", noBody(s.GetSeasonList))
	mux.HandleFunc("POST /v1/archive/get_channel_list", noBody(s.GetChannelList))
	for _, api := range []string{"get_channel_movie_list", "set_recommend_channel", "set_cancel_recommend_channel"} {
		mux.HandleFunc("POST /v1/archive/"+api, post(s.NoChannel(api)))
	}
	mux.HandleFunc("POST /v1/archive/set_purchase_ticket", post(s.SetPurchaseTicket))
	mux.HandleFunc("POST /v1/archive/withlive_gift", post(s.WithliveGift))
	mux.HandleFunc("GET /v1/archive/withlive_prize", func(w http.ResponseWriter, r *http.Request) {
		writeServiceError(w, r, s.WithlivePrize(r.URL.Query().Get("present_box_id")))
	})
	mux.HandleFunc("POST /v1/archive/withlive_stars", post(s.WithliveStars))
	mux.HandleFunc("POST /v1/archive/get_with_station_list", postAs(userOptional, ws.GetList))
	mux.HandleFunc("POST /v1/archive/get_with_station_data", postAs(userRequired, ws.GetData))
}
