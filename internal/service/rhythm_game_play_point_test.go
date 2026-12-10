package service

import (
	"testing"
	"time"

	"link-like-lovelive/internal/dto"
	"link-like-lovelive/internal/gamedata"
	"link-like-lovelive/internal/userdata"
)

// Play points are spent only when a live finishes: what the rate asks for,
// or what u has down to a multiple of 10. A retired live spends nothing.
func TestRhythmGamePlayPoints(t *testing.T) {
	s, users, u, _ := rhythmMissionTest(t)
	s.store.MusicScores = gamedata.NewOrderedMap[int, *gamedata.MusicScoresRecord]()
	s.store.MusicScores.Put(1, &gamedata.MusicScoresRecord{ID: 1})
	s.store.Missions = gamedata.NewOrderedMap[int, *gamedata.MissionsRecord]()
	setStamina := func(n int64) {
		t.Helper()
		if err := users.RecoverStamina(u.ID, userdata.Stamina{Now: n, UpdatedAt: time.Now()}, 0, nil, nil); err != nil {
			t.Fatal(err)
		}
	}
	stamina := func() int64 {
		t.Helper()
		st, err := users.Stamina(u.ID)
		if err != nil || st == nil {
			t.Fatalf("stamina = %v, %v", st, err)
		}
		return st.Now
	}
	start := func(rate int) {
		t.Helper()
		if err := users.StartLive(u.ID, &userdata.Live{MusicID: 1, Difficulty: 1, DeckNo: 1, StaminaMagnification: rate}); err != nil {
			t.Fatal(err)
		}
	}
	mental := 1
	finish := func() {
		t.Helper()
		if _, err := s.SetFinish(u, &dto.RhythmGameLiveSetFinishRequest{RemainMental: &mental}); err != nil {
			t.Fatal(err)
		}
	}

	setStamina(100)
	start(3)
	if got := stamina(); got != 100 {
		t.Fatalf("after start: %d", got)
	}
	if _, err := s.SetRetire(u); err != nil {
		t.Fatal(err)
	}
	if got := stamina(); got != 100 {
		t.Fatalf("after retire: %d", got)
	}

	start(3)
	finish()
	if got := stamina(); got != 70 {
		t.Fatalf("rate 3 from 100: %d", got)
	}

	setStamina(25)
	start(10)
	finish()
	if got := stamina(); got != 5 {
		t.Fatalf("rate 10 from 25: %d", got)
	}

	start(10)
	finish()
	if got := stamina(); got != 5 {
		t.Fatalf("rate 10 from 5: %d", got)
	}
}

func TestPlayPointsRate(t *testing.T) {
	s, users, u, _ := rhythmMissionTest(t)
	now := time.Now()
	if err := users.RecoverStamina(u.ID, userdata.Stamina{Now: 25, UpdatedAt: now}, 0, nil, nil); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		live userdata.Live
		paid int64
	}{
		{userdata.Live{StaminaMagnification: 10}, 20},
		{userdata.Live{StaminaMagnification: 1}, 10},
		{userdata.Live{StaminaMagnification: 0}, 0},
		{userdata.Live{StaminaMagnification: 1, GrandPrixSeriesID: 9}, 0},
	} {
		paid, st, err := s.playPoints(u, &c.live, now)
		if err != nil || paid != c.paid || (st == nil) != (c.paid == 0) || (st != nil && st.Now != 25-c.paid) {
			t.Fatalf("%+v: paid %d, %+v, %v", c.live, paid, st, err)
		}
	}
}
