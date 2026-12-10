package service

import (
	"strconv"
	"strings"
	"time"

	"link-like-lovelive/internal/dto"
	"link-like-lovelive/internal/enums"
	"link-like-lovelive/internal/gamedata"
	"link-like-lovelive/internal/userdata"
	"link-like-lovelive/internal/util"
)

type ActivityRecordService struct {
	store *gamedata.Store
	users userdata.Store
}

func NewActivityRecordService(store *gamedata.Store, users userdata.Store) *ActivityRecordService {
	return &ActivityRecordService{store: store, users: users}
}

// advPresentReceiptDays is how long a story's first-watch reward waits in
// the present box (the official present box shows watched-at + 30 days).
const advPresentReceiptDays = 30

// advPresentComment is the present comment when presenttexts has none for
// the reward (the official present box's text).
const advPresentComment = "活動記録の初回閲覧特典です。"

// GetTop is activity_record/get_top: every month of stories, with which of
// them u (if known) has watched and the rewards of the first watch.
func (s *ActivityRecordService) GetTop(u *userdata.User) (dto.GetTopResponse, error) {
	watched := map[int]bool{}
	if u != nil {
		var err error
		if watched, err = s.users.WatchedAdvs(u.ID); err != nil {
			return dto.GetTopResponse{}, err
		}
	}
	now := time.Now()
	out := []dto.ActivityRecordMonthlyInfo{}
	for _, series := range s.store.AdvSeries.Values() {
		m := dto.ActivityRecordMonthlyInfo{
			AdvSeriesID:        series.ID,
			MonthlyTitle:       series.Name,
			MonthlyDescription: series.Description,
			MonthlyStartDate:   series.StartTime,
			MonthlyEndDate:     series.EndTime,
			AdvInfoList:        []dto.AdventureInfo{},
		}
		if series.Advs != nil {
			for _, adv := range series.Advs.Values() {
				info := adventureInfo(adv)
				info.IsNotWatched = !watched[adv.ID]
				info.WatchRewardList = s.watchRewards(adv, now)
				m.IsMonthlyNotWatched = m.IsMonthlyNotWatched || info.IsNotWatched
				m.AdvInfoList = append(m.AdvInfoList, info)
			}
		}
		out = append(out, m)
	}
	return dto.GetTopResponse{ActivityRecordMonthlyInfoList: out}, nil
}

// PlayAdvData notes that u (if known) watched story adv_data_id: it counts
// for the story missions on it, and the first watch puts the story's watch
// rewards in u's present box and returns them.
func (s *ActivityRecordService) PlayAdvData(u *userdata.User, req *dto.PlayAdvDataRequest) (dto.PlayAdvDataResponse, error) {
	out := dto.PlayAdvDataResponse{WatchRewardList: []dto.WatchReward{}}
	adv, ok := s.store.AdvDatas.Get(req.AdvDataID)
	if u == nil || !ok {
		return out, nil
	}
	if err := addMissionProgressOf(s.store, s.users, u, enums.MissionConditionWatchStoryPart, req.AdvDataID, 1); err != nil {
		return out, err
	}
	now := time.Now()
	rewards := s.watchRewards(adv, now)
	limit := now.AddDate(0, 0, advPresentReceiptDays)
	presents := make([]userdata.Present, 0, len(rewards))
	for i, r := range rewards {
		comment := advPresentComment
		if i < len(adv.RewardTextID) {
			if c, ok := s.store.PresentTexts[adv.RewardTextID[i]]; ok {
				comment = c
			}
		}
		presents = append(presents, userdata.Present{
			ID: util.NewUUID(), ItemType: int(r.WatchRewardType), ItemID: r.WatchRewardID, Num: int(r.WatchRewardNum),
			Comment: comment, ReceiptLimitTime: &limit,
		})
	}
	first, err := s.users.WatchAdv(u.ID, adv.ID, presents)
	if err != nil || !first {
		return out, err
	}
	out.WatchRewardList = rewards
	return out, nil
}

// watchRewards is what watching adv the first time gives at now: its
// rewards if they are persistent or adv's month belongs to the current
// season, else none (the official server lists no rewards for the stories
// of past seasons whose rewards are not persistent).
func (s *ActivityRecordService) watchRewards(adv *gamedata.AdvDatasRecord, now time.Time) []dto.WatchReward {
	out := []dto.WatchReward{}
	if adv.IsPersistentReward != enums.IsPersistentRewardTrue {
		series, ok := s.store.AdvSeries.Get(adv.AdvSeriesID)
		cur := s.store.CurrentSeason(now)
		if !ok || cur == nil || series.SeasonsID != cur.ID {
			return out
		}
	}
	types := strings.Split(adv.RewardType, ",")
	for i, id := range adv.WatchRewardID {
		if i >= len(types) || i >= len(adv.WatchRewardNum) {
			break
		}
		t, err := strconv.Atoi(strings.TrimSpace(types[i]))
		if err != nil {
			continue
		}
		out = append(out, dto.WatchReward{WatchRewardType: enums.ItemType(t), WatchRewardID: id, WatchRewardNum: int64(adv.WatchRewardNum[i])})
	}
	return out
}

func adventureInfo(adv *gamedata.AdvDatasRecord) dto.AdventureInfo {
	return dto.AdventureInfo{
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
	}
}
