package service

import (
	"path/filepath"
	"testing"

	"link-like-lovelive/internal/dto"
	"link-like-lovelive/internal/gamedata"
	"link-like-lovelive/internal/userdata"
)

// A collection lists the owned cards of the character, those it can wear
// as a side style and, for 1054, the unit card of 1053, with movies opened
// by trainings.
func TestCollectionCharacterInfo(t *testing.T) {
	users, err := userdata.OpenSQLite(filepath.Join(t.TempDir(), "user.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer users.Close()
	store := &gamedata.Store{
		Characters: gamedata.NewOrderedMap[int, *gamedata.CharactersRecord](),
		CardDatas:  gamedata.NewOrderedMap[int, *gamedata.CardDatasRecord](),
		CardSeries: gamedata.NewOrderedMap[int, *gamedata.CardSeriesRecord](),
		StyleMovies: map[int][]*gamedata.StyleMoviesRecord{
			1: {{ID: 11, MovieType: 1}, {ID: 12, MovieType: 2}, {ID: 13, MovieType: 3}},
			3: {{ID: 31, MovieType: 1}, {ID: 32, MovieType: 2}},
		},
		StyleVoices: map[int][]*gamedata.StyleVoicesRecord{1: {{ID: 101, Priority: 1}}},
	}
	for _, id := range []int{1041, 1053, 1054, 1055} {
		store.Characters.Put(id, &gamedata.CharactersRecord{ID: id})
	}
	// Series 1: 1041's own card at its second stage. Series 2: 1053's unit
	// card, a side style of 1041. Series 3 starts at the first evolution.
	store.CardSeries.Put(1, &gamedata.CardSeriesRecord{ID: 1, Evolution0ID: 10, Evolution1ID: 11})
	store.CardSeries.Put(2, &gamedata.CardSeriesRecord{ID: 2, Evolution0ID: 20, SideStyleSettingCharacterID: "1042,1041"})
	store.CardSeries.Put(3, &gamedata.CardSeriesRecord{ID: 3, Evolution1ID: 31})
	store.CardDatas.Put(10, &gamedata.CardDatasRecord{ID: 10, CardSeriesID: 1, CharactersID: 1041})
	store.CardDatas.Put(11, &gamedata.CardDatasRecord{ID: 11, CardSeriesID: 1, CharactersID: 1041, EvolveTimes: 1})
	store.CardDatas.Put(20, &gamedata.CardDatasRecord{ID: 20, CardSeriesID: 2, CharactersID: 1053})
	store.CardDatas.Put(31, &gamedata.CardDatasRecord{ID: 31, CardSeriesID: 3, CharactersID: 1041, EvolveTimes: 1})
	u, err := users.CreateUser(&userdata.NewUser{
		User:  userdata.User{PlayerID: "P", DeviceSpecificID: "d"},
		Cards: []userdata.Card{{CardDatasID: 31, StyleLevel: 1}, {CardDatasID: 20, StyleLevel: 1}, {CardDatasID: 11, StyleLevel: 1}},
	})
	if err != nil {
		t.Fatal(err)
	}
	s := NewCollectionService(store, users)
	get := func(ch int) []dto.CardInfo {
		t.Helper()
		got, err := s.GetCharacterInfo(u, &dto.GetCharacterInfoRequest{CharacterID: ch})
		if err != nil {
			t.Fatal(err)
		}
		return got.CollectionCharacterInfo.CardList
	}
	opened := func(c dto.CardInfo) string {
		out := ""
		for _, m := range c.MovieList {
			if m.IsOpened {
				out += "o"
			} else {
				out += "-"
			}
		}
		return out
	}
	l := get(1041)
	if len(l) != 3 || l[0].CardDatasID != 11 || l[1].CardDatasID != 20 || l[2].CardDatasID != 31 ||
		opened(l[0]) != "oo-" || opened(l[2]) != "o-" || len(l[0].VoiceList) != 1 || !l[0].VoiceList[0].IsOpened ||
		l[1].VoiceList == nil || len(l[1].VoiceList) != 0 {
		t.Fatalf("1041 = %+v", l)
	}
	if l := get(1054); len(l) != 1 || l[0].CardDatasID != 20 {
		t.Fatalf("1054 = %+v", l)
	}
	if l := get(1053); len(l) != 1 || l[0].CardDatasID != 20 {
		t.Fatalf("1053 = %+v", l)
	}
	if l := get(1055); len(l) != 1 {
		t.Fatalf("1055 = %+v", l)
	}
	store.Characters.Put(1011, &gamedata.CharactersRecord{ID: 1011})
	if l := get(1011); l != nil {
		t.Fatalf("1011 = %+v, want null", l)
	}
}
