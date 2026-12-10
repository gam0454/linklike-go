package service

import (
	"errors"
	"testing"

	"link-like-lovelive/internal/dto"
	"link-like-lovelive/internal/gamedata"
)

func TestCheckNGWords(t *testing.T) {
	store := &gamedata.Store{NGWords: []string{"ngword", "ばか"}}
	for _, c := range []struct {
		text string
		ng   bool
	}{
		{"よろしくお願いします！ngword", true}, // a word at the end, as in the official capture
		{"NGWORD", true},
		{"ＮＧＷＯＲＤ", true},
		{"ばかみたい", true},
		{"よろしくお願いします！", false},
		{"", false},
	} {
		err := checkNGWords(store, "test", c.text)
		var apiErr *APIError
		if got := errors.As(err, &apiErr) && apiErr.Status == 400 && apiErr.Code == "00020_121802"; got != c.ng {
			t.Errorf("%q: NG = %v (%v), want %v", c.text, got, err, c.ng)
		}
	}
}

func TestSetCommentRefusesNGWords(t *testing.T) {
	p, users, me, _ := newProfileTest(t)
	p.store.NGWords = []string{"ngword"}
	const ng = "よろしくお願いします！ngword"
	if _, err := p.SetComment(me, &dto.ProfileSetCommentRequest{Comment: ng}); err == nil {
		t.Fatal("an NG comment was saved")
	}
	if u, _ := users.UserByPlayerID(me.PlayerID); u != nil && u.Comment == ng {
		t.Fatal("the NG comment is stored")
	}
	if r, err := p.SetComment(me, &dto.ProfileSetCommentRequest{Comment: "よろしく"}); err != nil || !r.Result {
		t.Fatal(r, err)
	}
}
