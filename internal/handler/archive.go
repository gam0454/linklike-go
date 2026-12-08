package handler

import (
	"net/http"

	"link-like-lovelive/internal/gamedata"
	"link-like-lovelive/internal/service"
)

// registerArchive ports ArchiveController.
func registerArchive(mux *http.ServeMux, store *gamedata.Store) {
	s := service.NewArchiveService(store)
	mux.HandleFunc("POST /v1/archive/get_home", noBody(s.GetHome))
	mux.HandleFunc("POST /v1/archive/get_archive_list", post(s.GetArchiveList))
	mux.HandleFunc("POST /v1/archive/get_with_archive_data", post(s.GetWithArchiveData))
	mux.HandleFunc("GET /v1/archive/withlive_info", noBody(s.WithliveInfo))
	mux.HandleFunc("POST /v1/archive/get_fes_archive_data", post(s.GetFesArchiveData))
	mux.HandleFunc("POST /v1/archive/get_fes_timeline_data", noBody(s.GetFesTimelineData))
	mux.HandleFunc("POST /v1/archive/set_fes_camera", post(s.SetFesCamera))
}
