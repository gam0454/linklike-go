package gamedata

import (
	"sort"
	"time"
)

// MusicLearningQuestSeriesRecord is musiclearningquestseries.tsv: the
// learning lives of one music. Its EX stages open once the music's mastery
// level reaches ExReleaseConditionsLevel.
type MusicLearningQuestSeriesRecord struct {
	ID                       int
	MusicsID                 int
	Name                     string
	StartTime                time.Time
	EndTime                  time.Time
	ExReleaseConditionsLevel int
}

// MusicLearningQuestStagesRecord is musiclearningqueststages.tsv: a stage
// of a learning series; QuestRank is its place (1-8) in the series. A clear
// (love of at least Score1) gains GainMusicExp mastery experience for the
// music.
type MusicLearningQuestStagesRecord struct {
	ID                       int
	LearningLiveSeriesID     int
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
	DropRewardSeriesID       int64
	RandomDropRewardSeriesID int64
	Score1                   int64
	GainStylePoint           int
	GainMusicExp             int
	SkipRestrictedType       int
	StartTime                time.Time
	EndTime                  time.Time
}

// LearningLiveReleaseConditionsRecord is learninglivereleaseconditions.tsv:
// what opens learning stage ReleaseLearningLiveID (type 0: nothing; 1:
// clearing stage ConditionsValue; 4: learning music ConditionsValue).
type LearningLiveReleaseConditionsRecord struct {
	ID                    int64
	ReleaseLearningLiveID int
	ConditionsType        int
	ConditionsValue       int
	StartTime             time.Time
	EndTime               time.Time
}

// MusicMasteryLevelsRecord is musicmasterylevels.tsv: the mastery skill
// (musicmasteryskill.tsv; the client's MusicMasteryBonusId) music MusicsID
// gets at mastery level Level.
type MusicMasteryLevelsRecord struct {
	ID                   int
	MusicsID             int
	Level                int
	MusicMasterySkillsID int
}

// CampaignRecord is campaign.tsv: a campaign (the client's CampaignType)
// on the lives of TargetContents, with its EffectValue (a rate in percent
// for the multiplying ones).
type CampaignRecord struct {
	ID             int
	CampaignType   int
	TargetContents int
	Name           string
	Description    string
	EffectValue    int
	StartTime      time.Time
	EndTime        time.Time
}

// loadLearning reads the learning live, music mastery and campaign tables.
func (s *Store) loadLearning(dir string) error {
	var err error
	if s.LearningSeries, err = loadOrdered(dir, "musiclearningquestseries.tsv", func(r *MusicLearningQuestSeriesRecord) int { return r.ID }); err != nil {
		return err
	}
	if s.LearningStages, err = loadOrdered(dir, "musiclearningqueststages.tsv", func(r *MusicLearningQuestStagesRecord) int { return r.ID }); err != nil {
		return err
	}
	conds, err := LoadMaster[LearningLiveReleaseConditionsRecord](dir, "learninglivereleaseconditions.tsv")
	if err != nil {
		return err
	}
	sort.SliceStable(conds, func(i, j int) bool { return conds[i].ID < conds[j].ID })
	s.LearningReleaseConditions = map[int][]LearningLiveReleaseConditionsRecord{}
	for _, c := range conds {
		s.LearningReleaseConditions[c.ReleaseLearningLiveID] = append(s.LearningReleaseConditions[c.ReleaseLearningLiveID], c)
	}
	levels, err := LoadMaster[MusicMasteryLevelsRecord](dir, "musicmasterylevels.tsv")
	if err != nil {
		return err
	}
	sort.SliceStable(levels, func(i, j int) bool { return levels[i].Level < levels[j].Level })
	s.MusicMasteryLevels = map[int][]MusicMasteryLevelsRecord{}
	for _, l := range levels {
		s.MusicMasteryLevels[l.MusicsID] = append(s.MusicMasteryLevels[l.MusicsID], l)
	}
	if s.Campaigns, err = LoadMaster[CampaignRecord](dir, "campaign.tsv"); err != nil {
		return err
	}
	sort.SliceStable(s.Campaigns, func(i, j int) bool { return s.Campaigns[i].ID < s.Campaigns[j].ID })
	return nil
}

// LearningSeriesStages is the stages of learning series seriesID, by rank.
func (s *Store) LearningSeriesStages(seriesID int) []*MusicLearningQuestStagesRecord {
	if s.LearningStages == nil {
		return nil
	}
	var out []*MusicLearningQuestStagesRecord
	for _, st := range s.LearningStages.Values() {
		if st.LearningLiveSeriesID == seriesID {
			out = append(out, st)
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].QuestRank < out[j].QuestRank })
	return out
}

// ActiveCampaigns is the campaigns of campaignType on targetContents
// running at now.
func (s *Store) ActiveCampaigns(campaignType, targetContents int, now time.Time) []CampaignRecord {
	var out []CampaignRecord
	for _, c := range s.Campaigns {
		if c.CampaignType == campaignType && c.TargetContents == targetContents && !now.Before(c.StartTime) && now.Before(c.EndTime) {
			out = append(out, c)
		}
	}
	return out
}

// MaxMusicMasteryLevel is the highest music mastery level (1 without the
// table).
func (s *Store) MaxMusicMasteryLevel() int {
	level := 1
	for _, r := range s.MusicLevels {
		level = max(level, r.Level)
	}
	return level
}
