package dto

import (
	"encoding/json"
	"strings"

	"link-like-lovelive/internal/enums"
)

const (
	OrderAsc  = "asc"
	OrderDesc = "desc"
)

type GetArchiveListRequestCharactersInner struct {
	CharacterID int                              `json:"character_id"`
	Appearance  *enums.FilterCharacterAppearance `json:"appearance"`
}

type GetArchiveListRequest struct {
	// Order is "asc" or "desc" (lower-cased by Normalize) or nil.
	Order                     *string                                `json:"order"`
	SeasonID                  int                                    `json:"season_id"`
	LiveType                  *enums.FilterLiveType                  `json:"live_type"`
	HasWithliveExtra          *enums.FilterHasWithliveExtra          `json:"has_withlive_extra"`
	HasWithliveExtraAdmission *enums.FilterHasWithliveExtraAdmission `json:"has_withlive_extra_admission"`
	Characters                []GetArchiveListRequestCharactersInner `json:"characters"`
	Limit                     int                                    `json:"limit"`
	Offset                    int                                    `json:"offset"`
	Sort                      string                                 `json:"sort"`
}

// Normalize reproduces Jackson's @JsonCreator fromInt/fromString behaviour:
// unknown enum codes become null instead of an error.
func (r *GetArchiveListRequest) Normalize() {
	if r.Order != nil {
		o := strings.ToLower(*r.Order)
		if o == OrderAsc || o == OrderDesc {
			r.Order = &o
		} else {
			r.Order = nil
		}
	}
	if r.LiveType != nil && !r.LiveType.Valid() {
		r.LiveType = nil
	}
	if r.HasWithliveExtra != nil && !r.HasWithliveExtra.Valid() {
		r.HasWithliveExtra = nil
	}
	if r.HasWithliveExtraAdmission != nil && !r.HasWithliveExtraAdmission.Valid() {
		r.HasWithliveExtraAdmission = nil
	}
	for i := range r.Characters {
		if a := r.Characters[i].Appearance; a != nil && !a.Valid() {
			r.Characters[i].Appearance = nil
		}
	}
}

type GetFesArchiveDataRequest struct {
	ArchivesID string `json:"archives_id"`
}

type GetWithArchiveDataRequest struct {
	ArchivesID string `json:"archives_id"`
}

type SetFesCameraRequest struct {
	LiveID           string                `json:"live_id"`
	CameraType       *enums.LiveCameraType `json:"camera_type"`
	FocusCharacterID int                   `json:"focus_character_id"`
}

func (r *SetFesCameraRequest) Normalize() {
	if r.CameraType != nil && !r.CameraType.Valid() {
		r.CameraType = nil
	}
}

type TicketInfo struct {
	ItemID          int                  `json:"item_id"`
	ShopItemID      int                  `json:"shop_item_id"`
	IsPaidSiscaOnly bool                 `json:"is_paid_sisca_only"`
	Price           int                  `json:"price"`
	OrderID         int                  `json:"order_id"`
	TicketRank      enums.LiveTicketRank `json:"ticket_rank"`
}

type FilterableCharacter struct {
	CharacterID int    `json:"character_id"`
	Label       string `json:"label"`
}

type SortableField struct {
	Key   string `json:"key"`
	Label string `json:"label"`
}

type LiveInfoCharacterListInner struct {
	CharacterID int `json:"character_id"`
}

type LiveArchiveCharacter struct {
	CharacterID int  `json:"character_id"`
	IsGuest     bool `json:"is_guest"`
}

type ArchiveFesliveChapter struct {
	Name           string `json:"name"`
	PlayTimeSecond int    `json:"play_time_second"`
	IsExtra        bool   `json:"is_extra"`
	IsAvailable    bool   `json:"is_available"`
}

type ArchiveWithliveChapter struct {
	Name           string `json:"name"`
	PlayTimeSecond int    `json:"play_time_second,omitempty"` // EmitDefaultValue = false
	IsExtra        bool   `json:"is_extra"`
}

type FavoriteChannel struct {
	LiveChannelsID int    `json:"live_channels_id"`
	Name           string `json:"name"`
	IsWatched      bool   `json:"is_watched"`
}

// LiveInfo: the *_time fields are pre-formatted as yyyy-MM-dd'T'HH:mm:ss'Z'
// (the @JsonFormat pattern in Java). Fields marked "v1.11.0" are never set by
// the Java service, so they always serialise as their zero value / null.
type LiveInfo struct {
	ArchivesID                          string                       `json:"archives_id"`
	LiveType                            enums.LiveType               `json:"live_type"`
	LiveID                              *string                      `json:"live_id"`
	Name                                *string                      `json:"name"`
	ArchiveNo                           int64                        `json:"archive_no"` // v1.11.0
	Description                         *string                      `json:"description"`
	TicketList                          []TicketInfo                 `json:"ticket_list"`
	TrailerStartTime                    string                       `json:"trailer_start_time"`
	TrailerEndTime                      string                       `json:"trailer_end_time"`
	LiveStartTime                       string                       `json:"live_start_time"`
	LiveEndTime                         string                       `json:"live_end_time"`
	StartTime                           string                       `json:"start_time"`
	EndTime                             string                       `json:"end_time"`
	OpenTime                            string                       `json:"open_time"`
	CloseTime                           string                       `json:"close_time"`
	ExternalLink                        *string                      `json:"external_link"`
	ThumbnailImageURL                   *string                      `json:"thumbnail_image_url"`
	AssetBundle                         *string                      `json:"asset_bundle"`       // v1.11.0
	ResourceFileName                    *string                      `json:"resource_file_name"` // v1.11.0
	TicketRank                          *enums.LiveTicketRank        `json:"ticket_rank"`
	CharacterList                       []LiveInfoCharacterListInner `json:"character_list"`
	IsWatched                           bool                         `json:"is_watched"` // v1.11.0
	TotalPlayingTimeSecond              int                          `json:"total_playing_time_second"`
	IsPublishVideoURL                   bool                         `json:"is_publish_video_url"`
	IsExtraStarted                      bool                         `json:"is_extra_started"`
	HasExtra                            bool                         `json:"has_extra"`
	HasExtraAdmission                   bool                         `json:"has_extra_admission"`
	ExtraAdmissionThreshold             int                          `json:"extra_admission_threshold"` // v1.11.0
	EarnedStarCount                     int                          `json:"earned_star_count"`
	GiftStarsThresholdForExtraAdmission int                          `json:"gift_stars_threshold_for_extra_admission"`
	VideoURL                            *string                      `json:"video_url"`
	ArchiveVideoSize                    *string                      `json:"archive_video_size"`           // v1.11.0
	ArchiveVideoSizeFormatted           *string                      `json:"archive_video_size_formatted"` // v1.11.0
	ArchiveVideoSizeInByte              int64                        `json:"archive_video_size_in_byte"`
	IsScheduledStartTimeVisible         bool                         `json:"is_scheduled_start_time_visible"`
}

// LiveInfoWithstation / LiveInfoMusicvideo are never populated by the current
// services (the lists are always empty). In Java their LocalDateTime fields had
// no @JsonFormat, i.e. they would serialise as ISO_LOCAL_DATE_TIME
// ("2006-01-02T15:04:05"); keep that format if you start filling them.
type LiveInfoWithstation struct {
	LiveType                            enums.LiveType               `json:"live_type"`
	LiveID                              string                       `json:"live_id"`
	Status                              enums.WithstationStatus      `json:"status"`
	Name                                string                       `json:"name"`
	Description                         string                       `json:"description"`
	TicketList                          []TicketInfo                 `json:"ticket_list"`
	TrailerStartTime                    string                       `json:"trailer_start_time"`
	TrailerEndTime                      string                       `json:"trailer_end_time"`
	StartTime                           string                       `json:"start_time"`
	EndTime                             string                       `json:"end_time"`
	InteractionStartTime                string                       `json:"interaction_start_time"`
	InteractionEndTime                  string                       `json:"interaction_end_time"`
	ExternalLink                        string                       `json:"external_link"`
	ThumbnailImageURL                   string                       `json:"thumbnail_image_url"`
	TicketRank                          enums.LiveTicketRank         `json:"ticket_rank"`
	CharacterList                       []LiveInfoCharacterListInner `json:"character_list"`
	TotalPlayingTimeSecond              int                          `json:"total_playing_time_second"`
	IsPublishVideoURL                   bool                         `json:"is_publish_video_url"`
	IsExtraStarted                      bool                         `json:"is_extra_started"`
	HasExtra                            bool                         `json:"has_extra"`
	HasExtraAdmission                   bool                         `json:"has_extra_admission"`
	EarnedStarCount                     int                          `json:"earned_star_count"`
	GiftStarsThresholdForExtraAdmission int                          `json:"gift_stars_threshold_for_extra_admission"`
	VideoURL                            string                       `json:"video_url"`
	ArchiveVideoSizeInByte              int64                        `json:"archive_video_size_in_byte"`
	IsScheduledStartTimeVisible         bool                         `json:"is_scheduled_start_time_visible"`
}

// LiveInfoMusicvideo has exactly the same shape as LiveInfoWithstation.
type LiveInfoMusicvideo LiveInfoWithstation

type LiveTimelineAnimationAnimation struct {
	IconNormalTwinkle bool `json:"icon_normal_twinkle"`
	IconStrongTwinkle bool `json:"icon_strong_twinkle"`
	GiftBoxFalling    bool `json:"gift_box_falling"`
}

type LiveTimeline struct {
	TimelineID         string                          `json:"timeline_id"`
	NameColor          string                          `json:"name_color"`
	BackgroundColor    string                          `json:"background_color"`
	TextColor          string                          `json:"text_color"`
	Animation          *LiveTimelineAnimationAnimation `json:"animation"`
	Type               enums.LiveTimelineType          `json:"type"`
	SenderType         enums.LiveTimelineSenderType    `json:"sender_type"`
	UserPlayerID       string                          `json:"user_player_id"`
	UserName           string                          `json:"user_name"`
	SubmitTime         string                          `json:"submit_time"`
	Body               string                          `json:"body"`
	TextSize           int                             `json:"text_size"`
	IsTextBold         bool                            `json:"is_text_bold"`
	ItemID             int                             `json:"item_id"`
	Amount             int                             `json:"amount"`
	GiftPt             int                             `json:"gift_pt"`
	UserIconPartsInfo  string                          `json:"user_icon_parts_info"`
	DisplayUserIcon    bool                            `json:"display_user_icon"`
	AssetIconPartsInfo string                          `json:"asset_icon_parts_info"`
	ImageSize          int                             `json:"image_size"`
	PlayTimeSecond     int                             `json:"play_time_second"`
}

type LiveGiftPtRankingsGiftPtRankingsInner struct {
	UserID            string `json:"user_id"`
	UserName          string `json:"user_name"`
	UserIconPartsInfo string `json:"user_icon_parts_info"`
	Ranking           int    `json:"ranking"`
	GiftPt            int    `json:"gift_pt"`
}

type WithliveEnqueteOption struct {
	OptionID     string `json:"option_id"`
	OptionLetter string `json:"option_letter"`
	Text         string `json:"text"`
	Rate         *int   `json:"rate"`
	IsCorrect    *bool  `json:"is_correct"`
	IsMaxRate    bool   `json:"is_max_rate"`
}

type WithliveEnquete struct {
	EnqueteID        string                      `json:"enquete_id"`
	Status           enums.WithliveEnqueteStatus `json:"status"`
	Question         string                      `json:"question"`
	SelectedOptionID string                      `json:"selected_option_id"`
	Options          []WithliveEnqueteOption     `json:"options"`
}

type GetFesArchiveDataResponseAllOfEnquetes struct {
	StartTimeSecond int `json:"start_time_second"`
	EndTimeSecond   int `json:"end_time_second"`
}

type GetHomeResponse struct {
	FavoriteChannelList  []FavoriteChannel     `json:"favorite_channel_list"`
	LiveArchiveList      []LiveInfo            `json:"live_archive_list"`
	TrailerArchiveList   []LiveInfo            `json:"trailer_archive_list"`
	RecommendArchiveList []LiveInfo            `json:"recommend_archive_list"`
	WithStationList      []LiveInfoWithstation `json:"with_station_list"`
	MusicVideoList       []LiveInfoMusicvideo  `json:"music_video_list"`
}

type GetArchiveListResponse struct {
	ArchiveList          []LiveInfo            `json:"archive_list"`
	FilterableCharacters []FilterableCharacter `json:"filterable_characters"`
	SortableFields       []SortableField       `json:"sortable_fields"`
}

// GetWithArchiveDataResponse: archive_url and is_horizontal are
// EmitDefaultValue = False (left out when empty), as on the official server.
type GetWithArchiveDataResponse struct {
	Timelines                           []json.RawMessage                       `json:"timelines"`
	GiftPtRankings                      []LiveGiftPtRankingsGiftPtRankingsInner `json:"gift_pt_rankings"`
	LiveLocationID                      int                                     `json:"live_location_id"`
	CostumeIDs                          []int                                   `json:"costume_ids"`
	TimelineIDs                         []int64                                 `json:"timeline_ids"`
	ArchiveURL                          *string                                 `json:"archive_url,omitempty"`
	VideoURL                            *string                                 `json:"video_url"`
	Chapters                            []ArchiveWithliveChapter                `json:"chapters"`
	HasExtra                            bool                                    `json:"has_extra"`
	GiftStarRewardSegments              []int                                   `json:"gift_star_reward_segments"`
	GiftStarsThresholdForExtraAdmission int                                     `json:"gift_stars_threshold_for_extra_admission"`
	HasExtraAdmission                   bool                                    `json:"has_extra_admission"`
	CurrentPlayTimeSecond               int                                     `json:"current_play_time_second"`
	TotalPlayTimeSecondWithoutExtra     int                                     `json:"total_play_time_second_without_extra"`
	TotalPlayTimeSecondIncludingExtra   int                                     `json:"total_play_time_second_including_extra"`
	UnixtimeLiveRecStarted              int64                                   `json:"unixtime_live_rec_started"`
	LiveStartTime                       string                                  `json:"live_start_time"`
	Title                               *string                                 `json:"title"`
	Description                         *string                                 `json:"description"`
	ContentCode                         int                                     `json:"content_code"`
	ViewerCount                         int                                     `json:"viewer_count"`
	UserIconPartsInfo                   string                                  `json:"user_icon_parts_info"`
	UserGiftPtWithoutArchive            int                                     `json:"user_gift_pt_without_archive"`
	UserGiftPtIncludingArchive          int                                     `json:"user_gift_pt_including_archive"`
	UserGiftPtRanking                   int                                     `json:"user_gift_pt_ranking"`
	TotalGiftPt                         *string                                 `json:"total_gift_pt"`
	Characters                          []LiveArchiveCharacter                  `json:"characters"`
	IsArchivePublished                  bool                                    `json:"is_archive_published"`
	IsHorizontal                        bool                                    `json:"is_horizontal,omitempty"`
	Enquetes                            []WithliveEnquete                       `json:"enquetes"`
}

type ArchiveWithliveInfoResponse struct {
	Timelines          []json.RawMessage `json:"timelines"`
	PollingInterval    int               `json:"polling_interval"`
	HasExtraAdmission  bool              `json:"has_extra_admission"`
	IsArchivePublished bool              `json:"is_archive_published"`
}

// GetFesArchiveDataResponse: archive_url, enquetes and
// camera_focus_character_id are EmitDefaultValue = False (left out when
// empty), as on the official server.
type GetFesArchiveDataResponse struct {
	Timelines              []json.RawMessage                        `json:"timelines"`
	GiftPtRankings         []LiveGiftPtRankingsGiftPtRankingsInner  `json:"gift_pt_rankings"`
	LiveLocationID         int                                      `json:"live_location_id"`
	CostumeIDs             []int                                    `json:"costume_ids"`
	LiveTimelineIDs        []int                                    `json:"live_timeline_ids"` // v1.11.0
	TimelineIDs            []int64                                  `json:"timeline_ids"`
	ArchiveURL             *string                                  `json:"archive_url,omitempty"`
	VideoURL               *string                                  `json:"video_url"`
	Chapters               []ArchiveFesliveChapter                  `json:"chapters"`
	HasExtraAdmission      bool                                     `json:"has_extra_admission"`
	CurrentPlayTimeSecond  int                                      `json:"current_play_time_second"`
	TotalPlayTimeSecond    int                                      `json:"total_play_time_second"`
	UnixtimeLiveRecStarted int64                                    `json:"unixtime_live_rec_started"`
	LiveStartTime          string                                   `json:"live_start_time"`
	Title                  *string                                  `json:"title"`
	Description            *string                                  `json:"description"`
	ContentCode            int                                      `json:"content_code"`
	ViewerCount            int                                      `json:"viewer_count"`
	UserIconPartsInfo      string                                   `json:"user_icon_parts_info"`
	UserGiftPt             int                                      `json:"user_gift_pt"`
	UserGiftPtRanking      int                                      `json:"user_gift_pt_ranking"`
	TotalGiftPt            *string                                  `json:"total_gift_pt"`
	CharacterIDs           []int                                    `json:"character_ids"` // v1.11.0
	Characters             []LiveArchiveCharacter                   `json:"characters"`
	Enquetes               []GetFesArchiveDataResponseAllOfEnquetes `json:"enquetes,omitempty"`
	CameraFocusCharacterID int                                      `json:"camera_focus_character_id,omitempty"`
	SelectableCameraTypes  []enums.LiveCameraType                   `json:"selectable_camera_types"`
	CurrentCameraType      enums.LiveCameraType                     `json:"current_camera_type"`
	TicketRank             enums.LiveTicketRank                     `json:"ticket_rank"`
}

// GetFesTimelineDataRequest asks for the timelines of a second of a Fes×LIVE
// archive: timeline_unixtime is the recording start plus play_time_second.
type GetFesTimelineDataRequest struct {
	ArchivesID       string `json:"archives_id"`
	PlayTimeSecond   int64  `json:"play_time_second"`
	TimelineUnixtime int64  `json:"timeline_unixtime"`
}

// GetFesTimelineDataResponse: timelines, like those of the archive data
// responses, are LiveTimeline entries kept as the official server sent
// them.
type GetFesTimelineDataResponse struct {
	Timelines       []json.RawMessage `json:"timelines"`
	PollingInterval int               `json:"polling_interval"`
}

type SetFesCameraResponse struct {
	CameraType       *enums.LiveCameraType `json:"camera_type"`
	FocusCharacterID int                   `json:"focus_character_id"`
}

// Cheer ranking target periods and my_rank_status values.
const (
	CheerPeriodCurrent       = "current"
	CheerPeriodPrevious      = "previous"
	CheerRankRanked          = "ranked"
	CheerRankOutOfRank       = "out_of_rank"
	CheerRankNotParticipated = "not_participated"
)

type ArchiveGetRankingListRequest struct {
	TargetPeriod string `json:"target_period"`
	MemberID     int    `json:"member_id"`
}

type ArchiveCheerRewardData struct {
	CheerRewardDatasID int64          `json:"cheer_reward_datas_id"`
	ItemType           enums.ItemType `json:"item_type"`
	ItemID             int            `json:"item_id"`
	Num                int            `json:"num"`
}

type ArchiveCheerReward struct {
	CheerRewardsID int64                    `json:"cheer_rewards_id"`
	MinTargetNum   int                      `json:"min_target_num"`
	MaxTargetNum   int                      `json:"max_target_num"`
	RewardDatas    []ArchiveCheerRewardData `json:"reward_datas"`
}

type ArchiveCheerRanking struct {
	Rank          int    `json:"rank"`
	PlayerID      string `json:"player_id"`
	PlayerName    string `json:"player_name"`
	IconPartsInfo string `json:"icon_parts_info"`
	CheerPoint    int64  `json:"cheer_point"`
	IsMutePlayer  bool   `json:"is_mute_player"`
}

// ArchiveGetRankingListResponse: fields in the order the official server
// sends them; the times are yyyy-MM-dd'T'HH:mm:ss'Z' or null.
type ArchiveGetRankingListResponse struct {
	Status           int                   `json:"status"`
	RankingStartTime *string               `json:"ranking_start_time"`
	RankingEndTime   *string               `json:"ranking_end_time"`
	MyRankStatus     string                `json:"my_rank_status"`
	MyRank           int                   `json:"my_rank"`
	CheerPoint       int64                 `json:"cheer_point"`
	CheerRewards     []ArchiveCheerReward  `json:"cheer_rewards"`
	CheerRankings    []ArchiveCheerRanking `json:"cheer_rankings"`
}

type GetSeasonListResponseSeasonListInner struct {
	SeasonID     int   `json:"season_id"`
	ArchiveCount int64 `json:"archive_count"`
	IsWatched    bool  `json:"is_watched"`
}

type GetSeasonListResponse struct {
	SeasonList []GetSeasonListResponseSeasonListInner `json:"season_list"`
}

type Channel struct {
	LiveChannelsID int    `json:"live_channels_id"`
	Name           string `json:"name"`
	IsFavorite     bool   `json:"is_favorite"`
	IsWatched      bool   `json:"is_watched"`
}

type GetChannelListResponse struct {
	ChannelList []Channel `json:"channel_list"`
}

// LiveChannelRequest is the body of get_channel_movie_list,
// set_recommend_channel and set_cancel_recommend_channel.
type LiveChannelRequest struct {
	LiveChannelsID int `json:"live_channels_id"`
}

type SetPurchaseTicketRequest struct {
	FesliveArchivesID string `json:"feslive_archives_id"`
	ShopItemID        int    `json:"shop_item_id"`
}

type ArchiveWithliveGiftRequest struct {
	LiveID string `json:"live_id"`
}

type ArchiveWithliveStarsPostRequest struct {
	PresentBoxID string `json:"present_box_id"`
	SetStarJSON  string `json:"set_star_json"`
}
