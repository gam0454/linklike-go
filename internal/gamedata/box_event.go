package gamedata

import (
	"cmp"
	"slices"
	"strconv"
	"strings"
	"time"
)

// BoxEventSeriesRecord is boxeventseries.tsv: a box event. A live drops a
// box with BoxDropOdds in 10000; every AddBoxProgressCount box progress
// adds box AddBoxDatasId. The boxes SpecialRewardCountTargetBoxDatasId
// lists (comma separated) count toward the special rewards.
type BoxEventSeriesRecord struct {
	ID                                 int
	EventName                          string
	BoxDropOdds                        int
	BoxDropLimit                       int
	BoxDropLimitResetType              int
	SpecialRewardCountTargetBoxDatasID string
	AddBoxProgressCount                int
	AddBoxDatasID                      int
	IsRewardViewType                   int
	StartTime                          time.Time
	EndTime                            time.Time
}

// SpecialTargets returns the boxes counted toward the special rewards.
func (r *BoxEventSeriesRecord) SpecialTargets() map[int]bool {
	out := map[int]bool{}
	for _, f := range strings.Split(r.SpecialRewardCountTargetBoxDatasID, ",") {
		if id, err := strconv.Atoi(strings.TrimSpace(f)); err == nil {
			out[id] = true
		}
	}
	return out
}

// BoxDatasRecord is boxdatas.tsv: a box of a box event, dropped with Odds
// (the bonus box has 0) and adding AddBoxProgressValue (negative for the
// bonus box) to the box progress.
type BoxDatasRecord struct {
	ID                  int
	BoxEventSeriesID    int
	Name                string
	Rarity              int
	Odds                int
	AddBoxProgressValue int
	IsRestrictView      int
}

// BoxItemDatasRecord is boxitemdatas.tsv: what a box holds, drawn with
// Odds; RewardLimitNum (0 for no limit) caps how often a player gets it.
type BoxItemDatasRecord struct {
	ID              int
	BoxDatasID      int
	ItemType        int
	ItemID          int
	ItemNum         int
	RewardLimitNum  int
	Odds            int
	OrderID         int
	IsDisplayIconID int
}

// SpecialRewardProgressDatasRecord is specialrewardprogressdatas.tsv: the
// special rewards of a box event, in OrderID order, each SpecialRewardProgressCount
// counted boxes after the one before; the IsLoop one repeats.
type SpecialRewardProgressDatasRecord struct {
	ID                         int
	BoxEventSeriesID           int
	SpecialRewardItemType      int
	SpecialRewardItemID        int
	SpecialRewardItemIDNum     int
	SpecialRewardProgressCount int
	OrderID                    int
	IsLoop                     int
}

func (s *Store) loadBoxEvents(dir string) error {
	series, err := LoadMaster[BoxEventSeriesRecord](dir, "boxeventseries.tsv")
	if err != nil {
		return err
	}
	s.BoxEventSeries = map[int]*BoxEventSeriesRecord{}
	for i := range series {
		s.BoxEventSeries[series[i].ID] = &series[i]
	}
	boxes, err := LoadMaster[BoxDatasRecord](dir, "boxdatas.tsv")
	if err != nil {
		return err
	}
	s.BoxDatas = map[int][]BoxDatasRecord{}
	for _, b := range boxes {
		s.BoxDatas[b.BoxEventSeriesID] = append(s.BoxDatas[b.BoxEventSeriesID], b)
	}
	items, err := LoadMaster[BoxItemDatasRecord](dir, "boxitemdatas.tsv")
	if err != nil {
		return err
	}
	s.BoxItemDatas = map[int][]BoxItemDatasRecord{}
	for _, it := range items {
		s.BoxItemDatas[it.BoxDatasID] = append(s.BoxItemDatas[it.BoxDatasID], it)
	}
	specials, err := LoadMaster[SpecialRewardProgressDatasRecord](dir, "specialrewardprogressdatas.tsv")
	if err != nil {
		return err
	}
	slices.SortStableFunc(specials, func(a, b SpecialRewardProgressDatasRecord) int {
		return cmp.Or(cmp.Compare(a.OrderID, b.OrderID), cmp.Compare(a.ID, b.ID))
	})
	s.SpecialRewardProgress = map[int][]SpecialRewardProgressDatasRecord{}
	for _, r := range specials {
		s.SpecialRewardProgress[r.BoxEventSeriesID] = append(s.SpecialRewardProgress[r.BoxEventSeriesID], r)
	}
	return nil
}
