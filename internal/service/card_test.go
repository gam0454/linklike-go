package service

import (
	"errors"
	"path/filepath"
	"testing"
	"time"

	"link-like-lovelive/internal/dto"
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
