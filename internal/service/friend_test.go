package service

import (
	"errors"
	"testing"

	"link-like-lovelive/internal/dto"
	"link-like-lovelive/internal/enums"
	"link-like-lovelive/internal/gamedata"
	"link-like-lovelive/internal/userdata"
)

func TestFollow(t *testing.T) {
	p, users, me, other := newProfileTest(t)
	s := NewFollowService(p.store, users, p)

	if r, err := s.SearchID(me, &dto.FollowSearchIdRequest{PlayerID: "NOBODY"}); err != nil || r.ResultCode != enums.FollowSearchIDResultNotExists {
		t.Fatal(r, err)
	}
	rec, err := s.RecommendList(me)
	if err != nil || len(rec.RecommendInfoList) != 1 || rec.RecommendInfoList[0].PlayerID != "OTHER" {
		t.Fatal(rec, err)
	}
	if _, err := s.SetFollow(me, &dto.FollowSetFollowRequest{FollowType: enums.FollowTypeFollow, PlayerID: "ME"}); !errors.Is(err, ErrBadRequest) {
		t.Fatal("followed self:", err)
	}
	if r, err := s.SetFollow(me, &dto.FollowSetFollowRequest{FollowType: enums.FollowTypeFollow, PlayerID: "OTHER"}); err != nil || r.ResultCode != enums.FollowSetFollowResultSuccess {
		t.Fatal(r, err)
	}
	l, err := s.GetList(me)
	if err != nil || len(l.FollowInfoList) != 1 || l.FollowInfoList[0].FollowStatus != enums.FollowStatusFollowing || l.FollowInfoList[0].FollowerStatus != enums.FollowerStatusNotFollower {
		t.Fatal(l, err)
	}
	if rec, _ := s.RecommendList(me); len(rec.RecommendInfoList) != 0 {
		t.Fatal("followed player still recommended")
	}
	f, err := s.GetFollowerList(other, &dto.FollowGetFollowerListRequest{OrderType: enums.FollowOrderTypeFanLevel})
	if err != nil || len(f.FollowerInfoList) != 1 || f.FollowerInfoList[0].PlayerID != "ME" || f.FollowerInfoList[0].FollowerStatus != enums.FollowerStatusFollower {
		t.Fatal(f, err)
	}
	info, err := p.GetInfo(me, &dto.ProfileGetInfoRequest{PlayerID: "OTHER"})
	if err != nil || info.FollowStatus != enums.FollowStatusFollowing || info.FriendRequestStatus != enums.FriendRequestStatusRequestable {
		t.Fatal(info, err)
	}

	// OTHER drops ME as a follower.
	if _, err := s.SetFollow(other, &dto.FollowSetFollowRequest{FollowType: enums.FollowTypeUnfollowFollower, PlayerID: "ME"}); err != nil {
		t.Fatal(err)
	}
	if l, _ := s.GetList(me); len(l.FollowInfoList) != 0 {
		t.Fatal("still following", l)
	}
	// Muting blocks following, both ways.
	if err := users.SetMute(other.ID, me.ID, true); err != nil {
		t.Fatal(err)
	}
	if r, _ := s.SetFollow(me, &dto.FollowSetFollowRequest{FollowType: enums.FollowTypeFollow, PlayerID: "OTHER"}); r.ResultCode != enums.FollowSetFollowResultTargetMute {
		t.Fatal(r)
	}
	if r, _ := s.SetFollow(other, &dto.FollowSetFollowRequest{FollowType: enums.FollowTypeFollow, PlayerID: "ME"}); r.ResultCode != enums.FollowSetFollowResultMute {
		t.Fatal(r)
	}
}

func TestFollowLimit(t *testing.T) {
	p, users, me, _ := newProfileTest(t)
	s := NewFollowService(p.store, users, p)
	for i := range followMaxCount {
		v, err := users.CreateUser(&userdata.NewUser{User: userdata.User{PlayerID: "F" + string(rune('A'+i)), DeviceSpecificID: "f" + string(rune('A'+i))}})
		if err != nil {
			t.Fatal(err)
		}
		if err := users.SetFollow(me.ID, v.ID, true); err != nil {
			t.Fatal(err)
		}
	}
	if r, _ := s.SetFollow(me, &dto.FollowSetFollowRequest{FollowType: enums.FollowTypeFollow, PlayerID: "OTHER"}); r.ResultCode != enums.FollowSetFollowResultMyFollowLimitExceeded {
		t.Fatal(r)
	}
}

func TestFriend(t *testing.T) {
	p, users, me, other := newProfileTest(t)
	s := NewFriendService(users, p)

	rec, err := s.SearchRecommend(me)
	if err != nil || len(rec.FriendInfoList) != 1 || rec.FriendInfoList[0].FriendRequestStatus != enums.FriendRequestStatusRequestable {
		t.Fatal(rec, err)
	}
	if r, err := s.SearchName(me, &dto.FriendSearchNameRequest{Name: "oth"}); err != nil || len(r.FriendInfoList) != 1 {
		t.Fatal(r, err)
	}
	if r, _ := s.SearchName(me, &dto.FriendSearchNameRequest{Name: "%"}); len(r.FriendInfoList) != 0 {
		t.Fatal("% matched", r)
	}
	if r, err := s.SetRequest(me, &dto.FriendSetRequestRequest{PlayerID: "OTHER"}); err != nil || !r.Result {
		t.Fatal(r, err)
	}
	mine, _ := s.GetRequestList(me)
	theirs, _ := s.GetRequestList(other)
	if len(mine.FriendRequestInfoData.RequestingList) != 1 || len(theirs.FriendRequestInfoData.WaitingList) != 1 || len(theirs.FriendRequestInfoData.RequestingList) != 0 {
		t.Fatal(mine, theirs)
	}
	id := theirs.FriendRequestInfoData.WaitingList[0].DFriendRequestsID
	if r, _ := s.SearchPlayerID(me, &dto.FriendSearchPlayerIdRequest{PlayerID: "OTHER"}); r.FriendInfo.FriendRequestStatus != enums.FriendRequestStatusRequestedInProgress {
		t.Fatal(r)
	}
	if r, _ := s.SearchPlayerID(other, &dto.FriendSearchPlayerIdRequest{PlayerID: "ME"}); r.FriendInfo.FriendRequestStatus != enums.FriendRequestStatusApprovalWaiting {
		t.Fatal(r)
	}
	// Only the receiver can approve.
	if _, err := s.SetApprovalRequest(me, &dto.FriendSetApprovalRequestRequest{DFriendRequestsID: id}); !errors.Is(err, ErrBadRequest) {
		t.Fatal("sender approved:", err)
	}
	if r, err := s.SetApprovalRequest(other, &dto.FriendSetApprovalRequestRequest{DFriendRequestsID: id}); err != nil || !r.Result {
		t.Fatal(r, err)
	}
	l, err := s.GetList(me, &dto.FriendGetListRequest{OrderType: enums.FriendOrderTypeRegist})
	if err != nil || len(l.FriendInfoList) != 1 || l.FriendInfoList[0].FriendRequestStatus != enums.FriendRequestStatusAlreadyFriend || l.FriendInfoList[0].DFriendsID == "" || l.FriendInfoList[0].FriendNum != 1 {
		t.Fatal(l, err)
	}
	if r, _ := s.GetRequestList(other); len(r.FriendRequestInfoData.WaitingList) != 0 {
		t.Fatal("request left after approval")
	}
	if _, err := s.SetBreakOff(me, &dto.FriendSetBreakOffRequest{PlayerID: "OTHER"}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.SetBreakOff(me, &dto.FriendSetBreakOffRequest{PlayerID: "OTHER"}); !errors.Is(err, ErrBadRequest) {
		t.Fatal("broke off twice:", err)
	}

	// Asking someone who already asked you makes you friends.
	s.SetRequest(other, &dto.FriendSetRequestRequest{PlayerID: "ME"})
	if r, err := s.SetRequest(me, &dto.FriendSetRequestRequest{PlayerID: "OTHER"}); err != nil || !r.Result {
		t.Fatal(r, err)
	}
	if st, _ := users.FriendState(me.ID, other.ID); st != userdata.FriendStateFriend {
		t.Fatal("not friends", st)
	}
	s.SetBreakOff(me, &dto.FriendSetBreakOffRequest{PlayerID: "OTHER"})

	// Cancel and refuse.
	s.SetRequest(me, &dto.FriendSetRequestRequest{PlayerID: "OTHER"})
	r, _ := s.GetRequestList(me)
	id = r.FriendRequestInfoData.RequestingList[0].DFriendRequestsID
	if _, err := s.SetRefuseRequestAll(me, &dto.FriendSetRefuseRequestAllRequest{DFriendRequestsIDList: []string{id}}); !errors.Is(err, ErrBadRequest) {
		t.Fatal("sender refused:", err)
	}
	if _, err := s.SetRequestCancel(me, &dto.FriendSetRequestCancelRequest{DFriendRequestsIDList: []string{id}}); err != nil {
		t.Fatal(err)
	}
	s.SetRequest(me, &dto.FriendSetRequestRequest{PlayerID: "OTHER"})
	r, _ = s.GetRequestList(other)
	if _, err := s.SetRefuseRequestAll(other, &dto.FriendSetRefuseRequestAllRequest{DFriendRequestsIDList: []string{r.FriendRequestInfoData.WaitingList[0].DFriendRequestsID}}); err != nil {
		t.Fatal(err)
	}
	if st, _ := users.FriendState(me.ID, other.ID); st != userdata.FriendStateNone {
		t.Fatal("request left", st)
	}
}

func TestFollowCards(t *testing.T) {
	p, users, me, _ := newProfileTest(t)
	p.store.CardDatas = gamedata.NewOrderedMap[int, *gamedata.CardDatasRecord]()
	p.store.CardRarities = gamedata.NewOrderedMap[int, *gamedata.CardRaritiesRecord]()
	for _, id := range []int{100, 200} {
		p.store.CardDatas.Put(id, &gamedata.CardDatasRecord{ID: id, CharactersID: 1021})
	}
	lender, err := users.CreateUser(&userdata.NewUser{
		User:  userdata.User{PlayerID: "LENDER", DeviceSpecificID: "d3", Name: "lender"},
		Cards: []userdata.Card{{CardDatasID: 100, StyleLevel: 1}, {CardDatasID: 200, StyleLevel: 1}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := users.SetFriendCards(lender.ID, map[int]int{int(enums.FollowCardTypeRhythmGame): 200}); err != nil {
		t.Fatal(err)
	}
	if cards, err := followCards(p.store, users, p.fan, me, enums.FollowCardTypeRhythmGame); err != nil || len(cards) != 0 {
		t.Fatal("cards before following:", cards, err)
	}
	if err := users.SetFollow(me.ID, lender.ID, true); err != nil {
		t.Fatal(err)
	}
	rhythm, err := followCards(p.store, users, p.fan, me, enums.FollowCardTypeRhythmGame)
	if err != nil || len(rhythm) != 1 || rhythm[0].PlayerID != "LENDER" || rhythm[0].FriendCardInfo.CardDatasID != 200 || rhythm[0].FriendStatus != enums.FollowFriendStatusFollow {
		t.Fatal(rhythm, err)
	}
	// Unset: the default card (lowest id).
	stage, err := followCards(p.store, users, p.fan, me, enums.FollowCardTypeSchoolIdolStage)
	if err != nil || len(stage) != 1 || stage[0].FriendCardInfo.CardDatasID != 100 {
		t.Fatal(stage, err)
	}

	id := rhythm[0].FriendCardInfo.DCardDatasID
	if err := checkFollowCard(p.store, users, p.fan, me, enums.FollowCardTypeRhythmGame, "", ""); err != nil {
		t.Fatal(err)
	}
	if err := checkFollowCard(p.store, users, p.fan, me, enums.FollowCardTypeRhythmGame, "LENDER", id); err != nil {
		t.Fatal(err)
	}
	if err := checkFollowCard(p.store, users, p.fan, me, enums.FollowCardTypeSchoolIdolStage, "LENDER", id); !errors.Is(err, ErrBadRequest) {
		t.Fatal("wrong type accepted:", err)
	}
	if err := checkFollowCard(p.store, users, p.fan, me, enums.FollowCardTypeRhythmGame, "OTHER", id); !errors.Is(err, ErrBadRequest) {
		t.Fatal("unfollowed player accepted:", err)
	}
}
