package gamedata

import (
	"sort"
	"time"
)

// MusicDropRewardsRecord is musicdroprewards.tsv: one drop slot of a drop
// reward series, which drops with MusicDropRewardOdds in 10000.
type MusicDropRewardsRecord struct {
	ID                  int
	DropRewardSeriesID  int
	MusicDropRewardOdds int
	StartTime           time.Time
	EndTime             time.Time
}

// MusicDropRewardDetailsRecord is musicdroprewarddetails.tsv: one reward a
// drop slot can give, weighted by Odds among the slot's rewards.
type MusicDropRewardDetailsRecord struct {
	ID                 int
	MusicDropRewardsID int
	RewardType         int
	RewardItemID       int
	RewardNum          int
	Odds               int
	IsRestrictAFKDrop  int
}

// MusicDropSlot is a drop slot with its rewards, by ID.
type MusicDropSlot struct {
	MusicDropRewardsRecord
	Details []MusicDropRewardDetailsRecord
}

// loadMusicDrops reads the rhythm game drop tables into s.MusicDropSlots,
// keyed by drop reward series and sorted by slot ID.
func (s *Store) loadMusicDrops(dir string) error {
	slots, err := LoadMaster[MusicDropRewardsRecord](dir, "musicdroprewards.tsv")
	if err != nil {
		return err
	}
	details, err := LoadMaster[MusicDropRewardDetailsRecord](dir, "musicdroprewarddetails.tsv")
	if err != nil {
		return err
	}
	sort.SliceStable(details, func(i, j int) bool { return details[i].ID < details[j].ID })
	bySlot := map[int][]MusicDropRewardDetailsRecord{}
	for _, d := range details {
		bySlot[d.MusicDropRewardsID] = append(bySlot[d.MusicDropRewardsID], d)
	}
	sort.SliceStable(slots, func(i, j int) bool { return slots[i].ID < slots[j].ID })
	s.MusicDropSlots = map[int][]*MusicDropSlot{}
	for _, r := range slots {
		s.MusicDropSlots[r.DropRewardSeriesID] = append(s.MusicDropSlots[r.DropRewardSeriesID], &MusicDropSlot{MusicDropRewardsRecord: r, Details: bySlot[r.ID]})
	}
	return nil
}

// DropRewardSeriesID is the chart's drop reward series for difficulty (1-4).
func (r *MusicScoresRecord) DropRewardSeriesID(difficulty int) int {
	return pick(difficulty, r.NormalDropRewardSeriesID, r.HardDropRewardSeriesID, r.ExpertDropRewardSeriesID, r.MasterDropRewardSeriesID)
}
