package service

import (
	"errors"
	"fmt"
	"log"
	"time"

	"link-like-lovelive/internal/dto"
	"link-like-lovelive/internal/enums"
	"link-like-lovelive/internal/gamedata"
	"link-like-lovelive/internal/userdata"
	"link-like-lovelive/internal/util"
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
	if req.Page == 1 {
		// Mission rewards achieved by owning things are paid out here too.
		if err := settleMissions(s.store, s.users, u, time.Now()); err != nil {
			return dto.PresentBoxGetListResponse{}, err
		}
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
		items = append(items, s.presentItem(&p))
	}
	rest := max(0, total-(req.Page-1)*presentPageSize)
	return dto.PresentBoxGetListResponse{TotalCount: rest, Page: req.Page, Items: items}, nil
}

func (s *PresentBoxService) presentItem(p *userdata.Present) dto.PresentItem {
	name := p.Name
	if it, ok := s.store.Items.Get(p.ItemID); ok && name == "" {
		name = it.Name
	}
	return dto.PresentItem{
		DPresentBoxesID:  p.ID,
		ItemType:         enums.ItemType(p.ItemType),
		ItemID:           p.ItemID,
		LiveID:           p.LiveID,
		Name:             name,
		Comment:          p.Comment,
		Num:              p.Num,
		GetTime:          p.CreatedAt,
		ReceiptLimitTime: p.ReceiptLimitTime,
		LifeTimeType:     enums.LifeTimeType(p.LifeTimeType),
		LifeTimeDays:     p.LifeTimeDays,
		LifeTimeDate:     p.LifeTimeDate,
		ReceiptedTime:    p.ReceivedAt,
	}
}

// GetHistory returns page `page` (from 1) of the presents u has received,
// latest first, paged and counted like GetList. The history tab
// (PresentHistoryTab.LoadNext) loads the next page as it scrolls near the
// end, until a page has no items.
func (s *PresentBoxService) GetHistory(u *userdata.User, req *dto.PresentBoxGetHistoryRequest) (dto.PresentBoxGetHistoryResponse, error) {
	if req.Page < 1 {
		return dto.PresentBoxGetHistoryResponse{}, fmt.Errorf("bad page %d: %w", req.Page, ErrBadRequest)
	}
	total, err := s.users.PresentHistoryCount(u.ID)
	if err != nil {
		return dto.PresentBoxGetHistoryResponse{}, err
	}
	presents, err := s.users.PresentHistory(u.ID, (req.Page-1)*presentPageSize, presentPageSize)
	if err != nil {
		return dto.PresentBoxGetHistoryResponse{}, err
	}
	var items []dto.PresentItem
	for _, p := range presents {
		items = append(items, s.presentItem(&p))
	}
	rest := max(0, total-(req.Page-1)*presentPageSize)
	return dto.PresentBoxGetHistoryResponse{TotalCount: rest, Page: req.Page, Items: items}, nil
}

// freeSiscaItemID is SIsCa (items.tsv), kept as the user's free jewels
// rather than as an item stack.
const freeSiscaItemID = 1002001

// SetItem receives one present. Items (item types 1 and 3) go to u's
// items, lasting as the present's life time says; free SIsCa goes to u's
// jewels; stickers are added; a card u does not have is added, one u has
// gives its limit break material. Other kinds (songs, ...) cannot be
// received yet: the present stays in the box and comes back as
// receipt_failed_item.
func (s *PresentBoxService) SetItem(u *userdata.User, req *dto.PresentBoxSetItemRequest) (dto.PresentBoxSetItemResponse, error) {
	p, err := s.users.Present(u.ID, req.DPresentBoxesID)
	if errors.Is(err, userdata.ErrNotFound) {
		return dto.PresentBoxSetItemResponse{}, fmt.Errorf("present %q is not in the box: %w", req.DPresentBoxesID, ErrBadRequest)
	}
	if err != nil {
		return dto.PresentBoxSetItemResponse{}, err
	}
	item := s.presentItem(p)
	now := time.Now()
	ok, err := s.receive(u, p, now)
	if err != nil {
		return dto.PresentBoxSetItemResponse{}, err
	}
	if !ok {
		return dto.PresentBoxSetItemResponse{Result: enums.ReceiptStatusFailed, ReceiptFailedItem: &item}, nil
	}
	item.ReceiptedTime = &now
	return dto.PresentBoxSetItemResponse{Result: enums.ReceiptStatusSuccess, ReceiptSuccessItem: &item}, nil
}

// SetItemAll receives every present on page `page` (as get_list pages
// them; 0 is taken as 1) like SetItem. A present that has a life time is
// left in the box and listed as excluded only when is_receive_with_expire
// is false; a With×STATION prize always is, without its name (as the
// official server lists it). result is success when at least one present
// was received.
func (s *PresentBoxService) SetItemAll(u *userdata.User, req *dto.PresentBoxSetItemAllRequest) (dto.PresentBoxSetItemAllResponse, error) {
	page := max(req.Page, 1)
	presents, err := s.users.Presents(u.ID, (page-1)*presentPageSize, presentPageSize)
	if err != nil {
		return dto.PresentBoxSetItemAllResponse{}, err
	}
	resp := dto.PresentBoxSetItemAllResponse{
		Result:              enums.ReceiptStatusFailed,
		ReceiptSuccessItems: []dto.PresentItem{},
		ReceiptFailedItems:  []dto.PresentItem{},
		ReceiptExcludeItems: []dto.PresentItem{},
	}
	now := time.Now()
	for _, p := range presents {
		item := s.presentItem(&p)
		if p.LiveID != "" {
			item.Name = ""
			resp.ReceiptExcludeItems = append(resp.ReceiptExcludeItems, item)
			continue
		}
		if req.IsReceiveWithExpire != nil && !*req.IsReceiveWithExpire && enums.LifeTimeType(p.LifeTimeType) != enums.LifeTimeTypeIndefinite {
			resp.ReceiptExcludeItems = append(resp.ReceiptExcludeItems, item)
			continue
		}
		ok, err := s.receive(u, &p, now)
		if err != nil {
			return dto.PresentBoxSetItemAllResponse{}, err
		}
		if !ok {
			resp.ReceiptFailedItems = append(resp.ReceiptFailedItems, item)
			continue
		}
		item.ReceiptedTime = &now
		resp.ReceiptSuccessItems = append(resp.ReceiptSuccessItems, item)
		resp.Result = enums.ReceiptStatusSuccess
	}
	return resp, nil
}

// receive grants present p to u at now; false (and nothing changed) if it
// is of a kind that cannot be received yet.
func (s *PresentBoxService) receive(u *userdata.User, p *userdata.Present, now time.Time) (bool, error) {
	g := &userdata.Grant{}
	switch t := enums.ItemType(p.ItemType); {
	case p.LiveID != "":
		log.Printf("present %s: a With×STATION prize is taken with withstation/set_star", p.ID)
		return false, nil
	case p.ItemID == freeSiscaItemID:
		g.JewelFree = int64(p.Num)
	case t == enums.ItemTypeSticker:
		if _, ok := s.store.Stickers.Get(p.ItemID); !ok {
			log.Printf("present %s: sticker %d is not in stickers.tsv", p.ID, p.ItemID)
			return false, nil
		}
		g.Stickers = []int{p.ItemID}
	case t == enums.ItemTypeCard:
		cg, _, err := NewGachaService(s.store, s.users).exchangeGrant(u, p.ItemType, p.ItemID, p.Num)
		if errors.Is(err, ErrBadRequest) {
			log.Printf("present %s: %v", p.ID, err)
			return false, nil
		}
		if err != nil {
			return false, err
		}
		g = cg
	case t == enums.ItemTypeItem || t == enums.ItemTypeAppResource:
		if _, ok := s.store.Items.Get(p.ItemID); !ok {
			log.Printf("present %s: item %d is not in items.tsv", p.ID, p.ItemID)
			return false, nil
		}
		it := userdata.Item{ID: util.NewUUID(), ItemID: p.ItemID, Num: p.Num}
		switch enums.LifeTimeType(p.LifeTimeType) {
		case enums.LifeTimeTypeFixedTerm:
			if p.LifeTimeDays != nil {
				limit := now.AddDate(0, 0, *p.LifeTimeDays)
				it.LimitDateTime = &limit
			}
		case enums.LifeTimeTypeSpecifyDateTime:
			it.LimitDateTime = p.LifeTimeDate
		}
		g.Items = append(g.Items, it)
	default:
		log.Printf("present %s: item type %d cannot be received yet", p.ID, p.ItemType)
		return false, nil
	}
	err := s.users.ReceivePresent(u.ID, p.ID, now, g)
	if errors.Is(err, userdata.ErrNotFound) {
		return false, fmt.Errorf("present %q is no longer in the box: %w", p.ID, ErrBadRequest)
	}
	return err == nil, err
}

// ItemDetail is one of u's presents (in the box or received) and how many
// of its item u holds now (free SIsCa: u's free jewels).
func (s *PresentBoxService) ItemDetail(u *userdata.User, req *dto.PresentBoxItemDetailRequest) (dto.PresentBoxItemDetailResponse, error) {
	p, err := s.users.FindPresent(u.ID, req.DPresentBoxesID)
	if errors.Is(err, userdata.ErrNotFound) {
		return dto.PresentBoxItemDetailResponse{}, fmt.Errorf("no present %q: %w", req.DPresentBoxesID, ErrBadRequest)
	}
	if err != nil {
		return dto.PresentBoxItemDetailResponse{}, err
	}
	var held int64
	if p.ItemID == freeSiscaItemID {
		held = u.JewelFree
	} else if held, err = itemCount(s.users, u, p.ItemID); err != nil {
		return dto.PresentBoxItemDetailResponse{}, err
	}
	return dto.PresentBoxItemDetailResponse{Item: s.presentItem(p), Num: int(held)}, nil
}
