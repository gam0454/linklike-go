package dto

import (
	"time"

	"link-like-lovelive/internal/enums"
)

// Shapes from the client's ProfileGetInfoRequest/Response (dump.cs).

type ProfileGetInfoRequest struct {
	PlayerID string `json:"player_id"`
}

type ProfileGetInfoResponse struct {
	ProfileInfo         ProfileInfo                      `json:"profile_info"`
	IsOwn               bool                             `json:"is_own"`
	IsMute              bool                             `json:"is_mute"`
	IsReport            bool                             `json:"is_report"`
	FriendRequestStatus enums.ProfileFriendRequestStatus `json:"friend_request_status"`
	CircleInviteStatus  enums.ProfileCircleInviteStatus  `json:"circle_invite_status"`
	FollowStatus        enums.ProfileFollowStatus        `json:"follow_status"`
}

// ProfileInfo is also the profile_info of home/get_home.
type ProfileInfo struct {
	PlayerName                      string                           `json:"player_name"`
	UserType                        enums.UserType                   `json:"user_type"`
	ProfileIconPartsInfo            string                           `json:"profile_icon_parts_info"`
	ProfileCardPartsInfo            string                           `json:"profile_card_parts_info"`
	FanLevel                        int64                            `json:"fan_level"`
	Birthday                        time.Time                        `json:"birthday"`
	IsBirthdayChangeable            bool                             `json:"is_birthday_changeable"`
	EntryTime                       time.Time                        `json:"entry_time"`
	PlayerID                        string                           `json:"player_id"`
	Comment                         string                           `json:"comment"`
	LastLoginDate                   time.Time                        `json:"last_login_date"`
	SearchGuildKey                  string                           `json:"search_guild_key"`
	GuildName                       string                           `json:"guild_name"`
	StickerNum                      int64                            `json:"sticker_num"`
	CardNum                         int64                            `json:"card_num"`
	DreamStyleNum                   int64                            `json:"dream_style_num"`
	FriendNum                       int64                            `json:"friend_num"`
	FriendMaxNum                    int64                            `json:"friend_max_num"`
	MusicNum                        int64                            `json:"music_num"`
	MusicMaxNum                     int64                            `json:"music_max_num"`
	StandardLiveClearNum            int64                            `json:"standard_live_clear_num"`
	StandardLiveTopClearNum         int64                            `json:"standard_live_top_clear_num"`
	StandardLiveMaxNum              int64                            `json:"standard_live_max_num"`
	StandardLiveStarTotalNum        int64                            `json:"standard_live_star_total_num"`
	GradeLiveClearNum               int64                            `json:"grade_live_clear_num"`
	GradeLiveSeriesTopClearRankList []GradeLiveSeriesTopClearRank    `json:"grade_live_series_top_clear_rank_list"`
	GradeLiveTopClearNum            int64                            `json:"grade_live_top_clear_num"`
	GradeLiveMaxNum                 int64                            `json:"grade_live_max_num"`
	FanLevelList                    []FanLevelInfo                   `json:"fan_level_list"`
	FriendCardInfo                  []ProfileInfoFriendCardInfoInner `json:"friend_card_info"`
}

type GradeLiveSeriesTopClearRank struct {
	MGradeQuestSeriesID string `json:"m_grade_quest_series_id"`
	TopClearRank        int64  `json:"top_clear_rank"`
}

type FanLevelInfo struct {
	CharacterID     int   `json:"character_id"`
	DSeasonFanLevel int64 `json:"d_season_fan_level"`
	MemberFanLevel  int64 `json:"member_fan_level"`
}

type ProfileInfoFriendCardInfoInner struct {
	CardType     *enums.FollowCardType `json:"card_type"`
	UserCardInfo UserCardData          `json:"user_card_info"`
}

// profile/get_my_design_card_list takes no body.
type ProfileGetMyDesignCardListResponse struct {
	MyDesignList []MyDesignInfo `json:"my_design_list"`
}

// profile/get_my_design_icon_list takes no body.
type ProfileGetMyDesignIconListResponse struct {
	MyDesignList []MyDesignInfo `json:"my_design_list"`
}

type MyDesignInfo struct {
	DProfileMyDesignsID string             `json:"d_profile_my_designs_id"`
	MyDesignType        enums.MyDesignType `json:"my_design_type"`
	MyDesignPartsInfo   string             `json:"my_design_parts_info"`
	MyDesignName        string             `json:"my_design_name"`
	IsSetting           bool               `json:"is_setting"`
}

// ProfileSetMyDesignCardRequest saves a profile-card design: an empty
// d_profile_my_designs_id creates a new one, otherwise that design is
// overwritten.
type ProfileSetMyDesignCardRequest struct {
	DProfileMyDesignsID  string `json:"d_profile_my_designs_id"`
	ProfileCardPartsInfo string `json:"profile_card_parts_info"`
	MyDesignName         string `json:"my_design_name"`
}

type ProfileSetMyDesignCardResponse struct {
	Result bool `json:"result"`
}

// ProfileSetMyDesignIconRequest saves a profile-icon design: an empty
// d_profile_my_designs_id creates a new one, otherwise that design is
// overwritten.
type ProfileSetMyDesignIconRequest struct {
	DProfileMyDesignsID  string `json:"d_profile_my_designs_id"`
	ProfileIconPartsInfo string `json:"profile_icon_parts_info"`
	MyDesignName         string `json:"my_design_name"`
}

type ProfileSetMyDesignIconResponse struct {
	Result bool `json:"result"`
}

type ProfileGetFanLevelInfoRequest struct {
	PlayerID string `json:"player_id"`
}

type ProfileGetFanLevelInfoResponse struct {
	FanLevelInfoList              []ProfileGetFanLevelInfoResponseFanLevelInfoListInner `json:"fan_level_info_list"`
	SeasonID                      int                                                   `json:"season_id"`
	SeasonFanlevelPointStock      int                                                   `json:"season_fanlevel_point_stock"`
	SeasonFanlevelPointStockLimit int                                                   `json:"season_fanlevel_point_stock_limit"`
}

type ProfileGetFanLevelInfoResponseFanLevelInfoListInner struct {
	CharacterID          int                       `json:"character_id"`
	DSeasonFanLevel      int64                     `json:"d_season_fan_level"`
	DSeasonFanExperience int64                     `json:"d_season_fan_experience"`
	MemberFanLevel       int64                     `json:"member_fan_level"`
	MemberFanExperience  int64                     `json:"member_fan_experience"`
	EarnProgressList     []ProfileEarnProgressInfo `json:"earn_progress_list"`
}

type ProfileEarnProgressInfo struct {
	EarnType               enums.FanLevelPointEarnType `json:"earn_type"`
	TotalPoint             int64                       `json:"total_point"`
	SeasonPointHistoryList []ProfileSeasonPointHistory `json:"season_point_history_list"`
}

type ProfileSeasonPointHistory struct {
	SeasonID         int                   `json:"season_id"`
	PointHistoryList []ProfilePointHistory `json:"point_history_list"`
}

type ProfilePointHistory struct {
	Date    time.Time `json:"date"`
	Message string    `json:"message"`
	Point   int64     `json:"point"`
}

type ProfileGetFanLevelRankingRequest struct {
	CharacterID int `json:"character_id"`
}

type ProfileGetFanLevelRankingResponse struct {
	MyRank           int                     `json:"my_rank"`
	MyMemberFanLevel int64                   `json:"my_member_fan_level"`
	Rankings         []MemberFanLevelRanking `json:"rankings"`
}

type MemberFanLevelRanking struct {
	Rank                 int    `json:"rank"`
	PlayerID             string `json:"player_id"`
	PlayerName           string `json:"player_name"`
	ProfileIconPartsInfo string `json:"profile_icon_parts_info"`
	MemberFanLevel       int64  `json:"member_fan_level"`
}

type ProfileSetNameRequest struct {
	Name string `json:"name"`
}

type ProfileSetNameResponse struct {
	Result bool `json:"result"`
}

// ProfileSetCommentRequest omits comment when it is empty
// (EmitDefaultValue = False), which clears the comment.
type ProfileSetCommentRequest struct {
	Comment string `json:"comment"`
}

type ProfileSetCommentResponse struct {
	Result bool `json:"result"`
}

type ProfileDeleteMyDesignRequest struct {
	DProfileMyDesignsID string `json:"d_profile_my_designs_id"`
}

type ProfileDeleteMyDesignResponse struct {
	Result bool `json:"result"`
}

type ProfileGetMuteListResponse struct {
	MuteList []Mute `json:"mute_list"`
}

type Mute struct {
	PlayerID   string `json:"player_id"`
	PlayerName string `json:"player_name"`
}

type ProfileGetMyDesignIconRequest struct {
	DProfileMyDesignsID string `json:"d_profile_my_designs_id"`
}

type ProfileGetMyDesignIconResponse struct {
	ProfileIconPartsInfo string `json:"profile_icon_parts_info"`
}

type ProfileGetProfileCardResponse struct {
	ProfileCardPartsInfo string `json:"profile_card_parts_info"`
}

type ProfileGetProfileIconResponse struct {
	ProfileIconPartsInfo string `json:"profile_icon_parts_info"`
}

type ProfileSetBirthdayRequest struct {
	Birthday FlexTime `json:"birthday"`
}

type ProfileSetBirthdayResponse struct {
	Result bool `json:"result"`
}

type ProfileSetMuteRequest struct {
	PlayerID string `json:"player_id"`
}

type ProfileSetMuteResponse struct {
	Result bool `json:"result"`
}

type ProfileSetMuteCancelRequest struct {
	PlayerID string `json:"player_id"`
}

type ProfileSetMuteCancelResponse struct {
	Result bool `json:"result"`
}

type ProfileSetMyDesignNameRequest struct {
	DProfileMyDesignsID string `json:"d_profile_my_designs_id"`
	MyDesignName        string `json:"my_design_name"`
}

type ProfileSetMyDesignNameResponse struct {
	Result bool `json:"result"`
}

type ProfileSetProfileCardRequest struct {
	DProfileMyDesignsID string `json:"d_profile_my_designs_id"`
}

type ProfileSetProfileCardResponse struct {
	Result bool `json:"result"`
}

type ProfileSetProfileIconRequest struct {
	DProfileMyDesignsID string `json:"d_profile_my_designs_id"`
}

type ProfileSetProfileIconResponse struct {
	Result bool `json:"result"`
}

type ProfileSetReportRequest struct {
	PlayerID   string           `json:"player_id"`
	ReportType enums.ReportType `json:"report_type"`
}

type ProfileSetReportResponse struct {
	Result bool `json:"result"`
}

type ProfileUseFanLevelPointStocksRequest struct {
	UseStockList []UseFanLevelPointStock `json:"use_stock_list"`
}

type UseFanLevelPointStock struct {
	CharactersID int `json:"characters_id"`
	UseStock     int `json:"use_stock"`
}

type ProfileUseFanLevelPointStocksResponse struct {
	SeasonFanLevelInfoList        []SeasonFanLevelInfoList `json:"season_fan_level_info_list"`
	SeasonFanlevelPointStock      int                      `json:"season_fanlevel_point_stock"`
	SeasonFanlevelPointStockLimit int                      `json:"season_fanlevel_point_stock_limit"`
}

type SeasonFanLevelInfoList struct {
	CharactersID         int   `json:"characters_id"`
	DSeasonFanLevel      int64 `json:"d_season_fan_level"`
	DSeasonFanExperience int64 `json:"d_season_fan_experience"`
	Grade                int   `json:"grade"`
}
