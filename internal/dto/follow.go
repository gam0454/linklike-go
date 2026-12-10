package dto

import (
	"time"

	"link-like-lovelive/internal/enums"
)

type FollowLiveChatGroupListResponse struct {
	GroupX []string `json:"group_x"`
	GroupY []string `json:"group_y"`
}

type FollowSetFriendCardRequest struct {
	SchoolIdolStageCardID string `json:"school_idol_stage_card_id"`
	RhythmGameCardID      string `json:"rhythm_game_card_id"`
}

type FollowSetFriendCardResponse struct {
	Result bool `json:"result"`
}

type FollowGetFollowerListRequest struct {
	OrderType enums.FollowOrderType `json:"order_type"`
	DescOrder *bool                 `json:"desc_order"`
	Limit     int                   `json:"limit"`
	Offset    int                   `json:"offset"`
}

type FollowGetFollowerListResponse struct {
	FollowerInfoList []FollowInfo `json:"follower_info_list"`
	MaxFollowerCount int64        `json:"max_follower_count"`
}

type FollowGetListResponse struct {
	FollowInfoList []FollowInfo `json:"follow_info_list"`
	MaxFollowCount int64        `json:"max_follow_count"`
}

type FollowRecommendListResponse struct {
	RecommendInfoList []FollowInfo `json:"recommend_info_list"`
	MaxRecommendCount int64        `json:"max_recommend_count"`
}

type FollowInfo struct {
	PlayerID             string                           `json:"player_id"`
	Name                 string                           `json:"name"`
	FanLevel             int64                            `json:"fan_level"`
	Comment              string                           `json:"comment"`
	ProfileIconPartsInfo string                           `json:"profile_icon_parts_info"`
	LastLoginDateTime    time.Time                        `json:"last_login_date_time"`
	FriendCardInfo       []ProfileInfoFriendCardInfoInner `json:"friend_card_info"`
	FollowStatus         enums.ProfileFollowStatus        `json:"follow_status"`
	FollowerStatus       enums.ProfileFollowerStatus      `json:"follower_status"`
}

type FollowSearchIdRequest struct {
	PlayerID string `json:"player_id"`
}

type FollowSearchIdResponse struct {
	ResultCode enums.FollowSearchIDResult `json:"resultCode"`
}

type FollowSetFollowRequest struct {
	FollowType enums.FollowType `json:"follow_type"`
	PlayerID   string           `json:"player_id"`
}

type FollowSetFollowResponse struct {
	ResultCode enums.FollowSetFollowResult `json:"resultCode"`
}
