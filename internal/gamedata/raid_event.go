package gamedata

import (
	"fmt"
	"sort"
	"time"
)

// RaidEventsRecord is raidevents.tsv: a raid event (the school idol
// stage's cooperative event). DropNumUp is its drop amount rate in
// percent; RaidRewardTargetType says whether its whole rewards are on the
// event's total (1) or each series' (2).
type RaidEventsRecord struct {
	ID                   int
	Name                 string
	Description          string
	DropNumUp            int
	PersonalRankingTabs  string
	InfoStartTime        time.Time
	InfoEndTime          time.Time
	StartTime            time.Time
	EndTime              time.Time
	RaidRewardTargetType int
	RaidUnitName         string
}

// RaidQuestSeriesRecord is raidquestseries.tsv: one stage (tank, plan or
// flower) of a raid event. PointAddLimit is the points it aims at (0 =
// none).
type RaidQuestSeriesRecord struct {
	ID            int
	Name          string
	Description   string
	RaidEventID   int
	PointAddLimit int64
	StartTime     time.Time
	EndTime       time.Time
}

// RaidQuestStagesRecord is raidqueststages.tsv: a rank (1-3) of a raid
// series.
type RaidQuestStagesRecord struct {
	ID                       int
	RaidQuestSeriesID        int
	Name                     string
	Description              string
	Hint                     string
	OrderID                  int
	StageType                int
	LiveStagesID             int
	QuestMusicsType          int
	QuestMusicsDetail        int
	DeckRestrictedType       int
	DeckRestrictedDetail     int
	QuestLevel               int
	QuestRank                int
	FirstClearRewardSeriesID int64
	CompleteRewardSeriesID   int64
	DropRewardSeriesID       int64
	RandomDropRewardSeriesID int64
	Score1                   int64
	Score2                   int64
	Score3                   int64
	StylePoint               int
	GainMusicExp             int
}

// RaidQuestReleaseConditionRecord is raidquestreleasecondition.tsv: what
// opens raid stage ReleaseRaidID (type 0: nothing; 1: clearing stage
// ConditionsValue).
type RaidQuestReleaseConditionRecord struct {
	ID              int64
	ReleaseRaidID   int
	ConditionsType  int
	ConditionsValue int
	StartTime       time.Time
	EndTime         time.Time
}

// RaidQuestDropRateUpRecord is raidquestdroprateup.tsv: an item kind whose
// drops a raid event can raise (Flame 1: a piece; 2: a charm).
type RaidQuestDropRateUpRecord struct {
	ID    int
	Name  string
	Flame int
}

// RaidResourceRecord is raidresource.tsv: a raid event's play count:
// DefaultNum at the start, at most Limit, and at most AddLimit SIsCa
// recoveries a day.
type RaidResourceRecord struct {
	ID          int
	RaidEventID int
	DefaultNum  int
	Limit       int
	AddLimit    int
}

// RaidResourceAddDateRecord is raidresourceadddate.tsv: AddNum plays
// given at AddTime.
type RaidResourceAddDateRecord struct {
	ID             int
	RaidResourceID int
	AddNum         int
	AddTime        time.Time
}

// RaidResourceRecoveryDatasRecord is raidresourcerecoverydatas.tsv: the
// price of the Order-th SIsCa recovery of a day.
type RaidResourceRecoveryDatasRecord struct {
	ID              int
	RaidResourceID  int
	Order           int
	RequireItemType int
	RequireItemID   int
	RequireItemNum  int
}

// RaidRewardsRecord is raidrewards.tsv: a reward for RequirePointAmount
// points (RewardType 1: the whole players' total; 2: the player's own), of
// series QuestSeriesID or of the event (0).
type RaidRewardsRecord struct {
	ID                 int
	RaidEventID        int
	RewardType         int
	RequirePointAmount int64
	QuestSeriesID      int
}

// RaidRewardDatasRecord is raidrewarddatas.tsv: one item of a raid
// reward.
type RaidRewardDatasRecord struct {
	ID            int64
	RaidRewardsID int
	RewardType    int
	RewardItemID  int
	RewardNum     int
}

// loadRaidEvents reads the raid event tables.
func (s *Store) loadRaidEvents(dir string) error {
	var err error
	if s.RaidEvents, err = loadOrdered(dir, "raidevents.tsv", func(r *RaidEventsRecord) int { return r.ID }); err != nil {
		return err
	}
	series, err := LoadMaster[RaidQuestSeriesRecord](dir, "raidquestseries.tsv")
	if err != nil {
		return err
	}
	sort.SliceStable(series, func(i, j int) bool { return series[i].ID < series[j].ID })
	s.RaidQuestSeries = map[int][]RaidQuestSeriesRecord{}
	for _, r := range series {
		s.RaidQuestSeries[r.RaidEventID] = append(s.RaidQuestSeries[r.RaidEventID], r)
	}
	if s.RaidQuestStages, err = loadOrdered(dir, "raidqueststages.tsv", func(r *RaidQuestStagesRecord) int { return r.ID }); err != nil {
		return err
	}
	conds, err := LoadMaster[RaidQuestReleaseConditionRecord](dir, "raidquestreleasecondition.tsv")
	if err != nil {
		return err
	}
	sort.SliceStable(conds, func(i, j int) bool { return conds[i].ID < conds[j].ID })
	s.RaidReleaseConditions = map[int][]RaidQuestReleaseConditionRecord{}
	for _, c := range conds {
		s.RaidReleaseConditions[c.ReleaseRaidID] = append(s.RaidReleaseConditions[c.ReleaseRaidID], c)
	}
	if s.RaidDropRateUps, err = LoadMaster[RaidQuestDropRateUpRecord](dir, "raidquestdroprateup.tsv"); err != nil {
		return err
	}
	sort.SliceStable(s.RaidDropRateUps, func(i, j int) bool { return s.RaidDropRateUps[i].ID < s.RaidDropRateUps[j].ID })
	resources, err := LoadMaster[RaidResourceRecord](dir, "raidresource.tsv")
	if err != nil {
		return err
	}
	s.RaidResources = map[int]*RaidResourceRecord{}
	for i := range resources {
		s.RaidResources[resources[i].RaidEventID] = &resources[i]
	}
	adds, err := LoadMaster[RaidResourceAddDateRecord](dir, "raidresourceadddate.tsv")
	if err != nil {
		return err
	}
	sort.SliceStable(adds, func(i, j int) bool { return adds[i].AddTime.Before(adds[j].AddTime) })
	s.RaidResourceAddDates = map[int][]RaidResourceAddDateRecord{}
	for _, a := range adds {
		s.RaidResourceAddDates[a.RaidResourceID] = append(s.RaidResourceAddDates[a.RaidResourceID], a)
	}
	recoveries, err := LoadMaster[RaidResourceRecoveryDatasRecord](dir, "raidresourcerecoverydatas.tsv")
	if err != nil {
		return err
	}
	sort.SliceStable(recoveries, func(i, j int) bool { return recoveries[i].Order < recoveries[j].Order })
	s.RaidResourceRecoveries = map[int][]RaidResourceRecoveryDatasRecord{}
	for _, r := range recoveries {
		s.RaidResourceRecoveries[r.RaidResourceID] = append(s.RaidResourceRecoveries[r.RaidResourceID], r)
	}
	rewards, err := LoadMaster[RaidRewardsRecord](dir, "raidrewards.tsv")
	if err != nil {
		return err
	}
	sort.SliceStable(rewards, func(i, j int) bool { return rewards[i].ID < rewards[j].ID })
	s.RaidRewards = map[int][]RaidRewardsRecord{}
	for _, r := range rewards {
		s.RaidRewards[r.RaidEventID] = append(s.RaidRewards[r.RaidEventID], r)
	}
	datas, err := LoadMaster[RaidRewardDatasRecord](dir, "raidrewarddatas.tsv")
	if err != nil {
		return err
	}
	sort.SliceStable(datas, func(i, j int) bool { return datas[i].ID < datas[j].ID })
	s.RaidRewardDatas = map[int][]RaidRewardDatasRecord{}
	for _, d := range datas {
		s.RaidRewardDatas[d.RaidRewardsID] = append(s.RaidRewardDatas[d.RaidRewardsID], d)
	}
	return nil
}

// RaidQuestStagesOf is the stages of raid series seriesID, by order.
func (s *Store) RaidQuestStagesOf(seriesID int) []*RaidQuestStagesRecord {
	if s.RaidQuestStages == nil {
		return nil
	}
	var out []*RaidQuestStagesRecord
	for _, st := range s.RaidQuestStages.Values() {
		if st.RaidQuestSeriesID == seriesID {
			out = append(out, st)
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].OrderID < out[j].OrderID })
	return out
}

// RaidQuestSeriesByID is raid series seriesID, or nil.
func (s *Store) RaidQuestSeriesByID(seriesID int) *RaidQuestSeriesRecord {
	for _, rows := range s.RaidQuestSeries {
		for i := range rows {
			if rows[i].ID == seriesID {
				return &rows[i]
			}
		}
	}
	return nil
}

// ReplayRaidEvent moves raid event id (its notice and play periods, its
// series, its stages' release conditions and its play count's add times)
// by whole days so that it started within the day before now: a raid
// event that ended long ago is held again from now on, with its own
// length.
func (s *Store) ReplayRaidEvent(id int, now time.Time) error {
	if s.RaidEvents == nil {
		return fmt.Errorf("no raid event %d", id)
	}
	ev, ok := s.RaidEvents.Get(id)
	if !ok {
		return fmt.Errorf("no raid event %d", id)
	}
	days := int(now.Sub(ev.StartTime) / (24 * time.Hour))
	if now.Before(ev.StartTime) {
		days-- // round down: starts before now
	}
	shift := time.Duration(days) * 24 * time.Hour
	ev.InfoStartTime, ev.InfoEndTime = ev.InfoStartTime.Add(shift), ev.InfoEndTime.Add(shift)
	ev.StartTime, ev.EndTime = ev.StartTime.Add(shift), ev.EndTime.Add(shift)
	for i := range s.RaidQuestSeries[id] {
		se := &s.RaidQuestSeries[id][i]
		se.StartTime, se.EndTime = se.StartTime.Add(shift), se.EndTime.Add(shift)
		for _, st := range s.RaidQuestStagesOf(se.ID) {
			conds := s.RaidReleaseConditions[st.ID]
			for j := range conds {
				conds[j].StartTime, conds[j].EndTime = conds[j].StartTime.Add(shift), conds[j].EndTime.Add(shift)
			}
		}
	}
	if res := s.RaidResources[id]; res != nil {
		adds := s.RaidResourceAddDates[res.ID]
		for i := range adds {
			adds[i].AddTime = adds[i].AddTime.Add(shift)
		}
	}
	return nil
}
