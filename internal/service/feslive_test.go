package service

import (
	"errors"
	"testing"

	"link-like-lovelive/internal/dto"
)

func TestFesliveHasNoLives(t *testing.T) {
	s := NewFesliveService()
	list, err := s.GetList()
	if err != nil || list.FesliveInfo == nil || len(list.FesliveInfo) != 0 {
		t.Fatalf("GetList = %+v, %v; want an empty, non-nil list", list, err)
	}
	if _, err := s.Live("enter")(&dto.FesliveLiveRequest{LiveID: "x"}); !errors.Is(err, ErrBadRequest) {
		t.Errorf("enter err = %v, want ErrBadRequest", err)
	}
	if err := s.LiveQuery("live_info", "x"); !errors.Is(err, ErrBadRequest) {
		t.Errorf("live_info err = %v, want ErrBadRequest", err)
	}
	if _, err := s.SetPrize(&dto.FesliveSetPrizeRequest{}); !errors.Is(err, ErrBadRequest) {
		t.Errorf("set_prize err = %v, want ErrBadRequest", err)
	}
	if _, err := s.GetGiftShopList(&dto.FesliveGetGiftShopListRequest{}); !errors.Is(err, ErrBadRequest) {
		t.Errorf("get_gift_shop_list err = %v, want ErrBadRequest", err)
	}
}
