package gamedata

import (
	"strconv"
	"strings"
)

// CardSkillLevelUpMaterialsRecord is cardskilllevelupmaterials.tsv: the
// items that raise school idol stage skill SkillType (1 special appeal, 2
// skill) of the cards of series CardSeriesID from SkillLevel to the next
// level. Steps of more than three items list them in CostItemsIDs and
// CostNums (comma separated) instead.
type CardSkillLevelUpMaterialsRecord struct {
	ID           int64
	CardSeriesID int
	SkillType    int
	SkillLevel   int
	CostItemsID1 int
	CostNum1     int
	CostItemsID2 int
	CostNum2     int
	CostItemsID3 int
	CostNum3     int
	CostItemsIDs string
	CostNums     string
}

// ItemCost is a number of an item spent.
type ItemCost struct {
	ItemID int
	Num    int
}

// Costs is the items of the step, in order.
func (r *CardSkillLevelUpMaterialsRecord) Costs() []ItemCost {
	var out []ItemCost
	if r.CostItemsIDs != "" {
		ids, nums := strings.Split(r.CostItemsIDs, ","), strings.Split(r.CostNums, ",")
		for i := range ids {
			id, err1 := strconv.Atoi(strings.TrimSpace(ids[i]))
			n := 0
			var err2 error
			if i < len(nums) {
				n, err2 = strconv.Atoi(strings.TrimSpace(nums[i]))
			}
			if err1 == nil && err2 == nil && id != 0 && n > 0 {
				out = append(out, ItemCost{ItemID: id, Num: n})
			}
		}
		return out
	}
	for _, c := range []ItemCost{{r.CostItemsID1, r.CostNum1}, {r.CostItemsID2, r.CostNum2}, {r.CostItemsID3, r.CostNum3}} {
		if c.ItemID != 0 && c.Num > 0 {
			out = append(out, c)
		}
	}
	return out
}

// CardLimitBreakMaterialsRecord is cardlimitbreakmaterials.tsv: the items
// that limit break the cards of series CardSeriesID to LimitBreakTimes.
type CardLimitBreakMaterialsRecord struct {
	ID              int
	CardSeriesID    int
	LimitBreakTimes int
	CostItemsID     int
	CostNum         int
}

// loadCardGrowth reads the card skill level up and limit break materials.
func (s *Store) loadCardGrowth(dir string) error {
	skills, err := LoadMaster[CardSkillLevelUpMaterialsRecord](dir, "cardskilllevelupmaterials.tsv")
	if err != nil {
		return err
	}
	s.CardSkillLevelUpMaterials = make(map[[3]int]*CardSkillLevelUpMaterialsRecord, len(skills))
	for i := range skills {
		r := &skills[i]
		s.CardSkillLevelUpMaterials[[3]int{r.CardSeriesID, r.SkillType, r.SkillLevel}] = r
	}
	lbs, err := LoadMaster[CardLimitBreakMaterialsRecord](dir, "cardlimitbreakmaterials.tsv")
	if err != nil {
		return err
	}
	s.CardLimitBreakMaterials = make(map[[2]int]*CardLimitBreakMaterialsRecord, len(lbs))
	for i := range lbs {
		r := &lbs[i]
		s.CardLimitBreakMaterials[[2]int{r.CardSeriesID, r.LimitBreakTimes}] = r
	}
	return nil
}

// CardSkillLevelUpCost is the items that raise skill skillType of a card
// of series seriesID from level to level+1, or false.
func (s *Store) CardSkillLevelUpCost(seriesID, skillType, level int) ([]ItemCost, bool) {
	r, ok := s.CardSkillLevelUpMaterials[[3]int{seriesID, skillType, level}]
	if !ok {
		return nil, false
	}
	return r.Costs(), true
}

// CardLimitBreakCost is the items that limit break a card of series
// seriesID to times, or false.
func (s *Store) CardLimitBreakCost(seriesID, times int) ([]ItemCost, bool) {
	r, ok := s.CardLimitBreakMaterials[[2]int{seriesID, times}]
	if !ok {
		return nil, false
	}
	if r.CostItemsID == 0 || r.CostNum <= 0 {
		return []ItemCost{}, true
	}
	return []ItemCost{{ItemID: r.CostItemsID, Num: r.CostNum}}, true
}

// LimitBreakFanPoint is the fan points limit breaking a card of c's series
// to times grants (cardseries.tsv limit_breakN_fan_lv_pt).
func (s *Store) LimitBreakFanPoint(c *CardDatasRecord, times int) int64 {
	if s.CardSeries == nil {
		return 0
	}
	se, ok := s.CardSeries.Get(c.CardSeriesID)
	if !ok {
		return 0
	}
	switch times {
	case 1:
		return int64(se.LimitBreak1FanLvPt)
	case 2:
		return int64(se.LimitBreak2FanLvPt)
	case 3:
		return int64(se.LimitBreak3FanLvPt)
	case 4:
		return int64(se.LimitBreak4FanLvPt)
	}
	return 0
}
