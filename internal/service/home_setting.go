package service

import (
	"encoding/json"
	"maps"
	"slices"

	"link-like-lovelive/internal/dto"
	"link-like-lovelive/internal/enums"
	"link-like-lovelive/internal/gamedata"
	"link-like-lovelive/internal/userdata"
)

// HomeSettingService handles what the client reports about its home screen
// settings. The settings themselves live on the device; the server only
// counts the beginner missions they complete.
type HomeSettingService struct {
	store    *gamedata.Store
	users    userdata.Store
	profiles *ProfileService
}

func NewHomeSettingService(store *gamedata.Store, users userdata.Store, profiles *ProfileService) *HomeSettingService {
	return &HomeSettingService{store: store, users: users, profiles: profiles}
}

// GetCustomSetting lists what the player owns for customizing the home
// screen and profile: sticker ids, card ids (card_datas) and icon frames,
// with the player's profile.
func (s *HomeSettingService) GetCustomSetting(u *userdata.User) (dto.HomeGetCustomSettingResponse, error) {
	stickers, err := s.users.Stickers(u.ID)
	if err != nil {
		return dto.HomeGetCustomSettingResponse{}, err
	}
	cards, err := memberCards(s.store, s.users, u)
	if err != nil {
		return dto.HomeGetCustomSettingResponse{}, err
	}
	frames, err := s.users.IconFrames(u.ID)
	if err != nil {
		return dto.HomeGetCustomSettingResponse{}, err
	}
	info, err := s.profiles.profileInfo(u)
	if err != nil {
		return dto.HomeGetCustomSettingResponse{}, err
	}
	resp := dto.HomeGetCustomSettingResponse{
		StickerInfoList:  slices.Sorted(maps.Keys(stickers)),
		UserCardDataList: make([]int, 0, len(cards)),
		UserIconFrame:    make([]dto.UserIconFrame, 0, len(frames)),
		ProfileInfo:      info,
	}
	if resp.StickerInfoList == nil {
		resp.StickerInfoList = []int{}
	}
	for _, c := range cards {
		resp.UserCardDataList = append(resp.UserCardDataList, c.CardDatasID)
	}
	slices.Sort(resp.UserCardDataList)
	for _, f := range frames {
		resp.UserIconFrame = append(resp.UserIconFrame, dto.UserIconFrame{FrameID: int64(f.FrameID), PickupTime: f.PickupAt})
	}
	return resp, nil
}

// clockSetting is the part of the client's clock setting JSON the server reads.
type clockSetting struct {
	IsDispOn bool `json:"_IsDispOn"`
	TypeID   int  `json:"_TypeId"`
	ColorID  int  `json:"_CollorId"`
}

func parseClock(s string) (clockSetting, bool) {
	var c clockSetting
	if s == "" || json.Unmarshal([]byte(s), &c) != nil {
		return c, false
	}
	return c, true
}

// NotifyWallpaperSetting counts the home setting beginner missions: a
// wallpaper was set (either wallpaper setting is non-empty), the clock is
// shown, or the clock design (type or color) changed.
func (s *HomeSettingService) NotifyWallpaperSetting(u *userdata.User, req *dto.NotifyWallpaperSettingRequest) (dto.Empty, error) {
	var conds []enums.MissionConditionType
	if req.WallpaperDetailSettingInfo != "" || req.WallpaperSimpleSettingInfo != "" {
		conds = append(conds, enums.MissionConditionHomeWallpaperChange)
	}
	before, okBefore := parseClock(req.BeforeClockSettingInfo)
	after, okAfter := parseClock(req.AfterClockSettingInfo)
	if okAfter && after.IsDispOn {
		conds = append(conds, enums.MissionConditionDisplayClockToHomeScreen)
	}
	if okBefore && okAfter && (before.TypeID != after.TypeID || before.ColorID != after.ColorID) {
		conds = append(conds, enums.MissionConditionChangeClockDesign)
	}
	for _, c := range conds {
		if err := countMission(s.store, s.users, u, c); err != nil {
			return dto.Empty{}, err
		}
	}
	return dto.Empty{}, nil
}
