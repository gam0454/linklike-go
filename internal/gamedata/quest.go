package gamedata

import (
	"sort"
	"time"
)

// StandardQuestAreasRecord is standardquestareas.tsv: an area of the
// standard school idol stage (a season of a generation).
type StandardQuestAreasRecord struct {
	ID            int
	Name          string
	Number        int
	Description   string
	OrderID       int
	ImageType     int
	BgImageID     int
	SoundID       int
	GenerationsID int
	StartTime     time.Time
	EndTime       time.Time
}

// StandardQuestStagesRecord is standardqueststages.tsv: a stage of an area.
// Score1-3 are the love needed for one, two and three stars;
// QuestMusicsType/Detail say which musics it can be played with.
type StandardQuestStagesRecord struct {
	ID                       int
	StandardQuestAreasID     int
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

// QuestAreaReleaseConditionsRecord is questareareleaseconditions.tsv: what
// opens area ReleaseAreaID (type 0: nothing; type 1: clearing stage
// ConditionsValue).
type QuestAreaReleaseConditionsRecord struct {
	ID              int
	ReleaseAreaID   int
	ConditionsType  int
	ConditionsValue int
	StartTime       time.Time
	EndTime         time.Time
}

// QuestLiveReleaseConditionsRecord is questlivereleaseconditions.tsv: what
// opens stage ReleaseQuestID (types as for areas).
type QuestLiveReleaseConditionsRecord struct {
	ID              int64
	ReleaseQuestID  int
	ConditionsType  int
	ConditionsValue int
	StartTime       time.Time
	EndTime         time.Time
}

// QuestSectionsRecord is questsections.tsv: the section skill of section
// SectionNo of stage QuestStagesID.
type QuestSectionsRecord struct {
	ID              int64
	SectionNo       int
	QuestStagesID   int
	SectionSkillsID int64
}

// loadQuests reads the school idol stage tables.
func (s *Store) loadQuests(dir string) error {
	var err error
	if s.StandardAreas, err = loadOrdered(dir, "standardquestareas.tsv", func(r *StandardQuestAreasRecord) int { return r.ID }); err != nil {
		return err
	}
	if s.StandardStages, err = loadOrdered(dir, "standardqueststages.tsv", func(r *StandardQuestStagesRecord) int { return r.ID }); err != nil {
		return err
	}
	areaConds, err := LoadMaster[QuestAreaReleaseConditionsRecord](dir, "questareareleaseconditions.tsv")
	if err != nil {
		return err
	}
	s.AreaReleaseConditions = map[int][]QuestAreaReleaseConditionsRecord{}
	for _, c := range areaConds {
		s.AreaReleaseConditions[c.ReleaseAreaID] = append(s.AreaReleaseConditions[c.ReleaseAreaID], c)
	}
	stageConds, err := LoadMaster[QuestLiveReleaseConditionsRecord](dir, "questlivereleaseconditions.tsv")
	if err != nil {
		return err
	}
	s.StageReleaseConditions = map[int][]QuestLiveReleaseConditionsRecord{}
	for _, c := range stageConds {
		s.StageReleaseConditions[c.ReleaseQuestID] = append(s.StageReleaseConditions[c.ReleaseQuestID], c)
	}
	sections, err := LoadMaster[QuestSectionsRecord](dir, "questsections.tsv")
	if err != nil {
		return err
	}
	sort.SliceStable(sections, func(i, j int) bool { return sections[i].ID < sections[j].ID })
	s.QuestSections = map[int][]QuestSectionsRecord{}
	for _, c := range sections {
		s.QuestSections[c.QuestStagesID] = append(s.QuestSections[c.QuestStagesID], c)
	}
	return nil
}

// AreaStages is the stages of standard area areaID, in id order.
func (s *Store) AreaStages(areaID int) []*StandardQuestStagesRecord {
	var out []*StandardQuestStagesRecord
	if s.StandardStages == nil {
		return nil
	}
	for _, st := range s.StandardStages.Values() {
		if st.StandardQuestAreasID == areaID {
			out = append(out, st)
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}
