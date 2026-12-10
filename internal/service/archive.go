package service

import (
	"encoding/json"
	"fmt"
	"sort"
	"time"

	"link-like-lovelive/internal/dto"
	"link-like-lovelive/internal/enums"
	"link-like-lovelive/internal/gamedata"
	"link-like-lovelive/internal/userdata"
	"link-like-lovelive/internal/util"
)

type ArchiveService struct {
	store        *gamedata.Store
	withstations *WithstationService
}

func NewArchiveService(store *gamedata.Store, withstations *WithstationService) *ArchiveService {
	return &ArchiveService{store: store, withstations: withstations}
}

// GetHome lists the With×STATIONs u has not opened yet.
func (s *ArchiveService) GetHome(u *userdata.User) (dto.GetHomeResponse, error) {
	ws, err := s.withstations.HomeList(u)
	if err != nil {
		return dto.GetHomeResponse{}, err
	}
	return dto.GetHomeResponse{
		FavoriteChannelList:  []dto.FavoriteChannel{},
		LiveArchiveList:      []dto.LiveInfo{},
		TrailerArchiveList:   []dto.LiveInfo{},
		RecommendArchiveList: []dto.LiveInfo{},
		WithStationList:      ws,
		MusicVideoList:       []dto.LiveInfoMusicvideo{},
	}, nil
}

func (s *ArchiveService) GetArchiveList(req *dto.GetArchiveListRequest) (dto.GetArchiveListResponse, error) {
	// season_id (from get_season_list) keeps the archives on air in that
	// season; an unknown or 0 one keeps all.
	var season *gamedata.SeasonsRecord
	if req.SeasonID != 0 && s.store.Seasons != nil {
		season, _ = s.store.Seasons.Get(req.SeasonID)
	}
	result := make([]*gamedata.Archive, 0, len(s.store.Archives.List))
	for _, a := range s.store.Archives.List {
		if req.LiveType != nil {
			// Same quirk as Java: the archive's live type is compared by raw
			// value against the *filter* enum (1 = fes live, 2 = with meets).
			if a.LiveType == nil || int(*a.LiveType) != int(*req.LiveType) {
				continue
			}
		}
		if req.HasWithliveExtra != nil {
			target := *req.HasWithliveExtra == enums.FilterHasWithliveExtraTrue
			if a.HasExtra != target {
				continue
			}
		}
		if req.HasWithliveExtraAdmission != nil {
			target := *req.HasWithliveExtraAdmission == enums.FilterHasWithliveExtraAdmissionTrue
			if a.HasExtraAdmission != target {
				continue
			}
		}
		if req.Characters != nil && !matchesCharacterFilters(a, req.Characters) {
			continue
		}
		if season != nil && !inSeason(a, season) {
			continue
		}
		result = append(result, a)
	}

	if req.Order != nil {
		desc := *req.Order == dto.OrderDesc
		byStarCount := req.Sort == "star_count"
		less := func(a, b *gamedata.Archive) bool {
			if byStarCount {
				return a.EarnedStarCount < b.EarnedStarCount
			}
			return a.LiveStartTime.Before(b.LiveStartTime)
		}
		// Stable, like java.util.List.sort.
		sort.SliceStable(result, func(i, j int) bool {
			if desc {
				return less(result[j], result[i])
			}
			return less(result[i], result[j])
		})
	}

	// offset and limit page the result (limit 0: all). The Java service
	// always returned results 10 to 25; the official server returns the
	// first limit (archive_get_archive_list captures: limit 16, no offset).
	from := min(max(req.Offset, 0), len(result))
	to := len(result)
	if req.Limit > 0 {
		to = min(from+req.Limit, to)
	}
	page := result[from:to]

	list := make([]dto.LiveInfo, 0, len(page))
	for _, a := range page {
		list = append(list, liveInfoFromArchive(a))
	}

	return dto.GetArchiveListResponse{
		ArchiveList:          list,
		FilterableCharacters: s.store.Archives.Filters,
		SortableFields:       s.store.Archives.Fields,
	}, nil
}

func matchesCharacterFilters(a *gamedata.Archive, filters []dto.GetArchiveListRequestCharactersInner) bool {
	for _, f := range filters {
		present := false
		for _, c := range a.CharacterList {
			if c.CharacterID == f.CharacterID {
				present = true
				break
			}
		}
		if f.Appearance == nil {
			continue
		}
		if *f.Appearance == enums.FilterCharacterAppearanceTrue && !present {
			return false
		}
		if *f.Appearance == enums.FilterCharacterAppearanceFalse && present {
			return false
		}
	}
	return true
}

func (s *ArchiveService) archiveOrError(id string) (*gamedata.Archive, error) {
	a := s.store.Archives.Get(id)
	if a == nil {
		return nil, fmt.Errorf("unknown archives_id %q", id)
	}
	return a, nil
}

// archiveTimelineWindowMS and archiveTimelinePage bound a timeline answer:
// the official server sends the entries submitted in the second from the
// requested time (the captures never hold more than 94).
const (
	archiveTimelineWindow = time.Second
	archiveTimelinePage   = 100
)

// archiveDetail is the captured detail of archive id when it is of kind.
func (s *ArchiveService) archiveDetail(id, kind string) *gamedata.ArchiveDetail {
	if d := s.store.ArchiveDetails[id]; d != nil && d.Kind == kind {
		return d
	}
	return nil
}

// GetWithArchiveData is a With×MEETS archive's data: what the official
// server sent when it was captured (cmd/archivedetail), else what the
// archive list has. The title, description and URLs are always the
// archive's own.
func (s *ArchiveService) GetWithArchiveData(req *dto.GetWithArchiveDataRequest) (dto.GetWithArchiveDataResponse, error) {
	a, err := s.archiveOrError(req.ArchivesID)
	if err != nil {
		return dto.GetWithArchiveDataResponse{}, err
	}
	own := withArchiveData(a)
	d := s.archiveDetail(a.ArchivesID, "with")
	if d == nil {
		return own, nil
	}
	// Decode into a fresh value: own's pointers are the archive's own.
	var resp dto.GetWithArchiveDataResponse
	if err := json.Unmarshal(d.Data, &resp); err != nil {
		return dto.GetWithArchiveDataResponse{}, fmt.Errorf("archive %s detail: %w", a.ArchivesID, err)
	}
	resp.ArchiveURL, resp.VideoURL, resp.Title, resp.Description = own.ArchiveURL, own.VideoURL, own.Title, own.Description
	return resp, nil
}

func withArchiveData(a *gamedata.Archive) dto.GetWithArchiveDataResponse {
	return dto.GetWithArchiveDataResponse{
		Timelines:                           []json.RawMessage{},
		GiftPtRankings:                      []dto.LiveGiftPtRankingsGiftPtRankingsInner{},
		LiveLocationID:                      a.LiveLocationID,
		CostumeIDs:                          []int{},
		TimelineIDs:                         []int64{},
		ArchiveURL:                          a.VideoURL, // (sic) Java used the video url for both
		VideoURL:                            a.VideoURL,
		Chapters:                            []dto.ArchiveWithliveChapter{},
		HasExtra:                            true,
		GiftStarRewardSegments:              []int{10000, 30000, 60000, 100000},
		GiftStarsThresholdForExtraAdmission: 1,
		HasExtraAdmission:                   false,
		CurrentPlayTimeSecond:               0,
		TotalPlayTimeSecondWithoutExtra:     0,
		TotalPlayTimeSecondIncludingExtra:   0,
		UnixtimeLiveRecStarted:              a.LiveStartTime.Unix(),
		LiveStartTime:                       util.FormatUTC(a.LiveStartTime),
		Title:                               a.Name,
		Description:                         a.Description,
		ContentCode:                         999,
		ViewerCount:                         0,
		UserIconPartsInfo:                   emptyPartsInfo,
		UserGiftPtWithoutArchive:            0,
		UserGiftPtIncludingArchive:          0,
		UserGiftPtRanking:                   0,
		TotalGiftPt:                         nil,
		Characters:                          []dto.LiveArchiveCharacter{},
		IsArchivePublished:                  true,
		Enquetes:                            []dto.WithliveEnquete{},
	}
}

// WithliveInfo is the timelines of a With×MEETS archive submitted in the
// second from timelineUnixtime (the recording start plus the play time),
// as far as the captures hold them.
func (s *ArchiveService) WithliveInfo(liveID string, timelineUnixtime int64) (dto.ArchiveWithliveInfoResponse, error) {
	resp := dto.ArchiveWithliveInfoResponse{
		Timelines:          []json.RawMessage{},
		PollingInterval:    1,
		HasExtraAdmission:  false,
		IsArchivePublished: true,
	}
	if d := s.archiveDetail(liveID, "with"); d != nil {
		resp.Timelines = d.Window(time.Unix(timelineUnixtime, 0), archiveTimelineWindow, archiveTimelinePage)
	}
	return resp, nil
}

// GetFesArchiveData is a Fes×LIVE archive's data: what the official server
// sent when it was captured (cmd/archivedetail), else what the archive list
// has. The title, description, URLs and the v1.11.0 fields are always the
// archive's own.
func (s *ArchiveService) GetFesArchiveData(req *dto.GetFesArchiveDataRequest) (dto.GetFesArchiveDataResponse, error) {
	a, err := s.archiveOrError(req.ArchivesID)
	if err != nil {
		return dto.GetFesArchiveDataResponse{}, err
	}
	own := fesArchiveData(a)
	d := s.archiveDetail(a.ArchivesID, "fes")
	if d == nil {
		return own, nil
	}
	// Decode into a fresh value: own's pointers are the archive's own.
	var resp dto.GetFesArchiveDataResponse
	if err := json.Unmarshal(d.Data, &resp); err != nil {
		return dto.GetFesArchiveDataResponse{}, fmt.Errorf("archive %s detail: %w", a.ArchivesID, err)
	}
	resp.ArchiveURL, resp.VideoURL, resp.Title, resp.Description = own.ArchiveURL, own.VideoURL, own.Title, own.Description
	resp.LiveTimelineIDs, resp.CharacterIDs = own.LiveTimelineIDs, own.CharacterIDs
	return resp, nil
}

func fesArchiveData(a *gamedata.Archive) dto.GetFesArchiveDataResponse {
	return dto.GetFesArchiveDataResponse{
		Timelines:              []json.RawMessage{},
		GiftPtRankings:         []dto.LiveGiftPtRankingsGiftPtRankingsInner{},
		LiveLocationID:         a.LiveLocationID,
		CostumeIDs:             append([]int{}, a.Costumes...),
		LiveTimelineIDs:        []int{},
		TimelineIDs:            []int64{}, // (Java had archive.getTimelines() commented out)
		ArchiveURL:             a.ExternalLink,
		VideoURL:               a.VideoURL,
		Chapters:               fesChaptersFromArchive(a.Chapters),
		HasExtraAdmission:      a.HasExtraAdmission,
		CurrentPlayTimeSecond:  0,
		TotalPlayTimeSecond:    a.TotalPlayingTimeSecond,
		UnixtimeLiveRecStarted: a.LiveStartTime.Unix(),
		LiveStartTime:          util.FormatUTC(a.LiveStartTime),
		Title:                  a.Name,
		Description:            a.Description,
		ContentCode:            999,
		ViewerCount:            0,
		UserIconPartsInfo:      emptyPartsInfo,
		UserGiftPt:             0,
		UserGiftPtRanking:      0,
		TotalGiftPt:            nil,
		CharacterIDs:           []int{1021, 1022, 1023, 1031, 1032, 1033},
		Characters:             liveArchiveCharactersFromArchive(a.CharacterList),
		Enquetes:               []dto.GetFesArchiveDataResponseAllOfEnquetes{},
		SelectableCameraTypes: []enums.LiveCameraType{
			enums.LiveCameraTypeDynamicView,
			enums.LiveCameraTypeArenaView,
			enums.LiveCameraTypeStandView,
			enums.LiveCameraTypeSchoolIdle,
		},
		CurrentCameraType: enums.LiveCameraTypeDynamicView,
		TicketRank:        enums.TicketRankS,
	}
}

// GetFesTimelineData is the timelines of a Fes×LIVE archive submitted in
// the second from timeline_unixtime, as far as the captures hold them.
func (s *ArchiveService) GetFesTimelineData(req *dto.GetFesTimelineDataRequest) (dto.GetFesTimelineDataResponse, error) {
	resp := dto.GetFesTimelineDataResponse{Timelines: []json.RawMessage{}, PollingInterval: 1}
	if d := s.archiveDetail(req.ArchivesID, "fes"); d != nil {
		resp.Timelines = d.Window(time.Unix(req.TimelineUnixtime, 0), archiveTimelineWindow, archiveTimelinePage)
	}
	return resp, nil
}

func (s *ArchiveService) SetFesCamera(req *dto.SetFesCameraRequest) (dto.SetFesCameraResponse, error) {
	return dto.SetFesCameraResponse{CameraType: req.CameraType, FocusCharacterID: 0}, nil
}

func liveInfoCharacterListFromArchive(chars []gamedata.ArchiveCharacter) []dto.LiveInfoCharacterListInner {
	out := make([]dto.LiveInfoCharacterListInner, 0, len(chars))
	for _, c := range chars {
		out = append(out, dto.LiveInfoCharacterListInner{CharacterID: c.CharacterID})
	}
	return out
}

func liveArchiveCharactersFromArchive(chars []gamedata.ArchiveCharacter) []dto.LiveArchiveCharacter {
	out := make([]dto.LiveArchiveCharacter, 0, len(chars))
	for _, c := range chars {
		out = append(out, dto.LiveArchiveCharacter{CharacterID: c.CharacterID, IsGuest: c.IsGuest})
	}
	return out
}

func fesChaptersFromArchive(chapters []gamedata.ArchiveChapter) []dto.ArchiveFesliveChapter {
	out := make([]dto.ArchiveFesliveChapter, 0, len(chapters))
	for _, c := range chapters {
		out = append(out, dto.ArchiveFesliveChapter{
			Name:           c.Name,
			PlayTimeSecond: c.PlayTimeSecond,
			IsExtra:        c.IsExtra,
			IsAvailable:    c.IsAvailable,
		})
	}
	return out
}

// liveInfoFromArchive mirrors LiveInfo.fromDto. The live type is the
// archive's live_type column, which matches the official responses; Java
// derived it from external_link (Fes×LIVE when set), which got 154 of the
// 398 archives wrong. That rule is kept only for an unknown column value.
func liveInfoFromArchive(a *gamedata.Archive) dto.LiveInfo {
	liveType := enums.LiveTypeWithMeets
	switch {
	case a.LiveType != nil:
		liveType = *a.LiveType
	case a.ExternalLink != nil && !util.IsBlank(*a.ExternalLink):
		liveType = enums.LiveTypeFesLive
	}
	return dto.LiveInfo{
		ArchivesID:                          a.ArchivesID,
		LiveType:                            liveType,
		LiveID:                              a.LiveID,
		Name:                                a.Name,
		Description:                         a.Description,
		TicketList:                          a.TicketList,
		TrailerStartTime:                    util.FormatUTC(a.TrailerStartTime),
		TrailerEndTime:                      util.FormatUTC(a.TrailerEndTime),
		LiveStartTime:                       util.FormatUTC(a.LiveStartTime),
		LiveEndTime:                         util.FormatUTC(a.LiveEndTime),
		StartTime:                           util.FormatUTC(a.StartTime),
		EndTime:                             util.FormatUTC(a.EndTime),
		OpenTime:                            util.FormatUTC(a.OpenTime),
		CloseTime:                           util.FormatUTC(a.CloseTime),
		ExternalLink:                        a.ExternalLink,
		ThumbnailImageURL:                   a.ThumbnailImageURL,
		TicketRank:                          a.TicketRank,
		CharacterList:                       liveInfoCharacterListFromArchive(a.CharacterList),
		TotalPlayingTimeSecond:              a.TotalPlayingTimeSecond,
		IsPublishVideoURL:                   a.IsPublishVideoURL,
		IsExtraStarted:                      a.IsExtraStarted,
		HasExtra:                            a.HasExtra,
		HasExtraAdmission:                   a.HasExtraAdmission,
		EarnedStarCount:                     a.EarnedStarCount,
		GiftStarsThresholdForExtraAdmission: a.GiftStarsThresholdForExtraAdmission,
		VideoURL:                            a.VideoURL,
		ArchiveVideoSizeInByte:              a.ArchiveVideoSizeInByte,
		IsScheduledStartTimeVisible:         a.IsScheduledStartTimeVisible,
	}
}
