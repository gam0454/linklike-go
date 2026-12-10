package dto

import (
	"time"

	"link-like-lovelive/internal/enums"
)

type UserItemGetDetailRequest struct {
	DItemDatasID string `json:"d_item_datas_id"`
}

type UserItemGetDetailResponse struct {
	DItemDatasID     string         `json:"d_item_datas_id"`
	ItemType         enums.ItemType `json:"item_type"`
	Name             string         `json:"name"`
	Description      string         `json:"description"`
	ItemNum          int            `json:"item_num"`
	QuestList        []ItemGetQuest `json:"quest_list"`
	LimitDateTime    *time.Time     `json:"limit_date_time"`
	TransitionScene  string         `json:"transition_scene"`
	ResourceFileName string         `json:"resource_file_name"`
}

type ItemGetQuest struct {
	QuestID      int    `json:"quest_id"`
	QuestType    int    `json:"quest_type"`
	QuestName    string `json:"quest_name"`
	IsTransition bool   `json:"is_transition"`
}

type UserJewelGetHistoryResponse struct {
	JewelFree      int64          `json:"jewel_free"`
	JewelPaid      int64          `json:"jewel_paid"`
	JewelHistories []JewelHistory `json:"jewel_histories"`
}

type JewelHistory struct {
	Date      time.Time `json:"date"`
	Usage     string    `json:"usage,omitempty"`
	JewelFree int64     `json:"jewel_free"`
	JewelPaid int64     `json:"jewel_paid"`
}

type UserSetContentsReleaseEffectHistoryRequest struct {
	ContentsID int `json:"contents_id"`
}

type UserSetContentsReleaseEffectHistoryResponse struct {
	ContentsID int                             `json:"contents_id"`
	Status     enums.ContentsReleaseEffectType `json:"status"`
}

type UserSetSimpleTutorialFinishRequest struct {
	ContentsID int64 `json:"contents_id"`
}

type CardGetInfoRequest struct {
	BaseCardSeriesID int `json:"base_card_series_id"`
}

type CardGetInfoResponse struct {
	BaseCardSeriesID int `json:"base_card_series_id"`
	DisplayCardID    int `json:"display_card_id"`
}

type CardSetInfoRequest struct {
	BaseCardSeriesID int `json:"base_card_series_id"`
	DisplayCardID    int `json:"display_card_id"`
}

type CardSetInfoResponse struct {
	BaseCardSeriesID    int `json:"base_card_series_id"`
	BeforeDisplayCardID int `json:"before_display_card_id"`
	AfterDisplayCardID  int `json:"after_display_card_id"`
}

type GetEmojiListResponse struct {
	EmojiInfoList  []EmojiInfoList `json:"emoji_info_list"`
	EmojiList      []int           `json:"emoji_list"`
	MembershipList []int           `json:"membership_list"`
}

type EmojiInfoList struct {
	MEmojiCategoriesID string      `json:"m_emoji_categories_id"`
	IsRelease          bool        `json:"is_release"`
	EmojiList          []EmojiList `json:"emoji_list"`
}

type EmojiList struct {
	MEmojisID string `json:"m_emojis_id"`
}

type SetGallaryDataRequest struct {
	ComicsID int `json:"comics_id"`
}

type SetGallaryDataResponse struct {
	Result bool `json:"result"`
}

type ReceiveCommonMissionRewardResponse struct {
	ReceivedCommonMissionIDs []int `json:"received_common_mission_ids"`
}

type SerialCodeSetExchangeRequest struct {
	PlayerID   string `json:"player_id"`
	SerialCode string `json:"serial_code"`
}

type SerialCodeSetExchangeResponse struct {
	Result bool `json:"result"`
}

type CommonGetHeaderAnnounsResponse struct {
	DHeaderAnnouncementsID string                        `json:"d_header_announcements_id"`
	AnnounceType           enums.CommonHeaderAnnounsType `json:"announce_type"`
	Text                   string                        `json:"text"`
	TransitionScene        string                        `json:"transition_scene"`
	TransitionValue        string                        `json:"transition_value"`
}

type AnnounceListRequest struct {
	AnnounceType *int `json:"announce_type"`
}

type AnnounceListResponse struct {
	AnnounceList []AnnounceListItem `json:"announce_list"`
}

type AnnounceListItem struct {
	MAnnouncesID     string     `json:"m_announces_id,omitempty"`
	MAnnouncesTitle  string     `json:"m_announces_title,omitempty"`
	MBannersID       string     `json:"m_banners_id,omitempty"`
	ResourceFileName string     `json:"resource_file_name,omitempty"`
	Description      string     `json:"description,omitempty"`
	PickupStartTime  *time.Time `json:"pickup_start_time,omitempty"`
	PickupEndTime    *time.Time `json:"pickup_end_time,omitempty"`
	AnnounceType     int        `json:"announce_type,omitempty"`
	StartTime        *time.Time `json:"start_time,omitempty"`
	Priority         int        `json:"priority,omitempty"`
}

type AnnounceDetailRequest struct {
	AnnounceID string `json:"announce_id"`
}

type AnnounceDetailResponse struct {
	MAnnouncesID     string     `json:"m_announces_id,omitempty"`
	MAnnouncesTitle  string     `json:"m_announces_title,omitempty"`
	MBannersID       string     `json:"m_banners_id,omitempty"`
	ResourceFileName string     `json:"resource_file_name,omitempty"`
	AnnounceType     int        `json:"announce_type,omitempty"`
	Contents         string     `json:"contents,omitempty"`
	StartTime        *time.Time `json:"start_time,omitempty"`
}

type DeleteConnectDataRequest struct {
	Provider enums.Provider `json:"provider"`
}

type DeleteConnectDataResponse struct {
	Result bool `json:"result"`
}

type GetConnectDataResponse struct {
	AccountConnectDataList []AccountConnectData `json:"account_connect_data_list"`
}

type AccountConnectData struct {
	DAccountConnectDatasID string         `json:"d_account_connect_datas_id"`
	Provider               enums.Provider `json:"provider"`
	UpdateTime             *time.Time     `json:"update_time"`
}

type GetConnectUserRequest struct {
	Provider     enums.Provider `json:"provider"`
	PlayerID     string         `json:"player_id"`
	IDToken      string         `json:"id_token"`
	PlatformType int            `json:"platform_type"`
}

type GetConnectUserResponse struct {
	PlayerID    string `json:"player_id"`
	PlayerName  string `json:"player_name"`
	PlayerLevel int64  `json:"player_level"`
}

type SetWatchableStatusRequest struct {
	AdvDataID int `json:"adv_data_id"`
}

type SetWatchableStatusResponse struct {
	WatchableStatus  enums.AdvWatchableStatus `json:"watchable_status"`
	AdvUnlockItemNum int64                    `json:"adv_unlock_item_num"`
}

type NotifyMonthDisplayedRequest struct {
	AdvSeriesID int `json:"adv_series_id"`
}
