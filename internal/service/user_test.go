package service

import (
	"path/filepath"
	"testing"

	"link-like-lovelive/internal/dto"
	"link-like-lovelive/internal/enums"
	"link-like-lovelive/internal/gamedata"
	"link-like-lovelive/internal/userdata"
)

func TestLoginUnknownDeviceWithPlayerID(t *testing.T) {
	users, err := userdata.OpenSQLite(filepath.Join(t.TempDir(), "user.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer users.Close()
	if _, err := users.CreateUser(&userdata.NewUser{User: userdata.User{PlayerID: "TAKEN0001", DeviceSpecificID: "dev-now"}}); err != nil {
		t.Fatal(err)
	}
	store := &gamedata.Store{
		CardDatas:  gamedata.NewOrderedMap[int, *gamedata.CardDatasRecord](),
		CardSeries: gamedata.NewOrderedMap[int, *gamedata.CardSeriesRecord](),
	}
	s := NewUserService(store, NewSessionService(store, users), users)

	// The account moved to another device: the old device gets no account.
	got, err := s.Login(nil, &dto.UserLoginRequest{DeviceSpecificID: "dev-old", PlayerID: "TAKEN0001"})
	if err != nil {
		t.Fatal(err)
	}
	if got.Type != enums.UserTypeTemporary {
		t.Fatalf("type = %v, want temporary", got.Type)
	}
	if _, err := users.UserByDeviceID("dev-old"); err != userdata.ErrNotFound {
		t.Fatalf("an account was created for dev-old: %v", err)
	}

	// An unknown player id (old stateless server install) still gets one.
	got, err = s.Login(nil, &dto.UserLoginRequest{DeviceSpecificID: "dev-legacy", PlayerID: "LEGACY001"})
	if err != nil {
		t.Fatal(err)
	}
	if u, err := users.UserByDeviceID("dev-legacy"); err != nil || u.PlayerID != "LEGACY001" || got.Type != enums.UserTypeRegisterd {
		t.Fatalf("legacy login: %+v %v %v", u, err, got.Type)
	}
}
