package handler

import (
	"net/http"

	"link-like-lovelive/internal/gamedata"
	"link-like-lovelive/internal/service"
	"link-like-lovelive/internal/userdata"
)

// registerCollection ports CollectionController.
func registerCollection(mux *http.ServeMux, store *gamedata.Store, users userdata.Store) {
	s := service.NewCollectionService(store, users)
	mux.HandleFunc("POST /v1/collection/get_sticker_list", noBodyAs(userRequired, s.GetStickerList))
	mux.HandleFunc("POST /v1/collection/get_gallary_list", noBody(s.GetGallaryList))
	mux.HandleFunc("POST /v1/collection/get_character_info", postAs(userRequired, s.GetCharacterInfo))
	mux.HandleFunc("POST /v1/collection/get_music_list", noBodyAs(userRequired, s.GetMusicList))
	mux.HandleFunc("POST /v1/collection/set_music_play", postAs(userRequired, s.SetMusicPlay))
	mux.HandleFunc("POST /v1/collection/get_emoji_list", noBodyAs(userRequired, s.GetEmojiList))
	mux.HandleFunc("POST /v1/collection/set_gallary_data", postAs(userRequired, s.SetGallaryData))
}
