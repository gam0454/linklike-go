package service

import (
	"link-like-lovelive/internal/dto"
	"link-like-lovelive/internal/enums"
	"link-like-lovelive/internal/gamedata"
	"link-like-lovelive/internal/userdata"
)

type ActivityRecordService struct {
	store *gamedata.Store
	users userdata.Store
}

func NewActivityRecordService(store *gamedata.Store, users userdata.Store) *ActivityRecordService {
	return &ActivityRecordService{store: store, users: users}
}

func (s *ActivityRecordService) GetTop() (dto.GetTopResponse, error) {
	return dto.GetTopResponse{
		ActivityRecordMonthlyInfoList: activityRecordMonthlyInfoToRows(s.store.AdvSeries),
	}, nil
}

// PlayAdvData notes that u (if known) watched story adv_data_id: it counts
// for the story missions on it.
func (s *ActivityRecordService) PlayAdvData(u *userdata.User, req *dto.PlayAdvDataRequest) (dto.PlayAdvDataResponse, error) {
	if u != nil {
		if _, ok := s.store.AdvDatas.Get(req.AdvDataID); ok {
			if err := addMissionProgressOf(s.store, s.users, u, enums.MissionConditionWatchStoryPart, req.AdvDataID, 1); err != nil {
				return dto.PlayAdvDataResponse{}, err
			}
		}
	}
	return dto.PlayAdvDataResponse{WatchRewardList: []dto.WatchReward{}}, nil
}

func adventureInfoToRows(advs *gamedata.OrderedMap[int, *gamedata.AdvDatasRecord]) []dto.AdventureInfo {
	out := []dto.AdventureInfo{}
	if advs == nil {
		return out
	}
	for _, adv := range advs.Values() {
		out = append(out, dto.AdventureInfo{
			AdvDataID:          adv.ID,
			Title:              adv.Name,
			OrderID:            int64(adv.OrderID),
			Subtitle:           adv.SubTitleName,
			Description:        adv.Description,
			WatchableStatus:    enums.AdvWatchableStatusAble,
			IsNotWatched:       true,
			OpenSeasonFanLevel: int64(adv.OpenSeasonFanLevel),
			WatchRewardList:    []dto.WatchReward{},
			AdvUnlockItemNum:   int64(adv.AdvUnlockItemNum),
		})
	}
	return out
}

func activityRecordMonthlyInfoToRows(series *gamedata.OrderedMap[int, *gamedata.AdvSeriesRecord]) []dto.ActivityRecordMonthlyInfo {
	out := []dto.ActivityRecordMonthlyInfo{}
	for _, s := range series.Values() {
		out = append(out, dto.ActivityRecordMonthlyInfo{
			AdvSeriesID:           s.ID,
			MonthlyTitle:          s.Name,
			MonthlyDescription:    s.Description,
			IsMonthlyNotWatched:   true,
			IsCurrentSeason:       false,
			MonthlyStartDate:      s.StartTime,
			MonthlyEndDate:        s.EndTime,
			AdvInfoList:           adventureInfoToRows(s.Advs),
			IsNotDisplayedNewPart: false,
		})
	}
	return out
}
