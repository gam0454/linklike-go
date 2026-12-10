package service

import (
	"fmt"

	"link-like-lovelive/internal/dto"
	"link-like-lovelive/internal/gamedata"
)

// inSeason reports whether archive a went on air during season se.
func inSeason(a *gamedata.Archive, se *gamedata.SeasonsRecord) bool {
	return !a.LiveStartTime.Before(se.StartTime) && !a.LiveStartTime.After(se.EndTime)
}

// GetSeasonList is archive/get_season_list: the seasons that have archives
// (by when they went on air), latest first, with how many. Archive watching
// is not recorded, so none is watched.
func (s *ArchiveService) GetSeasonList() (dto.GetSeasonListResponse, error) {
	resp := dto.GetSeasonListResponse{SeasonList: []dto.GetSeasonListResponseSeasonListInner{}}
	if s.store.Seasons == nil {
		return resp, nil
	}
	seasons := s.store.Seasons.Values()
	for i := len(seasons) - 1; i >= 0; i-- {
		var n int64
		for _, a := range s.store.Archives.List {
			if inSeason(a, seasons[i]) {
				n++
			}
		}
		if n > 0 {
			resp.SeasonList = append(resp.SeasonList, dto.GetSeasonListResponseSeasonListInner{SeasonID: seasons[i].ID, ArchiveCount: n})
		}
	}
	return resp, nil
}

// GetChannelList is archive/get_channel_list: there is no channel data.
func (s *ArchiveService) GetChannelList() (dto.GetChannelListResponse, error) {
	return dto.GetChannelListResponse{ChannelList: []dto.Channel{}}, nil
}

// NoChannel answers the calls about one channel (movie list, recommend,
// cancel recommend): no channel exists.
func (s *ArchiveService) NoChannel(api string) func(*dto.LiveChannelRequest) (struct{}, error) {
	return func(req *dto.LiveChannelRequest) (struct{}, error) {
		return struct{}{}, fmt.Errorf("archive/%s: no channel %d: %w", api, req.LiveChannelsID, ErrBadRequest)
	}
}

// SetPurchaseTicket is archive/set_purchase_ticket: no archive sells
// tickets (their ticket lists are empty).
func (s *ArchiveService) SetPurchaseTicket(req *dto.SetPurchaseTicketRequest) (struct{}, error) {
	return struct{}{}, fmt.Errorf("archive/set_purchase_ticket: archive %q sells no ticket %d: %w", req.FesliveArchivesID, req.ShopItemID, ErrBadRequest)
}

// WithliveGift is archive/withlive_gift: gifts are not taken.
func (s *ArchiveService) WithliveGift(req *dto.ArchiveWithliveGiftRequest) (struct{}, error) {
	return struct{}{}, fmt.Errorf("archive/withlive_gift: %q: gifts are not taken: %w", req.LiveID, ErrBadRequest)
}

// WithlivePrize is archive/withlive_prize: With×LIVE archives give no prize
// presents, so presentBoxID is never one.
func (s *ArchiveService) WithlivePrize(presentBoxID string) error {
	return fmt.Errorf("archive/withlive_prize: present %q is not a With×LIVE prize: %w", presentBoxID, ErrBadRequest)
}

// WithliveStars is archive/withlive_stars: see WithlivePrize.
func (s *ArchiveService) WithliveStars(req *dto.ArchiveWithliveStarsPostRequest) (struct{}, error) {
	return struct{}{}, s.WithlivePrize(req.PresentBoxID)
}
