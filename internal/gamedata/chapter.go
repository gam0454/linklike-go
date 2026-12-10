package gamedata

import (
	"cmp"
	"slices"
	"time"
)

// ChapterMissionsRecord is chaptermissions.tsv: a chapter mission of
// category ChapterMissionCategorysID, worth RewardSeasonPoint chapter points
// once received. MissionGroup 0 belongs to every chapter, any other value
// to the chapters of that mission group.
type ChapterMissionsRecord struct {
	ID                        int
	Description               string
	ChapterMissionCategorysID int
	MissionConditionType      int
	MissionConditionNum       int64
	MissionConditionDetail    int
	SortOrder                 int
	TransitionContentsID      int
	RewardSeasonPoint         int64
	MissionGroup              int
}

// ChapterPointRewardsRecord is chapterpointrewards.tsv: a reward of chapter
// ChapterID reached at ChapterPoint points.
type ChapterPointRewardsRecord struct {
	ID           int
	ChapterID    int
	ChapterPoint int64
}

// ChapterPointRewardDetailsRecord is chapterpointrewarddetails.tsv: one item
// of a chapter point reward.
type ChapterPointRewardDetailsRecord struct {
	ID                    int
	ChapterPointRewardsID int
	RewardType            int
	RewardItemID          int
	RewardNum             int
	LifeTimeDay           int
	RewardTextID          int
}

// ChapterPortalDatasRecord is chapterportaldatas.tsv: what a chapter
// features, among others its gacha.
type ChapterPortalDatasRecord struct {
	ID                    int
	ChapterID             int
	FeaturedGachaSeriesID int
	FeaturedAdvSeriesID   int
	StartTime             time.Time
	EndTime               time.Time
}

func (s *Store) loadChapterMissions(dir string) error {
	var err error
	if s.ChapterMissions, err = LoadMaster[ChapterMissionsRecord](dir, "chaptermissions.tsv"); err != nil {
		return err
	}
	slices.SortStableFunc(s.ChapterMissions, func(a, b ChapterMissionsRecord) int {
		return cmp.Or(cmp.Compare(a.SortOrder, b.SortOrder), cmp.Compare(a.ID, b.ID))
	})
	rewards, err := LoadMaster[ChapterPointRewardsRecord](dir, "chapterpointrewards.tsv")
	if err != nil {
		return err
	}
	slices.SortStableFunc(rewards, func(a, b ChapterPointRewardsRecord) int {
		return cmp.Or(cmp.Compare(a.ChapterPoint, b.ChapterPoint), cmp.Compare(a.ID, b.ID))
	})
	s.ChapterPointRewards = map[int][]ChapterPointRewardsRecord{}
	for _, r := range rewards {
		s.ChapterPointRewards[r.ChapterID] = append(s.ChapterPointRewards[r.ChapterID], r)
	}
	details, err := LoadMaster[ChapterPointRewardDetailsRecord](dir, "chapterpointrewarddetails.tsv")
	if err != nil {
		return err
	}
	slices.SortStableFunc(details, func(a, b ChapterPointRewardDetailsRecord) int { return cmp.Compare(a.ID, b.ID) })
	s.ChapterPointRewardDetails = map[int][]ChapterPointRewardDetailsRecord{}
	for _, d := range details {
		s.ChapterPointRewardDetails[d.ChapterPointRewardsID] = append(s.ChapterPointRewardDetails[d.ChapterPointRewardsID], d)
	}
	s.ChapterPortals, err = LoadMaster[ChapterPortalDatasRecord](dir, "chapterportaldatas.tsv")
	return err
}

// ChapterMissionsOf is chapter c's missions, in sort order.
func (s *Store) ChapterMissionsOf(c *ChaptersRecord) []ChapterMissionsRecord {
	var out []ChapterMissionsRecord
	for _, m := range s.ChapterMissions {
		if m.MissionGroup == 0 || m.MissionGroup == c.MissionGroup {
			out = append(out, m)
		}
	}
	return out
}

// ChapterCardSeries is the card series chapter chapterID features: the
// pick up series of its featured gacha.
func (s *Store) ChapterCardSeries(chapterID int) map[int]bool {
	out := map[int]bool{}
	for _, p := range s.ChapterPortals {
		if p.ChapterID != chapterID || s.GachaSeries == nil {
			continue
		}
		g, ok := s.GachaSeries.Get(p.FeaturedGachaSeriesID)
		if !ok {
			continue
		}
		for _, id := range []int{g.PickUpCardSeriesID1, g.PickUpCardSeriesID2, g.PickUpCardSeriesID3,
			g.PickUpCardSeriesID4, g.PickUpCardSeriesID5, g.PickUpCardSeriesID6} {
			if id != 0 {
				out[id] = true
			}
		}
	}
	return out
}

// ChapterCategory is chapter mission category id (nil if unknown).
func (s *Store) ChapterCategory(id int) *ChapterMissionCategorysRecord {
	for i := range s.ChapterCategories {
		if s.ChapterCategories[i].CategoryID == id {
			return &s.ChapterCategories[i]
		}
	}
	return nil
}

// EmojisRecord is emojis.tsv: an emoji of a category. RequirementType 8
// (JOIN_MEMBERSHIP) needs membership RequirementValue.
type EmojisRecord struct {
	ID                int
	Name              string
	Alias             string
	Category          int
	OrderID           int
	RequirementType   int
	RequirementDetail string
	RequirementValue  int
}

// EmojiCategoryRecord is emojicategory.tsv.
type EmojiCategoryRecord struct {
	ID        int
	Name      string
	OrderID   int
	StartTime time.Time
	EndTime   time.Time
}

func (s *Store) loadEmojis(dir string) error {
	var err error
	if s.Emojis, err = LoadMaster[EmojisRecord](dir, "emojis.tsv"); err != nil {
		return err
	}
	slices.SortStableFunc(s.Emojis, func(a, b EmojisRecord) int {
		return cmp.Or(cmp.Compare(a.OrderID, b.OrderID), cmp.Compare(a.ID, b.ID))
	})
	if s.EmojiCategories, err = LoadMaster[EmojiCategoryRecord](dir, "emojicategory.tsv"); err != nil {
		return err
	}
	slices.SortStableFunc(s.EmojiCategories, func(a, b EmojiCategoryRecord) int {
		return cmp.Or(cmp.Compare(a.OrderID, b.OrderID), cmp.Compare(a.ID, b.ID))
	})
	return nil
}
