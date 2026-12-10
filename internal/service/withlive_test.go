package service

import (
	"errors"
	"testing"

	"link-like-lovelive/internal/dto"
)

func TestWithliveHasNoLives(t *testing.T) {
	s := NewWithliveService()
	list, err := s.GetList()
	if err != nil || list.WithliveInfo == nil || len(list.WithliveInfo) != 0 {
		t.Fatalf("GetList = %+v, %v; want an empty, non-nil list", list, err)
	}
	if _, err := s.Live("enter")(&dto.WithliveLiveRequest{LiveID: "x"}); !errors.Is(err, ErrBadRequest) {
		t.Errorf("enter err = %v, want ErrBadRequest", err)
	}
	if err := s.LiveQuery("live_info", "x"); !errors.Is(err, ErrBadRequest) {
		t.Errorf("live_info err = %v, want ErrBadRequest", err)
	}
	if _, err := s.SetStar(&dto.WithliveSetStarRequest{}); !errors.Is(err, ErrBadRequest) {
		t.Errorf("set_star err = %v, want ErrBadRequest", err)
	}
}
