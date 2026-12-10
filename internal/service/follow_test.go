package service

import (
	"errors"
	"path/filepath"
	"testing"

	"link-like-lovelive/internal/dto"
	"link-like-lovelive/internal/gamedata"
	"link-like-lovelive/internal/userdata"
)

func TestSetFriendCard(t *testing.T) {
	users, err := userdata.OpenSQLite(filepath.Join(t.TempDir(), "user.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer users.Close()
	u, err := users.CreateUser(&userdata.NewUser{
		User:  userdata.User{PlayerID: "P", DeviceSpecificID: "d"},
		Cards: []userdata.Card{{CardDatasID: 100, StyleLevel: 1}, {CardDatasID: 200, StyleLevel: 1}},
	})
	if err != nil {
		t.Fatal(err)
	}
	store := &gamedata.Store{CardDatas: gamedata.NewOrderedMap[int, *gamedata.CardDatasRecord]()}
	for _, id := range []int{100, 200, 300} {
		store.CardDatas.Put(id, &gamedata.CardDatasRecord{ID: id})
	}
	s := NewFollowService(store, users, nil)

	if _, err := s.SetFriendCard(u, &dto.FollowSetFriendCardRequest{SchoolIdolStageCardID: "300"}); !errors.Is(err, ErrBadRequest) {
		t.Fatalf("unowned card: %v", err)
	}
	if r, err := s.SetFriendCard(u, &dto.FollowSetFriendCardRequest{SchoolIdolStageCardID: "100", RhythmGameCardID: "200"}); err != nil || !r.Result {
		t.Fatal(r, err)
	}
	if got, _ := users.FriendCards(u.ID); got[1] != 100 || got[2] != 200 {
		t.Fatalf("friend cards = %v", got)
	}
	if _, err := s.SetFriendCard(u, &dto.FollowSetFriendCardRequest{RhythmGameCardID: "100"}); err != nil {
		t.Fatal(err)
	}
	// An empty id keeps that type as it was.
	if got, _ := users.FriendCards(u.ID); got[1] != 100 || got[2] != 100 {
		t.Fatalf("friend cards after partial set = %v", got)
	}
}
