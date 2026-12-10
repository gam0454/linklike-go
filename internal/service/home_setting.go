package service

import (
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"time"

	"link-like-lovelive/internal/dto"
	"link-like-lovelive/internal/enums"
	"link-like-lovelive/internal/gamedata"
	"link-like-lovelive/internal/userdata"
	"link-like-lovelive/internal/util"
)

// HomeSettingService handles the home screen settings: what the client
// reports (the settings it keeps on the device) and the wallpapers and
// clock it saves on the server, counting the beginner missions they
// complete.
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
	if err := awardStickers(s.store, s.users, u, time.Now()); err != nil {
		return dto.HomeGetCustomSettingResponse{}, err
	}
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

// GetWallpaperSetting is u's saved wallpapers and the current one.
func (s *HomeSettingService) GetWallpaperSetting(u *userdata.User) (dto.HomeGetWallpaperSettingResponse, error) {
	h, err := s.users.HomeSettings(u.ID)
	if err != nil {
		return dto.HomeGetWallpaperSettingResponse{}, err
	}
	out := dto.HomeGetWallpaperSettingResponse{CurrentHomeWallPaperSettingsID: h.CurrentWallpaperID, WallPaperSettingList: []dto.WallpaperSetting{}}
	for _, w := range h.Wallpapers {
		out.WallPaperSettingList = append(out.WallPaperSettingList, dto.WallpaperSetting{DHomeWallPaperSettingsID: w.ID, WallpaperSettingInfo: w.Info})
	}
	return out, nil
}

// SetWallpaperSetting saves a wallpaper (a new one when it has no id) and
// counts the wallpaper beginner mission.
func (s *HomeSettingService) SetWallpaperSetting(u *userdata.User, req *dto.HomeSetWallpaperSettingRequest) (dto.HomeResultResponse, error) {
	id := req.DHomeWallPaperSettingsID
	if id == "" {
		id = util.NewUUID()
	}
	if err := s.users.SaveWallpaper(u.ID, userdata.Wallpaper{ID: id, Info: req.WallpaperSettingInfo}); err != nil {
		return dto.HomeResultResponse{}, err
	}
	if err := countMission(s.store, s.users, u, enums.MissionConditionHomeWallpaperChange); err != nil {
		return dto.HomeResultResponse{}, err
	}
	return dto.HomeResultResponse{Result: true}, nil
}

// SetCurrentWallpaperSetting makes one of u's saved wallpapers the current
// one.
func (s *HomeSettingService) SetCurrentWallpaperSetting(u *userdata.User, req *dto.HomeSetCurrentWallpaperSettingRequest) (dto.HomeResultResponse, error) {
	h, err := s.users.HomeSettings(u.ID)
	if err != nil {
		return dto.HomeResultResponse{}, err
	}
	if !slices.ContainsFunc(h.Wallpapers, func(w userdata.Wallpaper) bool { return w.ID == req.DHomeWallPaperSettingsID }) {
		return dto.HomeResultResponse{}, fmt.Errorf("no wallpaper %q: %w", req.DHomeWallPaperSettingsID, ErrBadRequest)
	}
	if err := s.users.SetCurrentWallpaper(u.ID, req.DHomeWallPaperSettingsID); err != nil {
		return dto.HomeResultResponse{}, err
	}
	return dto.HomeResultResponse{Result: true}, nil
}

// SetClockSetting saves u's clock and counts the clock beginner missions
// as notify_wallpaper_setting does: shown, or its design changed.
func (s *HomeSettingService) SetClockSetting(u *userdata.User, req *dto.HomeSetClockSettingRequest) (dto.HomeResultResponse, error) {
	h, err := s.users.HomeSettings(u.ID)
	if err != nil {
		return dto.HomeResultResponse{}, err
	}
	var before dto.HomeSetClockSettingRequest
	hadClock := h.Clock != "" && json.Unmarshal([]byte(h.Clock), &before) == nil
	body, err := json.Marshal(req)
	if err != nil {
		return dto.HomeResultResponse{}, err
	}
	if err := s.users.SetClock(u.ID, string(body)); err != nil {
		return dto.HomeResultResponse{}, err
	}
	var conds []enums.MissionConditionType
	if req.IsDispOn != nil && *req.IsDispOn {
		conds = append(conds, enums.MissionConditionDisplayClockToHomeScreen)
	}
	if hadClock && (before.TypeID != req.TypeID || before.CollorID != req.CollorID) {
		conds = append(conds, enums.MissionConditionChangeClockDesign)
	}
	for _, c := range conds {
		if err := countMission(s.store, s.users, u, c); err != nil {
			return dto.HomeResultResponse{}, err
		}
	}
	return dto.HomeResultResponse{Result: true}, nil
}

// SetShowRetire notes that u saw the notice of a retired quest live;
// nothing is kept (home's quest_quit_info is always null).
func (s *HomeSettingService) SetShowRetire(u *userdata.User) (dto.HomeResultResponse, error) {
	return dto.HomeResultResponse{Result: true}, nil
}
