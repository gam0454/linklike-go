package gamedata

import (
	"sort"
	"time"
)

// GradeQuestSeasonRecord is gradequestseason.tsv: a Grade Quest season
// (103期SPRING, ...).
type GradeQuestSeasonRecord struct {
	ID         int
	Name       string
	OrderID    int
	Generation int
	Season     int
	StartTime  time.Time
	EndTime    time.Time
}

// GradeQuestSeasonReleaseCondRecord is gradequestseasonreleasecond.tsv:
// what opens a season (type 0: nothing; 1: clearing series
// ConditionsValue).
type GradeQuestSeasonReleaseCondRecord struct {
	ID                    int
	GradeQuestSeasonID    int
	ConditionsType        int
	ConditionsValue       int
	ConditionsDescription string
	StartTime             time.Time
	EndTime               time.Time
}

// GradeQuestSeriesRecord is gradequestseries.tsv: a stage rank of a
// season, played as one run over its board.
type GradeQuestSeriesRecord struct {
	ID                      int
	Name                    string
	GradeQuestSeasonID      int
	OrderID                 int
	BackGroundID            int
	MapImageID              string
	SoundID                 int
	IsTutorial              int
	DefaultGradeAddSkillsID string // comma separated
	DefaultActionPoint      int
	LivePointBonusLimit     int
	StartTime               time.Time
	EndTime                 time.Time
}

// GradeQuestSeriesReleaseCondRecord is gradequestseriesreleasecond.tsv:
// what opens a series (types as for seasons).
type GradeQuestSeriesReleaseCondRecord struct {
	ID                 int
	GradeQuestSeriesID int
	ConditionsType     int
	ConditionsValue    int
	StartTime          time.Time
	EndTime            time.Time
}

// GradeQuestSquareRecord is gradequestsquare.tsv: a square of a series'
// board; it can be opened once one of OpenGradeQuestSquareIDs (comma
// separated) is open.
type GradeQuestSquareRecord struct {
	ID                      int
	GradeQuestSeriesID      int
	SquareID                int
	XCoord                  int
	YCoord                  int
	OpenGradeQuestSquareIDs string
}

// GradeQuestSquareDatasRecord is gradequestsquaredatas.tsv: what square ID
// is (SquareType, the client's GradeQuestSquareType) and the action points
// opening it costs. TargetID is the live stage of a live square, the add
// skill lottery of an add effect square, the add skill a clear square
// removes, or the bonus of a live point bonus square.
type GradeQuestSquareDatasRecord struct {
	ID             int
	Name           string
	SquareType     int
	TargetID       int64
	MinActionPoint int
	MaxActionPoint int
}

// GradeQuestStagesRecord is gradequeststages.tsv: a live stage of a board;
// LivePoint is the live points that open its square.
type GradeQuestStagesRecord struct {
	ID                   int
	Name                 string
	Description          string
	Hint                 string
	StageType            int
	LiveStagesID         int
	QuestMusicsType      int
	QuestMusicsDetail    int
	DeckRestrictedType   int
	DeckRestrictedDetail int
	LivePoint            int64
}

// GradeQuestRewardsRecord is gradequestrewards.tsv: a mission of a series.
// ConditionsValue2 is how ConditionsValue compares (2: at least, 3: at
// most).
type GradeQuestRewardsRecord struct {
	ID                    int
	GradeQuestSeriesID    int
	OrderID               int
	ConditionsType        int
	ConditionsValue       int
	ConditionsValue2      int
	ConditionsDescription string
	DisplayType           int
}

// GradeQuestRewardsDatasRecord is gradequestrewardsdatas.tsv: a reward of a
// mission (RewardType is an ItemType; 8 is Grade Pt.).
type GradeQuestRewardsDatasRecord struct {
	ID                  int64
	GradeQuestRewardsID int
	RewardType          int
	RewardItemID        int
	RewardNum           int
}

// GradeQuestLivePointBonusRecord is gradequestlivepointbonus.tsv: a deck
// card bonus of a series (ConditionsType 1: the card series' limited type
// is ConditionsValue; 2: its rarity is). BonusNum is percent;
// BonusLimitUp raises the series' cap.
type GradeQuestLivePointBonusRecord struct {
	ID                 int
	GradeQuestSeriesID int
	OrderID            int
	Description        string
	ConditionsType     int
	ConditionsValue    int
	BonusNum           int
	BonusLimitUp       int
}

// GradeRewardsRecord is graderewards.tsv: the prize of reaching GradeNum.
type GradeRewardsRecord struct {
	ID       int
	GradeNum int
}

// GradeRewardDatasRecord is graderewarddatas.tsv: an item of a grade prize.
type GradeRewardDatasRecord struct {
	ID             int
	GradeRewardsID int
	RewardType     int
	RewardItemID   int
	RewardNum      int
}

// GradeAddSkillsRecord is gradeaddskills.tsv: an add effect (追加効果) of
// Grade Quest lives.
type GradeAddSkillsRecord struct {
	ID                     int64
	Name                   string
	Description            string
	SkillIcon              int
	GradeAddSkillEffectsID string
	OrderID                int
}

// loadGrade reads the Grade Quest tables.
func (s *Store) loadGrade(dir string) error {
	var err error
	if s.GradeSeasons, err = loadOrdered(dir, "gradequestseason.tsv", func(r *GradeQuestSeasonRecord) int { return r.ID }); err != nil {
		return err
	}
	seasonConds, err := LoadMaster[GradeQuestSeasonReleaseCondRecord](dir, "gradequestseasonreleasecond.tsv")
	if err != nil {
		return err
	}
	s.GradeSeasonConditions = map[int][]GradeQuestSeasonReleaseCondRecord{}
	for _, c := range seasonConds {
		s.GradeSeasonConditions[c.GradeQuestSeasonID] = append(s.GradeSeasonConditions[c.GradeQuestSeasonID], c)
	}
	if s.GradeSeries, err = loadOrdered(dir, "gradequestseries.tsv", func(r *GradeQuestSeriesRecord) int { return r.ID }); err != nil {
		return err
	}
	seriesConds, err := LoadMaster[GradeQuestSeriesReleaseCondRecord](dir, "gradequestseriesreleasecond.tsv")
	if err != nil {
		return err
	}
	s.GradeSeriesConditions = map[int][]GradeQuestSeriesReleaseCondRecord{}
	for _, c := range seriesConds {
		s.GradeSeriesConditions[c.GradeQuestSeriesID] = append(s.GradeSeriesConditions[c.GradeQuestSeriesID], c)
	}
	squares, err := LoadMaster[GradeQuestSquareRecord](dir, "gradequestsquare.tsv")
	if err != nil {
		return err
	}
	sort.SliceStable(squares, func(i, j int) bool { return squares[i].ID < squares[j].ID })
	s.GradeSquares = map[int][]GradeQuestSquareRecord{}
	for _, q := range squares {
		s.GradeSquares[q.GradeQuestSeriesID] = append(s.GradeSquares[q.GradeQuestSeriesID], q)
	}
	if s.GradeSquareDatas, err = loadOrdered(dir, "gradequestsquaredatas.tsv", func(r *GradeQuestSquareDatasRecord) int { return r.ID }); err != nil {
		return err
	}
	if s.GradeStages, err = loadOrdered(dir, "gradequeststages.tsv", func(r *GradeQuestStagesRecord) int { return r.ID }); err != nil {
		return err
	}
	missions, err := LoadMaster[GradeQuestRewardsRecord](dir, "gradequestrewards.tsv")
	if err != nil {
		return err
	}
	sort.SliceStable(missions, func(i, j int) bool { return missions[i].ID < missions[j].ID })
	s.GradeMissions = map[int][]GradeQuestRewardsRecord{}
	for _, m := range missions {
		s.GradeMissions[m.GradeQuestSeriesID] = append(s.GradeMissions[m.GradeQuestSeriesID], m)
	}
	missionRewards, err := LoadMaster[GradeQuestRewardsDatasRecord](dir, "gradequestrewardsdatas.tsv")
	if err != nil {
		return err
	}
	sort.SliceStable(missionRewards, func(i, j int) bool { return missionRewards[i].ID < missionRewards[j].ID })
	s.GradeMissionRewards = map[int][]GradeQuestRewardsDatasRecord{}
	for _, r := range missionRewards {
		s.GradeMissionRewards[r.GradeQuestRewardsID] = append(s.GradeMissionRewards[r.GradeQuestRewardsID], r)
	}
	bonuses, err := LoadMaster[GradeQuestLivePointBonusRecord](dir, "gradequestlivepointbonus.tsv")
	if err != nil {
		return err
	}
	sort.SliceStable(bonuses, func(i, j int) bool { return bonuses[i].ID < bonuses[j].ID })
	s.GradeLivePointBonuses = map[int][]GradeQuestLivePointBonusRecord{}
	for _, b := range bonuses {
		s.GradeLivePointBonuses[b.GradeQuestSeriesID] = append(s.GradeLivePointBonuses[b.GradeQuestSeriesID], b)
	}
	if s.GradeRewards, err = loadOrdered(dir, "graderewards.tsv", func(r *GradeRewardsRecord) int { return r.ID }); err != nil {
		return err
	}
	rewardDatas, err := LoadMaster[GradeRewardDatasRecord](dir, "graderewarddatas.tsv")
	if err != nil {
		return err
	}
	sort.SliceStable(rewardDatas, func(i, j int) bool { return rewardDatas[i].ID < rewardDatas[j].ID })
	s.GradeRewardDatas = map[int][]GradeRewardDatasRecord{}
	for _, r := range rewardDatas {
		s.GradeRewardDatas[r.GradeRewardsID] = append(s.GradeRewardDatas[r.GradeRewardsID], r)
	}
	skills, err := LoadMaster[GradeAddSkillsRecord](dir, "gradeaddskills.tsv")
	if err != nil {
		return err
	}
	s.GradeAddSkills = map[int64]*GradeAddSkillsRecord{}
	for i := range skills {
		s.GradeAddSkills[skills[i].ID] = &skills[i]
	}
	return nil
}
