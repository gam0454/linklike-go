package gamedata

import (
	"sort"
	"time"
)

// DailyQuestSeriesRecord is dailyquestseries.tsv: a series of daily live
// stages (one per training material, and the Style Pt. one) and the days
// of the week it is open.
type DailyQuestSeriesRecord struct {
	ID          int
	Name        string
	Description string
	IsSunday    int
	IsMonday    int
	IsTuesday   int
	IsWednesday int
	IsThursday  int
	IsFriday    int
	IsSaturday  int
	StartTime   time.Time
	EndTime     time.Time
}

// OpenOn tells whether the series is open on weekday d.
func (r *DailyQuestSeriesRecord) OpenOn(d time.Weekday) bool {
	return []int{r.IsSunday, r.IsMonday, r.IsTuesday, r.IsWednesday, r.IsThursday, r.IsFriday, r.IsSaturday}[d] != 0
}

// DailyQuestStagesRecord is dailyqueststages.tsv: a stage of a daily
// series; QuestRank is its difficulty (1-5) in the series.
type DailyQuestStagesRecord struct {
	ID                       int
	DailyQuestSeriesID       int
	Name                     string
	Description              string
	Hint                     string
	StageType                int
	UseType                  int
	UseItem                  int
	UseNum                   int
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
	GainStylePoint           int
	GainMusicExp             int
	ItemSourceIconID         int
}

// DailyLiveReleaseConditionsRecord is dailylivereleaseconditions.tsv: what
// opens daily stage ReleaseDailyLivesID (as questlivereleaseconditions.tsv).
type DailyLiveReleaseConditionsRecord struct {
	ID                  int64
	ReleaseDailyLivesID int
	ConditionsType      int
	ConditionsValue     int
	StartTime           time.Time
	EndTime             time.Time
}

// DreamQuestSeriesRecord is dreamquestseries.tsv: the dream live of one
// member in one dream live series (DreamLiveSeriesListID).
type DreamQuestSeriesRecord struct {
	ID                    int
	CharactersID          int
	Name                  string
	OrderID               int
	StartTime             time.Time
	EndTime               time.Time
	DreamLiveSeriesListID int
	ReleaseStartTime      time.Time
	MessageTextID         int
}

// DreamQuestStagesRecord is dreamqueststages.tsv: a stage of a dream
// series. Clearing the first gets its DR card, the others limit break it.
type DreamQuestStagesRecord struct {
	ID                       int
	DreamQuestSeriesID       int
	Name                     string
	Description              string
	Hint                     string
	StageType                int
	UseType                  int
	UseItem                  int
	UseNum                   int
	LiveStagesID             int
	QuestMusicsType          int
	QuestMusicsDetail        int
	DeckRestrictedType       int
	DeckRestrictedDetail     int
	FirstClearRewardSeriesID int64
	DropRewardSeriesID       int64
	RandomDropRewardSeriesID int64
	Score1                   int64
}

// DreamLiveReleaseConditionsRecord is dreamlivereleaseconditions.tsv: what
// opens dream stage ReleaseDreamLiveID.
type DreamLiveReleaseConditionsRecord struct {
	ID                 int64
	ReleaseDreamLiveID int
	ConditionsType     int
	ConditionsValue    int
	StartTime          time.Time
	EndTime            time.Time
}

// GradeRecord is grade.tsv: a grade (ビギナー, ブロンズ, ...).
type GradeRecord struct {
	ID           int
	Name         string
	MaxGradeTier int
}

// GradeDatasRecord is gradedatas.tsv: a step of the grades; GradeNum is
// its place over all grades, GradeTier its level in grade GradeID.
type GradeDatasRecord struct {
	ID                 int
	GradeNum           int
	GradeID            int
	GradeTier          int
	RequireGradePoints int
	GradeLiveBonus     int
}

// loadDailyDream reads the daily and dream live tables and the grades.
func (s *Store) loadDailyDream(dir string) error {
	var err error
	if s.DailySeries, err = loadOrdered(dir, "dailyquestseries.tsv", func(r *DailyQuestSeriesRecord) int { return r.ID }); err != nil {
		return err
	}
	if s.DailyStages, err = loadOrdered(dir, "dailyqueststages.tsv", func(r *DailyQuestStagesRecord) int { return r.ID }); err != nil {
		return err
	}
	dailyConds, err := LoadMaster[DailyLiveReleaseConditionsRecord](dir, "dailylivereleaseconditions.tsv")
	if err != nil {
		return err
	}
	s.DailyReleaseConditions = map[int][]DailyLiveReleaseConditionsRecord{}
	for _, c := range dailyConds {
		s.DailyReleaseConditions[c.ReleaseDailyLivesID] = append(s.DailyReleaseConditions[c.ReleaseDailyLivesID], c)
	}
	if s.DreamSeries, err = loadOrdered(dir, "dreamquestseries.tsv", func(r *DreamQuestSeriesRecord) int { return r.ID }); err != nil {
		return err
	}
	if s.DreamStages, err = loadOrdered(dir, "dreamqueststages.tsv", func(r *DreamQuestStagesRecord) int { return r.ID }); err != nil {
		return err
	}
	dreamConds, err := LoadMaster[DreamLiveReleaseConditionsRecord](dir, "dreamlivereleaseconditions.tsv")
	if err != nil {
		return err
	}
	sort.SliceStable(dreamConds, func(i, j int) bool { return dreamConds[i].ID < dreamConds[j].ID })
	s.DreamReleaseConditions = map[int][]DreamLiveReleaseConditionsRecord{}
	for _, c := range dreamConds {
		s.DreamReleaseConditions[c.ReleaseDreamLiveID] = append(s.DreamReleaseConditions[c.ReleaseDreamLiveID], c)
	}
	if s.Grades, err = loadOrdered(dir, "grade.tsv", func(r *GradeRecord) int { return r.ID }); err != nil {
		return err
	}
	gradeDatas, err := LoadMaster[GradeDatasRecord](dir, "gradedatas.tsv")
	if err != nil {
		return err
	}
	s.GradeSteps = map[int]GradeDatasRecord{}
	for _, g := range gradeDatas {
		s.GradeSteps[g.GradeNum] = g
	}
	return nil
}

// DailySeriesStages is the stages of daily series seriesID, by rank.
func (s *Store) DailySeriesStages(seriesID int) []*DailyQuestStagesRecord {
	var out []*DailyQuestStagesRecord
	if s.DailyStages == nil {
		return nil
	}
	for _, st := range s.DailyStages.Values() {
		if st.DailyQuestSeriesID == seriesID {
			out = append(out, st)
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].QuestRank < out[j].QuestRank })
	return out
}

// DreamSeriesStages is the stages of dream series seriesID, in id order.
func (s *Store) DreamSeriesStages(seriesID int) []*DreamQuestStagesRecord {
	var out []*DreamQuestStagesRecord
	if s.DreamStages == nil {
		return nil
	}
	for _, st := range s.DreamStages.Values() {
		if st.DreamQuestSeriesID == seriesID {
			out = append(out, st)
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}
