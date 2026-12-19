package service

import (
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"link-like-lovelive/internal/dto"
	"link-like-lovelive/internal/enums"
	"link-like-lovelive/internal/gamedata"
	"link-like-lovelive/internal/userdata"
	"link-like-lovelive/internal/util"
)

type ActivityRecordService struct {
	store    *gamedata.Store
	users    userdata.Store
	japanese *atomic.Bool
}

// SetJapanese gives the switch that, when on, makes the titles and synopses
// the Japanese ones of masterdata/ja (the activity record translation is off).
func (s *ActivityRecordService) SetJapanese(on *atomic.Bool) { s.japanese = on }

func (s *ActivityRecordService) ja() bool { return s.japanese != nil && s.japanese.Load() }

func NewActivityRecordService(store *gamedata.Store, users userdata.Store) *ActivityRecordService {
	return &ActivityRecordService{store: store, users: users}
}

// advPresentReceiptDays is how long a story's first-watch reward waits in
// the present box (the official present box shows watched-at + 30 days).
const advPresentReceiptDays = 30

// advPresentComment is the present comment when presenttexts has none for
// the reward (the official present box's text).
const advPresentComment = "活動記録の初回閲覧特典です。"

// advState is what a user has done with the activity record stories.
type advState struct {
	watched, unlocked map[int]bool
	items             map[int]int64 // owned, by item id
}

func (s *ActivityRecordService) advState(u *userdata.User) (advState, error) {
	st := advState{watched: map[int]bool{}, unlocked: map[int]bool{}, items: map[int]int64{}}
	if u == nil {
		return st, nil
	}
	var err error
	if st.watched, err = s.users.WatchedAdvs(u.ID); err != nil {
		return st, err
	}
	if st.unlocked, err = s.users.UnlockedAdvs(u.ID); err != nil {
		return st, err
	}
	st.items, err = ownedItemCounts(s.users, u)
	return st, err
}

// watchableStatus is whether a user in state st can watch adv: Target part
// locked while the part it follows (AdvUnlockConditionValue) cannot be
// watched, Locked while it needs a key item (AdvUnlockItemID) and was not
// unlocked, else Able.
func (s *ActivityRecordService) watchableStatus(adv *gamedata.AdvDatasRecord, st advState) enums.AdvWatchableStatus {
	return s.watchableStatusDepth(adv, st, 0)
}

// watchableStatusDepth is watchableStatus; depth bounds the chain of parts
// in case the master data loops.
func (s *ActivityRecordService) watchableStatusDepth(adv *gamedata.AdvDatasRecord, st advState, depth int) enums.AdvWatchableStatus {
	if prev, ok := s.store.AdvDatas.Get(adv.AdvUnlockConditionValue); ok && depth < 64 &&
		s.watchableStatusDepth(prev, st, depth+1) != enums.AdvWatchableStatusAble {
		return enums.AdvWatchableStatusTargetPartLocked
	}
	if adv.AdvUnlockItemID != 0 && !st.unlocked[adv.ID] {
		return enums.AdvWatchableStatusLocked
	}
	return enums.AdvWatchableStatusAble
}

// GetTop is activity_record/get_top: every month of stories, with which of
// them u (if known) has watched or can watch and the rewards of the first
// watch.
func (s *ActivityRecordService) GetTop(u *userdata.User) (dto.GetTopResponse, error) {
	st, err := s.advState(u)
	if err != nil {
		return dto.GetTopResponse{}, err
	}
	now := time.Now()
	out := []dto.ActivityRecordMonthlyInfo{}
	ja := s.ja()
	for _, series := range s.store.AdvSeries.Values() {
		title, desc := s.store.AdvSeriesText(series, ja)
		m := dto.ActivityRecordMonthlyInfo{
			AdvSeriesID:        series.ID,
			MonthlyTitle:       title,
			MonthlyDescription: desc,
			MonthlyStartDate:   series.StartTime,
			MonthlyEndDate:     series.EndTime,
			AdvInfoList:        []dto.AdventureInfo{},
		}
		if series.Advs != nil {
			for _, adv := range series.Advs.Values() {
				info := adventureInfo(adv)
				info.Title, info.Subtitle, info.Description = s.store.AdvText(adv, ja)
				info.IsNotWatched = !st.watched[adv.ID]
				info.WatchableStatus = s.watchableStatus(adv, st)
				info.AdvUnlockItemNum = advUnlockItemNum(adv, st)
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
	}
}

// advUnlockItemNum is how many of adv's key item the user holds (0 for a
// story without one); the official server sends 0 to a player without keys.
func advUnlockItemNum(adv *gamedata.AdvDatasRecord, st advState) int64 {
	if adv.AdvUnlockItemID == 0 {
		return 0
	}
	return st.items[adv.AdvUnlockItemID]
}
