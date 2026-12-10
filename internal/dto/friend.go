package dto

import "link-like-lovelive/internal/enums"

type FriendGetListRequest struct {
	DescOrder *bool                 `json:"desc_order"`
	OrderType enums.FriendOrderType `json:"order_type"`
}

type FriendGetListResponse struct {
	FriendInfoList []FriendInfo `json:"friend_info_list"`
	MaxFriendCount int64        `json:"max_friend_count"`
}

type FriendInfo struct {
	DFriendsID           string                           `json:"d_friends_id"`
	PlayerID             string                           `json:"player_id"`
	Name                 string                           `json:"name"`
	PlayerLevel          int64                            `json:"player_level"`
	UserType             enums.UserType                   `json:"user_type"`
	Comment              string                           `json:"comment"`
	ProfileIconPartsInfo string                           `json:"profile_icon_parts_info"`
	LastLogin            string                           `json:"last_login"`
	FriendNum            int64                            `json:"friend_num"`
	FriendRequestStatus  enums.ProfileFriendRequestStatus `json:"friend_request_status"`
}

type FriendGetRequestListResponse struct {
	FriendRequestInfoData    *FriendRequestInfoList `json:"friend_request_info_data,omitempty"`
	MaxFriendWaitingCount    int64                  `json:"max_friend_waiting_count"`
	MaxFriendRequestingCount int64                  `json:"max_friend_requesting_count"`
}

type FriendRequestInfoList struct {
	WaitingList    []FriendRequestInfo `json:"waiting_list"`
	RequestingList []FriendRequestInfo `json:"requesting_list"`
}

type FriendRequestInfo struct {
	DFriendRequestsID    string `json:"d_friend_requests_id"`
	PlayerID             string `json:"player_id"`
	Name                 string `json:"name"`
	PlayerLevel          int64  `json:"player_level"`
	Comment              string `json:"comment"`
	ProfileIconPartsInfo string `json:"profile_icon_parts_info"`
	LastLogin            string `json:"last_login"`
}

type FriendSearchNameRequest struct {
	Name string `json:"name"`
}

type FriendSearchNameResponse struct {
	FriendInfoList []FriendInfo `json:"friend_info_list"`
}

type FriendSearchPlayerIdRequest struct {
	PlayerID string `json:"player_id"`
}

type FriendSearchPlayerIdResponse struct {
	FriendInfo FriendInfo `json:"friend_info"`
}

type FriendSearchRecommendResponse struct {
	FriendInfoList []FriendInfo `json:"friend_info_list"`
}

type FriendSetApprovalRequestRequest struct {
	DFriendRequestsID string `json:"d_friend_requests_id"`
}

type FriendSetApprovalRequestAllRequest struct {
	DFriendRequestsIDList []string `json:"d_friend_requests_id_list"`
}

type FriendSetRefuseRequestAllRequest struct {
	DFriendRequestsIDList []string `json:"d_friend_requests_id_list"`
}

type FriendSetRequestCancelRequest struct {
	DFriendRequestsIDList []string `json:"d_friend_requests_id_list"`
}

type FriendSetRequestRequest struct {
	PlayerID string `json:"player_id"`
}

type FriendSetBreakOffRequest struct {
	PlayerID string `json:"player_id"`
}

type FriendSetCommonResponse struct {
	Result bool `json:"result"`
}
