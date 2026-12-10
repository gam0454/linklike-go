package service

import (
	"cmp"
	"errors"
	"fmt"
	"slices"
	"time"

	"link-like-lovelive/internal/dto"
	"link-like-lovelive/internal/enums"
	"link-like-lovelive/internal/userdata"
	"link-like-lovelive/internal/util"
)

// Friend limits. The friend limit is the profile's friend_max_num.
const (
	friendMaxCount           = profileFriendMaxNum
	friendWaitingMaxCount    = 30
	friendRequestingMaxCount = 30
	friendSearchNum          = 20
)

type FriendService struct {
	users    userdata.Store
	profiles *ProfileService
}

func NewFriendService(users userdata.Store, profiles *ProfileService) *FriendService {
	return &FriendService{users: users, profiles: profiles}
}

// friendRequestStatus is how u stands with target as friends.
func friendRequestStatus(users userdata.Store, u, target *userdata.User) (enums.ProfileFriendRequestStatus, error) {
	if u.ID == target.ID {
		return enums.FriendRequestStatusNotRequested, nil
	}
	st, err := users.FriendState(u.ID, target.ID)
	switch st {
	case userdata.FriendStateFriend:
		return enums.FriendRequestStatusAlreadyFriend, err
	case userdata.FriendStateRequested:
		return enums.FriendRequestStatusRequestedInProgress, err
	case userdata.FriendStateWaiting:
		return enums.FriendRequestStatusApprovalWaiting, err
	}
	return enums.FriendRequestStatusRequestable, err
}

// lastLogin is the last_login string of the friend screens.
func lastLogin(t time.Time) string { return t.UTC().Format(time.RFC3339Nano) }

// friendInfo describes player p to u; friendID is their friendship's id.
func (s *FriendService) friendInfo(u, p *userdata.User, friendID string) (dto.FriendInfo, error) {
	sum, err := s.profiles.summary(p, false)
	if err != nil {
		return dto.FriendInfo{}, err
	}
	n, err := s.users.FriendCount(p.ID)
	if err != nil {
		return dto.FriendInfo{}, err
	}
	status, err := friendRequestStatus(s.users, u, p)
	if err != nil {
		return dto.FriendInfo{}, err
	}
	return dto.FriendInfo{
		DFriendsID:           friendID,
		PlayerID:             p.PlayerID,
		Name:                 p.Name,
		PlayerLevel:          sum.FanLevel,
		UserType:             enums.UserTypeRegisterd,
		Comment:              p.Comment,
		ProfileIconPartsInfo: sum.IconParts,
		LastLogin:            lastLogin(p.LastLoginAt),
		FriendNum:            int64(n),
		FriendRequestStatus:  status,
	}, nil
}

func (s *FriendService) friendInfos(u *userdata.User, players []userdata.User) ([]dto.FriendInfo, error) {
	out := make([]dto.FriendInfo, 0, len(players))
	for i := range players {
		info, err := s.friendInfo(u, &players[i], "")
		if err != nil {
			return nil, err
		}
		out = append(out, info)
	}
	return out, nil
}

// GetList is friend/get_list: u's friends sorted by req.OrderType (ties in
// the order they became friends), descending unless req.DescOrder is false.
func (s *FriendService) GetList(u *userdata.User, req *dto.FriendGetListRequest) (dto.FriendGetListResponse, error) {
	if !req.OrderType.Valid() {
		return dto.FriendGetListResponse{}, fmt.Errorf("friend/get_list: order type %d: %w", req.OrderType, ErrBadRequest)
	}
	links, err := s.users.Friends(u.ID)
	if err != nil {
		return dto.FriendGetListResponse{}, err
	}
	type row struct {
		info dto.FriendInfo
		key  int64
	}
	rows := make([]row, 0, len(links))
	for i := range links {
		l := &links[i]
		info, err := s.friendInfo(u, &l.User, l.ID)
		if err != nil {
			return dto.FriendGetListResponse{}, err
		}
		key := l.At.UnixMilli()
		switch req.OrderType {
		case enums.FriendOrderTypeLogin:
			key = l.User.LastLoginAt.UnixMilli()
		case enums.FriendOrderTypePlayerLank:
			key = info.PlayerLevel
		}
		rows = append(rows, row{info, key})
	}
	desc := req.DescOrder == nil || *req.DescOrder
	slices.SortStableFunc(rows, func(a, b row) int {
		if desc {
			return cmp.Compare(b.key, a.key)
		}
		return cmp.Compare(a.key, b.key)
	})
	list := make([]dto.FriendInfo, len(rows))
	for i, r := range rows {
		list[i] = r.info
	}
	return dto.FriendGetListResponse{FriendInfoList: list, MaxFriendCount: friendMaxCount}, nil
}

// GetRequestList is friend/get_request_list: the friend requests to u
// (waiting) and from u (requesting), oldest first.
func (s *FriendService) GetRequestList(u *userdata.User) (dto.FriendGetRequestListResponse, error) {
	waiting, requesting, err := s.users.FriendRequests(u.ID)
	if err != nil {
		return dto.FriendGetRequestListResponse{}, err
	}
	data := &dto.FriendRequestInfoList{}
	if data.WaitingList, err = s.requestInfos(waiting); err != nil {
		return dto.FriendGetRequestListResponse{}, err
	}
	if data.RequestingList, err = s.requestInfos(requesting); err != nil {
		return dto.FriendGetRequestListResponse{}, err
	}
	return dto.FriendGetRequestListResponse{
		FriendRequestInfoData:    data,
		MaxFriendWaitingCount:    friendWaitingMaxCount,
		MaxFriendRequestingCount: friendRequestingMaxCount,
	}, nil
}

func (s *FriendService) requestInfos(links []userdata.Link) ([]dto.FriendRequestInfo, error) {
	out := make([]dto.FriendRequestInfo, 0, len(links))
	for i := range links {
		l := &links[i]
		sum, err := s.profiles.summary(&l.User, false)
		if err != nil {
			return nil, err
		}
		out = append(out, dto.FriendRequestInfo{
			DFriendRequestsID:    l.ID,
			PlayerID:             l.User.PlayerID,
			Name:                 l.User.Name,
			PlayerLevel:          sum.FanLevel,
			Comment:              l.User.Comment,
			ProfileIconPartsInfo: sum.IconParts,
			LastLogin:            lastLogin(l.User.LastLoginAt),
		})
	}
	return out, nil
}

// SearchName is friend/search_name: players whose name contains req.Name,
// the latest login first.
func (s *FriendService) SearchName(u *userdata.User, req *dto.FriendSearchNameRequest) (dto.FriendSearchNameResponse, error) {
	if req.Name == "" {
		return dto.FriendSearchNameResponse{FriendInfoList: []dto.FriendInfo{}}, nil
	}
	players, err := s.users.UsersByName(req.Name, u.ID, friendSearchNum)
	if err != nil {
		return dto.FriendSearchNameResponse{}, err
	}
	list, err := s.friendInfos(u, players)
	return dto.FriendSearchNameResponse{FriendInfoList: list}, err
}

// SearchPlayerID is friend/search_player_id: the player req.PlayerID.
func (s *FriendService) SearchPlayerID(u *userdata.User, req *dto.FriendSearchPlayerIdRequest) (dto.FriendSearchPlayerIdResponse, error) {
	p, err := s.profiles.userByPlayerID("friend/search_player_id", req.PlayerID)
	if err != nil {
		return dto.FriendSearchPlayerIdResponse{}, err
	}
	info, err := s.friendInfo(u, p, "")
	return dto.FriendSearchPlayerIdResponse{FriendInfo: info}, err
}

// SearchRecommend is friend/search_recommend: the players who logged in
// last that u could send a friend request to.
func (s *FriendService) SearchRecommend(u *userdata.User) (dto.FriendSearchRecommendResponse, error) {
	recent, err := s.users.RecentUsers(u.ID, friendSearchNum+friendMaxCount+friendRequestingMaxCount+friendWaitingMaxCount)
	if err != nil {
		return dto.FriendSearchRecommendResponse{}, err
	}
	var picked []userdata.User
	for _, p := range recent {
		if len(picked) == friendSearchNum {
			break
		}
		st, err := s.users.FriendState(u.ID, p.ID)
		if err != nil {
			return dto.FriendSearchRecommendResponse{}, err
		}
		muted, err := mutedEitherWay(s.users, u.ID, p.ID)
		if err != nil {
			return dto.FriendSearchRecommendResponse{}, err
		}
		if st == userdata.FriendStateNone && !muted {
			picked = append(picked, p)
		}
	}
	list, err := s.friendInfos(u, picked)
	return dto.FriendSearchRecommendResponse{FriendInfoList: list}, err
}

// full tells whether a player with these numbers can take no more friends.
func (s *FriendService) full(userID int64) (bool, error) {
	n, err := s.users.FriendCount(userID)
	return n >= friendMaxCount, err
}

// SetRequest is friend/set_request: u asks req.PlayerID to be friends. If
// they already asked u, the two become friends. Result false when either is
// full or too many requests are open.
func (s *FriendService) SetRequest(u *userdata.User, req *dto.FriendSetRequestRequest) (dto.FriendSetCommonResponse, error) {
	target, err := s.profiles.otherPlayer("friend/set_request", u, req.PlayerID)
	if err != nil {
		return dto.FriendSetCommonResponse{}, err
	}
	st, err := s.users.FriendState(u.ID, target.ID)
	if err != nil {
		return dto.FriendSetCommonResponse{}, err
	}
	switch st {
	case userdata.FriendStateFriend, userdata.FriendStateRequested:
		return dto.FriendSetCommonResponse{Result: true}, nil
	case userdata.FriendStateWaiting:
		waiting, _, err := s.users.FriendRequests(u.ID)
		if err != nil {
			return dto.FriendSetCommonResponse{}, err
		}
		for _, w := range waiting {
			if w.User.ID == target.ID {
				return s.approve(u, w.ID)
			}
		}
	}
	if muted, err := mutedEitherWay(s.users, u.ID, target.ID); err != nil || muted {
		return dto.FriendSetCommonResponse{}, err
	}
	for _, id := range []int64{u.ID, target.ID} {
		if full, err := s.full(id); err != nil || full {
			return dto.FriendSetCommonResponse{}, err
		}
	}
	_, requesting, err := s.users.FriendRequests(u.ID)
	if err != nil {
		return dto.FriendSetCommonResponse{}, err
	}
	waiting, _, err := s.users.FriendRequests(target.ID)
	if err != nil || len(requesting) >= friendRequestingMaxCount || len(waiting) >= friendWaitingMaxCount {
		return dto.FriendSetCommonResponse{}, err
	}
	if err := s.users.AddFriendRequest(util.NewUUID(), u.ID, target.ID); err != nil {
		return dto.FriendSetCommonResponse{}, err
	}
	return dto.FriendSetCommonResponse{Result: true}, nil
}

// approve accepts request id to u. Result false when either player is full.
func (s *FriendService) approve(u *userdata.User, id string) (dto.FriendSetCommonResponse, error) {
	from, to, err := s.users.FriendRequest(id)
	if errors.Is(err, userdata.ErrNotFound) || (err == nil && to != u.ID) {
		return dto.FriendSetCommonResponse{}, fmt.Errorf("friend request %q is not to player %s: %w", id, u.PlayerID, ErrBadRequest)
	}
	if err != nil {
		return dto.FriendSetCommonResponse{}, err
	}
	for _, id := range []int64{from, to} {
		if full, err := s.full(id); err != nil || full {
			return dto.FriendSetCommonResponse{}, err
		}
	}
	if err := s.users.ApproveFriendRequest(id, util.NewUUID()); err != nil {
		return dto.FriendSetCommonResponse{}, err
	}
	return dto.FriendSetCommonResponse{Result: true}, nil
}

// SetApprovalRequest is friend/set_approval_request.
func (s *FriendService) SetApprovalRequest(u *userdata.User, req *dto.FriendSetApprovalRequestRequest) (dto.FriendSetCommonResponse, error) {
	return s.approve(u, req.DFriendRequestsID)
}

// SetApprovalRequestAll is friend/set_approval_request_all: accepts the
// listed requests in order until a player is full (result false).
func (s *FriendService) SetApprovalRequestAll(u *userdata.User, req *dto.FriendSetApprovalRequestAllRequest) (dto.FriendSetCommonResponse, error) {
	for _, id := range req.DFriendRequestsIDList {
		if r, err := s.approve(u, id); err != nil || !r.Result {
			return r, err
		}
	}
	return dto.FriendSetCommonResponse{Result: true}, nil
}

// dropRequests deletes the listed requests, each of which must be to u
// (incoming) or from u.
func (s *FriendService) dropRequests(u *userdata.User, ids []string, incoming bool) (dto.FriendSetCommonResponse, error) {
	for _, id := range ids {
		from, to, err := s.users.FriendRequest(id)
		if errors.Is(err, userdata.ErrNotFound) {
			continue // already approved, refused or cancelled
		}
		if err != nil {
			return dto.FriendSetCommonResponse{}, err
		}
		if (incoming && to != u.ID) || (!incoming && from != u.ID) {
			return dto.FriendSetCommonResponse{}, fmt.Errorf("friend request %q is not player %s's: %w", id, u.PlayerID, ErrBadRequest)
		}
		if err := s.users.DeleteFriendRequest(id); err != nil {
			return dto.FriendSetCommonResponse{}, err
		}
	}
	return dto.FriendSetCommonResponse{Result: true}, nil
}

// SetRefuseRequestAll is friend/set_refuse_request_all: refuses the listed
// requests to u.
func (s *FriendService) SetRefuseRequestAll(u *userdata.User, req *dto.FriendSetRefuseRequestAllRequest) (dto.FriendSetCommonResponse, error) {
	return s.dropRequests(u, req.DFriendRequestsIDList, true)
}

// SetRequestCancel is friend/set_request_cancel: withdraws the listed
// requests from u.
func (s *FriendService) SetRequestCancel(u *userdata.User, req *dto.FriendSetRequestCancelRequest) (dto.FriendSetCommonResponse, error) {
	return s.dropRequests(u, req.DFriendRequestsIDList, false)
}

// SetBreakOff is friend/set_break_off: u and req.PlayerID stop being
// friends.
func (s *FriendService) SetBreakOff(u *userdata.User, req *dto.FriendSetBreakOffRequest) (dto.FriendSetCommonResponse, error) {
	target, err := s.profiles.otherPlayer("friend/set_break_off", u, req.PlayerID)
	if err != nil {
		return dto.FriendSetCommonResponse{}, err
	}
	err = s.users.BreakOffFriend(u.ID, target.ID)
	if errors.Is(err, userdata.ErrNotFound) {
		return dto.FriendSetCommonResponse{}, fmt.Errorf("players %s and %s are not friends: %w", u.PlayerID, target.PlayerID, ErrBadRequest)
	}
	return dto.FriendSetCommonResponse{Result: err == nil}, err
}

// UpdateRequestViewHistory is friend/update_request_view_history: the
// client saw its friend requests. The "already read" header flag is not
// tracked, so there is nothing to record.
func (s *FriendService) UpdateRequestViewHistory(u *userdata.User) (*dto.Empty, error) {
	return nil, nil
}
