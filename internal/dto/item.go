package dto

import (
	"time"

	"link-like-lovelive/internal/enums"
)

type UserItem struct {
	UserItemID       string         `json:"user_item_id"`
	ItemID           int            `json:"item_id"`
	ItemType         enums.ItemType `json:"item_type"`
	Rarity           enums.Rarity   `json:"rarity"`
	ItemNum          int            `json:"item_num"`
	LimitDateTime    *time.Time     `json:"limit_date_time,omitempty"` // the official server leaves it out when there is none
	ResourceFileName string         `json:"resource_file_name"`
}

type ItemCategoryList struct {
	ItemCategory enums.ItemCategory `json:"item_category"`
	UserItemList []UserItem         `json:"user_item_list"`
}

type UserItemGetListResponse struct {
	ItemCategoryList []ItemCategoryList `json:"item_category_list"`
}
