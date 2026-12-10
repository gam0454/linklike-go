package service

import (
	"fmt"

	"link-like-lovelive/internal/dto"
	"link-like-lovelive/internal/gamedata"
	"link-like-lovelive/internal/userdata"
	"link-like-lovelive/internal/util"
)

// WebviewService serves the web pages' /v1/webview/live/* calls.
type WebviewService struct {
	store    *gamedata.Store
	accounts *AccountService
}

func NewWebviewService(store *gamedata.Store, users userdata.Store) *WebviewService {
	return &WebviewService{store: store, accounts: NewAccountService(store, users)}
}

// LiveLogin is webview/live/login: a player signs in to the live web page
// with their player id and transfer password. The token is not checked by
// the other webview calls, which only show archived lives.
func (s *WebviewService) LiveLogin(req *dto.WebviewLiveLoginRequest) (dto.WebviewLiveLoginResponse, error) {
	if _, err := s.accounts.checkPassword("webview/live/login", req.PlayerID, req.Password); err != nil {
		return dto.WebviewLiveLoginResponse{}, err
	}
	return dto.WebviewLiveLoginResponse{SessionToken: util.NewUUID()}, nil
}

// LiveInfo is webview/live/enter and webview/live/live_info: the archived
// live req.LiveID. Its timeline is not kept (empty), as in the archive
// calls.
func (s *WebviewService) LiveInfo(req *dto.WebviewLiveRequest) (dto.WebviewLiveResponse, error) {
	var a *gamedata.Archive
	if s.store.Archives != nil {
		for _, x := range s.store.Archives.List {
			if x.LiveID != nil && *x.LiveID == req.LiveID {
				a = x
				break
			}
		}
	}
	if a == nil || req.LiveID == "" {
		return dto.WebviewLiveResponse{}, fmt.Errorf("webview/live: no live %q: %w", req.LiveID, ErrBadRequest)
	}
	start, end := a.LiveStartTime, a.LiveEndTime
	info := dto.WebviewLiveInfo{StartTime: &start, EndTime: &end, VideoURL: a.VideoURL, LobbyImageURL: a.ThumbnailImageURL}
	if a.Name != nil {
		info.Title = *a.Name
	}
	if a.Description != nil {
		info.Description = *a.Description
	}
	return dto.WebviewLiveResponse{Timelines: []dto.LiveTimeline{}, LiveInfo: info, PollingInterval: 1}, nil
}
