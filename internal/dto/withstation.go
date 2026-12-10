package dto

import (
	"encoding/json"

	"link-like-lovelive/internal/enums"
)

// GetWithStationListRequest has the same fields as GetArchiveListRequest.
type GetWithStationListRequest = GetArchiveListRequest

type GetWithStationListResponse struct {
	WithStationList      []LiveInfoWithstation `json:"with_station_list"`
	FilterableCharacters []FilterableCharacter `json:"filterable_characters"`
	SortableFields       []SortableField       `json:"sortable_fields"`
}

type GetWithStationDataRequest struct {
	WithstationID string `json:"withstation_id"`
}

// WithliveEnterResponseAllOfCharacters is a performer of a With×LIVE or
// With×STATION with the player's fan levels; the *_exp_per_next are how far
// the experience is into the current level (0 to 1).
type WithliveEnterResponseAllOfCharacters struct {
	CharacterID      int     `json:"character_id"`
	IsGuest          bool    `json:"is_guest"`
	SeasonFanLevel   int     `json:"season_fan_level"`
	SeasonExpPerNext float32 `json:"season_exp_per_next"`
	MemberFanLevel   int     `json:"member_fan_level"`
	MemberExpPerNext float32 `json:"member_exp_per_next"`
	Order            int     `json:"order"`
}

type LiveUserProfile struct {
	Name          string `json:"name"`
	IconPartsInfo string `json:"icon_parts_info"`
}

// GetWithStationDataResponse: timelines are LiveTimeline entries kept as the
// official server sent them.
type GetWithStationDataResponse struct {
	Timelines                           []json.RawMessage                       `json:"timelines"`
	GiftPtRankings                      []LiveGiftPtRankingsGiftPtRankingsInner `json:"gift_pt_rankings"`
	LiveLocationID                      int                                     `json:"live_location_id"`
	CostumeIDs                          []int                                   `json:"costume_ids"`
	TimelineIDs                         []int64                                 `json:"timeline_ids"`
	Status                              *enums.WithstationStatus                `json:"status,omitempty"`
	VideoURL                            string                                  `json:"video_url"`
	Chapters                            []ArchiveWithliveChapter                `json:"chapters"`
	HasExtra                            bool                                    `json:"has_extra"`
	GiftStarRewardSegments              []int                                   `json:"gift_star_reward_segments"`
	GiftStarsThresholdForExtraAdmission int                                     `json:"gift_stars_threshold_for_extra_admission"`
	HasExtraAdmission                   bool                                    `json:"has_extra_admission"`
	CurrentPlayTimeSecond               int                                     `json:"current_play_time_second"`
	TotalPlayTimeSecondWithoutExtra     int                                     `json:"total_play_time_second_without_extra"`
	TotalPlayTimeSecondIncludingExtra   int                                     `json:"total_play_time_second_including_extra"`
	StartTime                           string                                  `json:"start_time"`
	Title                               string                                  `json:"title"`
	Description                         string                                  `json:"description"`
	ContentCode                         int                                     `json:"content_code"`
	ViewerCount                         int                                     `json:"viewer_count"`
	UserIconPartsInfo                   string                                  `json:"user_icon_parts_info"`
	UserGiftPt                          int                                     `json:"user_gift_pt"`
	UserGiftPtRanking                   int                                     `json:"user_gift_pt_ranking"`
	TotalGiftPt                         string                                  `json:"total_gift_pt"`
	Characters                          []WithliveEnterResponseAllOfCharacters  `json:"characters"`
	IsArchivePublished                  bool                                    `json:"is_archive_published"`
	IsHorizontal                        bool                                    `json:"is_horizontal"`
	CoverImageURL                       string                                  `json:"cover_image_url"`
	BgmAcbPath                          string                                  `json:"bgmAcbPath"`
	EmojiList                           []int                                   `json:"emoji_list"`
	MembershipList                      []int                                   `json:"membership_list"`
	UserProfile                         LiveUserProfile                         `json:"user_profile"`
	MaxSeasonFanLevel                   int                                     `json:"max_season_fan_level"`
	HasAdmission                        bool                                    `json:"has_admission"`
	Enquetes                            []WithliveEnquete                       `json:"enquetes"`
}

// WithstationInfoResponse: timelines are LiveTimelineWithstation entries
// kept as the official server sent them.
type WithstationInfoResponse struct {
	Timelines          []json.RawMessage `json:"timelines"`
	PollingIntervalMS  int64             `json:"polling_interval_ms"`
	HasExtraAdmission  bool              `json:"has_extra_admission"`
	IsArchivePublished bool              `json:"is_archive_published"`
}

type LivePrize struct {
	ItemID   int            `json:"item_id"`
	ItemType enums.ItemType `json:"item_type"`
	ItemNum  int            `json:"item_num"`
}

type WithstationPrizeResponseStarInfo struct {
	StarNum          int   `json:"star_num"`
	MemberExpPerStar int64 `json:"member_exp_per_star"`
	SeasonExpPerStar int64 `json:"season_exp_per_star"`
}

type WithstationPrizeResponseCharactersInnerSeasonFanLevelInfo struct {
	InSeason    bool  `json:"in_season"`
	MaxLevel    int64 `json:"max_level"`
	BeforeLevel int64 `json:"before_level"`
	BeforeExp   int64 `json:"before_exp"`
}

type WithstationPrizeResponseCharactersInnerMemberFanLevelInfo struct {
	BeforeLevel int64 `json:"before_level"`
	BeforeExp   int64 `json:"before_exp"`
}

type WithstationPrizeResponseCharactersInner struct {
	CharacterID        int                                                       `json:"character_id"`
	SeasonFanLevelInfo WithstationPrizeResponseCharactersInnerSeasonFanLevelInfo `json:"season_fan_level_info"`
	MemberFanLevelInfo WithstationPrizeResponseCharactersInnerMemberFanLevelInfo `json:"member_fan_level_info"`
}

type WithstationPrizeResponse struct {
	Items                         []LivePrize                               `json:"items"`
	UserGiftPt                    int                                       `json:"user_gift_pt"`
	StarInfo                      WithstationPrizeResponseStarInfo          `json:"star_info"`
	Characters                    []WithstationPrizeResponseCharactersInner `json:"characters"`
	SeasonID                      int                                       `json:"season_id"`
	SeasonFanlevelPointStock      int                                       `json:"season_fanlevel_point_stock"`
	SeasonFanlevelPointStockLimit int                                       `json:"season_fanlevel_point_stock_limit"`
}

type WithstationSetStarRequest struct {
	PresentBoxID string `json:"present_box_id"`
	SetStarJSON  string `json:"set_star_json"`
}

// WithstationSetStarInfo is one entry of set_star_json's set_star_info_list
// (the client's WithLiveResultPopupOutputIdolJson).
type WithstationSetStarInfo struct {
	CharacterID int `json:"character_id"`
	SetStarNum  int `json:"set_star_num"`
}

type WithstationSetStarJSON struct {
	SetStarInfoList []WithstationSetStarInfo `json:"set_star_info_list"`
}

type WithstationSetStarResponse struct {
	Result bool `json:"result"`
}

// WithstationLiveRequest carries the live_id of the With×STATION
// interaction calls (comment, gift, message_card, result_ranking); their
// other fields are not read.
type WithstationLiveRequest struct {
	LiveID string `json:"live_id"`
}

type WithstationGetGiftShopListRequest struct {
	MWithstationsID string `json:"m_withstations_id"`
}
