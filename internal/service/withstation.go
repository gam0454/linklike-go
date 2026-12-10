package service

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"sort"
	"time"

	"link-like-lovelive/internal/dto"
	"link-like-lovelive/internal/enums"
	"link-like-lovelive/internal/gamedata"
	"link-like-lovelive/internal/userdata"
	"link-like-lovelive/internal/util"
)

// With×STATION prize values from the official captures (withstation/prize,
// present_box/get_list): every prize is the same.
const (
	withstationPrizeItemID     = 2017001 // the prize present (not in items.tsv)
	withstationStarNum         = 1       // stars to give with no gift points
	withstationExpPerStar      = 1000    // member (and season) experience per star
	withstationPrizeSisca      = 100     // free SIsCa in every prize
	withstationPointStockLimit = 10000
	// withstation_info answers the timelines from the requested play time
	// on: a second's worth, at most 100. When 100 do not reach the second,
	// the client is told to come back at the last one.
	withstationPollingMS     = 1000
	withstationTimelinePage  = 100
	withstationPrizeNameTail = "With×STATIONプライズ"
)

// WithstationService serves the With×STATION archives (archive/
// get_with_station_*, withstation/*) from the captured official data
// (gamedata.WithstationStore). Opening one the first time puts its prize in
// the present box; the prize gives SIsCa and stars to hand to the
// performers as member fan experience. Comments, gifts and message cards
// are not taken.
type WithstationService struct {
	store *gamedata.Store
	users userdata.Store
	fan   *FanLevelService
}

func NewWithstationService(store *gamedata.Store, users userdata.Store, fan *FanLevelService) *WithstationService {
	return &WithstationService{store: store, users: users, fan: fan}
}

func (s *WithstationService) stations() []*gamedata.Withstation {
	if s.store.Withstations == nil {
		return nil
	}
	return s.store.Withstations.List
}

func (s *WithstationService) station(api, liveID string) (*gamedata.Withstation, error) {
	if s.store.Withstations != nil {
		if w := s.store.Withstations.Get(liveID); w != nil {
			return w, nil
		}
	}
	return nil, fmt.Errorf("%s: no With×STATION %q: %w", api, liveID, ErrBadRequest)
}

// opened is the set of With×STATIONs u has opened (none without a player).
func (s *WithstationService) opened(u *userdata.User) (map[string]bool, error) {
	if u == nil {
		return map[string]bool{}, nil
	}
	return s.users.OpenedWithstations(u.ID)
}

// info is w's list entry for a player who has or has not opened it: the
// prize's stars count as earned once it is opened.
func withstationInfo(w *gamedata.Withstation, opened bool) dto.LiveInfoWithstation {
	info := w.Info
	info.EarnedStarCount = 0
	if opened {
		info.EarnedStarCount = withstationStarNum
	}
	return info
}

// HomeList is archive/get_home's with_station_list: the With×STATIONs u has
// not opened yet, latest first (all of them without a player).
func (s *WithstationService) HomeList(u *userdata.User) ([]dto.LiveInfoWithstation, error) {
	opened, err := s.opened(u)
	if err != nil {
		return nil, err
	}
	out := []dto.LiveInfoWithstation{}
	for _, w := range s.stations() {
		if !opened[w.Info.LiveID] {
			out = append(out, withstationInfo(w, false))
		}
	}
	return out, nil
}

// GetList is archive/get_with_station_list. A character filter keeps the
// With×STATIONs with any of the characters; the order is by start time
// (sort live_start_time) or star count, latest/most first unless order is
// asc; offset and limit page it (limit 0: all).
func (s *WithstationService) GetList(u *userdata.User, req *dto.GetWithStationListRequest) (dto.GetWithStationListResponse, error) {
	opened, err := s.opened(u)
	if err != nil {
		return dto.GetWithStationListResponse{}, err
	}
	list := []dto.LiveInfoWithstation{}
	for _, w := range s.stations() {
		if req.HasWithliveExtra != nil && w.Info.HasExtra != (*req.HasWithliveExtra == enums.FilterHasWithliveExtraTrue) {
			continue
		}
		if req.HasWithliveExtraAdmission != nil &&
			w.Info.HasExtraAdmission != (*req.HasWithliveExtraAdmission == enums.FilterHasWithliveExtraAdmissionTrue) {
			continue
		}
		if len(req.Characters) > 0 && !slices.ContainsFunc(req.Characters, func(c dto.GetArchiveListRequestCharactersInner) bool {
			return slices.Contains(w.CharacterIDs(), c.CharacterID)
		}) {
			continue
		}
		list = append(list, withstationInfo(w, opened[w.Info.LiveID]))
	}
	asc := req.Order != nil && *req.Order == dto.OrderAsc
	// list is latest first already (the store's order); the start times
	// are all formatted alike, so they compare as strings.
	sort.SliceStable(list, func(i, j int) bool {
		a, b := list[i], list[j]
		if asc {
			a, b = b, a
		}
		if req.Sort == "star_count" && a.EarnedStarCount != b.EarnedStarCount {
			return a.EarnedStarCount > b.EarnedStarCount
		}
		return a.StartTime > b.StartTime
	})
	from := min(max(req.Offset, 0), len(list))
	to := len(list)
	if req.Limit > 0 {
		to = min(from+req.Limit, to)
	}
	resp := dto.GetWithStationListResponse{WithStationList: list[from:to], FilterableCharacters: []dto.FilterableCharacter{}, SortableFields: []dto.SortableField{}}
	if s.store.Withstations != nil {
		resp.FilterableCharacters = s.store.Withstations.Filters
		resp.SortableFields = s.store.Withstations.Fields
	}
	return resp, nil
}

// GetData is archive/get_with_station_data: the captured response with u's
// fan levels and name. The first time u opens a With×STATION its prize goes
// to u's present box.
func (s *WithstationService) GetData(u *userdata.User, req *dto.GetWithStationDataRequest) (dto.GetWithStationDataResponse, error) {
	w, err := s.station("archive/get_with_station_data", req.WithstationID)
	if err != nil {
		return dto.GetWithStationDataResponse{}, err
	}
	if w.Data == nil {
		return dto.GetWithStationDataResponse{}, fmt.Errorf("archive/get_with_station_data: With×STATION %q has no captured data: %w", req.WithstationID, ErrBadRequest)
	}
	fans, seasonID, err := s.fan.Levels(u)
	if err != nil {
		return dto.GetWithStationDataResponse{}, err
	}
	resp := *w.Data
	resp.Characters = make([]dto.WithliveEnterResponseAllOfCharacters, len(w.Data.Characters))
	for i, c := range w.Data.Characters {
		f := fanOf(fans, c.CharacterID)
		c.SeasonFanLevel = f.SeasonLevel
		c.SeasonExpPerNext = s.store.SeasonFanProgress(seasonID, f.SeasonExp)
		c.MemberFanLevel = f.MemberLevel
		c.MemberExpPerNext = s.store.MemberFanProgress(f.MemberExp)
		resp.Characters[i] = c
	}
	resp.UserIconPartsInfo = ""
	resp.UserGiftPt = 0
	resp.UserGiftPtRanking = 0
	resp.UserProfile = dto.LiveUserProfile{Name: u.Name}
	resp.MaxSeasonFanLevel = s.store.MaxSeasonFanLevel(seasonID)
	resp.HasAdmission = true
	if _, err := s.users.OpenWithstation(u.ID, w.Info.LiveID, withstationPrize(w)); err != nil {
		return dto.GetWithStationDataResponse{}, err
	}
	return resp, nil
}

// withstationPrize is the prize present of w: named after w's start date
// (Japan time), thanking for watching w.
func withstationPrize(w *gamedata.Withstation) *userdata.Present {
	start := w.StartTime.In(gameDayZone)
	return &userdata.Present{
		ID:       util.NewUUID(),
		ItemType: int(enums.ItemTypeItem),
		ItemID:   withstationPrizeItemID,
		Num:      1,
		Comment:  fmt.Sprintf("「%s」ご視聴ありがとうございました。", w.Info.Name),
		LiveID:   w.Info.LiveID,
		Name:     fmt.Sprintf("【%d/%d】%s", start.Month(), start.Day(), withstationPrizeNameTail),
	}
}

// Info is withstation/withstation_info: the timelines from playTimeMS on
// (see withstationPollingMS).
func (s *WithstationService) Info(liveID string, playTimeMS int64) (dto.WithstationInfoResponse, error) {
	w, err := s.station("withstation/withstation_info", liveID)
	if err != nil {
		return dto.WithstationInfoResponse{}, err
	}
	resp := dto.WithstationInfoResponse{
		Timelines:          []json.RawMessage{},
		PollingIntervalMS:  withstationPollingMS,
		HasExtraAdmission:  w.HasExtraAdmission,
		IsArchivePublished: w.IsArchivePublished || !w.HasInfo,
	}
	i := sort.Search(len(w.Timelines), func(i int) bool { return w.Timelines[i].PlayTimeMS >= playTimeMS })
	for ; i < len(w.Timelines) && w.Timelines[i].PlayTimeMS < playTimeMS+withstationPollingMS; i++ {
		if len(resp.Timelines) == withstationTimelinePage {
			resp.PollingIntervalMS = max(w.Timelines[i-1].PlayTimeMS-playTimeMS, 1)
			break
		}
		resp.Timelines = append(resp.Timelines, w.Timelines[i].Raw)
	}
	return resp, nil
}

// prizePresent is u's With×STATION prize presentBoxID, still in the box.
func (s *WithstationService) prizePresent(api string, u *userdata.User, presentBoxID string) (*userdata.Present, *gamedata.Withstation, error) {
	p, err := s.users.Present(u.ID, presentBoxID)
	if errors.Is(err, userdata.ErrNotFound) {
		return nil, nil, fmt.Errorf("%s: present %q is not in the box: %w", api, presentBoxID, ErrBadRequest)
	}
	if err != nil {
		return nil, nil, err
	}
	if p.LiveID == "" {
		return nil, nil, fmt.Errorf("%s: present %q is not a With×STATION prize: %w", api, presentBoxID, ErrBadRequest)
	}
	w, err := s.station(api, p.LiveID)
	if err != nil {
		return nil, nil, err
	}
	return p, w, nil
}

// Prize is withstation/prize: what prize presentBoxID (of With×STATION
// liveID) gives, and the performers' fan levels before.
func (s *WithstationService) Prize(u *userdata.User, liveID, presentBoxID string) (dto.WithstationPrizeResponse, error) {
	p, w, err := s.prizePresent("withstation/prize", u, presentBoxID)
	if err != nil {
		return dto.WithstationPrizeResponse{}, err
	}
	if p.LiveID != liveID {
		return dto.WithstationPrizeResponse{}, fmt.Errorf("withstation/prize: present %q is the prize of %q, not %q: %w", presentBoxID, p.LiveID, liveID, ErrBadRequest)
	}
	fans, seasonID, err := s.fan.Levels(u)
	if err != nil {
		return dto.WithstationPrizeResponse{}, err
	}
	maxLevel := int64(s.store.MaxSeasonFanLevel(seasonID))
	chars := []dto.WithstationPrizeResponseCharactersInner{}
	for _, id := range w.CharacterIDs() {
		f := fanOf(fans, id)
		chars = append(chars, dto.WithstationPrizeResponseCharactersInner{
			CharacterID: id,
			SeasonFanLevelInfo: dto.WithstationPrizeResponseCharactersInnerSeasonFanLevelInfo{
				InSeason:    seasonID != 0,
				MaxLevel:    maxLevel,
				BeforeLevel: int64(f.SeasonLevel),
				BeforeExp:   f.SeasonExp,
			},
			MemberFanLevelInfo: dto.WithstationPrizeResponseCharactersInnerMemberFanLevelInfo{
				BeforeLevel: int64(f.MemberLevel),
				BeforeExp:   f.MemberExp,
			},
		})
	}
	return dto.WithstationPrizeResponse{
		Items:      []dto.LivePrize{{ItemID: freeSiscaItemID, ItemType: enums.ItemTypeAppResource, ItemNum: withstationPrizeSisca}},
		UserGiftPt: 0,
		StarInfo: dto.WithstationPrizeResponseStarInfo{
			StarNum:          withstationStarNum,
			MemberExpPerStar: withstationExpPerStar,
			SeasonExpPerStar: withstationExpPerStar,
		},
		Characters:                    chars,
		SeasonID:                      seasonID,
		SeasonFanlevelPointStock:      0,
		SeasonFanlevelPointStockLimit: withstationPointStockLimit,
	}, nil
}

// SetStar is withstation/set_star: hands the prize's stars to the
// With×STATION's performers (all of them, each to one of them) as member
// fan experience, gives the prize's SIsCa and takes the prize out of the
// box.
func (s *WithstationService) SetStar(u *userdata.User, req *dto.WithstationSetStarRequest) (dto.WithstationSetStarResponse, error) {
	p, w, err := s.prizePresent("withstation/set_star", u, req.PresentBoxID)
	if err != nil {
		return dto.WithstationSetStarResponse{}, err
	}
	var stars dto.WithstationSetStarJSON
	if err := json.Unmarshal([]byte(req.SetStarJSON), &stars); err != nil {
		return dto.WithstationSetStarResponse{}, fmt.Errorf("withstation/set_star: set_star_json: %v: %w", err, ErrBadRequest)
	}
	g := &userdata.Grant{JewelFree: withstationPrizeSisca}
	total := 0
	for _, st := range stars.SetStarInfoList {
		if st.SetStarNum <= 0 || !slices.Contains(w.CharacterIDs(), st.CharacterID) {
			return dto.WithstationSetStarResponse{}, fmt.Errorf("withstation/set_star: %d stars to character %d of %v: %w",
				st.SetStarNum, st.CharacterID, w.CharacterIDs(), ErrBadRequest)
		}
		total += st.SetStarNum
		g.FanPoints = append(g.FanPoints, userdata.FanPoint{
			CharacterID: st.CharacterID,
			EarnType:    int(enums.FanlevelPointEarnTypeWithMeets),
			Point:       int64(st.SetStarNum) * withstationExpPerStar,
			Message:     w.Info.Name,
		})
	}
	if total != withstationStarNum {
		return dto.WithstationSetStarResponse{}, fmt.Errorf("withstation/set_star: %d stars given, the prize has %d: %w", total, withstationStarNum, ErrBadRequest)
	}
	err = s.users.ReceivePresent(u.ID, p.ID, time.Now(), g)
	if errors.Is(err, userdata.ErrNotFound) {
		return dto.WithstationSetStarResponse{}, fmt.Errorf("withstation/set_star: present %q is no longer in the box: %w", p.ID, ErrBadRequest)
	}
	if err != nil {
		return dto.WithstationSetStarResponse{}, err
	}
	return dto.WithstationSetStarResponse{Result: true}, nil
}

// NoInteraction answers the calls that send comments, gifts and message
// cards or ask for live rankings and gift shops: none is taken.
func (s *WithstationService) NoInteraction(api, liveID string) error {
	return fmt.Errorf("withstation/%s: %q: comments, gifts and rankings are not served: %w", api, liveID, ErrBadRequest)
}
