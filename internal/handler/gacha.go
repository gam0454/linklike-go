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

// registerGacha ports GachaController and the gacha webview pages.
func registerGacha(mux *http.ServeMux, store *gamedata.Store, users userdata.Store) {
	s := service.NewGachaService(store, users)
	mux.HandleFunc("POST /v1/gacha/get_series_list", noBodyAs(userRequired, s.GetSeriesList))
	mux.HandleFunc("POST /v1/gacha/get_history", noBodyAs(userRequired, s.GetHistory))
	mux.HandleFunc("POST /v1/gacha/get_guarantee_point_list", postAs(userRequired, s.GetGuaranteePointList))
	mux.HandleFunc("POST /v1/gacha/set_guarantee_point_exchange", postAs(userRequired, s.SetGuaranteePointExchange))
	mux.HandleFunc("POST /v1/gacha/set_prize_receive", postAs(userRequired, s.SetPrizeReceive))
	mux.HandleFunc("POST /v1/gacha/get_exchange_card_list", postAs(userRequired, s.GetExchangeCardList))
	mux.HandleFunc("POST /v1/gacha/get_exchange_card_having_list", postAs(userRequired, s.GetExchangeCardHavingList))
	mux.HandleFunc("POST /v1/gacha/set_select_ticket_exchange", postAs(userRequired, s.SetSelectTicketExchange))
	mux.HandleFunc("POST /v1/gacha/confirm_ticket_expired_time", postAs(userRequired, s.ConfirmTicketExpiredTime))
	mux.HandleFunc("POST /v1/gacha/set_purchase", postAs(userRequired, s.SetPurchase))
	mux.HandleFunc("POST /v1/gacha/get_lottery_chance", postAs(userRequired, s.GetLotteryChance))
	mux.HandleFunc("GET /v1/webview/gacha/get_detail", func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.Atoi(r.URL.Query().Get("gacha_series_id"))
		if err != nil {
			writeServiceError(w, r, fmt.Errorf("bad gacha_series_id: %w", service.ErrBadRequest))
			return
		}
		resp, err := s.Detail(id)
		if err != nil {
			writeServiceError(w, r, err)
			return
		}
		httpx.WriteJSON(w, r, resp)
	})
	mux.HandleFunc("GET /v1/webview/gacha/get_select_card_list", func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.Atoi(r.URL.Query().Get("select_ticket_series_id"))
		if err != nil {
			writeServiceError(w, r, fmt.Errorf("bad select_ticket_series_id: %w", service.ErrBadRequest))
			return
		}
		resp, err := s.SelectCardList(id)
		if err != nil {
			writeServiceError(w, r, err)
			return
		}
		httpx.WriteJSON(w, r, resp)
	})
}
