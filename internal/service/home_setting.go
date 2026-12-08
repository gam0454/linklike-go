package service

import (
	"encoding/json"

	"link-like-lovelive/internal/dto"
	"link-like-lovelive/internal/enums"
	"link-like-lovelive/internal/gamedata"
	"link-like-lovelive/internal/userdata"
)

// HomeSettingService handles what the client reports about its home screen
// settings. The settings themselves live on the device; the server only
// counts the beginner missions they complete.
type HomeSettingService struct {
	store *gamedata.Store
	users userdata.Store
}

func NewHomeSettingService(store *gamedata.Store, users userdata.Store) *HomeSettingService {
	return &HomeSettingService{store: store, users: users}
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
