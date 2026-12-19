package service

import (
	"testing"
	"time"

	"link-like-lovelive/internal/enums"
	"link-like-lovelive/internal/gamedata"
)

// A new account starts like an official one: no SIsCa, one untrained
// starter card per member (style level 1, never limit broken, skills at
// level 1) and their first-obtain fan points.
func TestNewUserStartsLikeOfficial(t *testing.T) {
	store := &gamedata.Store{}
	store.CardDatas = gamedata.NewOrderedMap[int, *gamedata.CardDatasRecord]()
	store.CardSeries = gamedata.NewOrderedMap[int, *gamedata.CardSeriesRecord]()
	store.Characters = gamedata.NewOrderedMap[int, *gamedata.CharactersRecord]()
	store.Seasons = gamedata.NewOrderedMap[int, *gamedata.SeasonsRecord]()
	for i, id := range []int{10213030, 10313050, 99999999} {
		ch := 1021 + i
		store.CardDatas.Put(id, &gamedata.CardDatasRecord{ID: id, CardSeriesID: i + 1, CharactersID: ch, Style: 3, Name: "card"})
		store.CardSeries.Put(i+1, &gamedata.CardSeriesRecord{ID: i + 1, Evolution0ID: id, ObtainFanLvPt: 10})
		store.Characters.Put(ch, &gamedata.CharactersRecord{ID: ch, IsExistFanLv: enums.IsExistFanLvTrue})
	}

	nu := NewSessionService(store, nil).newUser("dev")
	if len(nu.Cards) != 2 || nu.Cards[0].CardDatasID != 10213030 || nu.Cards[1].CardDatasID != 10313050 {
		t.Fatalf("cards = %+v", nu.Cards)
	}
	for _, c := range nu.Cards {
		if c.StyleLevel != 1 || c.LimitBreakTimes != 0 || c.SkillLevel > 1 || c.SpecialAppealLevel > 1 ||
			c.CenterSkillLevel > 1 || c.RhythmGameSkillLevel > 1 {
			t.Errorf("card = %+v", c)
		}
	}
	if u := nu.User; u.JewelFree != 0 || u.JewelPaidApple != 0 || u.JewelPaidGoogle != 0 {
		t.Errorf("user = %+v", u)
	}
	if len(nu.FanPoints) != 2 || nu.FanPoints[0].Point != 10 || nu.FanPoints[0].EarnType != int(enums.FanlevelPointEarnTypeNewCard) {
		t.Errorf("fan points = %+v", nu.FanPoints)
	}
}

// is_grand_prix_open is true only while a grand prix is being played.
func TestGrandPrixOpen(t *testing.T) {
	start := time.Date(2026, 5, 2, 3, 0, 0, 0, time.UTC)
	store := &gamedata.Store{GrandPrix: gamedata.NewOrderedMap[int, *gamedata.GrandPrixRecord]()}
	store.GrandPrix.Put(1, &gamedata.GrandPrixRecord{ID: 1, InfoStartTime: start.AddDate(0, 0, -3), StartTime: start, EndTime: start.AddDate(0, 0, 11)})
	s := &SessionService{store: store}
	for _, c := range []struct {
		at   time.Time
		want bool
	}{
		{start.Add(-time.Second), false}, // notice only
		{start, true},
		{start.AddDate(0, 0, 11).Add(-time.Second), true},
		{start.AddDate(0, 0, 11), false},
	} {
		if got := s.GrandPrixOpen(c.at); got != c.want {
			t.Errorf("at %v: %v, want %v", c.at, got, c.want)
		}
	}
	if (&SessionService{store: &gamedata.Store{}}).GrandPrixOpen(start) {
		t.Error("no grand prix table: want false")
	}
}
