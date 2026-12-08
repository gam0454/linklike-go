package service

import (
	"fmt"

	"link-like-lovelive/internal/dto"
	"link-like-lovelive/internal/enums"
	"link-like-lovelive/internal/gamedata"
	"link-like-lovelive/internal/userdata"
)

// presentPageSize is how many presents one present_box/get_list page holds.
const presentPageSize = 50

type PresentBoxService struct {
	store *gamedata.Store
	users userdata.Store
}

func NewPresentBoxService(store *gamedata.Store, users userdata.Store) *PresentBoxService {
	return &PresentBoxService{store: store, users: users}
}

// GetList returns page `page` (from 1) of the presents u can still
// receive, newest first. total_count is how many there are from this page
// on, so 0 only past the last page: the client
// (PresentBoxSceneController.UpdatePresentListDataAll) keeps a page's items
// and asks for the next page while total_count > 0, and drops the items of
// the response that has 0. An empty page has no items field
// (EmitDefaultValue = False).
func (s *PresentBoxService) GetList(u *userdata.User, req *dto.PresentBoxGetListRequest) (dto.PresentBoxGetListResponse, error) {
	if req.Page < 1 {
		return dto.PresentBoxGetListResponse{}, fmt.Errorf("bad page %d: %w", req.Page, ErrBadRequest)
	}
	total, err := s.users.PresentCount(u.ID)
	if err != nil {
		return dto.PresentBoxGetListResponse{}, err
	}
	presents, err := s.users.Presents(u.ID, (req.Page-1)*presentPageSize, presentPageSize)
	if err != nil {
		return dto.PresentBoxGetListResponse{}, err
	}
	var items []dto.PresentItem
	for _, p := range presents {
		name := ""
		if it, ok := s.store.Items.Get(p.ItemID); ok {
			name = it.Name
		}
		items = append(items, dto.PresentItem{
			DPresentBoxesID:  p.ID,
			ItemType:         enums.ItemType(p.ItemType),
			ItemID:           p.ItemID,
			Name:             name,
			Comment:          p.Comment,
			Num:              p.Num,
			GetTime:          p.CreatedAt,
			ReceiptLimitTime: p.ReceiptLimitTime,
			LifeTimeType:     enums.LifeTimeType(p.LifeTimeType),
			LifeTimeDays:     p.LifeTimeDays,
			LifeTimeDate:     p.LifeTimeDate,
		})
	}
	rest := max(0, total-(req.Page-1)*presentPageSize)
	return dto.PresentBoxGetListResponse{TotalCount: rest, Page: req.Page, Items: items}, nil
}
