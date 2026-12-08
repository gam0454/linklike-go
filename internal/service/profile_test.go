package service

import (
	"path/filepath"
	"testing"

	"link-like-lovelive/internal/dto"
	"link-like-lovelive/internal/userdata"
)

func TestSetComment(t *testing.T) {
	users, err := userdata.OpenSQLite(filepath.Join(t.TempDir(), "user.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer users.Close()
	u, err := users.CreateUser(&userdata.NewUser{User: userdata.User{PlayerID: "P", DeviceSpecificID: "d", Comment: "old"}})
	if err != nil {
		t.Fatal(err)
	}
	store := fanTestStore()
	s := NewProfileService(store, users, NewFanLevelService(store, users))

	for _, c := range []string{"よろしくお願いします！", ""} {
		if r, err := s.SetComment(u, &dto.ProfileSetCommentRequest{Comment: c}); err != nil || !r.Result {
			t.Fatal(r, err)
		}
		got, err := users.UserByPlayerID("P")
		if err != nil {
			t.Fatal(err)
		}
		if got.Comment != c {
			t.Fatalf("comment = %q, want %q", got.Comment, c)
		}
	}
}
