package dto

import (
	"time"

	"link-like-lovelive/internal/enums"
)

type CircleInfo struct {
	SearchGuildKey        string                      `json:"search_guild_key"`
	GuildID               string                      `json:"guild_id"`
	GuildName             string                      `json:"guild_name"`
	LeaderPlayerID        string                      `json:"leader_player_id"`
	GuildRank             enums.GuildRank             `json:"guild_rank"`
	GuildPolicyAction     enums.GuildPolicyAction     `json:"guild_policy_action"`
	GuildPolicyRecruiting enums.GuildPolicyRecruiting `json:"guild_policy_recruiting"`
	GuildComment          string                      `json:"guild_comment"`
	GuildMemberNum        int64                       `json:"guild_member_num"`
	GuildIconPartsInfo    string                      `json:"guild_icon_parts_info"`
	DChatRoomsID          string                      `json:"d_chat_rooms_id"`
	FesliveRankMessage    string                      `json:"feslive_rank_message"`
	DGuildInvitationsID   string                      `json:"d_guild_invitations_id"`
	CircleInvitationsID   string                      `json:"circle_invitations_id"`
	CircleRankingInfo     CircleRankingInfo           `json:"circle_ranking_info"`
	IsJoinGuildRanking    bool                        `json:"is_join_guild_ranking"`
}

type CircleMember struct {
	PlayerID             string             `json:"player_id"`
	PlayerName           string             `json:"player_name"`
	PlayerLevel          int64              `json:"player_level"`
	UserType             enums.UserType     `json:"user_type"`
	PositionType         enums.PositionType `json:"position_type"`
	ProfileCardPartsInfo string             `json:"profile_card_parts_info"`
	ProfileIconPartsInfo string             `json:"profile_icon_parts_info"`
	LastLoginDateTime    time.Time          `json:"last_login_date_time"`
	IsVoiceChatBan       bool               `json:"is_voice_chat_ban"`
	IsMutePlayer         bool               `json:"is_mute_player"`
}

type CircleRankingInfo struct {
	Name              string          `json:"name"`
	Rank              int             `json:"rank"`
	Month             int64           `json:"month"`
	Point             int64           `json:"point"`
	MemberRankingList []MemberRanking `json:"member_ranking_list"`
}

type MemberRanking struct {
	PlayerID             string         `json:"player_id"`
	PlayerName           string         `json:"player_name"`
	UserType             enums.UserType `json:"user_type"`
	ProfileIconPartsInfo string         `json:"profile_icon_parts_info"`
	Rank                 int            `json:"rank"`
	Point                int64          `json:"point"`
	IsMutePlayer         bool           `json:"is_mute_player"`
}

type CircleChatLogList struct {
	DChatDatasID string         `json:"d_chat_datas_id"`
	ChatType     enums.ChatType `json:"chat_type"`
	PlayerID     string         `json:"player_id"`
	Comment      string         `json:"comment"`
	OrderID      int64          `json:"order_id"`
	CreateTime   *time.Time     `json:"create_time"`
}

type CommenterInfoList struct {
	PlayerID             string         `json:"player_id"`
	PlayerName           string         `json:"player_name"`
	UserType             enums.UserType `json:"user_type"`
	ProfileIconPartsInfo string         `json:"profile_icon_parts_info"`
	IsMutePlayer         bool           `json:"is_mute_player"`
}

type CircleGetChatLogListResponse struct {
	CircleChatLogList []CircleChatLogList `json:"circle_chat_log_list"`
	CommenterInfoList []CommenterInfoList `json:"commenter_info_list"`
	PollingInterval   int64               `json:"polling_interval"`
	LatestChatOrderID int64               `json:"latest_chat_order_id"`
}

// CircleKeyRequest is the body of get_detail, get_info,
// get_invite_and_join_info and set_join.
type CircleKeyRequest struct {
	SearchGuildKey string `json:"search_guild_key"`
}

type CircleGetDetailResponse struct {
	CircleInfo        CircleInfo        `json:"circle_info"`
	CircleMemberList  []CircleMember    `json:"circle_member_list"`
	CircleRankingInfo CircleRankingInfo `json:"circle_ranking_info"`
}

type CircleGetInfoResponse struct {
	CircleInfo CircleInfo `json:"circle_info"`
}

type InviteJoinInfo struct {
	DGuildInvitationsID  string         `json:"d_guild_invitations_id"`
	PlayerID             string         `json:"player_id"`
	PlayerName           string         `json:"player_name"`
	PlayerLevel          int64          `json:"player_level"`
	UserType             enums.UserType `json:"user_type"`
	ProfileCardPartsInfo string         `json:"profile_card_parts_info"`
	ProfileIconPartsInfo string         `json:"profile_icon_parts_info"`
	LastLoginDateTime    time.Time      `json:"last_login_date_time"`
	CreateTime           *time.Time     `json:"create_time"`
	IsMutePlayer         bool           `json:"is_mute_player"`
}

type CircleGetInviteAndJoinInfoResponse struct {
	InviteInfoList []InviteJoinInfo `json:"invite_info_list"`
	JoinInfoList   []InviteJoinInfo `json:"join_info_list"`
}

type InvitationsInfo struct {
	DGuildInvitationsID   string                      `json:"d_guild_invitations_id"`
	SearchGuildKey        string                      `json:"search_guild_key"`
	GuildName             string                      `json:"guild_name"`
	GuildRank             enums.GuildRank             `json:"guild_rank"`
	GuildPolicyAction     enums.GuildPolicyAction     `json:"guild_policy_action"`
	GuildPolicyRecruiting enums.GuildPolicyRecruiting `json:"guild_policy_recruiting"`
	GuildMemberNum        int64                       `json:"guild_member_num"`
	GuildIconPartsInfo    string                      `json:"guild_icon_parts_info"`
}

type CircleGetInviteListResponse struct {
	InvitationsList []InvitationsInfo `json:"invitations_list"`
}

type CircleGetListRequest struct {
	SearchConditions string `json:"search_conditions"`
}

// CircleSearchConditions is the JSON in CircleGetListRequest's
// search_conditions (the client's CircleGetListSearchCondition*): every
// field may be left out.
type CircleSearchConditions struct {
	GuildName             string `json:"guild_name"`
	GuildMemberNum        int    `json:"guild_member_num"`
	GuildPolicyAction     int    `json:"guild_policy_action"`
	GuildPolicyRecruiting int    `json:"guild_policy_recruiting"`
	PageNum               int64  `json:"page_num"`
}

type CircleGetListResponse struct {
	CircleInfoList []CircleInfo `json:"circle_info_list"`
	PageNum        int64        `json:"page_num"`
	TotalPage      int64        `json:"total_page"`
}

// CircleResultResponse is the {result} body of the circle set_* calls.
type CircleResultResponse struct {
	Result bool `json:"result"`
}

// CircleInvitationRequest is the body of set_approve_invite,
// set_approve_join, set_cancel_invite, set_cancel_join,
// set_reject_invite and set_reject_join.
type CircleInvitationRequest struct {
	DGuildInvitationsID string `json:"d_guild_invitations_id"`
}

// CirclePlayerRequest is the body of set_dismissal, set_expulsion,
// set_invite and set_transfer_leader.
type CirclePlayerRequest struct {
	PlayerID string `json:"player_id"`
}

type CircleSetChatMessageRequest struct {
	GuildChatInfo string `json:"guild_chat_info"`
}

// CircleChatMessage is the JSON in guild_chat_info (the client's
// CircleSetChatMessage).
type CircleChatMessage struct {
	DChatRoomsID string `json:"d_chat_rooms_id"`
	ChatComment  string `json:"chat_comment"`
}

type CircleSetChatMessageResponse struct {
	ChatComment string `json:"chat_comment"`
}

type CircleSetCreateRequest struct {
	GuildSetting string `json:"guild_setting"`
}

// CircleGuildSetting is the JSON in guild_setting (the client's
// CircleGuildSetting).
type CircleGuildSetting struct {
	GuildName             string `json:"guild_name"`
	GuildComment          string `json:"guild_comment"`
	GuildPolicyAction     int    `json:"guild_policy_action"`
	GuildPolicyRecruiting int    `json:"guild_policy_recruiting"`
	GuildIconPartsInfo    string `json:"guild_icon_parts_info"`
}

type CircleSetCreateResponse struct {
	CircleInfo CircleInfo `json:"circle_info"`
}

type CircleSetDonationRequest struct {
	DonationItemInfo string `json:"donation_item_info"`
}

// CircleDonation is the JSON in donation_item_info (the client's
// CircleSetDonation).
type CircleDonation struct {
	DChatDatasID string `json:"d_chat_datas_id"`
	ItemNum      int    `json:"item_num"`
}

type CircleSetItemRequestRequest struct {
	RequestItemInfo string `json:"request_item_info"`
}

// CircleItemRequest is the JSON in request_item_info (the client's
// CircleSetItemRequest).
type CircleItemRequest struct {
	DChatRoomsID string `json:"d_chat_rooms_id"`
	MItemsID     int    `json:"m_items_id"`
	ItemNum      int    `json:"item_num"`
}

type CircleSetPositionRequest struct {
	PositionType enums.PositionType `json:"position_type"`
	PlayerID     string             `json:"player_id"`
}

type CircleSetSettingRequest struct {
	SearchGuildKey string `json:"search_guild_key"`
	GuildSetting   string `json:"guild_setting"`
}

type ItemRequestResult struct {
	ItemID int   `json:"item_id"`
	Num    int64 `json:"num"`
}

type CircleTopGetInfoResponse struct {
	CircleInfo        CircleInfo        `json:"circle_info"`
	CircleMemberList  []CircleMember    `json:"circle_member_list"`
	CircleRankingInfo CircleRankingInfo `json:"circle_ranking_info"`
	ItemRequestResult ItemRequestResult `json:"item_request_result"`
	EmojiList         []int             `json:"emoji_list"`
	MembershipList    []int             `json:"membership_list"`
}
