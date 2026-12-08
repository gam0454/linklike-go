package service

import (
	"errors"
	"path/filepath"
	"testing"
	"time"

	"link-like-lovelive/internal/dto"
	"link-like-lovelive/internal/enums"
	"link-like-lovelive/internal/gamedata"
	"link-like-lovelive/internal/userdata"
)

func TestStyleLevelUp(t *testing.T) {
	users, err := userdata.OpenSQLite(filepath.Join(t.TempDir(), "user.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer users.Close()
	u, err := users.CreateUser(&userdata.NewUser{
		User:  userdata.User{PlayerID: "PLAYER_A", DeviceSpecificID: "dev-a"},
		Cards: []userdata.Card{{ID: "card-uid", CardDatasID: 100, StyleLevel: 1}},
	})
	if err != nil {
		t.Fatal(err)
	}
	soon, past := time.Now().Add(time.Hour), time.Now().Add(-time.Hour)
	for _, it := range []userdata.Item{
		{ID: "a", ItemID: stylePointItemID, Num: 100},
		{ID: "b", ItemID: stylePointItemID, Num: 30, LimitDateTime: &soon},
		{ID: "c", ItemID: stylePointItemID, Num: 500, LimitDateTime: &past},
	} {
		if err := users.AddItem(u.ID, &it); err != nil {
			t.Fatal(err)
		}
	}
	store := fanTestStore()
	store.CardDatas = gamedata.NewOrderedMap[int, *gamedata.CardDatasRecord]()
	store.CardDatas.Put(100, &gamedata.CardDatasRecord{ID: 100, CharactersID: 1021, Rarity: 3})
	store.CardRarities = gamedata.NewOrderedMap[int, *gamedata.CardRaritiesRecord]()
	store.CardRarities.Put(3, &gamedata.CardRaritiesRecord{ID: 3, MaxStyleLevelLB0: 4})
	store.SetCardLevels([]gamedata.CardLevelsRecord{
		{Rarity: 3, Level: 2, TotalExp: 50},
		{Rarity: 3, Level: 3, TotalExp: 120},
		{Rarity: 3, Level: 4, TotalExp: 200},
	})
	store.Missions = gamedata.NewOrderedMap[int, *gamedata.MissionsRecord]()
	store.Missions.Put(20300001, &gamedata.MissionsRecord{ID: 20300001, MissionType: 2, MissionConditionType: 30, MissionConditionNum: 20})
	s := NewCardService(store, users, NewFanLevelService(store, users))

	for _, lv := range []int64{1, 5} {
		if _, err := s.StyleLevelUp(u, &dto.StyleLevelUpRequest{DCardDatasID: "card-uid", StyleLevel: lv}); !errors.Is(err, ErrBadRequest) {
			t.Fatalf("level %d: %v", lv, err)
		}
	}
	// Level 4 costs 200 but only 130 is unexpired.
	if _, err := s.StyleLevelUp(u, &dto.StyleLevelUpRequest{DCardDatasID: "card-uid", StyleLevel: 4}); !errors.Is(err, ErrBadRequest) {
		t.Fatalf("too expensive: %v", err)
	}
	if r, err := s.StyleLevelUp(u, &dto.StyleLevelUpRequest{DCardDatasID: "card-uid", StyleLevel: 3}); err != nil || !r.Result {
		t.Fatal(r, err)
	}
	cards, _ := users.Cards(u.ID)
	if cards[0].StyleLevel != 3 {
		t.Fatalf("style level = %d", cards[0].StyleLevel)
	}
	// 120 spent: the expiring stack (30) first, then 90 of the other.
	if n, _ := itemCount(users, u, stylePointItemID); n != 10 {
		t.Fatalf("style points left = %d", n)
	}
	if m, _ := users.Missions(u.ID); m[20300001].AchievedNum != 2 {
		t.Fatalf("missions = %+v", m)
	}
}

func TestRhythmGameSkillLevelUp(t *testing.T) {
	users, err := userdata.OpenSQLite(filepath.Join(t.TempDir(), "user.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer users.Close()
	u, err := users.CreateUser(&userdata.NewUser{
		User:  userdata.User{PlayerID: "PLAYER_A", DeviceSpecificID: "dev-a"},
		Cards: []userdata.Card{{ID: "card-uid", CardDatasID: 100, StyleLevel: 1}},
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, it := range []userdata.Item{{ID: "a", ItemID: 3006001, Num: 10}, {ID: "b", ItemID: 3006111, Num: 40}} {
		if err := users.AddItem(u.ID, &it); err != nil {
			t.Fatal(err)
		}
	}
	store := fanTestStore()
	store.CardDatas = gamedata.NewOrderedMap[int, *gamedata.CardDatasRecord]()
	store.CardDatas.Put(100, &gamedata.CardDatasRecord{ID: 100, CharactersID: 1021, CenterSkillLvUpItemID: 32, RhythmGameSkillLvUpItemID: 31})
	store.CardRarities = gamedata.NewOrderedMap[int, *gamedata.CardRaritiesRecord]()
	store.SetSkillLvUpCosts(
		[]gamedata.RhythmGameSkillLvUpItemsRecord{
			{ItemSeriesID: 31, SkillLevel: 1, ItemDetailSeriesID: 31001},
			{ItemSeriesID: 31, SkillLevel: 2, ItemDetailSeriesID: 31002},
			{ItemSeriesID: 32, SkillLevel: 1, ItemDetailSeriesID: 32001},
		},
		[]gamedata.RhythmGameSkillLvUpItemDetailsRecord{
			{ItemDetailSeriesID: 31001, CostItemsID: 3006001, CostNum: 1},
			{ItemDetailSeriesID: 31001, CostItemsID: 3006111, CostNum: 15},
			{ItemDetailSeriesID: 31002, CostItemsID: 3006001, CostNum: 3},
			{ItemDetailSeriesID: 31002, CostItemsID: 3006111, CostNum: 30},
			{ItemDetailSeriesID: 32001, CostItemsID: 3006001, CostNum: 2},
		},
	)
	store.Missions = gamedata.NewOrderedMap[int, *gamedata.MissionsRecord]()
	store.Missions.Put(20410002, &gamedata.MissionsRecord{ID: 20410002, MissionType: 2, MissionConditionType: 41, MissionConditionNum: 3})
	s := NewCardService(store, users, NewFanLevelService(store, users))
	up := func(typ enums.LevelUpTargetRhythmGameSkillType, lv int64) error {
		_, err := s.RhythmGameSkillLevelUp(u, &dto.RhythmGameSkillLevelUpRequest{DCardDatasID: "card-uid", RhythmGameSkillType: typ, SkillLevel: lv})
		return err
	}

	// Past the cost table, back down, unknown type, and too expensive (1->3 needs 45).
	for _, c := range []struct {
		typ enums.LevelUpTargetRhythmGameSkillType
		lv  int64
	}{{2, 4}, {2, 1}, {3, 2}, {2, 3}} {
		if err := up(c.typ, c.lv); !errors.Is(err, ErrBadRequest) {
			t.Fatalf("type %d level %d: %v", c.typ, c.lv, err)
		}
	}
	if err := up(2, 2); err != nil {
		t.Fatal(err)
	}
	if err := up(1, 2); err != nil {
		t.Fatal(err)
	}
	cards, _ := users.Cards(u.ID)
	if c := cards[0]; c.RhythmGameSkillLevel != 2 || c.CenterSkillLevel != 2 || c.StyleLevel != 1 {
		t.Fatalf("card = %+v", c)
	}
	if a, _ := itemCount(users, u, 3006001); a != 7 {
		t.Fatalf("3006001 left = %d", a)
	}
	if b, _ := itemCount(users, u, 3006111); b != 25 {
		t.Fatalf("3006111 left = %d", b)
	}
	if m, _ := users.Missions(u.ID); m[20410002].AchievedNum != 2 {
		t.Fatalf("missions = %+v", m)
	}
	list, err := s.GetList(u, &dto.CardGetListRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if sk := list.UserCardDataList[0].RhythmGameSkillList; sk[0].SkillLevel != 2 || sk[1].SkillLevel != 2 {
		t.Fatalf("skill list = %+v", sk)
	}
}
