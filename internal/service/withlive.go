package service

import (
	"fmt"

	"link-like-lovelive/internal/dto"
)

// WithliveService serves /v1/withlive/*. Withlives are real-time broadcasts run
// by the operator; this server has no broadcast schedule (no master data and
// no captures), so none is ever listed and every call naming a live fails as
// an unknown live. Past broadcasts are served as archives instead.
type WithliveService struct{}

func NewWithliveService() *WithliveService { return &WithliveService{} }

func (s *WithliveService) GetList() (dto.WithliveGetListResponse, error) {
	return dto.WithliveGetListResponse{WithliveInfo: []dto.WithliveInfo{}}, nil
}

// noLive is the error for any call about a broadcast.
func (s *WithliveService) noLive(api, liveID string) error {
	return fmt.Errorf("withlive/%s: no live %q on air: %w", api, liveID, ErrBadRequest)
}

// Live returns the handler body for a per-live call named api.
func (s *WithliveService) Live(api string) func(*dto.WithliveLiveRequest) (struct{}, error) {
	return func(req *dto.WithliveLiveRequest) (struct{}, error) {
		return struct{}{}, s.noLive(api, req.LiveID)
	}
}

// LiveQuery is Live for the GET calls, which pass live_id in the query.
func (s *WithliveService) LiveQuery(api, liveID string) error { return s.noLive(api, liveID) }

func (s *WithliveService) SetStar(req *dto.WithliveSetStarRequest) (struct{}, error) {
	return struct{}{}, fmt.Errorf("withlive/set_star: no live prize %q: %w", req.PresentBoxID, ErrBadRequest)
}

func (s *WithliveService) GetGiftShopList(req *dto.WithliveGetGiftShopListRequest) (struct{}, error) {
	return struct{}{}, s.noLive("get_gift_shop_list", req.MWithlivesID)
}
