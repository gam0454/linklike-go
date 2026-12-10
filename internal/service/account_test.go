package service

import (
	"errors"
	"path/filepath"
	"testing"

	_ "modernc.org/sqlite"

	"link-like-lovelive/internal/dto"
	"link-like-lovelive/internal/enums"
	"link-like-lovelive/internal/userdata"
)

func TestConnectTransfersAccount(t *testing.T) {
	users, err := userdata.OpenSQLite(filepath.Join(t.TempDir(), "user.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer users.Close()
	u, err := users.CreateUser(&userdata.NewUser{User: userdata.User{PlayerID: "PLAYER001", DeviceSpecificID: "old-device", Name: "そよ"}})
	if err != nil {
		t.Fatal(err)
	}
	s := NewAccountService(nil, users)

	authcode := enums.ProviderAuthcode
	google := enums.ProviderGoogle
	connect := func(provider *enums.Provider, player, password string) (dto.ConnectResponse, error) {
		return s.Connect(nil, &dto.ConnectRequest{Provider: provider, PlayerID: player, IDToken: password})
	}
	wantConnectError := func(name string, err error) {
		t.Helper()
		var apiErr *APIError
		if !errors.As(err, &apiErr) || apiErr.Status != 400 || apiErr.Code != "02008_300201" {
			t.Fatalf("%s: got %v, want 400 02008_300201", name, err)
		}
	}

	_, err = connect(&authcode, "PLAYER001", "secret")
	wantConnectError("no password set yet", err)

	if _, err := s.SetConnectData(u, &dto.SetConnectDataRequest{Provider: &google, IDToken: "secret"}); !errors.Is(err, ErrBadRequest) {
		t.Fatalf("set_connect_data with google: got %v, want ErrBadRequest", err)
	}
	if _, err := s.SetConnectData(u, &dto.SetConnectDataRequest{Provider: &authcode}); !errors.Is(err, ErrBadRequest) {
		t.Fatalf("set_connect_data with empty password: got %v, want ErrBadRequest", err)
	}
	if resp, err := s.SetConnectData(u, &dto.SetConnectDataRequest{Provider: &authcode, IDToken: "secret"}); err != nil || !resp.Result {
		t.Fatalf("set_connect_data: %+v %v", resp, err)
	}

	_, err = connect(&authcode, "PLAYER001", "wrong")
	wantConnectError("wrong password", err)
	_, err = connect(&authcode, "NOBODY", "secret")
	wantConnectError("unknown player", err)
	_, err = connect(&google, "PLAYER001", "secret")
	wantConnectError("unsupported provider", err)
	_, err = connect(nil, "PLAYER001", "secret")
	wantConnectError("missing provider", err)
	_, err = connect(&authcode, "PLAYER001", "")
	wantConnectError("empty password", err)

	// A failed attempt must not move the account.
	if _, err := users.UserByDeviceID("old-device"); err != nil {
		t.Fatalf("old device lost the account after failed attempts: %v", err)
	}

	resp, err := connect(&authcode, "PLAYER001", "secret")
	if err != nil {
		t.Fatal(err)
	}
	if resp.PlayerID != "PLAYER001" || resp.PlayerName != "そよ" || resp.DeviceSpecificID == "" || resp.DeviceSpecificID == "old-device" {
		t.Fatalf("unexpected response %+v", resp)
	}
	if _, err := users.UserByDeviceID("old-device"); !errors.Is(err, userdata.ErrNotFound) {
		t.Fatalf("old device still finds the account: %v", err)
	}
	moved, err := users.UserByDeviceID(resp.DeviceSpecificID)
	if err != nil || moved.ID != u.ID {
		t.Fatalf("new device does not find the account: %v %+v", err, moved)
	}

	// The password stays valid for the next transfer.
	if _, err := connect(&authcode, "PLAYER001", "secret"); err != nil {
		t.Fatalf("second transfer: %v", err)
	}
}
