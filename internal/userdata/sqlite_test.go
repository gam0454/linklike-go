package userdata

import (
	"errors"
	"path/filepath"
	"testing"

	_ "modernc.org/sqlite"
)

func openTemp(t *testing.T) (*SQLiteStore, string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "user.db")
	s, err := OpenSQLite(path)
	if err != nil {
		t.Fatal(err)
	}
	return s, path
}

func sampleUser(player, device string) *NewUser {
	return &NewUser{
		User: User{PlayerID: player, DeviceSpecificID: device, Name: "そよ", FanLevel: 10, JewelFree: 5},
		Cards: []Card{
			{CardDatasID: 100, StyleLevel: 1, LimitBreakTimes: 4},
			{CardDatasID: 200, StyleLevel: 2, LimitBreakTimes: 0},
		},
		Decks: []Deck{{DeckNo: 1, DeckID: "deck-1", Name: "デッキ1", Cards: []DeckCard{
			{SlotNo: 2, DeckCardID: "dc-2", CardDatasID: 200},
			{SlotNo: 1, DeckCardID: "dc-1", CardDatasID: 100},
		}}},
	}
}

func TestUserLifecycle(t *testing.T) {
	s, path := openTemp(t)

	if _, err := s.UserByDeviceID("dev"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("lookup of unknown device: got %v, want ErrNotFound", err)
	}

	u, err := s.CreateUser(sampleUser("PLAYER001", "dev"))
	if err != nil {
		t.Fatal(err)
	}
	if u.ID == 0 || u.CreatedAt.IsZero() {
		t.Fatalf("CreateUser did not fill ID/CreatedAt: %+v", u)
	}

	// Duplicate device or player id must fail.
	if _, err := s.CreateUser(sampleUser("PLAYER002", "dev")); err == nil {
		t.Fatal("duplicate device id accepted")
	}
	if _, err := s.CreateUser(sampleUser("PLAYER001", "dev2")); err == nil {
		t.Fatal("duplicate player id accepted")
	}

	u.Name, u.JewelFree, u.TermsApproved = "かほ", 42, true
	if err := s.UpdateUser(u); err != nil {
		t.Fatal(err)
	}
	if err := s.CompleteTutorial(u.ID, 7); err != nil {
		t.Fatal(err)
	}
	if err := s.CompleteTutorial(u.ID, 7); err != nil { // idempotent
		t.Fatal(err)
	}
	if err := s.CompleteTutorial(u.ID, 3); err != nil {
		t.Fatal(err)
	}

	// Reopen: data must survive and migrations must not run twice.
	s.Close()
	s, err = OpenSQLite(path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()

	got, err := s.UserByDeviceID("dev")
	if err != nil {
		t.Fatal(err)
	}
	if got.Name != "かほ" || got.JewelFree != 42 || !got.TermsApproved || got.PlayerID != "PLAYER001" {
		t.Fatalf("user not saved: %+v", got)
	}

	tut, err := s.CompletedTutorials(u.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(tut) != 2 || tut[0] != 3 || tut[1] != 7 {
		t.Fatalf("tutorials = %v, want [3 7]", tut)
	}

	cards, err := s.Cards(u.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(cards) != 2 || cards[0].CardDatasID != 100 || cards[1].StyleLevel != 2 {
		t.Fatalf("cards = %+v", cards)
	}

	decks, err := s.Decks(u.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(decks) != 1 || decks[0].DeckID != "deck-1" || len(decks[0].Cards) != 2 ||
		decks[0].Cards[0].SlotNo != 1 || decks[0].Cards[0].CardDatasID != 100 {
		t.Fatalf("decks = %+v", decks)
	}
}

func TestUpdateUnknownUser(t *testing.T) {
	s, _ := openTemp(t)
	defer s.Close()
	if err := s.UpdateUser(&User{ID: 999}); !errors.Is(err, ErrNotFound) {
		t.Fatalf("got %v, want ErrNotFound", err)
	}
}

func TestMyDesigns(t *testing.T) {
	s, _ := openTemp(t)
	defer s.Close()
	a, err := s.CreateUser(sampleUser("PLAYER_A", "dev-a"))
	if err != nil {
		t.Fatal(err)
	}
	b, err := s.CreateUser(sampleUser("PLAYER_B", "dev-b"))
	if err != nil {
		t.Fatal(err)
	}
	const card, icon = 1, 2

	for _, d := range []*MyDesign{
		{ID: "d1", Type: card, PartsInfo: `"{}"`, Name: "カスタム1"},
		{ID: "d2", Type: card, PartsInfo: `"{x}"`, Name: "カスタム2"},
		{ID: "i1", Type: icon, PartsInfo: `"{}"`, Name: "icon"},
	} {
		if err := s.CreateMyDesign(a.ID, d); err != nil {
			t.Fatal(err)
		}
	}
	if err := s.UpdateMyDesign(a.ID, &MyDesign{ID: "d1", Type: card, PartsInfo: `"{new}"`, Name: "改名"}); err != nil {
		t.Fatal(err)
	}
	// Another player's design, or a design of the other type, is not found.
	if err := s.UpdateMyDesign(b.ID, &MyDesign{ID: "d1", Type: card}); !errors.Is(err, ErrNotFound) {
		t.Fatalf("update of another user's design: got %v, want ErrNotFound", err)
	}
	if err := s.UpdateMyDesign(a.ID, &MyDesign{ID: "i1", Type: card}); !errors.Is(err, ErrNotFound) {
		t.Fatalf("update of an icon as a card: got %v, want ErrNotFound", err)
	}

	cards, err := s.MyDesigns(a.ID, card)
	if err != nil {
		t.Fatal(err)
	}
	if len(cards) != 2 || cards[0].ID != "d1" || cards[0].Name != "改名" || cards[0].PartsInfo != `"{new}"` || cards[1].ID != "d2" {
		t.Fatalf("card designs = %+v", cards)
	}
	if other, _ := s.MyDesigns(b.ID, card); len(other) != 0 {
		t.Fatalf("player B sees designs: %+v", other)
	}
}

func TestMusicPlays(t *testing.T) {
	s, _ := openTemp(t)
	defer s.Close()
	a, err := s.CreateUser(sampleUser("PLAYER_A", "dev-a"))
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range []int{101, 101, 202} {
		if err := s.AddMusicPlay(a.ID, id); err != nil {
			t.Fatal(err)
		}
	}
	plays, err := s.MusicPlays(a.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(plays) != 2 || plays[101].PlayCount != 2 || plays[202].PlayCount != 1 || plays[101].LatestPlayAt.IsZero() {
		t.Fatalf("plays = %+v", plays)
	}
}

func TestStickers(t *testing.T) {
	s, _ := openTemp(t)
	defer s.Close()
	a, err := s.CreateUser(sampleUser("PLAYER_A", "dev-a"))
	if err != nil {
		t.Fatal(err)
	}
	if got, _ := s.Stickers(a.ID); len(got) != 0 {
		t.Fatalf("new user owns stickers: %+v", got)
	}
	for _, id := range []int{10, 20, 10} { // owning twice is fine
		if err := s.AddSticker(a.ID, id); err != nil {
			t.Fatal(err)
		}
	}
	got, err := s.Stickers(a.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[10].CreatedAt.IsZero() {
		t.Fatalf("stickers = %+v", got)
	}
}

func TestLive(t *testing.T) {
	s, _ := openTemp(t)
	defer s.Close()
	a, err := s.CreateUser(sampleUser("PLAYER_A", "dev-a"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.CurrentLive(a.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("no live: got %v", err)
	}
	if err := s.StartLive(a.ID, &Live{MusicID: 1, Difficulty: 1, DeckNo: 1, StaminaMagnification: 1}, nil); err != nil {
		t.Fatal(err)
	}
	// Starting again replaces the unfinished live.
	if err := s.StartLive(a.ID, &Live{MusicID: 2, Difficulty: 3, DeckNo: 1, StaminaMagnification: 2}, nil); err != nil {
		t.Fatal(err)
	}
	l, err := s.CurrentLive(a.ID)
	if err != nil {
		t.Fatal(err)
	}
	if l.MusicID != 2 || l.Difficulty != 3 || l.StaminaMagnification != 2 || l.StartedAt.IsZero() {
		t.Fatalf("live = %+v", l)
	}
	if err := s.EndLive(a.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := s.CurrentLive(a.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("after end: got %v", err)
	}
}

func TestSetDeckCards(t *testing.T) {
	s, _ := openTemp(t)
	defer s.Close()
	a, err := s.CreateUser(sampleUser("PLAYER_A", "dev-a"))
	if err != nil {
		t.Fatal(err)
	}
	err = s.SetDeckCards(a.ID, []Deck{
		// deck 1 exists: keeps its id/name, slot 1 keeps dc-1, slot 2 is now empty
		{DeckNo: 1, DeckID: "ignored", Name: "ignored", Cards: []DeckCard{{SlotNo: 1, DeckCardID: "new-1", CardDatasID: 200}, {SlotNo: 3, DeckCardID: "new-3", CardDatasID: 100}}},
		// deck 2 is new
		{DeckNo: 2, DeckID: "deck-2", Name: "デッキ2", Cards: []DeckCard{{SlotNo: 1, DeckCardID: "n2-1", CardDatasID: 100}}},
	})
	if err != nil {
		t.Fatal(err)
	}
	decks, err := s.Decks(a.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(decks) != 2 {
		t.Fatalf("decks = %+v", decks)
	}
	d1 := decks[0]
	if d1.DeckID != "deck-1" || d1.Name != "デッキ1" || len(d1.Cards) != 2 ||
		d1.Cards[0] != (DeckCard{SlotNo: 1, DeckCardID: "dc-1", CardDatasID: 200}) ||
		d1.Cards[1] != (DeckCard{SlotNo: 3, DeckCardID: "new-3", CardDatasID: 100}) {
		t.Fatalf("deck 1 = %+v", d1)
	}
	if d2 := decks[1]; d2.DeckID != "deck-2" || len(d2.Cards) != 1 || d2.Cards[0].DeckCardID != "n2-1" {
		t.Fatalf("deck 2 = %+v", d2)
	}
}

// A database that applied the grand prix migration before it gained
// user_rhythm_musics.learned gets the column when opened.
func TestRepairColumns(t *testing.T) {
	path := filepath.Join(t.TempDir(), "user.db")
	s, err := OpenSQLite(path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.Exec(`ALTER TABLE user_rhythm_musics DROP COLUMN learned`); err != nil {
		t.Fatal(err)
	}
	s.Close()
	if s, err = OpenSQLite(path); err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if _, err := s.RhythmGameMusics(1); err != nil {
		t.Fatalf("rhythm game musics after repair: %v", err)
	}
}
