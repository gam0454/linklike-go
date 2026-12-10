package gamedata

import (
	"cmp"
	"slices"
	"time"
)

// CheerMembersRecord is cheermembers.tsv: a member with cheer rankings.
type CheerMembersRecord struct {
	ID          int
	CharacterID int
	OrderID     int
	StartTime   time.Time
	EndTime     time.Time
}

// CheerRankingsRecord is cheerrankings.tsv: one ranking period of a
// member's cheer ranking.
type CheerRankingsRecord struct {
	ID          int
	CharacterID int
	StartTime   time.Time
	EndTime     time.Time
}

// CheerRewardsRecord is cheerrewards.tsv: the reward of ranks MinTargetNum
// to MaxTargetNum of a cheer ranking.
type CheerRewardsRecord struct {
	ID              int64
	CheerRankingsID int
	MinTargetNum    int
	MaxTargetNum    int
}

// CheerRewardDatasRecord is cheerrewarddatas.tsv: an item of a cheer
// reward. The last two columns are not used yet (365 and an id that looks
// like a title's).
type CheerRewardDatasRecord struct {
	ID             int64
	CheerRewardsID int64
	ItemType       int
	ItemID         int
	Num            int
	Column6        int
	Column7        int
}

// loadCheer reads the cheer ranking tables: the rankings of each character
// by start time, the rewards of each ranking by rank, and their items.
func (s *Store) loadCheer(dir string) error {
	var err error
	if s.CheerMembers, err = LoadMaster[CheerMembersRecord](dir, "cheermembers.tsv"); err != nil {
		return err
	}
	rankings, err := LoadMaster[CheerRankingsRecord](dir, "cheerrankings.tsv")
	if err != nil {
		return err
	}
	s.CheerRankings = map[int][]CheerRankingsRecord{}
	for _, r := range rankings {
		s.CheerRankings[r.CharacterID] = append(s.CheerRankings[r.CharacterID], r)
	}
	for _, rows := range s.CheerRankings {
		slices.SortStableFunc(rows, func(a, b CheerRankingsRecord) int { return a.StartTime.Compare(b.StartTime) })
	}
	rewards, err := LoadMaster[CheerRewardsRecord](dir, "cheerrewards.tsv")
	if err != nil {
		return err
	}
	s.CheerRewards = map[int][]CheerRewardsRecord{}
	for _, r := range rewards {
		s.CheerRewards[r.CheerRankingsID] = append(s.CheerRewards[r.CheerRankingsID], r)
	}
	for _, rows := range s.CheerRewards {
		slices.SortStableFunc(rows, func(a, b CheerRewardsRecord) int { return cmp.Compare(a.MinTargetNum, b.MinTargetNum) })
	}
	datas, err := LoadMaster[CheerRewardDatasRecord](dir, "cheerrewarddatas.tsv")
	if err != nil {
		return err
	}
	s.CheerRewardDatas = map[int64][]CheerRewardDatasRecord{}
	for _, d := range datas {
		s.CheerRewardDatas[d.CheerRewardsID] = append(s.CheerRewardDatas[d.CheerRewardsID], d)
	}
	for _, rows := range s.CheerRewardDatas {
		slices.SortStableFunc(rows, func(a, b CheerRewardDatasRecord) int { return cmp.Compare(a.ID, b.ID) })
	}
	return nil
}

// CheerRanking returns characterID's cheer ranking running at now
// (current) or the last one ended before now (previous), or nil.
func (s *Store) CheerRanking(characterID int, now time.Time, previous bool) *CheerRankingsRecord {
	rows := s.CheerRankings[characterID]
	for i := len(rows) - 1; i >= 0; i-- {
		r := &rows[i]
		if previous && r.EndTime.Before(now) {
			return r
		}
		if !previous && !now.Before(r.StartTime) && !now.After(r.EndTime) {
			return r
		}
	}
	return nil
}
