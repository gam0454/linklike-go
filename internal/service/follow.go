package service

import (
	"cmp"
	"errors"
	"fmt"
	"slices"

	"link-like-lovelive/internal/dto"
	"link-like-lovelive/internal/enums"
	"link-like-lovelive/internal/gamedata"
	"link-like-lovelive/internal/userdata"
)

// Follow limits, as the official server sends them.
const (
	followMaxCount     = 30
	followerMaxCount   = 50
	followRecommendNum = 20
)

type FollowService struct {
	store    *gamedata.Store
	users    userdata.Store
	profiles *ProfileService
}

func NewFollowService(store *gamedata.Store, users userdata.Store, profiles *ProfileService) *FollowService {
	return &FollowService{store: store, users: users, profiles: profiles}
}

// SetFriendCard sets the cards other players borrow from u: one for the
// school idol stage, one for the rhythm game. An empty id leaves that one
// as it is; any other id must be a card u owns.
func (s *FollowService) SetFriendCard(u *userdata.User, req *dto.FollowSetFriendCardRequest) (dto.FollowSetFriendCardResponse, error) {
	cards := make(map[int]int, 2)
	for t, id := range map[enums.FollowCardType]string{
		enums.FollowCardTypeSchoolIdolStage: req.SchoolIdolStageCardID,
		enums.FollowCardTypeRhythmGame:      req.RhythmGameCardID,
	} {
		if id == "" {
			continue
		}
		c, _, err := findOwnedCard(s.store, s.users, u, id)
		if err != nil {
			return dto.FollowSetFriendCardResponse{}, err
		}
		cards[int(t)] = c.CardDatasID
	}
	if err := s.users.SetFriendCards(u.ID, cards); err != nil {
		return dto.FollowSetFriendCardResponse{}, err
	}
	return dto.FollowSetFriendCardResponse{Result: true}, nil
}

func (s *FollowService) LiveChatGroupList() (dto.FollowLiveChatGroupListResponse, error) {
	return dto.FollowLiveChatGroupListResponse{GroupX: []string{}, GroupY: []string{}}, nil
}

// followInfo describes player p to u.
func (s *FollowService) followInfo(u, p *userdata.User) (dto.FollowInfo, error) {
	sum, err := s.profiles.summary(p, true)
	if err != nil {
		return dto.FollowInfo{}, err
	}
	following, follower, err := s.users.FollowState(u.ID, p.ID)
	if err != nil {
		return dto.FollowInfo{}, err
	}
	info := dto.FollowInfo{
		PlayerID:             p.PlayerID,
		Name:                 p.Name,
		FanLevel:             sum.FanLevel,
		Comment:              p.Comment,
		ProfileIconPartsInfo: sum.IconParts,
		LastLoginDateTime:    p.LastLoginAt,
		FriendCardInfo:       sum.FriendCards,
	}
	if following {
		info.FollowStatus = enums.FollowStatusFollowing
	}
	if follower {
		info.FollowerStatus = enums.FollowerStatusFollower
	}
	return info, nil
}

func (s *FollowService) followInfos(u *userdata.User, players []userdata.User) ([]dto.FollowInfo, error) {
	out := make([]dto.FollowInfo, 0, len(players))
	for i := range players {
		info, err := s.followInfo(u, &players[i])
		if err != nil {
			return nil, err
		}
		out = append(out, info)
	}
	return out, nil
}

func linkUsers(links []userdata.Link) []userdata.User {
	out := make([]userdata.User, len(links))
	for i, l := range links {
		out[i] = l.User
	}
	return out
}

// GetList is follow/get_list: the players u follows, in the order followed.
func (s *FollowService) GetList(u *userdata.User) (dto.FollowGetListResponse, error) {
	links, err := s.users.Follows(u.ID)
	if err != nil {
		return dto.FollowGetListResponse{}, err
	}
	list, err := s.followInfos(u, linkUsers(links))
	return dto.FollowGetListResponse{FollowInfoList: list, MaxFollowCount: followMaxCount}, err
}

// GetFollowerList is follow/get_follower_list: the players following u,
// sorted by req.OrderType (ties in the order they followed) and paged by
// req.Offset and req.Limit (0: no limit).
func (s *FollowService) GetFollowerList(u *userdata.User, req *dto.FollowGetFollowerListRequest) (dto.FollowGetFollowerListResponse, error) {
	if !req.OrderType.Valid() || req.Limit < 0 || req.Offset < 0 {
		return dto.FollowGetFollowerListResponse{}, fmt.Errorf("follow/get_follower_list: %+v: %w", req, ErrBadRequest)
	}
	links, err := s.users.Followers(u.ID)
	if err != nil {
		return dto.FollowGetFollowerListResponse{}, err
	}
	list, err := s.followInfos(u, linkUsers(links))
	if err != nil {
		return dto.FollowGetFollowerListResponse{}, err
	}
	key := func(f dto.FollowInfo) int64 {
		switch req.OrderType {
		case enums.FollowOrderTypeLastLogin:
			return f.LastLoginDateTime.UnixMilli()
		case enums.FollowOrderTypeStyleLevel:
			if len(f.FriendCardInfo) > 0 {
				return f.FriendCardInfo[0].UserCardInfo.StyleLevel
			}
			return 0
		case enums.FollowOrderTypeSkillLevel:
			var n int64
			if len(f.FriendCardInfo) > 0 {
				for _, sk := range f.FriendCardInfo[0].UserCardInfo.SkillList {
					n += sk.SkillLevel
				}
			}
			return n
		}
		return f.FanLevel
	}
	desc := req.DescOrder != nil && *req.DescOrder
	slices.SortStableFunc(list, func(a, b dto.FollowInfo) int {
		if desc {
			return cmp.Compare(key(b), key(a))
		}
		return cmp.Compare(key(a), key(b))
	})
	list = list[min(req.Offset, len(list)):]
	if req.Limit > 0 && len(list) > req.Limit {
		list = list[:req.Limit]
	}
	return dto.FollowGetFollowerListResponse{FollowerInfoList: list, MaxFollowerCount: followerMaxCount}, nil
}

// RecommendList is follow/recommend_list: the players who logged in last,
// leaving out u, those u follows and those muted either way.
func (s *FollowService) RecommendList(u *userdata.User) (dto.FollowRecommendListResponse, error) {
	// Read past the ones left out; a small server has few players anyway.
	recent, err := s.users.RecentUsers(u.ID, followRecommendNum+followMaxCount+100)
	if err != nil {
		return dto.FollowRecommendListResponse{}, err
	}
	var picked []userdata.User
	for _, p := range recent {
		if len(picked) == followRecommendNum {
			break
		}
		following, _, err := s.users.FollowState(u.ID, p.ID)
		if err != nil {
			return dto.FollowRecommendListResponse{}, err
		}
		muted, err := mutedEitherWay(s.users, u.ID, p.ID)
		if err != nil {
			return dto.FollowRecommendListResponse{}, err
		}
		if !following && !muted {
			picked = append(picked, p)
		}
	}
	list, err := s.followInfos(u, picked)
	// The official server sends 0 here.
	return dto.FollowRecommendListResponse{RecommendInfoList: list, MaxRecommendCount: 0}, err
}

// mutedEitherWay tells whether a muted b or b muted a.
func mutedEitherWay(users userdata.Store, a, b int64) (bool, error) {
	ab, _, err := users.MuteAndReport(a, b)
	if err != nil || ab {
		return ab, err
	}
	ba, _, err := users.MuteAndReport(b, a)
	return ba, err
}

// SearchID is follow/search_id: whether req.PlayerID is a player (the
// client then opens their profile).
func (s *FollowService) SearchID(u *userdata.User, req *dto.FollowSearchIdRequest) (dto.FollowSearchIdResponse, error) {
	_, err := s.users.UserByPlayerID(req.PlayerID)
	if errors.Is(err, userdata.ErrNotFound) {
		return dto.FollowSearchIdResponse{ResultCode: enums.FollowSearchIDResultNotExists}, nil
	}
	return dto.FollowSearchIdResponse{ResultCode: enums.FollowSearchIDResultSuccess}, err
}

// SetFollow is follow/set_follow: u follows or unfollows req.PlayerID, or
// makes them stop following u. A refused follow is told by its result code.
func (s *FollowService) SetFollow(u *userdata.User, req *dto.FollowSetFollowRequest) (dto.FollowSetFollowResponse, error) {
	if !req.FollowType.Valid() {
		return dto.FollowSetFollowResponse{}, fmt.Errorf("follow/set_follow: follow type %d: %w", req.FollowType, ErrBadRequest)
	}
	target, err := s.profiles.otherPlayer("follow/set_follow", u, req.PlayerID)
	if err != nil {
		return dto.FollowSetFollowResponse{}, err
	}
	ok := dto.FollowSetFollowResponse{ResultCode: enums.FollowSetFollowResultSuccess}
	switch req.FollowType {
	case enums.FollowTypeUnfollow:
		return ok, s.users.SetFollow(u.ID, target.ID, false)
	case enums.FollowTypeUnfollowFollower:
		return ok, s.users.SetFollow(target.ID, u.ID, false)
	}
	if following, _, err := s.users.FollowState(u.ID, target.ID); err != nil || following {
		return ok, err
	}
	refuse := func(code enums.FollowSetFollowResult) (dto.FollowSetFollowResponse, error) {
		return dto.FollowSetFollowResponse{ResultCode: code}, nil
	}
	if muted, _, err := s.users.MuteAndReport(u.ID, target.ID); err != nil {
		return dto.FollowSetFollowResponse{}, err
	} else if muted {
		return refuse(enums.FollowSetFollowResultMute)
	}
	if muted, _, err := s.users.MuteAndReport(target.ID, u.ID); err != nil {
		return dto.FollowSetFollowResponse{}, err
	} else if muted {
		return refuse(enums.FollowSetFollowResultTargetMute)
	}
	if follows, _, err := s.users.FollowCounts(u.ID); err != nil {
		return dto.FollowSetFollowResponse{}, err
	} else if follows >= followMaxCount {
		return refuse(enums.FollowSetFollowResultMyFollowLimitExceeded)
	}
	if _, followers, err := s.users.FollowCounts(target.ID); err != nil {
		return dto.FollowSetFollowResponse{}, err
	} else if followers >= followerMaxCount {
		return refuse(enums.FollowSetFollowResultTargetFollowerLimitExceeded)
	}
	return ok, s.users.SetFollow(u.ID, target.ID, true)
}
