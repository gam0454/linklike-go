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

func deckTest(t *testing.T) (*DeckService, *gamedata.Store, *userdata.User) {
	t.Helper()
	users, err := userdata.OpenSQLite(filepath.Join(t.TempDir(), "user.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { users.Close() })
	u, err := users.CreateUser(&userdata.NewUser{
		User: userdata.User{PlayerID: "PLAYER_A", DeviceSpecificID: "dev-a"},
		Cards: []userdata.Card{
			{ID: "a1", CardDatasID: 100, StyleLevel: 1},
			{ID: "a2", CardDatasID: 101, StyleLevel: 30},
			{ID: "b1", CardDatasID: 200, StyleLevel: 1},
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	past, future := time.Now().Add(-time.Hour), time.Now().Add(time.Hour)
	end := time.Now().AddDate(10, 0, 0)
	store := fanTestStore()
	store.CardDatas = gamedata.NewOrderedMap[int, *gamedata.CardDatasRecord]()
	store.CardDatas.Put(100, &gamedata.CardDatasRecord{ID: 100, CharactersID: 1021, Rarity: 3, InitialSmile: 10, MaxSmile: 20})
	store.CardDatas.Put(101, &gamedata.CardDatasRecord{ID: 101, CharactersID: 1021, Rarity: 3, EvolveTimes: 1, InitialSmile: 100, MaxSmile: 200})
	store.CardDatas.Put(200, &gamedata.CardDatasRecord{ID: 200, CharactersID: 1022, Rarity: 3})
	store.CardRarities = gamedata.NewOrderedMap[int, *gamedata.CardRaritiesRecord]()
	store.CardRarities.Put(3, &gamedata.CardRaritiesRecord{ID: 3, Evolution0MaxLevel: 20, Evolution1MaxLevel: 40})
	store.Generations = gamedata.NewOrderedMap[int, *gamedata.GenerationsRecord]()
	store.Generations.Put(102, &gamedata.GenerationsRecord{ID: 102, StartTime: past, EndTime: end, OrderID: 2})
	store.Generations.Put(1059, &gamedata.GenerationsRecord{ID: 1059, StartTime: past, EndTime: end, OrderID: 1})
	store.Generations.Put(103, &gamedata.GenerationsRecord{ID: 103, StartTime: future, EndTime: end, OrderID: 3})
	store.DeckPositions = []gamedata.DeckMemberPositionsRecord{
		{ID: 1, GenerationsID: 102, CharactersID: 1021, OrderID: 1, StartTime: past, EndTime: end},
		{ID: 2, GenerationsID: 102, CharactersID: 1022, OrderID: 2, StartTime: past, EndTime: end},
		{ID: 3, GenerationsID: 1059, CharactersID: 1021, OrderID: 1, StartTime: past, EndTime: end},
	}
	store.RentalDecks = []gamedata.RentalDecksRecord{
		{ID: 10, GenerationsID: 102, ReleaseDeckStartTime: past, ReleaseDeckEndTime: end},
		{ID: 11, GenerationsID: 102, ReleaseDeckStartTime: future, ReleaseDeckEndTime: end},
	}
	store.RentalDeckCards = map[int][]gamedata.RentalDeckCardsRecord{10: {{ID: 1001}}}
	store.RentalCards = map[int64]*gamedata.RentalCardDatasRecord{
		9002: {ID: 9002, CardDatasID: 101, StyleLevel: 40},
		9001: {ID: 9001, CardDatasID: 100, StyleLevel: 20},
	}
	return NewDeckService(store, users, NewFanLevelService(store, users)), store, u
}

func TestCardParameters(t *testing.T) {
	_, store, _ := deckTest(t)
	unevolved, evolved := store.CardData(100), store.CardData(101)
	for _, c := range []struct {
		card       *gamedata.CardDatasRecord
		level      int
		smile, max int
	}{
		{unevolved, 1, 10, 20}, {unevolved, 2, 11, 20}, {unevolved, 20, 20, 20},
		{evolved, 20, 100, 40}, {evolved, 21, 105, 40}, {evolved, 40, 200, 40},
	} {
		if got := store.CardParameters(c.card, c.level).Smile; got != c.smile {
			t.Errorf("card %d level %d: smile %d, want %d", c.card.ID, c.level, got, c.smile)
		}
		if got := store.CardMaxStyleLevel(c.card); got != c.max {
			t.Errorf("card %d: max level %d, want %d", c.card.ID, got, c.max)
		}
	}
}

func TestDeckGetList(t *testing.T) {
	s, _, u := deckTest(t)
	r, err := s.GetList(u)
	if err != nil {
		t.Fatal(err)
	}
	// One deck 1 for each open generation, in generation order.
	if len(r.DeckList) != 2 || r.DeckList[0].GenerationsID != 1059 || r.DeckList[1].GenerationsID != 102 {
		t.Fatalf("decks = %+v", r.DeckList)
	}
	d := r.DeckList[1]
	if d.DeckNo != 1 || d.DeckName != "デッキ1タイトル" || d.DDeckDatasID == "" || len(d.DeckCardsList) != 2 ||
		d.DeckCardsList[1].SlotNo != 2 || d.DeckCardsList[1].DDeckCardsID == "" || d.DeckCardsList[1].DCardDatasID != "" {
		t.Fatalf("deck = %+v", d)
	}
	if len(r.UserCardDataList) != 3 || r.UserCardDataList[1].CardParameters.Smile != 150 {
		t.Fatalf("cards = %+v", r.UserCardDataList)
	}
	if len(r.RentalDeckList) != 1 || r.RentalDeckList[0].RentalDeckID != 10 || !r.RentalDeckList[0].IsReleased ||
		len(r.RentalDeckList[0].RentalDeckCardsList) != 1 {
		t.Fatalf("rental decks = %+v", r.RentalDeckList)
	}
	if len(r.RentalCardDataList) != 2 || r.RentalCardDataList[0].RentalCardDatasID != 9001 ||
		r.RentalCardDataList[0].CardParameters.Smile != 20 || r.RentalCardDataList[1].CardParameters.Smile != 200 {
		t.Fatalf("rental cards = %+v", r.RentalCardDataList)
	}

	// The decks are made once.
	again, _ := s.GetList(u)
	if again.DeckList[1].DDeckDatasID != d.DDeckDatasID || again.DeckList[1].DeckCardsList[0].DDeckCardsID != d.DeckCardsList[0].DDeckCardsID {
		t.Fatalf("deck changed: %+v", again.DeckList[1])
	}

	cards, err := s.GetCardList(u, &dto.DeckGetCardListRequest{GenerationsID: 102, MemberOrder: 2})
	if err != nil || len(cards.UserCardDataList) != 1 || cards.UserCardDataList[0].DCardDatasID != "b1" {
		t.Fatal(cards, err)
	}
}

func TestDeckEdit(t *testing.T) {
	s, _, u := deckTest(t)
	list, err := s.GetList(u)
	if err != nil {
		t.Fatal(err)
	}
	deck := list.DeckList[1]

	// Matched by generation and number when the id is empty.
	r, err := s.ModifyDeckList(u, &dto.DeckModifyDeckListRequest{ModifyDeckList: []dto.StageDeck{{
		GenerationsID: 102, DeckNo: 1, DeckName: "mine", AceCard: "a1",
		DeckCardsList: []dto.StageDeckCards{{SlotNo: 1, DCardDatasID: "a1", SideStyle1DCardDatasID: "a2"}},
	}}})
	if err != nil {
		t.Fatal(err)
	}
	got := r.DeckList[0]
	if len(r.DeckList) != 1 || got.DDeckDatasID != deck.DDeckDatasID || got.DeckName != "mine" || got.AceCard != "a1" ||
		len(got.DeckCardsList) != 2 || got.DeckCardsList[0].DDeckCardsID != deck.DeckCardsList[0].DDeckCardsID ||
		got.DeckCardsList[0].SideStyle1DCardDatasID != "a2" || got.DeckCardsList[1].DCardDatasID != "" {
		t.Fatalf("modified = %+v", r.DeckList)
	}
	for _, bad := range []dto.StageDeck{
		{GenerationsID: 102, DeckNo: 1, DeckCardsList: []dto.StageDeckCards{{SlotNo: 1, DCardDatasID: "nope"}}},
		{GenerationsID: 103, DeckNo: 1},
		{GenerationsID: 102, DeckNo: 1, DeckCardsList: []dto.StageDeckCards{{SlotNo: 1}, {SlotNo: 1}}},
	} {
		if _, err := s.ModifyDeckList(u, &dto.DeckModifyDeckListRequest{ModifyDeckList: []dto.StageDeck{bad}}); !errors.Is(err, ErrBadRequest) {
			t.Fatalf("%+v: %v", bad, err)
		}
	}

	// Side styles.
	slot1 := got.DeckCardsList[0].DDeckCardsID
	if _, err := s.SetSideStyle(u, &dto.DeckSetSideStyleRequest{DDeckCardsID: slot1, DUserCardsID: "b1", SideStyleNo: 2}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.RemoveSideStyle(u, &dto.DeckRemoveSideStyleRequest{DDeckCardsID: slot1, SideStyleNo: 1}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.SetSideStyle(u, &dto.DeckSetSideStyleRequest{DDeckCardsID: slot1, DUserCardsID: "b1", SideStyleNo: 3}); !errors.Is(err, ErrBadRequest) {
		t.Fatal(err)
	}

	// Position 1 (slot 1) to slot 2.
	if _, err := s.SetPosition(u, &dto.DeckSetPositionRequest{DDeckDatasID: deck.DDeckDatasID, PositionID: 1, SlotNo: 2}); err != nil {
		t.Fatal(err)
	}
	list, _ = s.GetList(u)
	cards := list.DeckList[1].DeckCardsList
	if cards[0].DCardDatasID != "" || cards[1].DCardDatasID != "a1" || cards[1].SideStyle1DCardDatasID != "" || cards[1].SideStyle2DCardDatasID != "b1" {
		t.Fatalf("after position = %+v", cards)
	}

	// Copy to deck 2, then delete deck 2.
	if _, err := s.SetCopyDeck(u, &dto.DeckSetCopyDeckRequest{DDeckDatasID: deck.DDeckDatasID, DeckNo: 2}); err != nil {
		t.Fatal(err)
	}
	list, _ = s.GetList(u)
	if len(list.DeckList) != 3 || list.DeckList[2].DeckNo != 2 || list.DeckList[2].DeckCardsList[1].DCardDatasID != "a1" ||
		list.DeckList[2].DeckCardsList[1].DDeckCardsID == cards[1].DDeckCardsID {
		t.Fatalf("after copy = %+v", list.DeckList)
	}
	if _, err := s.SetDeleteDeck(u, &dto.DeckSetDeleteRequest{DDeckDatasID: list.DeckList[2].DDeckDatasID}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.SetDeleteDeck(u, &dto.DeckSetDeleteRequest{DDeckDatasID: list.DeckList[2].DDeckDatasID}); !errors.Is(err, ErrBadRequest) {
		t.Fatal(err)
	}
	if list, _ = s.GetList(u); len(list.DeckList) != 2 {
		t.Fatalf("after delete = %+v", list.DeckList)
	}
}
