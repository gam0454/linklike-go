package service

import (
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"link-like-lovelive/internal/dto"
	"link-like-lovelive/internal/enums"
	"link-like-lovelive/internal/gamedata"
	"link-like-lovelive/internal/userdata"
	"link-like-lovelive/internal/util"
)

// Circle limits. circleMaxMembers and circleListPageSize are from the
// official circle/get_list; the rest are guesses.
const (
	circleMaxMembers       = 30
	circleMaxSubLeaders    = 2
	circleListPageSize     = 20
	circleListMaxPages     = 10
	circleChatLogNum       = 100
	circlePollingInterval  = 5000 // milliseconds, as officially
	circleItemRequestHours = 24
)

type CircleService struct {
	store    *gamedata.Store
	users    userdata.Store
	profiles *ProfileService
}

func NewCircleService(store *gamedata.Store, users userdata.Store, profiles *ProfileService) *CircleService {
	return &CircleService{store: store, users: users, profiles: profiles}
}

func circleResult(ok bool) dto.CircleResultResponse { return dto.CircleResultResponse{Result: ok} }

// emptyCircleRankingInfo is the ranking of a circle not in one (as the
// official circle/get_circle_top_info sends for a player in no circle).
func emptyCircleRankingInfo() dto.CircleRankingInfo { return dto.CircleRankingInfo{} }

// circleRankingInfo is a circle's ranking: there are no circle rankings, so
// it is empty but for the month.
func circleRankingInfo(now time.Time) dto.CircleRankingInfo {
	return dto.CircleRankingInfo{Month: int64(now.In(gameDayZone).Month()), MemberRankingList: []dto.MemberRanking{}}
}

// userCircle returns u's circle membership, nil if u is in none.
func (s *CircleService) userCircle(u *userdata.User) (*userdata.CircleMember, *userdata.Circle, error) {
	m, err := s.users.UserCircle(u.ID)
	if errors.Is(err, userdata.ErrNotFound) {
		return nil, nil, nil
	}
	if err != nil {
		return nil, nil, err
	}
	c, err := s.users.Circle(m.CircleID)
	if err != nil {
		return nil, nil, err
	}
	return m, c, nil
}

// myCircle is userCircle for calls only members make.
func (s *CircleService) myCircle(api string, u *userdata.User) (*userdata.CircleMember, *userdata.Circle, error) {
	m, c, err := s.userCircle(u)
	if err == nil && m == nil {
		err = fmt.Errorf("%s: player %s is in no circle: %w", api, u.PlayerID, ErrBadRequest)
	}
	return m, c, err
}

// staffCircle is myCircle for calls only the leader and sub leaders make.
func (s *CircleService) staffCircle(api string, u *userdata.User) (*userdata.CircleMember, *userdata.Circle, error) {
	m, c, err := s.myCircle(api, u)
	if err == nil && m.Position == int(enums.PositionTypeMember) {
		err = fmt.Errorf("%s: player %s leads no circle: %w", api, u.PlayerID, ErrBadRequest)
	}
	return m, c, err
}

// leaderCircle is myCircle for calls only the leader makes.
func (s *CircleService) leaderCircle(api string, u *userdata.User) (*userdata.CircleMember, *userdata.Circle, error) {
	m, c, err := s.myCircle(api, u)
	if err == nil && m.Position != int(enums.PositionTypeLeader) {
		err = fmt.Errorf("%s: player %s is not a circle leader: %w", api, u.PlayerID, ErrBadRequest)
	}
	return m, c, err
}

func (s *CircleService) circleByKey(api, key string) (*userdata.Circle, error) {
	c, err := s.users.CircleByKey(key)
	if errors.Is(err, userdata.ErrNotFound) {
		return nil, fmt.Errorf("%s: no circle %q: %w", api, key, ErrBadRequest)
	}
	return c, err
}

// leaderPlayerID is the player id of circle c's leader.
func (s *CircleService) leaderPlayerID(members []userdata.CircleMember) string {
	for _, m := range members {
		if m.Position == int(enums.PositionTypeLeader) {
			return m.User.PlayerID
		}
	}
	return ""
}

// circleInfo describes circle c to u (nil for nobody in particular): the
// chat room only to its members, u's invitation or join request to it to
// others.
func (s *CircleService) circleInfo(u *userdata.User, c *userdata.Circle, members []userdata.CircleMember, now time.Time) (dto.CircleInfo, error) {
	if members == nil {
		var err error
		if members, err = s.users.CircleMembers(c.ID); err != nil {
			return dto.CircleInfo{}, err
		}
	}
	info := dto.CircleInfo{
		SearchGuildKey:        c.SearchKey,
		GuildID:               c.ID,
		GuildName:             c.Name,
		LeaderPlayerID:        s.leaderPlayerID(members),
		GuildRank:             enums.GuildRank(c.Rank),
		GuildPolicyAction:     enums.GuildPolicyAction(c.PolicyAction),
		GuildPolicyRecruiting: enums.GuildPolicyRecruiting(c.PolicyRecruiting),
		GuildComment:          c.Comment,
		GuildMemberNum:        int64(len(members)),
		GuildIconPartsInfo:    c.IconParts,
		CircleRankingInfo:     circleRankingInfo(now),
	}
	if u == nil {
		return info, nil
	}
	for _, m := range members {
		if m.User.ID == u.ID {
			info.DChatRoomsID = c.ChatRoomID
			return info, nil
		}
	}
	inv, err := s.users.CircleInvitationOf(c.ID, u.ID)
	if errors.Is(err, userdata.ErrNotFound) {
		return info, nil
	}
	if err != nil {
		return dto.CircleInfo{}, err
	}
	if inv.Kind == userdata.CircleJoinRequest {
		info.DGuildInvitationsID = inv.ID
	} else {
		info.CircleInvitationsID = inv.ID
	}
	return info, nil
}

// muted tells whether u muted player id.
func (s *CircleService) muted(u *userdata.User, id int64) (bool, error) {
	if u.ID == id {
		return false, nil
	}
	m, _, err := s.users.MuteAndReport(u.ID, id)
	return m, err
}

func (s *CircleService) memberList(u *userdata.User, members []userdata.CircleMember) ([]dto.CircleMember, error) {
	out := make([]dto.CircleMember, 0, len(members))
	for i := range members {
		m := &members[i]
		sum, err := s.profiles.summary(&m.User, false)
		if err != nil {
			return nil, err
		}
		card, err := s.profiles.chosenParts(&m.User, enums.DesignTypeCard)
		if err != nil {
			return nil, err
		}
		muted, err := s.muted(u, m.User.ID)
		if err != nil {
			return nil, err
		}
		out = append(out, dto.CircleMember{
			PlayerID:             m.User.PlayerID,
			PlayerName:           m.User.Name,
			PlayerLevel:          sum.FanLevel,
			UserType:             enums.UserTypeRegisterd,
			PositionType:         enums.PositionType(m.Position),
			ProfileCardPartsInfo: card,
			ProfileIconPartsInfo: sum.IconParts,
			LastLoginDateTime:    m.User.LastLoginAt,
			IsMutePlayer:         muted,
		})
	}
	return out, nil
}

// GetCircleTopInfo is circle/get_circle_top_info: u's circle with its
// members, and the items donated to u since last time (which u got when
// they were donated). All zero values when u is in no circle, as on the
// official server.
func (s *CircleService) GetCircleTopInfo(u *userdata.User) (dto.CircleTopGetInfoResponse, error) {
	out := dto.CircleTopGetInfoResponse{
		CircleMemberList:  []dto.CircleMember{},
		CircleRankingInfo: emptyCircleRankingInfo(),
		EmojiList:         []int{},
		MembershipList:    []int{},
	}
	out.CircleInfo.CircleRankingInfo = emptyCircleRankingInfo()
	m, c, err := s.userCircle(u)
	if err != nil || m == nil {
		return out, err
	}
	now := time.Now()
	members, err := s.users.CircleMembers(c.ID)
	if err != nil {
		return out, err
	}
	if out.CircleInfo, err = s.circleInfo(u, c, members, now); err != nil {
		return out, err
	}
	if out.CircleMemberList, err = s.memberList(u, members); err != nil {
		return out, err
	}
	out.CircleRankingInfo = circleRankingInfo(now)
	itemID, num, err := s.users.TakeCircleItemResult(u.ID)
	if err != nil {
		return out, err
	}
	out.ItemRequestResult = dto.ItemRequestResult{ItemID: itemID, Num: int64(num)}
	emojis, err := NewCollectionService(s.store, s.users).GetEmojiList(u)
	if err != nil {
		return out, err
	}
	out.EmojiList = emojis.EmojiList
	return out, nil
}

// GetDetail is circle/get_detail: circle req.SearchGuildKey with its
// members.
func (s *CircleService) GetDetail(u *userdata.User, req *dto.CircleKeyRequest) (dto.CircleGetDetailResponse, error) {
	c, err := s.circleByKey("circle/get_detail", req.SearchGuildKey)
	if err != nil {
		return dto.CircleGetDetailResponse{}, err
	}
	members, err := s.users.CircleMembers(c.ID)
	if err != nil {
		return dto.CircleGetDetailResponse{}, err
	}
	now := time.Now()
	out := dto.CircleGetDetailResponse{CircleRankingInfo: circleRankingInfo(now)}
	if out.CircleInfo, err = s.circleInfo(u, c, members, now); err != nil {
		return out, err
	}
	out.CircleMemberList, err = s.memberList(u, members)
	return out, err
}

// GetInfo is circle/get_info: circle req.SearchGuildKey.
func (s *CircleService) GetInfo(u *userdata.User, req *dto.CircleKeyRequest) (dto.CircleGetInfoResponse, error) {
	c, err := s.circleByKey("circle/get_info", req.SearchGuildKey)
	if err != nil {
		return dto.CircleGetInfoResponse{}, err
	}
	info, err := s.circleInfo(u, c, nil, time.Now())
	return dto.CircleGetInfoResponse{CircleInfo: info}, err
}

// GetList is circle/get_list: the circles matching req.SearchConditions,
// the newest first, a page of circleListPageSize (page_num counts from 0).
func (s *CircleService) GetList(u *userdata.User, req *dto.CircleGetListRequest) (dto.CircleGetListResponse, error) {
	var cond dto.CircleSearchConditions
	if req.SearchConditions != "" {
		if err := json.Unmarshal([]byte(req.SearchConditions), &cond); err != nil {
			return dto.CircleGetListResponse{}, fmt.Errorf("circle/get_list: search conditions %q: %v: %w", req.SearchConditions, err, ErrBadRequest)
		}
	}
	page := max(cond.PageNum, 0)
	circles, total, err := s.users.Circles(userdata.CircleFilter{
		Name:             cond.GuildName,
		MaxMembers:       cond.GuildMemberNum,
		PolicyAction:     cond.GuildPolicyAction,
		PolicyRecruiting: cond.GuildPolicyRecruiting,
	}, int(page)*circleListPageSize, circleListPageSize)
	if err != nil {
		return dto.CircleGetListResponse{}, err
	}
	pages := min((total+circleListPageSize-1)/circleListPageSize, circleListMaxPages)
	out := dto.CircleGetListResponse{CircleInfoList: []dto.CircleInfo{}, PageNum: page, TotalPage: int64(pages)}
	if page >= int64(pages) {
		return out, nil
	}
	now := time.Now()
	for i := range circles {
		info, err := s.circleInfo(u, &circles[i], nil, now)
		if err != nil {
			return dto.CircleGetListResponse{}, err
		}
		// The official list sends no chat room, even for one's own circle.
		info.DChatRoomsID = ""
		out.CircleInfoList = append(out.CircleInfoList, info)
	}
	return out, nil
}

// GetInviteList is circle/get_invite_list: the circles that invited u,
// oldest first.
func (s *CircleService) GetInviteList(u *userdata.User) (dto.CircleGetInviteListResponse, error) {
	invs, err := s.users.UserCircleInvitations(u.ID, userdata.CircleInvite)
	if err != nil {
		return dto.CircleGetInviteListResponse{}, err
	}
	out := dto.CircleGetInviteListResponse{InvitationsList: []dto.InvitationsInfo{}}
	for _, inv := range invs {
		c, err := s.users.Circle(inv.CircleID)
		if err != nil {
			return dto.CircleGetInviteListResponse{}, err
		}
		out.InvitationsList = append(out.InvitationsList, dto.InvitationsInfo{
			DGuildInvitationsID:   inv.ID,
			SearchGuildKey:        c.SearchKey,
			GuildName:             c.Name,
			GuildRank:             enums.GuildRank(c.Rank),
			GuildPolicyAction:     enums.GuildPolicyAction(c.PolicyAction),
			GuildPolicyRecruiting: enums.GuildPolicyRecruiting(c.PolicyRecruiting),
			GuildMemberNum:        int64(c.MemberNum),
			GuildIconPartsInfo:    c.IconParts,
		})
	}
	return out, nil
}

func (s *CircleService) inviteJoinInfos(u *userdata.User, invs []userdata.CircleInvitation) ([]dto.InviteJoinInfo, error) {
	out := make([]dto.InviteJoinInfo, 0, len(invs))
	for i := range invs {
		inv := &invs[i]
		sum, err := s.profiles.summary(&inv.User, false)
		if err != nil {
			return nil, err
		}
		card, err := s.profiles.chosenParts(&inv.User, enums.DesignTypeCard)
		if err != nil {
			return nil, err
		}
		muted, err := s.muted(u, inv.User.ID)
		if err != nil {
			return nil, err
		}
		at := inv.At
		out = append(out, dto.InviteJoinInfo{
			DGuildInvitationsID:  inv.ID,
			PlayerID:             inv.User.PlayerID,
			PlayerName:           inv.User.Name,
			PlayerLevel:          sum.FanLevel,
			UserType:             enums.UserTypeRegisterd,
			ProfileCardPartsInfo: card,
			ProfileIconPartsInfo: sum.IconParts,
			LastLoginDateTime:    inv.User.LastLoginAt,
			CreateTime:           &at,
			IsMutePlayer:         muted,
		})
	}
	return out, nil
}

// GetInviteAndJoinInfo is circle/get_invite_and_join_info: the players u's
// circle invited and those asking to join it, oldest first.
func (s *CircleService) GetInviteAndJoinInfo(u *userdata.User, req *dto.CircleKeyRequest) (dto.CircleGetInviteAndJoinInfoResponse, error) {
	_, c, err := s.myCircle("circle/get_invite_and_join_info", u)
	if err != nil {
		return dto.CircleGetInviteAndJoinInfoResponse{}, err
	}
	if req.SearchGuildKey != "" && req.SearchGuildKey != c.SearchKey {
		return dto.CircleGetInviteAndJoinInfoResponse{}, fmt.Errorf("circle/get_invite_and_join_info: player %s is not in circle %q: %w", u.PlayerID, req.SearchGuildKey, ErrBadRequest)
	}
	var out dto.CircleGetInviteAndJoinInfoResponse
	for _, kind := range []int{userdata.CircleInvite, userdata.CircleJoinRequest} {
		invs, err := s.users.CircleInvitations(c.ID, kind)
		if err != nil {
			return out, err
		}
		list, err := s.inviteJoinInfos(u, invs)
		if err != nil {
			return out, err
		}
		if kind == userdata.CircleInvite {
			out.InviteInfoList = list
		} else {
			out.JoinInfoList = list
		}
	}
	return out, nil
}

// systemChat is a chat posted in circle c by player userID.
func systemChat(c *userdata.Circle, t enums.ChatType, userID int64, comment string) *userdata.CircleChat {
	return &userdata.CircleChat{ID: util.NewUUID(), CircleID: c.ID, Type: int(t), UserID: userID, Comment: comment}
}

// circleNoticeTexts are the texts of the circle notices (chat types 11 and
// up) about a player. Officially a notice is the whole sentence with the
// player's name; the create and profile texts are from captures.
var circleNoticeTexts = map[enums.ChatType]string{
	enums.ChatTypeCircleCreate:         "%sがサークルを設立しました",
	enums.ChatTypeCircleSetSetting:     "%sがサークルプロフィールを変更しました",
	enums.ChatTypeCircleMemberJoin:     "%sがサークルに加入しました",
	enums.ChatTypeCircleMemberOut:      "%sがサークルを脱退しました",
	enums.ChatTypeCircleTransferLeader: "%sがリーダーになりました",
}

// circlePositionTexts are the set position notices by the new position.
var circlePositionTexts = map[enums.PositionType]string{
	enums.PositionTypeSubLeader: "%sがサブリーダーになりました",
	enums.PositionTypeMember:    "%sがメンバーになりました",
}

// noticeChat is the notice of type t about player p in circle c.
func noticeChat(c *userdata.Circle, t enums.ChatType, p *userdata.User) *userdata.CircleChat {
	return systemChat(c, t, p.ID, fmt.Sprintf(circleNoticeTexts[t], p.Name))
}

// isCircleNotice tells whether chat type t is a notice: it is sent with no
// id, player or time, like the official ones.
func isCircleNotice(t int) bool { return t >= int(enums.ChatTypeCircleCreate) }

// guildSetting reads and checks the circle settings JSON of api.
func guildSetting(api, raw string) (*dto.CircleGuildSetting, error) {
	var g dto.CircleGuildSetting
	if err := json.Unmarshal([]byte(raw), &g); err != nil {
		return nil, fmt.Errorf("%s: guild setting %q: %v: %w", api, raw, err, ErrBadRequest)
	}
	if util.IsBlank(g.GuildName) || !enums.GuildPolicyAction(g.GuildPolicyAction).Valid() ||
		!enums.GuildPolicyRecruiting(g.GuildPolicyRecruiting).Valid() {
		return nil, fmt.Errorf("%s: guild setting %q: %w", api, raw, ErrBadRequest)
	}
	return &g, nil
}

// circleRejoinWait is how long leaving or dissolving a circle keeps the
// player from joining or founding one (the client's leave and dissolve
// dialogs: 24時間経過するまでサークルの加入、設立が制限されます).
const circleRejoinWait = 24 * time.Hour

// checkRejoinWait fails with the official error while u's rejoin wait
// runs.
func (s *CircleService) checkRejoinWait(api string, u *userdata.User, now time.Time) error {
	left, err := s.users.CircleLeftAt(u.ID)
	if err != nil {
		return err
	}
	if !left.IsZero() && now.Before(left.Add(circleRejoinWait)) {
		return errCircleWait(fmt.Errorf("%s: player %s left a circle at %s", api, u.PlayerID, left.Format(time.RFC3339)))
	}
	return nil
}

// SetCreate is circle/set_create: u founds a circle and leads it, unless
// u left or dissolved one within circleRejoinWait.
func (s *CircleService) SetCreate(u *userdata.User, req *dto.CircleSetCreateRequest) (dto.CircleSetCreateResponse, error) {
	if err := s.checkRejoinWait("circle/set_create", u, time.Now()); err != nil {
		return dto.CircleSetCreateResponse{}, err
	}
	g, err := guildSetting("circle/set_create", req.GuildSetting)
	if err != nil {
		return dto.CircleSetCreateResponse{}, err
	}
	if err := checkNGWords(s.store, "circle/set_create", g.GuildName, g.GuildComment); err != nil {
		return dto.CircleSetCreateResponse{}, err
	}
	for attempt := 0; ; attempt++ {
		c := &userdata.Circle{
			ID:               util.NewUUID(),
			SearchKey:        newPlayerID(),
			Name:             g.GuildName,
			Comment:          g.GuildComment,
			PolicyAction:     g.GuildPolicyAction,
			PolicyRecruiting: g.GuildPolicyRecruiting,
			IconParts:        g.GuildIconPartsInfo,
			ChatRoomID:       util.NewUUID(),
			Rank:             int(enums.GuildRankE),
		}
		err := s.users.CreateCircle(c, u.ID, noticeChat(c, enums.ChatTypeCircleCreate, u))
		if errors.Is(err, userdata.ErrConflict) {
			if m, _, uerr := s.userCircle(u); uerr != nil {
				return dto.CircleSetCreateResponse{}, uerr
			} else if m != nil {
				return dto.CircleSetCreateResponse{}, fmt.Errorf("circle/set_create: player %s is in a circle: %w", u.PlayerID, ErrBadRequest)
			}
			if attempt < 5 {
				continue // the search key was taken
			}
		}
		if err != nil {
			return dto.CircleSetCreateResponse{}, err
		}
		if c, err = s.users.Circle(c.ID); err != nil {
			return dto.CircleSetCreateResponse{}, err
		}
		info, err := s.circleInfo(u, c, nil, time.Now())
		return dto.CircleSetCreateResponse{CircleInfo: info}, err
	}
}

// SetSetting is circle/set_setting: the leader or a sub leader edits u's
// circle.
func (s *CircleService) SetSetting(u *userdata.User, req *dto.CircleSetSettingRequest) (dto.CircleResultResponse, error) {
	_, c, err := s.staffCircle("circle/set_setting", u)
	if err != nil {
		return circleResult(false), err
	}
	if req.SearchGuildKey != c.SearchKey {
		return circleResult(false), fmt.Errorf("circle/set_setting: player %s is not in circle %q: %w", u.PlayerID, req.SearchGuildKey, ErrBadRequest)
	}
	g, err := guildSetting("circle/set_setting", req.GuildSetting)
	if err != nil {
		return circleResult(false), err
	}
	if err := checkNGWords(s.store, "circle/set_setting", g.GuildName, g.GuildComment); err != nil {
		return circleResult(false), err
	}
	c.Name, c.Comment, c.IconParts = g.GuildName, g.GuildComment, g.GuildIconPartsInfo
	c.PolicyAction, c.PolicyRecruiting = g.GuildPolicyAction, g.GuildPolicyRecruiting
	err = s.users.UpdateCircle(c, noticeChat(c, enums.ChatTypeCircleSetSetting, u))
	return circleResult(err == nil), err
}

// SetDissolution is circle/set_dissolution: the leader breaks up u's
// circle.
func (s *CircleService) SetDissolution(u *userdata.User) (dto.CircleResultResponse, error) {
	_, c, err := s.leaderCircle("circle/set_dissolution", u)
	if err != nil {
		return circleResult(false), err
	}
	err = s.users.DissolveCircle(c.ID, u.ID)
	return circleResult(err == nil), err
}

// join makes u a member of circle c; result false if it is full.
func (s *CircleService) join(u *userdata.User, c *userdata.Circle) (dto.CircleResultResponse, error) {
	err := s.users.JoinCircle(c.ID, u.ID, circleMaxMembers, noticeChat(c, enums.ChatTypeCircleMemberJoin, u))
	if errors.Is(err, userdata.ErrFull) {
		return circleResult(false), nil
	}
	if errors.Is(err, userdata.ErrConflict) {
		return circleResult(false), fmt.Errorf("player %s is in a circle already: %w", u.PlayerID, ErrBadRequest)
	}
	return circleResult(err == nil), err
}

// SetJoin is circle/set_join: u joins circle req.SearchGuildKey (at once if
// it takes anyone or invited u) or asks to. Result false when the circle
// is full or only invites.
func (s *CircleService) SetJoin(u *userdata.User, req *dto.CircleKeyRequest) (dto.CircleResultResponse, error) {
	c, err := s.circleByKey("circle/set_join", req.SearchGuildKey)
	if err != nil {
		return circleResult(false), err
	}
	if m, _, err := s.userCircle(u); err != nil {
		return circleResult(false), err
	} else if m != nil {
		return circleResult(false), fmt.Errorf("circle/set_join: player %s is in a circle already: %w", u.PlayerID, ErrBadRequest)
	}
	if err := s.checkRejoinWait("circle/set_join", u, time.Now()); err != nil {
		return circleResult(false), err
	}
	inv, err := s.users.CircleInvitationOf(c.ID, u.ID)
	if err != nil && !errors.Is(err, userdata.ErrNotFound) {
		return circleResult(false), err
	}
	if inv != nil && inv.Kind == userdata.CircleJoinRequest {
		return circleResult(true), nil // asked already
	}
	switch {
	case inv != nil || enums.GuildPolicyRecruiting(c.PolicyRecruiting) == enums.GuildPolicyRecruitingAutomaticApproval:
		return s.join(u, c)
	case enums.GuildPolicyRecruiting(c.PolicyRecruiting) == enums.GuildPolicyRecruitingSolicitationOnly:
		return circleResult(false), nil
	}
	if c.MemberNum >= circleMaxMembers {
		return circleResult(false), nil
	}
	err = s.users.AddCircleInvitation(util.NewUUID(), c.ID, u.ID, userdata.CircleJoinRequest)
	if errors.Is(err, userdata.ErrConflict) {
		err = nil
	}
	return circleResult(err == nil), err
}

// invitation finds invitation or join request id of kind.
func (s *CircleService) invitation(api, id string, kind int) (*userdata.CircleInvitation, *userdata.Circle, error) {
	inv, err := s.users.CircleInvitation(id)
	if errors.Is(err, userdata.ErrNotFound) || (err == nil && inv.Kind != kind) {
		return nil, nil, fmt.Errorf("%s: no circle invitation %q of kind %d: %w", api, id, kind, ErrBadRequest)
	}
	if err != nil {
		return nil, nil, err
	}
	c, err := s.users.Circle(inv.CircleID)
	return inv, c, err
}

// ownInvitation is invitation for one to u.
func (s *CircleService) ownInvitation(api string, u *userdata.User, id string, kind int) (*userdata.CircleInvitation, *userdata.Circle, error) {
	inv, c, err := s.invitation(api, id, kind)
	if err == nil && inv.User.ID != u.ID {
		err = fmt.Errorf("%s: circle invitation %q is not player %s's: %w", api, id, u.PlayerID, ErrBadRequest)
	}
	return inv, c, err
}

// circleInvitation is invitation for one of the circle u leads or helps
// lead.
func (s *CircleService) circleInvitation(api string, u *userdata.User, id string, kind int) (*userdata.CircleInvitation, *userdata.Circle, error) {
	_, mine, err := s.staffCircle(api, u)
	if err != nil {
		return nil, nil, err
	}
	inv, c, err := s.invitation(api, id, kind)
	if err == nil && c.ID != mine.ID {
		err = fmt.Errorf("%s: circle invitation %q is not to player %s's circle: %w", api, id, u.PlayerID, ErrBadRequest)
	}
	return inv, c, err
}

// SetApproveInvite is circle/set_approve_invite: u accepts a circle's
// invitation. Result false if the circle is full.
func (s *CircleService) SetApproveInvite(u *userdata.User, req *dto.CircleInvitationRequest) (dto.CircleResultResponse, error) {
	_, c, err := s.ownInvitation("circle/set_approve_invite", u, req.DGuildInvitationsID, userdata.CircleInvite)
	if err != nil {
		return circleResult(false), err
	}
	if err := s.checkRejoinWait("circle/set_approve_invite", u, time.Now()); err != nil {
		return circleResult(false), err
	}
	return s.join(u, c)
}

// SetRejectInvite is circle/set_reject_invite: u turns down a circle's
// invitation.
func (s *CircleService) SetRejectInvite(u *userdata.User, req *dto.CircleInvitationRequest) (dto.CircleResultResponse, error) {
	inv, _, err := s.ownInvitation("circle/set_reject_invite", u, req.DGuildInvitationsID, userdata.CircleInvite)
	if err != nil {
		return circleResult(false), err
	}
	err = s.users.DeleteCircleInvitation(inv.ID)
	return circleResult(err == nil), err
}

// SetCancelJoin is circle/set_cancel_join: u withdraws a join request.
func (s *CircleService) SetCancelJoin(u *userdata.User, req *dto.CircleInvitationRequest) (dto.CircleResultResponse, error) {
	inv, _, err := s.ownInvitation("circle/set_cancel_join", u, req.DGuildInvitationsID, userdata.CircleJoinRequest)
	if err != nil {
		return circleResult(false), err
	}
	err = s.users.DeleteCircleInvitation(inv.ID)
	return circleResult(err == nil), err
}

// SetApproveJoin is circle/set_approve_join: a leader takes a player who
// asked to join. Result false if the circle is full or the player joined
// another.
func (s *CircleService) SetApproveJoin(u *userdata.User, req *dto.CircleInvitationRequest) (dto.CircleResultResponse, error) {
	inv, c, err := s.circleInvitation("circle/set_approve_join", u, req.DGuildInvitationsID, userdata.CircleJoinRequest)
	if err != nil {
		return circleResult(false), err
	}
	err = s.users.JoinCircle(c.ID, inv.User.ID, circleMaxMembers, noticeChat(c, enums.ChatTypeCircleMemberJoin, &inv.User))
	if errors.Is(err, userdata.ErrFull) || errors.Is(err, userdata.ErrConflict) {
		return circleResult(false), nil
	}
	return circleResult(err == nil), err
}

// SetRejectJoin is circle/set_reject_join: a leader turns down a join
// request.
func (s *CircleService) SetRejectJoin(u *userdata.User, req *dto.CircleInvitationRequest) (dto.CircleResultResponse, error) {
	inv, _, err := s.circleInvitation("circle/set_reject_join", u, req.DGuildInvitationsID, userdata.CircleJoinRequest)
	if err != nil {
		return circleResult(false), err
	}
	err = s.users.DeleteCircleInvitation(inv.ID)
	return circleResult(err == nil), err
}

// SetCancelInvite is circle/set_cancel_invite: a leader withdraws an
// invitation.
func (s *CircleService) SetCancelInvite(u *userdata.User, req *dto.CircleInvitationRequest) (dto.CircleResultResponse, error) {
	inv, _, err := s.circleInvitation("circle/set_cancel_invite", u, req.DGuildInvitationsID, userdata.CircleInvite)
	if err != nil {
		return circleResult(false), err
	}
	err = s.users.DeleteCircleInvitation(inv.ID)
	return circleResult(err == nil), err
}

// SetInvite is circle/set_invite: a leader invites req.PlayerID to u's
// circle. A player who asked to join is taken at once. Result false when
// the player is in a circle or the circle is full.
func (s *CircleService) SetInvite(u *userdata.User, req *dto.CirclePlayerRequest) (dto.CircleResultResponse, error) {
	_, c, err := s.staffCircle("circle/set_invite", u)
	if err != nil {
		return circleResult(false), err
	}
	target, err := s.profiles.otherPlayer("circle/set_invite", u, req.PlayerID)
	if err != nil {
		return circleResult(false), err
	}
	if _, err := s.users.UserCircle(target.ID); err == nil {
		return circleResult(false), nil
	} else if !errors.Is(err, userdata.ErrNotFound) {
		return circleResult(false), err
	}
	if c.MemberNum >= circleMaxMembers {
		return circleResult(false), nil
	}
	if inv, err := s.users.CircleInvitationOf(c.ID, target.ID); err == nil {
		if inv.Kind == userdata.CircleInvite {
			return circleResult(true), nil
		}
		return s.SetApproveJoin(u, &dto.CircleInvitationRequest{DGuildInvitationsID: inv.ID})
	} else if !errors.Is(err, userdata.ErrNotFound) {
		return circleResult(false), err
	}
	err = s.users.AddCircleInvitation(util.NewUUID(), c.ID, target.ID, userdata.CircleInvite)
	if errors.Is(err, userdata.ErrConflict) {
		err = nil
	}
	return circleResult(err == nil), err
}

// member finds player playerID among the members of u's circle.
func (s *CircleService) member(api string, u *userdata.User, c *userdata.Circle, playerID string) (*userdata.CircleMember, error) {
	members, err := s.users.CircleMembers(c.ID)
	if err != nil {
		return nil, err
	}
	for i := range members {
		if members[i].User.PlayerID == playerID && members[i].User.ID != u.ID {
			return &members[i], nil
		}
	}
	return nil, fmt.Errorf("%s: player %q is not another member of player %s's circle: %w", api, playerID, u.PlayerID, ErrBadRequest)
}

// SetOut is circle/set_out: u leaves their circle. A leader alone breaks it
// up; a leader with members must hand over first (result false).
func (s *CircleService) SetOut(u *userdata.User) (dto.CircleResultResponse, error) {
	m, c, err := s.myCircle("circle/set_out", u)
	if err != nil {
		return circleResult(false), err
	}
	if m.Position == int(enums.PositionTypeLeader) {
		if c.MemberNum > 1 {
			return circleResult(false), nil
		}
		err = s.users.DissolveCircle(c.ID, u.ID)
		return circleResult(err == nil), err
	}
	err = s.users.LeaveCircle(u.ID, noticeChat(c, enums.ChatTypeCircleMemberOut, u), true)
	return circleResult(err == nil), err
}

// SetExpulsion is circle/set_expulsion: a leader puts req.PlayerID out of
// u's circle; sub leaders can put out only members.
func (s *CircleService) SetExpulsion(u *userdata.User, req *dto.CirclePlayerRequest) (dto.CircleResultResponse, error) {
	me, c, err := s.staffCircle("circle/set_expulsion", u)
	if err != nil {
		return circleResult(false), err
	}
	target, err := s.member("circle/set_expulsion", u, c, req.PlayerID)
	if err != nil {
		return circleResult(false), err
	}
	if target.Position == int(enums.PositionTypeLeader) ||
		(me.Position == int(enums.PositionTypeSubLeader) && target.Position != int(enums.PositionTypeMember)) {
		return circleResult(false), fmt.Errorf("circle/set_expulsion: player %s cannot put out player %s: %w", u.PlayerID, req.PlayerID, ErrBadRequest)
	}
	err = s.users.LeaveCircle(target.User.ID, noticeChat(c, enums.ChatTypeCircleMemberOut, &target.User), false)
	return circleResult(err == nil), err
}

// setPosition makes member target of circle c position p.
func (s *CircleService) setPosition(c *userdata.Circle, target *userdata.CircleMember, p enums.PositionType) (dto.CircleResultResponse, error) {
	if target.Position == int(p) {
		return circleResult(true), nil
	}
	if p == enums.PositionTypeSubLeader {
		members, err := s.users.CircleMembers(c.ID)
		if err != nil {
			return circleResult(false), err
		}
		n := 0
		for _, m := range members {
			if m.Position == int(enums.PositionTypeSubLeader) {
				n++
			}
		}
		if n >= circleMaxSubLeaders {
			return circleResult(false), nil
		}
	}
	err := s.users.SetCirclePositions(map[int64]int{target.User.ID: int(p)},
		systemChat(c, enums.ChatTypeCircleSetPosition, target.User.ID, fmt.Sprintf(circlePositionTexts[p], target.User.Name)))
	return circleResult(err == nil), err
}

// SetPosition is circle/set_position: the leader makes req.PlayerID a sub
// leader or a member (making them leader hands over). Result false when
// there are circleMaxSubLeaders sub leaders already.
func (s *CircleService) SetPosition(u *userdata.User, req *dto.CircleSetPositionRequest) (dto.CircleResultResponse, error) {
	if !req.PositionType.Valid() {
		return circleResult(false), fmt.Errorf("circle/set_position: position %d: %w", req.PositionType, ErrBadRequest)
	}
	if req.PositionType == enums.PositionTypeLeader {
		return s.SetTransferLeader(u, &dto.CirclePlayerRequest{PlayerID: req.PlayerID})
	}
	_, c, err := s.leaderCircle("circle/set_position", u)
	if err != nil {
		return circleResult(false), err
	}
	target, err := s.member("circle/set_position", u, c, req.PlayerID)
	if err != nil {
		return circleResult(false), err
	}
	return s.setPosition(c, target, req.PositionType)
}

// SetDismissal is circle/set_dismissal: the leader makes sub leader
// req.PlayerID a member again.
func (s *CircleService) SetDismissal(u *userdata.User, req *dto.CirclePlayerRequest) (dto.CircleResultResponse, error) {
	_, c, err := s.leaderCircle("circle/set_dismissal", u)
	if err != nil {
		return circleResult(false), err
	}
	target, err := s.member("circle/set_dismissal", u, c, req.PlayerID)
	if err != nil {
		return circleResult(false), err
	}
	return s.setPosition(c, target, enums.PositionTypeMember)
}

// SetTransferLeader is circle/set_transfer_leader: the leader hands the
// circle to req.PlayerID and becomes a member.
func (s *CircleService) SetTransferLeader(u *userdata.User, req *dto.CirclePlayerRequest) (dto.CircleResultResponse, error) {
	_, c, err := s.leaderCircle("circle/set_transfer_leader", u)
	if err != nil {
		return circleResult(false), err
	}
	target, err := s.member("circle/set_transfer_leader", u, c, req.PlayerID)
	if err != nil {
		return circleResult(false), err
	}
	err = s.users.SetCirclePositions(map[int64]int{
		u.ID:           int(enums.PositionTypeMember),
		target.User.ID: int(enums.PositionTypeLeader),
	}, noticeChat(c, enums.ChatTypeCircleTransferLeader, &target.User))
	return circleResult(err == nil), err
}

// chatRoom checks that room is the chat room of u's circle.
func (s *CircleService) chatRoom(api string, u *userdata.User, room string) (*userdata.Circle, error) {
	_, c, err := s.myCircle(api, u)
	if err != nil {
		return nil, err
	}
	if room != c.ChatRoomID {
		return nil, fmt.Errorf("%s: chat room %q is not player %s's: %w", api, room, u.PlayerID, ErrBadRequest)
	}
	return c, nil
}

// SetChatMessage is circle/set_chat_message: u says something in their
// circle's chat. Emojis are text too (":name:") and post a plain message,
// as officially.
func (s *CircleService) SetChatMessage(u *userdata.User, req *dto.CircleSetChatMessageRequest) (dto.CircleSetChatMessageResponse, error) {
	var msg dto.CircleChatMessage
	if err := json.Unmarshal([]byte(req.GuildChatInfo), &msg); err != nil {
		return dto.CircleSetChatMessageResponse{}, fmt.Errorf("circle/set_chat_message: %q: %v: %w", req.GuildChatInfo, err, ErrBadRequest)
	}
	c, err := s.chatRoom("circle/set_chat_message", u, msg.DChatRoomsID)
	if err != nil {
		return dto.CircleSetChatMessageResponse{}, err
	}
	if util.IsBlank(msg.ChatComment) {
		return dto.CircleSetChatMessageResponse{}, fmt.Errorf("circle/set_chat_message: empty comment: %w", ErrBadRequest)
	}
	if err := checkNGWords(s.store, "circle/set_chat_message", msg.ChatComment); err != nil {
		return dto.CircleSetChatMessageResponse{}, err
	}
	err = s.users.AddCircleChat(systemChat(c, enums.ChatTypeMessage, u.ID, msg.ChatComment))
	return dto.CircleSetChatMessageResponse{ChatComment: msg.ChatComment}, err
}

// itemRequestOpen tells whether item request chat can still be donated to.
func itemRequestOpen(chat *userdata.CircleChat, now time.Time) bool {
	return chat.DonatedNum < chat.ItemNum && now.Before(chat.At.Add(circleItemRequestHours*time.Hour))
}

// itemRequestComment is the comment of an item request chat:
// "item id,items asked for,items donated".
func itemRequestComment(chat *userdata.CircleChat) string {
	return fmt.Sprintf("%d,%d,%d", chat.ItemID, chat.ItemNum, chat.DonatedNum)
}

// SetItemRequest is circle/set_item_request: u asks their circle for items.
// Result false while u's last request is still open.
func (s *CircleService) SetItemRequest(u *userdata.User, req *dto.CircleSetItemRequestRequest) (dto.CircleResultResponse, error) {
	var r dto.CircleItemRequest
	if err := json.Unmarshal([]byte(req.RequestItemInfo), &r); err != nil {
		return circleResult(false), fmt.Errorf("circle/set_item_request: %q: %v: %w", req.RequestItemInfo, err, ErrBadRequest)
	}
	c, err := s.chatRoom("circle/set_item_request", u, r.DChatRoomsID)
	if err != nil {
		return circleResult(false), err
	}
	if _, ok := s.store.Items.Get(r.MItemsID); !ok || r.ItemNum <= 0 {
		return circleResult(false), fmt.Errorf("circle/set_item_request: %d of item %d: %w", r.ItemNum, r.MItemsID, ErrBadRequest)
	}
	requests, err := s.users.CircleChats(c.ID, 0, true, circleChatLogNum)
	if err != nil {
		return circleResult(false), err
	}
	now := time.Now()
	for i := range requests {
		if requests[i].UserID == u.ID && itemRequestOpen(&requests[i], now) {
			return circleResult(false), nil
		}
	}
	chat := systemChat(c, enums.ChatTypeItemRequest, u.ID, "")
	chat.ItemID, chat.ItemNum = r.MItemsID, r.ItemNum
	chat.Comment = itemRequestComment(chat)
	err = s.users.AddCircleChat(chat)
	return circleResult(err == nil), err
}

// SetDonation is circle/set_donation: u gives items asked for by another
// member. Result false when the request is closed or u lacks the items.
func (s *CircleService) SetDonation(u *userdata.User, req *dto.CircleSetDonationRequest) (dto.CircleResultResponse, error) {
	var d dto.CircleDonation
	if err := json.Unmarshal([]byte(req.DonationItemInfo), &d); err != nil {
		return circleResult(false), fmt.Errorf("circle/set_donation: %q: %v: %w", req.DonationItemInfo, err, ErrBadRequest)
	}
	_, c, err := s.myCircle("circle/set_donation", u)
	if err != nil {
		return circleResult(false), err
	}
	chat, err := s.users.CircleChat(d.DChatDatasID)
	if errors.Is(err, userdata.ErrNotFound) || (err == nil && (chat.CircleID != c.ID || chat.Type != int(enums.ChatTypeItemRequest))) {
		return circleResult(false), fmt.Errorf("circle/set_donation: no item request %q in player %s's circle: %w", d.DChatDatasID, u.PlayerID, ErrBadRequest)
	}
	if err != nil {
		return circleResult(false), err
	}
	if chat.UserID == u.ID || d.ItemNum <= 0 {
		return circleResult(false), fmt.Errorf("circle/set_donation: %d items to player %s's own request: %w", d.ItemNum, u.PlayerID, ErrBadRequest)
	}
	now := time.Now()
	if !itemRequestOpen(chat, now) || chat.DonatedNum+d.ItemNum > chat.ItemNum {
		return circleResult(false), nil
	}
	if m, err := s.users.UserCircle(chat.UserID); err != nil || m.CircleID != c.ID {
		if errors.Is(err, userdata.ErrNotFound) || err == nil {
			return circleResult(false), nil // the requester left
		}
		return circleResult(false), err
	}
	err = s.users.DonateCircleItem(chat.ID, u.ID, d.ItemNum, now)
	if errors.Is(err, userdata.ErrNotEnough) {
		return circleResult(false), nil
	}
	return circleResult(err == nil), err
}

// CircleChatLogQuery is the query of circle/get_chat_log_list.
type CircleChatLogQuery struct {
	DiffOrderID        int64
	IsItemRequest      bool
	AlreadyReadOrderID int64
}

// GetChatLogList is circle/get_chat_log_list: the chats of u's circle after
// q.DiffOrderID (the last circleChatLogNum of them), or its item requests,
// with who wrote them. q.AlreadyReadOrderID is the last chat u read.
func (s *CircleService) GetChatLogList(u *userdata.User, q CircleChatLogQuery) (dto.CircleGetChatLogListResponse, error) {
	_, c, err := s.myCircle("circle/get_chat_log_list", u)
	if err != nil {
		return dto.CircleGetChatLogListResponse{}, err
	}
	if q.AlreadyReadOrderID > 0 {
		if err := s.users.SetCircleReadOrder(u.ID, q.AlreadyReadOrderID); err != nil {
			return dto.CircleGetChatLogListResponse{}, err
		}
	}
	chats, err := s.users.CircleChats(c.ID, max(q.DiffOrderID, 0), q.IsItemRequest, circleChatLogNum)
	if err != nil {
		return dto.CircleGetChatLogListResponse{}, err
	}
	latest, err := s.users.LatestCircleChat(c.ID)
	if err != nil {
		return dto.CircleGetChatLogListResponse{}, err
	}
	out := dto.CircleGetChatLogListResponse{
		CircleChatLogList: []dto.CircleChatLogList{},
		CommenterInfoList: []dto.CommenterInfoList{},
		PollingInterval:   circlePollingInterval,
		LatestChatOrderID: latest,
	}
	seen := map[int64]bool{}
	for i := range chats {
		chat := &chats[i]
		if chat.Type == int(enums.ChatTypeItemRequest) {
			chat.Comment = itemRequestComment(chat)
		}
		if isCircleNotice(chat.Type) {
			out.CircleChatLogList = append(out.CircleChatLogList, dto.CircleChatLogList{
				ChatType: enums.ChatType(chat.Type),
				Comment:  chat.Comment,
				OrderID:  chat.OrderID,
			})
			continue
		}
		at := chat.At
		out.CircleChatLogList = append(out.CircleChatLogList, dto.CircleChatLogList{
			DChatDatasID: chat.ID,
			ChatType:     enums.ChatType(chat.Type),
			PlayerID:     chat.PlayerID,
			Comment:      chat.Comment,
			OrderID:      chat.OrderID,
			CreateTime:   &at,
		})
		if chat.PlayerID == "" || seen[chat.UserID] {
			continue
		}
		seen[chat.UserID] = true
		p, err := s.users.UserByPlayerID(chat.PlayerID)
		if err != nil {
			return dto.CircleGetChatLogListResponse{}, err
		}
		sum, err := s.profiles.summary(p, false)
		if err != nil {
			return dto.CircleGetChatLogListResponse{}, err
		}
		muted, err := s.muted(u, p.ID)
		if err != nil {
			return dto.CircleGetChatLogListResponse{}, err
		}
		out.CommenterInfoList = append(out.CommenterInfoList, dto.CommenterInfoList{
			PlayerID:             p.PlayerID,
			PlayerName:           p.Name,
			UserType:             enums.UserTypeRegisterd,
			ProfileIconPartsInfo: sum.IconParts,
			IsMutePlayer:         muted,
		})
	}
	return out, nil
}

// circleOf returns the search key and name of u's circle ("" if none), for
// profiles.
func circleOf(users userdata.Store, u *userdata.User) (key, name string, err error) {
	m, err := users.UserCircle(u.ID)
	if errors.Is(err, userdata.ErrNotFound) {
		return "", "", nil
	}
	if err != nil {
		return "", "", err
	}
	c, err := users.Circle(m.CircleID)
	if err != nil {
		return "", "", err
	}
	return c.SearchKey, c.Name, nil
}

// circleInviteStatus is whether u can invite target to u's circle.
func circleInviteStatus(users userdata.Store, u, target *userdata.User) (enums.ProfileCircleInviteStatus, error) {
	mine, err := users.UserCircle(u.ID)
	if errors.Is(err, userdata.ErrNotFound) {
		return enums.CircleInviteStatusNotInvited, nil
	}
	if err != nil {
		return 0, err
	}
	if _, err := users.UserCircle(target.ID); err == nil {
		return enums.CircleInviteStatusAlreadyJoined, nil
	} else if !errors.Is(err, userdata.ErrNotFound) {
		return 0, err
	}
	if mine.Position == int(enums.PositionTypeMember) {
		return enums.CircleInviteStatusNotInvited, nil
	}
	inv, err := users.CircleInvitationOf(mine.CircleID, target.ID)
	if errors.Is(err, userdata.ErrNotFound) {
		return enums.CircleInviteStatusInvitable, nil
	}
	if err != nil {
		return 0, err
	}
	if inv.Kind == userdata.CircleInvite {
		return enums.CircleInviteStatusInvitedInProgress, nil
	}
	return enums.CircleInviteStatusApprovalWaiting, nil
}
