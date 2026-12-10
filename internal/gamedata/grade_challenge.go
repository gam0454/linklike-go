package gamedata

import (
	"cmp"
	"slices"
	"time"
)

// GradeChalSeasonRecord is gradechalseason.tsv: a Grade Challenge season.
type GradeChalSeasonRecord struct {
	ID                int
	Name              string
	GiveSeasonGradeID int
	BgImageID         int
	StartTime         time.Time
	EndTime           time.Time
	IsRankingPrize    int
}

// GradeChalQuestStagesRecord is gradechalqueststages.tsv: a stage of a
// season.
type GradeChalQuestStagesRecord struct {
	ID                 int
	GradeChalSeasonID  int
	Name               string
	Description        string
	Hint               string
	CharacterID        int
	OrderID            int
	StageType          int
	StageIconID        int
	LiveStagesID       int
	QuestMusicsType    int
	QuestMusicsDetail  int
	DeckRestrictedType int
}

// GradeChalQuestStagesRewardsRecord is gradechalqueststagesrewards.tsv: a
// stage reward, got once ConditionsType (1: a clear, 2: a high score of
// ConditionsValue) is met.
type GradeChalQuestStagesRewardsRecord struct {
	ID                     int64
	GradeChalQuestStagesID int
	OrderID                int
	ConditionsType         int
	ConditionsValue        int
}

// GradeChalRewardDataRecord is the items of a reward
// (gradechalqueststagerewarddatas.tsv, gradechaltotalscorerewarddatas.tsv).
type GradeChalRewardDataRecord struct {
	ID           int64
	RewardID     int64
	RewardType   int
	RewardItemID int
	RewardNum    int
	OrderID      int
}

// GradeChalTotalScoreRewardsRecord is gradechaltotalscorerewards.tsv: a
// reward for a season's total high score reaching TotalScore.
type GradeChalTotalScoreRewardsRecord struct {
	ID                int
	GradeChalSeasonID int
	TotalScore        int64
	OrderID           int
}

func (s *Store) loadGradeChallenge(dir string) error {
	seasons, err := LoadMaster[GradeChalSeasonRecord](dir, "gradechalseason.tsv")
	if err != nil {
		return err
	}
	s.GradeChalSeasons = map[int]*GradeChalSeasonRecord{}
	for i := range seasons {
		s.GradeChalSeasons[seasons[i].ID] = &seasons[i]
	}
	stages, err := LoadMaster[GradeChalQuestStagesRecord](dir, "gradechalqueststages.tsv")
	if err != nil {
		return err
	}
	slices.SortStableFunc(stages, func(a, b GradeChalQuestStagesRecord) int {
		return cmp.Or(cmp.Compare(a.OrderID, b.OrderID), cmp.Compare(a.ID, b.ID))
	})
	s.GradeChalStages = map[int]*GradeChalQuestStagesRecord{}
	s.GradeChalSeasonStages = map[int][]*GradeChalQuestStagesRecord{}
	for i := range stages {
		st := &stages[i]
		s.GradeChalStages[st.ID] = st
		s.GradeChalSeasonStages[st.GradeChalSeasonID] = append(s.GradeChalSeasonStages[st.GradeChalSeasonID], st)
	}
	rewards, err := LoadMaster[GradeChalQuestStagesRewardsRecord](dir, "gradechalqueststagesrewards.tsv")
	if err != nil {
		return err
	}
	slices.SortStableFunc(rewards, func(a, b GradeChalQuestStagesRewardsRecord) int {
		return cmp.Or(cmp.Compare(a.OrderID, b.OrderID), cmp.Compare(a.ID, b.ID))
	})
	s.GradeChalStageRewards = map[int][]GradeChalQuestStagesRewardsRecord{}
	for _, r := range rewards {
		s.GradeChalStageRewards[r.GradeChalQuestStagesID] = append(s.GradeChalStageRewards[r.GradeChalQuestStagesID], r)
	}
	if s.GradeChalStageRewardData, err = gradeChalRewardData(dir, "gradechalqueststagerewarddatas.tsv"); err != nil {
		return err
	}
	totals, err := LoadMaster[GradeChalTotalScoreRewardsRecord](dir, "gradechaltotalscorerewards.tsv")
	if err != nil {
		return err
	}
	slices.SortStableFunc(totals, func(a, b GradeChalTotalScoreRewardsRecord) int {
		return cmp.Or(cmp.Compare(a.TotalScore, b.TotalScore), cmp.Compare(a.OrderID, b.OrderID), cmp.Compare(a.ID, b.ID))
	})
	s.GradeChalTotalScoreRewards = map[int][]GradeChalTotalScoreRewardsRecord{}
	for _, r := range totals {
		s.GradeChalTotalScoreRewards[r.GradeChalSeasonID] = append(s.GradeChalTotalScoreRewards[r.GradeChalSeasonID], r)
	}
	s.GradeChalTotalScoreRewardData, err = gradeChalRewardData(dir, "gradechaltotalscorerewarddatas.tsv")
	return err
}

// gradeChalRewardData loads a reward data file, by reward, in order.
func gradeChalRewardData(dir, file string) (map[int64][]GradeChalRewardDataRecord, error) {
	rows, err := LoadMaster[GradeChalRewardDataRecord](dir, file)
	if err != nil {
		return nil, err
	}
	slices.SortStableFunc(rows, func(a, b GradeChalRewardDataRecord) int {
		return cmp.Or(cmp.Compare(a.OrderID, b.OrderID), cmp.Compare(a.ID, b.ID))
	})
	out := map[int64][]GradeChalRewardDataRecord{}
	for _, r := range rows {
		out[r.RewardID] = append(out[r.RewardID], r)
	}
	return out, nil
}
