package handler

import (
	"net/http"

	"link-like-lovelive/internal/gamedata"
	"link-like-lovelive/internal/service"
	"link-like-lovelive/internal/userdata"
)

func registerPresentBox(mux *http.ServeMux, store *gamedata.Store, users userdata.Store) {
	s := service.NewPresentBoxService(store, users)
	mux.HandleFunc("POST /v1/present_box/get_list", postAs(userRequired, s.GetList))
	mux.HandleFunc("POST /v1/present_box/set_item", postAs(userRequired, s.SetItem))
	mux.HandleFunc("POST /v1/present_box/set_item_all", postAs(userRequired, s.SetItemAll))
	mux.HandleFunc("POST /v1/present_box/get_history", postAs(userRequired, s.GetHistory))
	mux.HandleFunc("POST /v1/present_box/item_detail", postAs(userRequired, s.ItemDetail))
}
