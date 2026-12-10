package gamedata

import (
	"fmt"
	"sort"
	"time"
)

// GrandPrixQuestSeriesRecord is grandprixquestseries.tsv: one school idol
// stage series (ステージA, B, C) of a grand prix. PlayLimitCount and
// RetireLimitCount are the lives and retires a day (0 = no limit).
type GrandPrixQuestSeriesRecord struct {
	ID               int
	Name             string
	Description      string
	GrandPrixesID    int
	PlayLimitCount   int
	RetireLimitCount int
	OrderID          int
	SeriesNum        int
	StartTime        time.Time
	EndTime          time.Time
}

// GrandPrixQuestStagesRecord is grandprixqueststages.tsv: a stage (rank
// QuestRank, 1-4) of a grand prix series. ScoreBonusValue0-3 are the
// point rates (10000 = x1) for lives of 0-3 stars.
type GrandPrixQuestStagesRecord struct {
	ID                       int
	GrandPrixSeriesID        int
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
	ScoreBonusValue0         int
	ScoreBonusValue1         int
	ScoreBonusValue2         int
	ScoreBonusValue3         int
	SkipRestrictedType       int
}

// ScoreBonus is the point rate of a live of stars stars.
func (r *GrandPrixQuestStagesRecord) ScoreBonus(stars int) int {
	return []int{r.ScoreBonusValue0, r.ScoreBonusValue1, r.ScoreBonusValue2, r.ScoreBonusValue3}[min(max(stars, 0), 3)]
}

// GrandPrixReleaseConditionRecord is grandprixreleasecondition.tsv: what
// opens grand prix stage ReleaseGrandPrixID (type 0: nothing; 1: clearing
// stage ConditionsValue).
type GrandPrixReleaseConditionRecord struct {
	ID                 int64
	ReleaseGrandPrixID int
	ConditionsType     int
	ConditionsValue    int
	StartTime          time.Time
	EndTime            time.Time
}

// GrandPrixRewardsRecord is grandprixrewards.tsv: the rewards of ranks
// MinTargetNum-MaxTargetNum in a grand prix's ranking (GrandPrixRewardType
// 1 personal, 2 circle).
type GrandPrixRewardsRecord struct {
	ID                  int
	GrandPrixesID       int
	GrandPrixRewardType int
	MinTargetNum        int
	MaxTargetNum        int
	IsDisplay           int
}

// GrandPrixRewardDatasRecord is grandprixrewarddatas.tsv: one item of a
// ranking reward; RewardTextID is its presenttexts.tsv comment.
type GrandPrixRewardDatasRecord struct {
	ID                 int64
	GrandPrixRewardsID int
	RewardType         int
	RewardItemID       int
	RewardNum          int
	IsEmphasize        int
	IsUsePresentBox    int
	LifeTimeDay        int
	RewardTextID       int
}

// GrandPrixDailyPointsRecord is grandprixdailypoints.tsv: the ranking
// score of the daily ranks MinRank-MaxRank (CalculationType 1: by rank;
// 2: by top ratio, in 1/10000).
type GrandPrixDailyPointsRecord struct {
	ID              int
	MinRank         int
	MaxRank         int
	BasePoint       int64
	AdditionalPoint int64
	CalculationType int
}

// PresentTextsRecord is presenttexts.tsv: a present box comment.
type PresentTextsRecord struct {
	ID   int
	Text string
}

// loadGrandPrixQuest reads the school idol stage grand prix tables and the
// present comments.
func (s *Store) loadGrandPrixQuest(dir string) error {
	series, err := LoadMaster[GrandPrixQuestSeriesRecord](dir, "grandprixquestseries.tsv")
	if err != nil {
		return err
	}
	s.GrandPrixQuestSeries = map[int][]GrandPrixQuestSeriesRecord{}
	for _, r := range series {
		s.GrandPrixQuestSeries[r.GrandPrixesID] = append(s.GrandPrixQuestSeries[r.GrandPrixesID], r)
	}
	for _, rows := range s.GrandPrixQuestSeries {
		sort.SliceStable(rows, func(i, j int) bool { return rows[i].OrderID < rows[j].OrderID })
	}
	if s.GrandPrixQuestStages, err = loadOrdered(dir, "grandprixqueststages.tsv", func(r *GrandPrixQuestStagesRecord) int { return r.ID }); err != nil {
		return err
	}
	conds, err := LoadMaster[GrandPrixReleaseConditionRecord](dir, "grandprixreleasecondition.tsv")
	if err != nil {
		return err
	}
	sort.SliceStable(conds, func(i, j int) bool { return conds[i].ID < conds[j].ID })
	s.GrandPrixReleaseConditions = map[int][]GrandPrixReleaseConditionRecord{}
	for _, c := range conds {
		s.GrandPrixReleaseConditions[c.ReleaseGrandPrixID] = append(s.GrandPrixReleaseConditions[c.ReleaseGrandPrixID], c)
	}
	rewards, err := LoadMaster[GrandPrixRewardsRecord](dir, "grandprixrewards.tsv")
	if err != nil {
		return err
	}
	sort.SliceStable(rewards, func(i, j int) bool { return rewards[i].ID < rewards[j].ID })
	s.GrandPrixRewards = map[int][]GrandPrixRewardsRecord{}
	for _, r := range rewards {
		s.GrandPrixRewards[r.GrandPrixesID] = append(s.GrandPrixRewards[r.GrandPrixesID], r)
	}
	datas, err := LoadMaster[GrandPrixRewardDatasRecord](dir, "grandprixrewarddatas.tsv")
	if err != nil {
		return err
	}
	sort.SliceStable(datas, func(i, j int) bool { return datas[i].ID < datas[j].ID })
	s.GrandPrixRewardDatas = map[int][]GrandPrixRewardDatasRecord{}
	for _, d := range datas {
		s.GrandPrixRewardDatas[d.GrandPrixRewardsID] = append(s.GrandPrixRewardDatas[d.GrandPrixRewardsID], d)
	}
	if s.GrandPrixDailyPoints, err = LoadMaster[GrandPrixDailyPointsRecord](dir, "grandprixdailypoints.tsv"); err != nil {
		return err
	}
	sort.SliceStable(s.GrandPrixDailyPoints, func(i, j int) bool { return s.GrandPrixDailyPoints[i].ID < s.GrandPrixDailyPoints[j].ID })
	texts, err := LoadMaster[PresentTextsRecord](dir, "presenttexts.tsv")
	if err != nil {
		return err
	}
	s.PresentTexts = map[int]string{}
	for _, t := range texts {
		s.PresentTexts[t.ID] = t.Text
	}
	return nil
}

// GrandPrixQuestStagesOf is the stages of grand prix series seriesID, by
// order.
func (s *Store) GrandPrixQuestStagesOf(seriesID int) []*GrandPrixQuestStagesRecord {
	if s.GrandPrixQuestStages == nil {
		return nil
	}
	var out []*GrandPrixQuestStagesRecord
	for _, st := range s.GrandPrixQuestStages.Values() {
		if st.GrandPrixSeriesID == seriesID {
			out = append(out, st)
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].OrderID < out[j].OrderID })
	return out
}

// GrandPrixQuestSeriesByID is grand prix series seriesID, or nil.
func (s *Store) GrandPrixQuestSeriesByID(seriesID int) *GrandPrixQuestSeriesRecord {
	for _, rows := range s.GrandPrixQuestSeries {
		for i := range rows {
			if rows[i].ID == seriesID {
				return &rows[i]
			}
		}
	}
	return nil
}

// GrandPrixHeldAt is when grand prix gp first started, before any
// ReplayGrandPrix: its rules follow the time it was held.
func (s *Store) GrandPrixHeldAt(gp *GrandPrixRecord) time.Time {
	return gp.StartTime.Add(-s.GrandPrixShifts[gp.ID])
}

// ReplayGrandPrix moves grand prix id (its notice, play and series
// periods and its stages' release conditions) by whole days so that it
// started within the day before now: a grand prix that ended long ago is
// held again from now on, with its own length.
func (s *Store) ReplayGrandPrix(id int, now time.Time) error {
	if s.GrandPrix == nil {
		return fmt.Errorf("no grand prix %d", id)
	}
	gp, ok := s.GrandPrix.Get(id)
	if !ok {
		return fmt.Errorf("no grand prix %d", id)
	}
	days := int(now.Sub(gp.StartTime) / (24 * time.Hour))
	if now.Before(gp.StartTime) {
		days-- // round down: starts before now
	}
	shift := time.Duration(days) * 24 * time.Hour
	if s.GrandPrixShifts == nil {
		s.GrandPrixShifts = map[int]time.Duration{}
	}
	s.GrandPrixShifts[id] += shift
	gp.InfoStartTime, gp.InfoEndTime = gp.InfoStartTime.Add(shift), gp.InfoEndTime.Add(shift)
	gp.StartTime, gp.EndTime = gp.StartTime.Add(shift), gp.EndTime.Add(shift)
	for i := range s.GrandPrixQuestSeries[id] {
		se := &s.GrandPrixQuestSeries[id][i]
		se.StartTime, se.EndTime = se.StartTime.Add(shift), se.EndTime.Add(shift)
		for _, st := range s.GrandPrixQuestStagesOf(se.ID) {
			conds := s.GrandPrixReleaseConditions[st.ID]
			for j := range conds {
				conds[j].StartTime, conds[j].EndTime = conds[j].StartTime.Add(shift), conds[j].EndTime.Add(shift)
			}
		}
	}
	return nil
}
