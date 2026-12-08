package service

import (
	"log"
	"time"

	"link-like-lovelive/internal/dto"
	"link-like-lovelive/internal/enums"
	"link-like-lovelive/internal/gamedata"
	"link-like-lovelive/internal/userdata"
)

type ItemService struct {
	store *gamedata.Store
	users userdata.Store
}

func NewItemService(store *gamedata.Store, users userdata.Store) *ItemService {
	return &ItemService{store: store, users: users}
}

// GetList returns u's items grouped by item category (every category, in
// enum order, even when empty). Expired stacks are left out.
func (s *ItemService) GetList(u *userdata.User) (dto.UserItemGetListResponse, error) {
	items, err := s.users.Items(u.ID)
	if err != nil {
		return dto.UserItemGetListResponse{}, err
	}
	now := time.Now()
	byCategory := make(map[enums.ItemCategory][]dto.UserItem)
	for _, it := range items {
		if it.LimitDateTime != nil && !it.LimitDateTime.After(now) {
			continue
		}
		m, ok := s.store.Items.Get(it.ItemID)
		if !ok {
			log.Printf("user %d owns item %d which is not in masterdata; skipped", u.ID, it.ItemID)
			continue
		}
		cat := enums.ItemCategory(m.ItemCategory)
		byCategory[cat] = append(byCategory[cat], dto.UserItem{
			UserItemID:       it.ID,
			ItemID:           it.ItemID,
			ItemType:         enums.ItemType(m.ItemType),
			Rarity:           enums.Rarity(m.Rarity),
			ItemNum:          it.Num,
			LimitDateTime:    it.LimitDateTime,
			ResourceFileName: "",
		})
	}
	out := make([]dto.ItemCategoryList, 0, len(enums.AllItemCategories))
	for _, c := range enums.AllItemCategories {
		list := byCategory[c]
		if list == nil {
			list = []dto.UserItem{}
		}
		out = append(out, dto.ItemCategoryList{ItemCategory: c, UserItemList: list})
	}
	return dto.UserItemGetListResponse{ItemCategoryList: out}, nil
}
