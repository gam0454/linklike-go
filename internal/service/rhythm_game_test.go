package service

import (
	"database/sql"
	"errors"
	"path/filepath"
	"testing"
	"time"

	_ "modernc.org/sqlite"

	"link-like-lovelive/internal/dto"
	"link-like-lovelive/internal/enums"
	"link-like-lovelive/internal/gamedata"
	"link-like-lovelive/internal/userdata"
)

func TestRhythmGameHome(t *testing.T) {
	path := filepath.Join(t.TempDir(), "user.db")
	users, err := userdata.OpenSQLite(path)
	if err != nil {
		t.Fatal(err)
	}
	defer users.Close()
	u, err := users.CreateUser(&userdata.NewUser{User: userdata.User{PlayerID: "PLAYER_A", DeviceSpecificID: "dev-a"}})
	if err != nil {
		t.Fatal(err)
	}

	// Songs 1 (from the start) and 2 (Music Pt.) have charts; 3 has none.
	store := fanTestStore()
	store.Musics.Put(1, &gamedata.MusicsRecord{ID: 1, ReleaseConditionType: 0})
	store.Musics.Put(2, &gamedata.MusicsRecord{ID: 2, ReleaseConditionType: 2})
	store.Musics.Put(3, &gamedata.MusicsRecord{ID: 3, ReleaseConditionType: 0})
	store.MusicScores = gamedata.NewOrderedMap[int, *gamedata.MusicScoresRecord]()
	store.MusicScores.Put(1, &gamedata.MusicScoresRecord{ID: 1})
	store.MusicScores.Put(2, &gamedata.MusicScoresRecord{ID: 2})
	s := NewRhythmGameService(store, users, NewFanLevelService(store, users))

	home, err := s.Home(u)
	if err != nil {
		t.Fatal(err)
	}
	if len(home.MusicList) != 1 || home.MusicList[0].MusicID != 1 || home.MusicList[0].MusicMasteryLevel != 1 {
		t.Fatalf("fresh music list = %+v", home.MusicList)
	}
	if a := home.AutoPlayTicketInfo; a.Num != 10 || a.Max != 10 {
		t.Fatalf("auto play = %+v", a)
	}
	if len(home.ClassMissionList) != 3 || home.ClassMissionList[0].ProgressNum != 0 {
		t.Fatalf("missions = %+v", home.ClassMissionList)
	}

	if err := users.LearnMusic(u.ID, 2, 0, 0); err != nil {
		t.Fatal(err)
	}
	// Saved play data, written directly until the result APIs exist.
	db, err := openRaw(path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	today, _ := gameDay(time.Now())
	for _, q := range []string{
		`INSERT INTO user_rhythm_musics (user_id, music_id, mastery_level, high_score, high_score_status, learned_at) VALUES (1, 1, 5, 123456, 3, 0)`,
		`INSERT INTO user_rhythm_music_scores VALUES (1, 1, 3, 98765, 400, 4, 2)`,
		`INSERT INTO user_rhythm_class_missions VALUES (1, 2, 5000, 1)`,
		`INSERT INTO user_rhythm_game VALUES (1, 42, 2, 3, '` + today + `')`,
	} {
		if _, err := db.Exec(q); err != nil {
			t.Fatal(err)
		}
	}

	home, err = s.Home(u)
	if err != nil {
		t.Fatal(err)
	}
	if len(home.MusicList) != 2 || home.MusicList[1].MusicID != 2 {
		t.Fatalf("music list after learning = %+v", home.MusicList)
	}
	m := home.MusicList[0]
	if m.MusicMasteryLevel != 5 || m.HighScore != 123456 || m.HighScoreAchievementStatus != enums.RhythmGameAchievementStatusA ||
		len(m.MusicScores) != 1 || m.MusicScores[0].Difficulty != enums.MusicScoreDifficultyExpert ||
		m.MusicScores[0].ClearLamp != enums.MusicScoreClearLampFullCombo {
		t.Fatalf("played song = %+v", m)
	}
	if home.RhythmGameStarTotalCount != 42 || home.ReceivedTotalMissionOrder != 2 || home.AutoPlayTicketInfo.Num != 7 {
		t.Fatalf("totals = %d %d %+v", home.RhythmGameStarTotalCount, home.ReceivedTotalMissionOrder, home.AutoPlayTicketInfo)
	}
	if c := home.ClassMissionList[1]; c.ConditionType != enums.RhythmGameConditionTypeTotalScore || c.ProgressNum != 5000 || c.ReceivedOrder != 1 {
		t.Fatalf("mission = %+v", c)
	}
}

func TestAutoPlayTicketResetsAt4JST(t *testing.T) {
	// 03:00 JST on the 8th is still game day the 7th.
	early := time.Date(2026, 12, 8, 3, 0, 0, 0, gameDayZone)
	got := autoPlayTicket(&userdata.RhythmGameState{AutoPlayUsed: 4, AutoPlayDay: "2026-12-07"}, early)
	if got.Num != 6 || !got.NextResetTime.Equal(time.Date(2026, 12, 8, 4, 0, 0, 0, gameDayZone)) {
		t.Fatalf("before reset: %+v", got)
	}
	late := time.Date(2026, 12, 8, 5, 0, 0, 0, gameDayZone)
	got = autoPlayTicket(&userdata.RhythmGameState{AutoPlayUsed: 4, AutoPlayDay: "2026-12-07"}, late)
	if got.Num != 10 || !got.NextResetTime.Equal(time.Date(2026, 12, 9, 4, 0, 0, 0, gameDayZone)) {
		t.Fatalf("after reset: %+v", got)
	}
}

func openRaw(path string) (*sql.DB, error) { return sql.Open("sqlite", path) }

func TestSetResetDeck(t *testing.T) {
	users, err := userdata.OpenSQLite(filepath.Join(t.TempDir(), "user.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer users.Close()
	u, err := users.CreateUser(&userdata.NewUser{
		User:  userdata.User{PlayerID: "PLAYER_A", DeviceSpecificID: "dev-a"},
		Cards: []userdata.Card{{CardDatasID: 100, StyleLevel: 1}},
		Decks: []userdata.Deck{{DeckNo: 1, DeckID: "deck-1", Name: "My Deck", Cards: []userdata.DeckCard{{SlotNo: 1, DeckCardID: "dc-1", CardDatasID: 100}}}},
	})
	if err != nil {
		t.Fatal(err)
	}
	store := fanTestStore()
	s := NewRhythmGameService(store, users, NewFanLevelService(store, users))

	if _, err := s.SetResetDeck(u, &dto.RhythmGameDeckSetResetRequest{DeckNo: 2}); !errors.Is(err, ErrBadRequest) {
		t.Fatalf("missing deck: %v", err)
	}
	if _, err := s.SetResetDeck(u, &dto.RhythmGameDeckSetResetRequest{DeckNo: 1}); err != nil {
		t.Fatal(err)
	}
	decks, err := users.Decks(u.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(decks) != 1 || decks[0].DeckID != "deck-1" || decks[0].Name != "My Deck" || len(decks[0].Cards) != 0 {
		t.Fatalf("decks = %+v", decks)
	}
}
