package service

import (
	"errors"
	"path/filepath"
	"testing"

	"link-like-lovelive/internal/dto"
	"link-like-lovelive/internal/enums"
	"link-like-lovelive/internal/gamedata"
	"link-like-lovelive/internal/userdata"
)

// Card 100 (series 1, character 1021): skill level ups cost item 7 (2, 3,
// then 4 a level), the skill's 10->11 also item 8 x5 from the list
// columns; limit breaks cost 10 of material 9 each and grant 100 fan
// points.
func cardGrowthTest(t *testing.T) (*CardService, userdata.Store, *userdata.User) {
	t.Helper()
	users, err := userdata.OpenSQLite(filepath.Join(t.TempDir(), "user.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { users.Close() })
	u, err := users.CreateUser(&userdata.NewUser{
		User:  userdata.User{PlayerID: "PLAYER_A", DeviceSpecificID: "dev-a"},
		Cards: []userdata.Card{{ID: "card-uid", CardDatasID: 100, StyleLevel: 1}},
	})
	if err != nil {
		t.Fatal(err)
	}
	store := fanTestStore()
	store.CardDatas = gamedata.NewOrderedMap[int, *gamedata.CardDatasRecord]()
	store.CardDatas.Put(100, &gamedata.CardDatasRecord{ID: 100, CardSeriesID: 1, CharactersID: 1021, Rarity: 3, Name: "card", SpecialAppealSeriesID: 10, SkillSeriesID: 20})
	store.CardSeries = gamedata.NewOrderedMap[int, *gamedata.CardSeriesRecord]()
	store.CardSeries.Put(1, &gamedata.CardSeriesRecord{ID: 1, Evolution0ID: 100, LimitBreak1FanLvPt: 100, LimitBreak2FanLvPt: 100})
	store.Missions = gamedata.NewOrderedMap[int, *gamedata.MissionsRecord]()
	store.Missions.Put(20410001, &gamedata.MissionsRecord{ID: 20410001, MissionType: 2, MissionConditionType: 41, MissionConditionNum: 20})
	store.CardRarities = gamedata.NewOrderedMap[int, *gamedata.CardRaritiesRecord]()
	store.CardRarities.Put(3, &gamedata.CardRaritiesRecord{ID: 3, Evolution0MaxLevel: 40, Evolution1MaxLevel: 50})
	store.CardSkillLevelUpMaterials = map[[3]int]*gamedata.CardSkillLevelUpMaterialsRecord{}
	for lv := 1; lv < cardSkillLevelMaxCap; lv++ {
		for _, typ := range []int{cardSkillSpecialAppeal, cardSkillSkill} {
			r := &gamedata.CardSkillLevelUpMaterialsRecord{CardSeriesID: 1, SkillType: typ, SkillLevel: lv, CostItemsID1: 7, CostNum1: min(lv+1, 4)}
			if typ == cardSkillSkill && lv == 10 {
				r = &gamedata.CardSkillLevelUpMaterialsRecord{CardSeriesID: 1, SkillType: typ, SkillLevel: lv, CostItemsIDs: "7,8", CostNums: "4,5"}
			}
			store.CardSkillLevelUpMaterials[[3]int{1, typ, lv}] = r
		}
	}
	store.CardLimitBreakMaterials = map[[2]int]*gamedata.CardLimitBreakMaterialsRecord{}
	for times := 1; times <= cardMaxLimitBreakTimes; times++ {
		store.CardLimitBreakMaterials[[2]int{1, times}] = &gamedata.CardLimitBreakMaterialsRecord{CardSeriesID: 1, LimitBreakTimes: times, CostItemsID: 9, CostNum: 10}
	}
	for i, it := range []userdata.Item{{ItemID: 7, Num: 10}, {ItemID: 9, Num: 25}} {
		it.ID = string(rune('a' + i))
		if err := users.AddItem(u.ID, &it); err != nil {
			t.Fatal(err)
		}
	}
	return NewCardService(store, users, NewFanLevelService(store, users)), users, u
}

func TestCardSkillLevelUp(t *testing.T) {
	s, users, u := cardGrowthTest(t)
	// 2 + 3 + 4 = 9 of the 10 item 7 pay up to level 4, but the cap is 10.
	c, err := s.CheckSkillLevelUp(u, &dto.CheckSkillLevelUpRequest{DCardDatasID: "card-uid", SkillType: cardSkillSkill})
	if err != nil {
		t.Fatal(err)
	}
	if !c.IsPossible || c.CurrentSkillLevel != 1 || c.SelectableMaxLevel != 10 || len(c.RequiredItemList) != 9 ||
		c.RequiredItemList[0].CostItemID1 != 7 || c.RequiredItemList[0].CostNum1 != 2 ||
		len(c.UserItemList) != 1 || c.UserItemList[0].OwnNum != 10 {
		t.Fatalf("check = %+v", c)
	}
	if _, err := s.SkillLevelUp(u, &dto.SkillLevelUpRequest{DCardDatasID: "card-uid", SkillType: cardSkillSkill, SkillLevel: 5}); !errors.Is(err, ErrBadRequest) {
		t.Fatalf("too expensive: %v", err)
	}
	if _, err := s.SkillLevelUp(u, &dto.SkillLevelUpRequest{DCardDatasID: "card-uid", SkillType: cardSkillSkill, SkillLevel: 11}); !errors.Is(err, ErrBadRequest) {
		t.Fatalf("past the max: %v", err)
	}
	if r, err := s.SkillLevelUp(u, &dto.SkillLevelUpRequest{DCardDatasID: "card-uid", SkillType: cardSkillSkill, SkillLevel: 3}); err != nil || !r.Result {
		t.Fatal(r, err)
	}
	if n, _ := itemCount(users, u, 7); n != 5 {
		t.Fatalf("items left = %d", n)
	}
	if m, _ := users.Missions(u.ID); m[20410001].AchievedNum != 2 {
		t.Fatalf("missions = %+v", m)
	}
	d, err := s.GetDetail(u, &dto.GetDetailRequest{DCardDatasID: "card-uid"})
	if err != nil {
		t.Fatal(err)
	}
	if sk := d.UserCardData.SkillList; sk[0].SkillLevel != 1 || sk[1].SkillLevel != 3 || sk[1].MaxSkillLevel != 10 {
		t.Fatalf("skills = %+v", sk)
	}
	// After a limit break the max is 11: the 10->11 step lists item 8 too.
	if _, err := s.LimitBreak(u, &dto.LimitBreakRequest{DCardDatasID: "card-uid", LimitBreakStep: 1}); err != nil {
		t.Fatal(err)
	}
	c, _ = s.CheckSkillLevelUp(u, &dto.CheckSkillLevelUpRequest{DCardDatasID: "card-uid", SkillType: cardSkillSkill})
	if last := c.RequiredItemList[len(c.RequiredItemList)-1]; len(c.RequiredItemList) != 8 || last.CostItemID2 != 8 || last.CostNum2 != 5 || len(c.UserItemList) != 2 {
		t.Fatalf("check after a limit break = %+v", c)
	}
}

func TestCardLimitBreak(t *testing.T) {
	s, users, u := cardGrowthTest(t)
	c, err := s.CheckLimitBreak(u, &dto.CardIDRequest{DCardDatasID: "card-uid"})
	if err != nil {
		t.Fatal(err)
	}
	if !c.IsPossible || c.CurrentLimitBreakTimes != 0 || c.SelectableLimitBreakTimes != 2 || len(c.RequiredItemList) != 4 ||
		c.RequiredItemList[0].CostItemID1 != 9 || c.RequiredItemList[0].CostNum1 != 10 {
		t.Fatalf("check = %+v", c)
	}
	if _, err := s.LimitBreak(u, &dto.LimitBreakRequest{DCardDatasID: "card-uid", LimitBreakStep: 3}); !errors.Is(err, ErrBadRequest) {
		t.Fatalf("too expensive: %v", err)
	}
	if r, err := s.LimitBreak(u, &dto.LimitBreakRequest{DCardDatasID: "card-uid", LimitBreakStep: 2}); err != nil || !r.Result {
		t.Fatal(r, err)
	}
	if n, _ := itemCount(users, u, 9); n != 5 {
		t.Fatalf("materials left = %d", n)
	}
	if pts, _ := users.FanPoints(u.ID, 1021); len(pts) != 2 {
		t.Fatalf("fan points = %+v", pts)
	}
	d, _ := s.GetDetail(u, &dto.GetDetailRequest{DCardDatasID: "card-uid"})
	if d.UserCardData.LimitBreakTimes != 2 || d.UserCardData.SkillList[0].MaxSkillLevel != 12 {
		t.Fatalf("card = %+v", d.UserCardData)
	}
	if _, err := s.LimitBreak(u, &dto.LimitBreakRequest{DCardDatasID: "card-uid", LimitBreakStep: 2}); !errors.Is(err, ErrBadRequest) {
		t.Fatalf("same step again: %v", err)
	}
}

func TestCheckEvolutionAndRental(t *testing.T) {
	s, _, u := cardGrowthTest(t)
	s.store.CardDatas.Put(101, &gamedata.CardDatasRecord{ID: 101, CardSeriesID: 1, CharactersID: 1021, Rarity: 3, EvolveTimes: 1})
	se, _ := s.store.CardSeries.Get(1)
	se.Evolution1ID = 101
	s.store.CardEvolutionMaterials = gamedata.NewOrderedMap[int, *gamedata.CardEvolutionMaterialsRecord]()
	s.store.CardEvolutionMaterials.Put(101, &gamedata.CardEvolutionMaterialsRecord{ID: 101, CostItemsID1: 7, CostNum1: 10, CostItemsID2: 9, CostNum2: 30})
	c, err := s.CheckEvolution(u, &dto.CardIDRequest{DCardDatasID: "card-uid"})
	if err != nil {
		t.Fatal(err)
	}
	// 25 of the 30 of item 9.
	if c.IsPossible || c.NextMaxStyleLevel != 50 || len(c.RequiredItemList) != 1 || c.RequiredItemList[0].CostNum2 != 30 || len(c.UserItemList) != 2 {
		t.Fatalf("check = %+v", c)
	}

	s.store.RentalCards = map[int64]*gamedata.RentalCardDatasRecord{5: {ID: 5, CardDatasID: 100, StyleLevel: 1}}
	r, err := s.GetDetailRental(u, &dto.GetDetailRentalRequest{RentalCardDatasID: 5})
	if err != nil || r.RentalCardData.RentalCardDatasID != 5 {
		t.Fatalf("rental = %+v, %v", r, err)
	}
	if _, err := s.GetDetailRental(u, &dto.GetDetailRentalRequest{RentalCardDatasID: 6}); !errors.Is(err, ErrBadRequest) {
		t.Fatalf("no rental card: %v", err)
	}
}

// A unit card without a special appeal (B.G.P. 撮影係 in the official
// user/card/get_list) lists only its skill and ability, with its
// character's generation.
func TestUnitCardData(t *testing.T) {
	store := &gamedata.Store{
		Characters:   gamedata.NewOrderedMap[int, *gamedata.CharactersRecord](),
		CardRarities: gamedata.NewOrderedMap[int, *gamedata.CardRaritiesRecord](),
		CardSeries:   gamedata.NewOrderedMap[int, *gamedata.CardSeriesRecord](),
	}
	store.Characters.Put(1053, &gamedata.CharactersRecord{ID: 1053, GenerationsID: 100})
	card := &gamedata.CardDatasRecord{ID: 19534010, CharactersID: 1053, SkillSeriesID: 29534010, AttributeID: 39534010}
	got := userCardData(store, card, userdata.Card{ID: "u", StyleLevel: 1}, CharacterFan{})
	if len(got.SkillList) != 2 || got.SkillList[0].SkillType != enums.SkillTypeSkill || got.SkillList[0].CardSkillSeriesID != 29534010 ||
		got.SkillList[1].SkillType != enums.SkillTypeAbility || got.SkillList[1].MaxSkillLevel != 1 || got.GenerationsID != 100 {
		t.Fatalf("card = %+v", got)
	}
}
