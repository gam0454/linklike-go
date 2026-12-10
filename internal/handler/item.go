package handler

import (
	"net/http"

	"link-like-lovelive/internal/gamedata"
	"link-like-lovelive/internal/service"
	"link-like-lovelive/internal/userdata"
)

func registerItem(mux *http.ServeMux, store *gamedata.Store, users userdata.Store) {
	s := service.NewItemService(store, users)
	mux.HandleFunc("POST /v1/user/items/get_list", noBodyAs(userRequired, s.GetList))
	mux.HandleFunc("POST /v1/user/item/get_detail", postAs(userRequired, s.GetDetail))
}
