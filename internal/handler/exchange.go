package handler

import (
	"net/http"

	"link-like-lovelive/internal/gamedata"
	"link-like-lovelive/internal/service"
	"link-like-lovelive/internal/userdata"
)

// registerExchange ports the exchange shops (交換所).
func registerExchange(mux *http.ServeMux, store *gamedata.Store, users userdata.Store) {
	s := service.NewExchangeService(store, users)
	mux.HandleFunc("POST /v1/petal_exchange/get_list", noBodyAs(userRequired, s.PetalGetList))
	mux.HandleFunc("POST /v1/petal_exchange/set_purchase", postAs(userRequired, s.PetalSetPurchase))
	mux.HandleFunc("POST /v1/gp_prize_exchange/get_list", noBodyAs(userRequired, s.GpPrizeGetList))
	mux.HandleFunc("POST /v1/gp_prize_exchange/set_purchase", postAs(userRequired, s.GpPrizeSetPurchase))
	mux.HandleFunc("POST /v1/item_exchange/get_list", postAs(userRequired, s.ItemGetList))
	mux.HandleFunc("POST /v1/item_exchange/get_list_new", postAs(userRequired, s.ItemGetList))
	mux.HandleFunc("POST /v1/item_exchange/set_purchase", postAs(userRequired, s.ItemSetPurchase))
	mux.HandleFunc("POST /v1/item_exchange/get_limit_break_material_convert_list", noBodyAs(userRequired, s.ItemGetLimitBreakMaterialConvertList))
	mux.HandleFunc("POST /v1/item_exchange/set_limit_break_material_convert", noBodyAs(userRequired, s.ItemSetLimitBreakMaterialConvert))
	mux.HandleFunc("POST /v1/sticker_exchange/get_list", noBodyAs(userRequired, s.StickerGetList))
	mux.HandleFunc("POST /v1/sticker_exchange/set_purchase", postAs(userRequired, s.StickerSetPurchase))
	mux.HandleFunc("POST /v1/select_ticket_exchange/get_list", noBodyAs(userRequired, s.SelectTicketGetList))
}
