package service

import (
	"fmt"

	"link-like-lovelive/internal/dto"
)

// FesliveService serves /v1/feslive/*. Fes×LIVEs are real-time broadcasts
// run by the operator; this server has no broadcast schedule (no master data
// and no captures), so none is ever listed and every call naming a live
// fails as an unknown live. Past ones are served as archives instead.
type FesliveService struct{}

func NewFesliveService() *FesliveService { return &FesliveService{} }

func (s *FesliveService) GetList() (dto.FesliveGetListResponse, error) {
	return dto.FesliveGetListResponse{FesliveInfo: []dto.FesliveInfo{}}, nil
}

// noLive is the error for any call about a broadcast.
func (s *FesliveService) noLive(api, liveID string) error {
	return fmt.Errorf("feslive/%s: no live %q on air: %w", api, liveID, ErrBadRequest)
}

// Live returns the handler body for a per-live call named api.
func (s *FesliveService) Live(api string) func(*dto.FesliveLiveRequest) (struct{}, error) {
	return func(req *dto.FesliveLiveRequest) (struct{}, error) {
		return struct{}{}, s.noLive(api, req.LiveID)
	}
}

// LiveQuery is Live for the GET calls, which pass live_id in the query.
func (s *FesliveService) LiveQuery(api, liveID string) error { return s.noLive(api, liveID) }

func (s *FesliveService) SetPrize(req *dto.FesliveSetPrizeRequest) (struct{}, error) {
	return struct{}{}, fmt.Errorf("feslive/set_prize: no prize %q of live %q: %w", req.PresentBoxID, req.LiveID, ErrBadRequest)
}

func (s *FesliveService) GetGiftShopList(req *dto.FesliveGetGiftShopListRequest) (struct{}, error) {
	return struct{}{}, s.noLive("get_gift_shop_list", req.MFeslivesID)
}
