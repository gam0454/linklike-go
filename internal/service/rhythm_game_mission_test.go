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

func rhythmMissionTest(t *testing.T) (*RhythmGameService, userdata.Store, *userdata.User, string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "user.db")
	users, err := userdata.OpenSQLite(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { users.Close() })
	u, err := users.CreateUser(&userdata.NewUser{
		User:  userdata.User{PlayerID: "PLAYER_A", DeviceSpecificID: "dev-a"},
		Decks: []userdata.Deck{{DeckNo: 1, DeckID: "deck-1", Name: "デッキ1"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	store := fanTestStore()
	store.Items = gamedata.NewOrderedMap[int, *gamedata.ItemsRecord]()
	for _, it := range []*gamedata.ItemsRecord{
		{ID: musicPtItemID, ItemType: 3},
		{ID: freeSiscaItemID, ItemType: 3},
		{ID: 3004000, ItemType: 3},
		{ID: 3005011, ItemType: 1},
	} {
		store.Items.Put(it.ID, it)
	}
	return NewRhythmGameService(store, users, NewFanLevelService(store, users)), users, u, path
}

func TestSetMusic(t *testing.T) {
	s, users, u, _ := rhythmMissionTest(t)
	s.store.Musics.Put(1, &gamedata.MusicsRecord{ID: 1, ReleaseConditionType: 0})
	s.store.Musics.Put(2, &gamedata.MusicsRecord{ID: 2, ReleaseConditionType: 2, ReleaseConditionDetail: 1})
	s.store.MusicScores = gamedata.NewOrderedMap[int, *gamedata.MusicScoresRecord]()
	s.store.MusicScores.Put(1, &gamedata.MusicScoresRecord{ID: 1})
	s.store.MusicScores.Put(2, &gamedata.MusicScoresRecord{ID: 2})
	set := func(id int) (dto.RhythmGameSetMusicResponse, error) {
		return s.SetMusic(u, &dto.RhythmGameSetMusicRequest{MusicID: id})
	}

	if _, err := set(2); !errors.Is(err, ErrBadRequest) {
		t.Fatalf("without Music Pt.: %v", err)
	}
	if err := users.AddItem(u.ID, &userdata.Item{ID: "pt", ItemID: musicPtItemID, Num: 3}); err != nil {
		t.Fatal(err)
	}
	if _, err := set(1); !errors.Is(err, ErrBadRequest) {
		t.Fatalf("song learned from the start: %v", err)
	}
	r, err := set(2)
	if err != nil {
		t.Fatal(err)
	}
	if r.MusicInfo.MusicID != 2 || r.MusicInfo.MusicMasteryLevel != 1 ||
		r.ConsumedItem != (dto.RhythmGameItemInfo{DItemDatasID: "pt", ItemID: musicPtItemID, ItemType: enums.ItemTypeAppResource, ItemNum: 2}) {
		t.Fatalf("set_music = %+v", r)
	}
	if _, err := set(2); !errors.Is(err, ErrBadRequest) {
		t.Fatalf("learned twice: %v", err)
	}
	home, err := s.Home(u)
	if err != nil {
		t.Fatal(err)
	}
	if len(home.MusicList) != 2 {
		t.Fatalf("music list = %+v", home.MusicList)
	}
}

func TestReceiveClassAndTotalMission(t *testing.T) {
	s, users, u, path := rhythmMissionTest(t)
	start := time.Now().AddDate(-1, 0, 0)
	end := time.Now().AddDate(1, 0, 0)
	var classes []gamedata.RhythmGameClassDatasRecord
	for _, ct := range enums.AllRhythmGameConditionTypes {
		for i, goal := range []int64{0, 3, 10} {
			classes = append(classes, gamedata.RhythmGameClassDatasRecord{
				ID: int(ct)*100 + i + 1, RhythmGameConditionType: int(ct), GoalCount: goal, OrderID: i + 1,
				ReleaseStartTime: start, ReleaseEndTime: end,
			})
		}
	}
	s.store.SetClassMissions(classes,
		[]gamedata.RhythmGameClassMissionRewardsRecord{
			{ID: 1, RhythmGameClassDatasID: 102, RewardType: 3, RewardItemID: freeSiscaItemID, RewardNum: 50, OrderID: 1},
			{ID: 2, RhythmGameClassDatasID: 102, RewardType: 1, RewardItemID: 3005011, RewardNum: 200, OrderID: 2},
			{ID: 3, RhythmGameClassDatasID: 103, RewardType: 3, RewardItemID: 3004000, RewardNum: 1000, OrderID: 1},
		},
		[]gamedata.RhythmGameTotalMissionsRecord{
			{ID: 10001, ConditionRhythmGameClassDatasOrderID: 1, OrderID: 1, ReleaseStartTime: start, ReleaseEndTime: end},
			{ID: 10002, ConditionRhythmGameClassDatasOrderID: 2, OrderID: 2, ReleaseStartTime: start, ReleaseEndTime: end},
		},
		[]gamedata.RhythmGameTotalMissionRewardsRecord{
			{ID: 1, RhythmGameTotalMissionsID: 10002, RewardType: 1, RewardItemID: 3005011, RewardNum: 5, OrderID: 1},
		})
	db, err := openRaw(path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.Exec(`INSERT INTO user_rhythm_class_missions VALUES (1, 1, 5, 0), (1, 2, 3, 0), (1, 3, 0, 0)`); err != nil {
		t.Fatal(err)
	}
	receive := func(ct enums.RhythmGameConditionType) dto.RhythmGameReceiveClassMissionResponse {
		t.Helper()
		r, err := s.ReceiveClassMission(u, &dto.RhythmGameReceiveClassMissionRequest{TargetConditionType: ct})
		if err != nil {
			t.Fatal(err)
		}
		return r
	}

	// Progress 5 reaches classes 1 and 2 (goal 3) but not 3 (goal 10).
	r := receive(1)
	if len(r.ReceivedClassDataIDs) != 2 || r.ReceivedClassDataIDs[0] != 101 || r.ReceivedClassDataIDs[1] != 102 ||
		r.ClassMissionInfo != (dto.RhythmGameClassMissionInfo{ConditionType: 1, ProgressNum: 5, ReceivedOrder: 2}) {
		t.Fatalf("class mission = %+v", r)
	}
	if r := receive(1); len(r.ReceivedClassDataIDs) != 0 || r.ClassMissionInfo.ReceivedOrder != 2 {
		t.Fatalf("again = %+v", r)
	}
	user, err := users.UserByPlayerID("PLAYER_A")
	if err != nil {
		t.Fatal(err)
	}
	if user.JewelFree != u.JewelFree+50 {
		t.Fatalf("jewels %d -> %d", u.JewelFree, user.JewelFree)
	}
	if _, err := s.ReceiveClassMission(u, &dto.RhythmGameReceiveClassMissionRequest{TargetConditionType: 9}); !errors.Is(err, ErrBadRequest) {
		t.Fatalf("bad type: %v", err)
	}

	// Lowest received class is 0 (type 3 not received yet): nothing.
	if tr, err := s.ReceiveTotalMission(u); err != nil || len(tr.ReceivedTotalMissionIDs) != 0 || tr.ReceivedTotalMissionOrder != 0 {
		t.Fatalf("total before = %+v, %v", tr, err)
	}
	receive(2) // up to class 2
	receive(3) // class 1 only
	tr, err := s.ReceiveTotalMission(u)
	if err != nil || len(tr.ReceivedTotalMissionIDs) != 1 || tr.ReceivedTotalMissionIDs[0] != 10001 || tr.ReceivedTotalMissionOrder != 1 {
		t.Fatalf("total = %+v, %v", tr, err)
	}
	if _, err := db.Exec(`UPDATE user_rhythm_class_missions SET progress = 4 WHERE condition_type = 3`); err != nil {
		t.Fatal(err)
	}
	receive(3)
	if tr, err := s.ReceiveTotalMission(u); err != nil || len(tr.ReceivedTotalMissionIDs) != 1 || tr.ReceivedTotalMissionOrder != 2 {
		t.Fatalf("total 2 = %+v, %v", tr, err)
	}
	items, err := users.Items(u.ID)
	if err != nil {
		t.Fatal(err)
	}
	// Class 102 of types 1 and 2 (200 each) and total mission 10002 (5).
	var got int
	for _, it := range items {
		if it.ItemID == 3005011 {
			got += it.Num
		}
	}
	if got != 200+5 {
		t.Fatalf("items = %+v", items)
	}
	if st, _ := users.RhythmGameState(u.ID); st.ReceivedTotalMissionOrder != 2 {
		t.Fatalf("state = %+v", st)
	}
}

func TestSetDeckName(t *testing.T) {
	s, users, u, _ := rhythmMissionTest(t)
	if _, err := s.SetDeckName(u, &dto.RhythmGameDeckSetDeckNameRequest{DeckNo: 2, Name: "x"}); !errors.Is(err, ErrBadRequest) {
		t.Fatalf("missing deck: %v", err)
	}
	if _, err := s.SetDeckName(u, &dto.RhythmGameDeckSetDeckNameRequest{DeckNo: 1}); !errors.Is(err, ErrBadRequest) {
		t.Fatalf("empty name: %v", err)
	}
	if _, err := s.SetDeckName(u, &dto.RhythmGameDeckSetDeckNameRequest{DeckNo: 1, Name: "スリーズ"}); err != nil {
		t.Fatal(err)
	}
	if d, _ := users.Decks(u.ID); len(d) != 1 || d[0].Name != "スリーズ" {
		t.Fatalf("decks = %+v", d)
	}
}
