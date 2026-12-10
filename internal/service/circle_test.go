package service

import (
	"errors"
	"strings"
	"testing"
	"time"

	"link-like-lovelive/internal/dto"
	"link-like-lovelive/internal/enums"
	"link-like-lovelive/internal/gamedata"
	"link-like-lovelive/internal/userdata"
)

func newCircleTest(t *testing.T) (*CircleService, *userdata.SQLiteStore, *userdata.User, *userdata.User, *userdata.User) {
	t.Helper()
	p, users, me, other := newProfileTest(t)
	third, err := users.CreateUser(&userdata.NewUser{User: userdata.User{PlayerID: "THIRD", DeviceSpecificID: "d3", Name: "third"}})
	if err != nil {
		t.Fatal(err)
	}
	p.store.Items = gamedata.NewOrderedMap[int, *gamedata.ItemsRecord]()
	p.store.Items.Put(100, &gamedata.ItemsRecord{ID: 100})
	return NewCircleService(p.store, users, p), users, me, other, third
}

func circleSetting(name string, recruiting enums.GuildPolicyRecruiting) string {
	return `{"guild_name":"` + name + `","guild_comment":"hi","guild_policy_action":1,"guild_policy_recruiting":` +
		string(rune('0'+int(recruiting))) + `,"guild_icon_parts_info":"{}"}`
}

func TestCircleLifecycle(t *testing.T) {
	s, users, me, other, third := newCircleTest(t)

	top, err := s.GetCircleTopInfo(me)
	if err != nil || top.CircleInfo.GuildID != "" || top.CircleRankingInfo.MemberRankingList != nil {
		t.Fatal("not in a circle:", top, err)
	}
	created, err := s.SetCreate(me, &dto.CircleSetCreateRequest{GuildSetting: circleSetting("club", enums.GuildPolicyRecruitingApprovalSystem)})
	if err != nil || created.CircleInfo.LeaderPlayerID != "ME" || created.CircleInfo.GuildMemberNum != 1 || created.CircleInfo.DChatRoomsID == "" || created.CircleInfo.GuildRank != enums.GuildRankE {
		t.Fatal(created, err)
	}
	key := created.CircleInfo.SearchGuildKey
	if _, err := s.SetCreate(me, &dto.CircleSetCreateRequest{GuildSetting: circleSetting("again", 1)}); !errors.Is(err, ErrBadRequest) {
		t.Fatal("created a second circle:", err)
	}

	// OTHER asks to join (approval system), then ME approves.
	if r, err := s.SetJoin(other, &dto.CircleKeyRequest{SearchGuildKey: key}); err != nil || !r.Result {
		t.Fatal(r, err)
	}
	info, err := s.GetInfo(other, &dto.CircleKeyRequest{SearchGuildKey: key})
	if err != nil || info.CircleInfo.DGuildInvitationsID == "" || info.CircleInfo.DChatRoomsID != "" {
		t.Fatal(info, err)
	}
	ij, err := s.GetInviteAndJoinInfo(me, &dto.CircleKeyRequest{SearchGuildKey: key})
	if err != nil || len(ij.JoinInfoList) != 1 || ij.JoinInfoList[0].PlayerID != "OTHER" || len(ij.InviteInfoList) != 0 {
		t.Fatal(ij, err)
	}
	if _, err := s.SetApproveJoin(other, &dto.CircleInvitationRequest{DGuildInvitationsID: ij.JoinInfoList[0].DGuildInvitationsID}); !errors.Is(err, ErrBadRequest) {
		t.Fatal("a player out of the circle approved:", err)
	}
	if r, err := s.SetApproveJoin(me, &dto.CircleInvitationRequest{DGuildInvitationsID: ij.JoinInfoList[0].DGuildInvitationsID}); err != nil || !r.Result {
		t.Fatal(r, err)
	}

	// ME invites THIRD, who accepts.
	pinfo, err := s.profiles.GetInfo(me, &dto.ProfileGetInfoRequest{PlayerID: "THIRD"})
	if err != nil || pinfo.CircleInviteStatus != enums.CircleInviteStatusInvitable {
		t.Fatal(pinfo.CircleInviteStatus, err)
	}
	if r, err := s.SetInvite(me, &dto.CirclePlayerRequest{PlayerID: "THIRD"}); err != nil || !r.Result {
		t.Fatal(r, err)
	}
	if pinfo, _ := s.profiles.GetInfo(me, &dto.ProfileGetInfoRequest{PlayerID: "THIRD"}); pinfo.CircleInviteStatus != enums.CircleInviteStatusInvitedInProgress {
		t.Fatal(pinfo.CircleInviteStatus)
	}
	invites, err := s.GetInviteList(third)
	if err != nil || len(invites.InvitationsList) != 1 || invites.InvitationsList[0].SearchGuildKey != key || invites.InvitationsList[0].GuildMemberNum != 2 {
		t.Fatal(invites, err)
	}
	if r, err := s.SetApproveInvite(third, &dto.CircleInvitationRequest{DGuildInvitationsID: invites.InvitationsList[0].DGuildInvitationsID}); err != nil || !r.Result {
		t.Fatal(r, err)
	}
	if pinfo, _ := s.profiles.GetInfo(me, &dto.ProfileGetInfoRequest{PlayerID: "THIRD"}); pinfo.CircleInviteStatus != enums.CircleInviteStatusAlreadyJoined || pinfo.ProfileInfo.SearchGuildKey != key || pinfo.ProfileInfo.GuildName != "club" {
		t.Fatal(pinfo)
	}

	// Positions: OTHER becomes sub leader, then leader.
	if r, err := s.SetPosition(me, &dto.CircleSetPositionRequest{PositionType: enums.PositionTypeSubLeader, PlayerID: "OTHER"}); err != nil || !r.Result {
		t.Fatal(r, err)
	}
	if _, err := s.SetPosition(other, &dto.CircleSetPositionRequest{PositionType: enums.PositionTypeSubLeader, PlayerID: "THIRD"}); !errors.Is(err, ErrBadRequest) {
		t.Fatal("a sub leader set a position:", err)
	}
	if r, err := s.SetTransferLeader(me, &dto.CirclePlayerRequest{PlayerID: "OTHER"}); err != nil || !r.Result {
		t.Fatal(r, err)
	}
	detail, err := s.GetDetail(third, &dto.CircleKeyRequest{SearchGuildKey: key})
	if err != nil || detail.CircleInfo.LeaderPlayerID != "OTHER" || len(detail.CircleMemberList) != 3 || detail.CircleMemberList[0].PlayerID != "OTHER" {
		t.Fatal(detail, err)
	}

	// Settings, expulsion and leaving.
	if r, err := s.SetSetting(other, &dto.CircleSetSettingRequest{SearchGuildKey: key, GuildSetting: circleSetting("renamed", enums.GuildPolicyRecruitingAutomaticApproval)}); err != nil || !r.Result {
		t.Fatal(r, err)
	}
	if r, err := s.SetExpulsion(other, &dto.CirclePlayerRequest{PlayerID: "THIRD"}); err != nil || !r.Result {
		t.Fatal(r, err)
	}
	if r, err := s.SetJoin(third, &dto.CircleKeyRequest{SearchGuildKey: key}); err != nil || !r.Result {
		t.Fatal("automatic approval:", r, err)
	}
	if r, _ := s.SetOut(other); r.Result {
		t.Fatal("the leader left members behind")
	}
	if r, err := s.SetOut(me); err != nil || !r.Result {
		t.Fatal(r, err)
	}
	list, err := s.GetList(me, &dto.CircleGetListRequest{SearchConditions: `{"guild_name":"ren"}`})
	if err != nil || len(list.CircleInfoList) != 1 || list.CircleInfoList[0].GuildMemberNum != 2 || list.TotalPage != 1 {
		t.Fatal(list, err)
	}
	if list, _ := s.GetList(me, &dto.CircleGetListRequest{SearchConditions: `{"guild_policy_recruiting":2}`}); len(list.CircleInfoList) != 0 {
		t.Fatal(list)
	}

	// The chat tells the story.
	chats, err := s.GetChatLogList(other, CircleChatLogQuery{})
	if err != nil {
		t.Fatal(err)
	}
	var types []enums.ChatType
	for _, c := range chats.CircleChatLogList {
		types = append(types, c.ChatType)
	}
	want := []enums.ChatType{11, 13, 13, 16, 15, 12, 14, 13, 14}
	if len(types) != len(want) {
		t.Fatal(types)
	}
	for i := range want {
		if types[i] != want[i] {
			t.Fatal(types)
		}
	}
	// Notices, as officially: no id, player or time, the player named in
	// the comment, and no commenters.
	if len(chats.CommenterInfoList) != 0 || chats.LatestChatOrderID != chats.CircleChatLogList[len(want)-1].OrderID || chats.PollingInterval != 5000 {
		t.Fatal(chats.CommenterInfoList, chats.LatestChatOrderID, chats.PollingInterval)
	}
	for _, c := range chats.CircleChatLogList {
		if c.DChatDatasID != "" || c.PlayerID != "" || c.CreateTime != nil || !strings.HasSuffix(c.Comment, "ました") {
			t.Fatalf("notice = %+v", c)
		}
	}
	if c := chats.CircleChatLogList[len(want)-2]; c.Comment != "thirdがサークルに加入しました" {
		t.Fatalf("join notice = %q", c.Comment)
	}

	if r, err := s.SetDissolution(other); err != nil || !r.Result {
		t.Fatal(r, err)
	}
	if _, err := users.UserCircle(third.ID); !errors.Is(err, userdata.ErrNotFound) {
		t.Fatal("member left in a dissolved circle:", err)
	}
}

func TestCircleChatAndDonation(t *testing.T) {
	s, users, me, other, _ := newCircleTest(t)
	created, err := s.SetCreate(me, &dto.CircleSetCreateRequest{GuildSetting: circleSetting("club", enums.GuildPolicyRecruitingAutomaticApproval)})
	if err != nil {
		t.Fatal(err)
	}
	room := created.CircleInfo.DChatRoomsID
	if r, err := s.SetJoin(other, &dto.CircleKeyRequest{SearchGuildKey: created.CircleInfo.SearchGuildKey}); err != nil || !r.Result {
		t.Fatal(r, err)
	}
	if _, err := s.SetChatMessage(other, &dto.CircleSetChatMessageRequest{GuildChatInfo: `{"d_chat_rooms_id":"x","chat_comment":"hi"}`}); !errors.Is(err, ErrBadRequest) {
		t.Fatal("wrong room accepted:", err)
	}
	if r, err := s.SetChatMessage(other, &dto.CircleSetChatMessageRequest{GuildChatInfo: `{"d_chat_rooms_id":"` + room + `","chat_comment":"hi"}`}); err != nil || r.ChatComment != "hi" {
		t.Fatal(r, err)
	}
	if r, err := s.SetItemRequest(me, &dto.CircleSetItemRequestRequest{RequestItemInfo: `{"d_chat_rooms_id":"` + room + `","m_items_id":100,"item_num":3}`}); err != nil || !r.Result {
		t.Fatal(r, err)
	}
	if r, _ := s.SetItemRequest(me, &dto.CircleSetItemRequestRequest{RequestItemInfo: `{"d_chat_rooms_id":"` + room + `","m_items_id":100,"item_num":1}`}); r.Result {
		t.Fatal("two open requests")
	}
	reqs, err := s.GetChatLogList(other, CircleChatLogQuery{IsItemRequest: true})
	if err != nil || len(reqs.CircleChatLogList) != 1 || reqs.CircleChatLogList[0].Comment != "100,3,0" {
		t.Fatal(reqs, err)
	}
	chatID := reqs.CircleChatLogList[0].DChatDatasID
	donate := func(u *userdata.User, n int) dto.CircleResultResponse {
		r, err := s.SetDonation(u, &dto.CircleSetDonationRequest{DonationItemInfo: `{"d_chat_datas_id":"` + chatID + `","item_num":` + string(rune('0'+n)) + `}`})
		if err != nil {
			t.Fatal(err)
		}
		return r
	}
	if donate(other, 2).Result {
		t.Fatal("donated items not owned")
	}
	if err := users.AddItem(other.ID, &userdata.Item{ID: "i1", ItemID: 100, Num: 5}); err != nil {
		t.Fatal(err)
	}
	if !donate(other, 2).Result || donate(other, 2).Result || !donate(other, 1).Result {
		t.Fatal("donations")
	}
	top, err := s.GetCircleTopInfo(me)
	if err != nil || top.ItemRequestResult.ItemID != 100 || top.ItemRequestResult.Num != 3 {
		t.Fatal(top.ItemRequestResult, err)
	}
	if top, _ := s.GetCircleTopInfo(me); top.ItemRequestResult.Num != 0 {
		t.Fatal("donations shown twice")
	}
	items, _ := users.Items(me.ID)
	if len(items) != 1 || items[0].Num != 3 {
		t.Fatal(items)
	}
	after, err := s.GetChatLogList(me, CircleChatLogQuery{DiffOrderID: reqs.CircleChatLogList[0].OrderID - 1})
	if err != nil || len(after.CircleChatLogList) != 1 || after.CircleChatLogList[0].Comment != "100,3,3" {
		t.Fatal(after, err)
	}
	if _, err := s.GetChatLogList(&userdata.User{ID: 999, PlayerID: "NONE"}, CircleChatLogQuery{}); !errors.Is(err, ErrBadRequest) {
		t.Fatal("chat of no circle:", err)
	}
}

// Leaving or dissolving a circle keeps the player from joining or founding
// one for 24 hours (official 401 06036_011307); being put out does not.
func TestCircleRejoinWait(t *testing.T) {
	s, _, me, other, third := newCircleTest(t)
	isWait := func(err error) bool {
		var apiErr *APIError
		return errors.As(err, &apiErr) && apiErr.Status == 401 && apiErr.Code == "06036_011307"
	}
	a, err := s.SetCreate(me, &dto.CircleSetCreateRequest{GuildSetting: circleSetting("a", enums.GuildPolicyRecruitingAutomaticApproval)})
	if err != nil {
		t.Fatal(err)
	}
	b, err := s.SetCreate(other, &dto.CircleSetCreateRequest{GuildSetting: circleSetting("b", enums.GuildPolicyRecruitingAutomaticApproval)})
	if err != nil {
		t.Fatal(err)
	}
	if r, err := s.SetJoin(third, &dto.CircleKeyRequest{SearchGuildKey: a.CircleInfo.SearchGuildKey}); err != nil || !r.Result {
		t.Fatal(r, err)
	}
	// ME puts THIRD out: THIRD may join again at once.
	if r, err := s.SetExpulsion(me, &dto.CirclePlayerRequest{PlayerID: "THIRD"}); err != nil || !r.Result {
		t.Fatal(r, err)
	}
	if r, err := s.SetJoin(third, &dto.CircleKeyRequest{SearchGuildKey: b.CircleInfo.SearchGuildKey}); err != nil || !r.Result {
		t.Fatal("an expelled player could not join:", r, err)
	}
	// THIRD leaves, ME dissolves: both wait.
	if r, err := s.SetOut(third); err != nil || !r.Result {
		t.Fatal(r, err)
	}
	if _, err := s.SetJoin(third, &dto.CircleKeyRequest{SearchGuildKey: b.CircleInfo.SearchGuildKey}); !isWait(err) {
		t.Fatal("joined right after leaving:", err)
	}
	if r, err := s.SetDissolution(me); err != nil || !r.Result {
		t.Fatal(r, err)
	}
	if _, err := s.SetJoin(me, &dto.CircleKeyRequest{SearchGuildKey: b.CircleInfo.SearchGuildKey}); !isWait(err) {
		t.Fatal("joined right after dissolving:", err)
	}
	if _, err := s.SetCreate(me, &dto.CircleSetCreateRequest{GuildSetting: circleSetting("c", 1)}); !isWait(err) {
		t.Fatal("founded right after dissolving:", err)
	}
	if err := s.checkRejoinWait("test", me, time.Now().Add(circleRejoinWait+time.Minute)); err != nil {
		t.Fatal("still waiting after 24 hours:", err)
	}
}
