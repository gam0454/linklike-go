package gamedata

import (
	"cmp"
	"slices"
	"time"
)

// LoginBonusesRecord is loginbonuses.tsv: a regular login bonus, its
// rewards (series LoginBonusRewardSeriesID) starting over after the last
// day when IsLoop is 1.
type LoginBonusesRecord struct {
	ID                       int
	Name                     string
	LoginBonusRewardSeriesID int
	IsLoop                   int
	LoginBonusTextID         string
	StartTime                time.Time
	EndTime                  time.Time
}

// EventLoginBonusesRecord is eventloginbonuses.tsv: an event login bonus.
type EventLoginBonusesRecord struct {
	ID                       int
	Name                     string
	LoginBonusRewardSeriesID int
	EventLoginBonusType      int
	LoginBonusTextID         string
	StartTime                time.Time
	EndTime                  time.Time
}

// LoginBonusRewardDatasRecord is loginbonusrewarddatas.tsv: a reward of
// day DayCount of reward series LoginBonusRewardSeriesID, a present
// (comment presenttexts.tsv RewardTextID) to receive within LifeTimeDay
// days.
type LoginBonusRewardDatasRecord struct {
	ID                       int
	LoginBonusRewardSeriesID int
	DayCount                 int
	RewardType               int
	RewardID                 int
	RewardNum                int
	LifeTimeDay              int
	RewardTextID             int
}

// loadLoginBonuses reads the login bonuses (by id) and their rewards (by
// series, in day then id order).
func (s *Store) loadLoginBonuses(dir string) error {
	var err error
	if s.LoginBonuses, err = LoadMaster[LoginBonusesRecord](dir, "loginbonuses.tsv"); err != nil {
		return err
	}
	slices.SortStableFunc(s.LoginBonuses, func(a, b LoginBonusesRecord) int { return cmp.Compare(a.ID, b.ID) })
	if s.EventLoginBonuses, err = LoadMaster[EventLoginBonusesRecord](dir, "eventloginbonuses.tsv"); err != nil {
		return err
	}
	slices.SortStableFunc(s.EventLoginBonuses, func(a, b EventLoginBonusesRecord) int { return cmp.Compare(a.ID, b.ID) })
	rewards, err := LoadMaster[LoginBonusRewardDatasRecord](dir, "loginbonusrewarddatas.tsv")
	if err != nil {
		return err
	}
	slices.SortStableFunc(rewards, func(a, b LoginBonusRewardDatasRecord) int {
		return cmpOrder(a.DayCount, b.DayCount, a.ID, b.ID)
	})
	s.LoginBonusRewards = map[int][]LoginBonusRewardDatasRecord{}
	for _, r := range rewards {
		s.LoginBonusRewards[r.LoginBonusRewardSeriesID] = append(s.LoginBonusRewards[r.LoginBonusRewardSeriesID], r)
	}
	return nil
}
