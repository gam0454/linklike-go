package service

import (
	"errors"
	"path/filepath"
	"testing"

	"link-like-lovelive/internal/dto"
	"link-like-lovelive/internal/gamedata"
	"link-like-lovelive/internal/userdata"
)

func TestWebviewLiveLogin(t *testing.T) {
	users, err := userdata.OpenSQLite(filepath.Join(t.TempDir(), "user.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer users.Close()
	u, err := users.CreateUser(&userdata.NewUser{User: userdata.User{PlayerID: "WEB1", DeviceSpecificID: "d"}})
	if err != nil {
		t.Fatal(err)
	}
	s := NewWebviewService(&gamedata.Store{}, users)
	var apiErr *APIError
	if _, err := s.LiveLogin(&dto.WebviewLiveLoginRequest{PlayerID: "WEB1", Password: "pw"}); !errors.As(err, &apiErr) {
		t.Fatal("logged in without a password set:", err)
	}
	if err := NewAccountService(nil, users).SetTransferPassword(u, "pw"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.LiveLogin(&dto.WebviewLiveLoginRequest{PlayerID: "WEB1", Password: "bad"}); !errors.As(err, &apiErr) {
		t.Fatal("wrong password accepted:", err)
	}
	r, err := s.LiveLogin(&dto.WebviewLiveLoginRequest{PlayerID: "WEB1", Password: "pw"})
	if err != nil || r.SessionToken == "" {
		t.Fatal(r, err)
	}
	if _, err := s.LiveInfo(&dto.WebviewLiveRequest{LiveID: "nope"}); !errors.Is(err, ErrBadRequest) {
		t.Fatal("unknown live:", err)
	}
}
