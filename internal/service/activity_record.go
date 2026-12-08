package service

import (
	"link-like-lovelive/internal/dto"
	"link-like-lovelive/internal/enums"
	"link-like-lovelive/internal/gamedata"
)

type ActivityRecordService struct{ store *gamedata.Store }

func NewActivityRecordService(store *gamedata.Store) *ActivityRecordService {
	return &ActivityRecordService{store: store}
}

func (s *ActivityRecordService) GetTop() (dto.GetTopResponse, error) {
	return dto.GetTopResponse{
		ActivityRecordMonthlyInfoList: activityRecordMonthlyInfoToRows(s.store.AdvSeries),
	}, nil
}

func (s *ActivityRecordService) PlayAdvData(req *dto.PlayAdvDataRequest) (dto.PlayAdvDataResponse, error) {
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
