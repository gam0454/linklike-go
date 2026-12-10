package handler

import (
	"net/http"

	"link-like-lovelive/internal/gamedata"
	"link-like-lovelive/internal/service"
	"link-like-lovelive/internal/userdata"
)

// registerShop ports the shop menu, the SIsCa store and the real money
// shops.
func registerShop(mux *http.ServeMux, store *gamedata.Store, users userdata.Store) {
	s := service.NewShopService(store, users)
	mux.HandleFunc("POST /v1/shop/get_list", noBodyAs(userRequired, s.GetList))
	mux.HandleFunc("POST /v1/shop/check_purchase", postAs(userRequired, s.CheckPurchase))
	mux.HandleFunc("POST /v1/sisca_store/get_list", noBodyAs(userRequired, s.SiscaStoreGetList))
	mux.HandleFunc("POST /v1/sisca_store/set_purchase", postAs(userRequired, s.SiscaStoreSetPurchase))
	mux.HandleFunc("POST /v1/item_store/get_list", noBodyAs(userRequired, s.ItemStoreGetList))
	mux.HandleFunc("POST /v1/jewel_shop/get_list", noBodyAs(userRequired, s.JewelShopGetList))
	mux.HandleFunc("POST /v1/jewel_shop/get_membership_list", noBodyAs(userRequired, s.JewelShopGetMembershipList))
	mux.HandleFunc("POST /v1/jewel_shop/get_birthday", noBodyAs(userRequired, s.JewelShopGetBirthday))
	mux.HandleFunc("POST /v1/jewel_shop/set_birthday", postAs(userRequired, s.JewelShopSetBirthday))
	mux.HandleFunc("POST /v1/jewel_shop/set_purchase", postAs(userRequired, s.JewelShopSetPurchase))
	mux.HandleFunc("POST /v1/jewel_shop/set_membership_purchase", postAs(userRequired, s.JewelShopSetMembershipPurchase))
	mux.HandleFunc("POST /v1/gift_shop/set_purchase", postAs(userRequired, s.GiftShopSetPurchase))
}
