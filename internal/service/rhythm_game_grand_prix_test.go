package service

import (
	"errors"
	"testing"
	"time"

	"link-like-lovelive/internal/dto"
	"link-like-lovelive/internal/enums"
	"link-like-lovelive/internal/gamedata"
	"link-like-lovelive/internal/userdata"
)

// grandPrixTest has grand prix 900 (open) with stage 9001 (theme song 1) and
// stage 9002 (any learned song), grand prix 800 (ended) with stage 8001, and
// a user owning cards 100 (character 1021, rarity 3, limit broken twice)
// and 200 (character 1022).
func grandPrixTest(t *testing.T) (*RhythmGameService, userdata.Store, *userdata.User) {
	t.Helper()
	s, users, _, _ := rhythmMissionTest(t)
	u, err := users.CreateUser(&userdata.NewUser{
		User: userdata.User{PlayerID: "PLAYER_B", DeviceSpecificID: "dev-b"},
		Cards: []userdata.Card{
			{ID: "card-100", CardDatasID: 100, StyleLevel: 1, LimitBreakTimes: 2},
			{ID: "card-200", CardDatasID: 200, StyleLevel: 1},
			{ID: "card-300", CardDatasID: 300, StyleLevel: 1},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	st := s.store
	st.CardDatas = gamedata.NewOrderedMap[int, *gamedata.CardDatasRecord]()
	st.CardDatas.Put(100, &gamedata.CardDatasRecord{ID: 100, CharactersID: 1021, Rarity: 3})
	st.CardDatas.Put(200, &gamedata.CardDatasRecord{ID: 200, CharactersID: 1022, Rarity: 4})
	st.CardDatas.Put(300, &gamedata.CardDatasRecord{ID: 300, CharactersID: 1021, Rarity: 4})
	st.Missions = gamedata.NewOrderedMap[int, *gamedata.MissionsRecord]()
	st.Musics.Put(1, &gamedata.MusicsRecord{ID: 1, ReleaseConditionType: 2})
	st.Musics.Put(2, &gamedata.MusicsRecord{ID: 2, ReleaseConditionType: 0})
	st.MusicScores = gamedata.NewOrderedMap[int, *gamedata.MusicScoresRecord]()
	st.MusicScores.Put(1, &gamedata.MusicScoresRecord{ID: 1})
	st.MusicScores.Put(2, &gamedata.MusicScoresRecord{ID: 2})
	now := time.Now()
	st.GrandPrix = gamedata.NewOrderedMap[int, *gamedata.GrandPrixRecord]()
	st.GrandPrix.Put(900, &gamedata.GrandPrixRecord{ID: 900, StartTime: now.Add(-time.Hour), EndTime: now.Add(time.Hour)})
	st.GrandPrix.Put(800, &gamedata.GrandPrixRecord{ID: 800, StartTime: now.Add(-2 * time.Hour), EndTime: now.Add(-time.Hour)})
	st.SetGrandPrixSeries(
		[]gamedata.GrandPrixRhythmGameSeriesRecord{
			{ID: 9002, GrandPrixesID: 900, OrderID: 2, QuestMusicsType: 0},
			{ID: 9001, GrandPrixesID: 900, OrderID: 1, QuestMusicsType: 2, QuestMusicsDetail: 1},
			{ID: 8001, GrandPrixesID: 800, OrderID: 1},
		},
		[]gamedata.GrandPrixPointBonusesRecord{
			{GrandPrixesID: 900, TargetType: 1, TargetDetail: 3, TargetNum: 2, BonusValue: 11500},
			{GrandPrixesID: 900, TargetType: 1, TargetDetail: 4, TargetNum: 0, BonusValue: 10000},
			{GrandPrixesID: 900, TargetType: 2, TargetDetail: 1021, TargetNum: 1, BonusValue: 10000},
			{GrandPrixesID: 800, TargetType: 1, TargetDetail: 3, TargetNum: 2, BonusValue: 20000},
		})
	return s, users, u
}

func TestGrandPrixDeck(t *testing.T) {
	s, _, u := grandPrixTest(t)
	set := func(series int, cards ...dto.RhythmGameGrandPrixSetDeckData) (dto.RhythmGameGrandPrixDeckResponse, error) {
		return s.GrandPrixSetDeck(u, &dto.RhythmGameGrandPrixSetDeckRequest{GrandPrixRhythmGameSeriesID: series, DeckCardList: cards})
	}
	if _, err := set(8001, dto.RhythmGameGrandPrixSetDeckData{SlotNo: 1, DCardDatasID: "card-100"}); !errors.Is(err, ErrBadRequest) {
		t.Fatalf("ended grand prix: %v", err)
	}
	if _, err := set(9001, dto.RhythmGameGrandPrixSetDeckData{SlotNo: 1, DCardDatasID: "card-100"}, dto.RhythmGameGrandPrixSetDeckData{SlotNo: 2, DCardDatasID: "card-300"}); !errors.Is(err, ErrBadRequest) {
		t.Fatalf("same character twice: %v", err)
	}
	r, err := set(9001,
		dto.RhythmGameGrandPrixSetDeckData{SlotNo: 2, DCardDatasID: "card-100", IsCenter: true},
		dto.RhythmGameGrandPrixSetDeckData{SlotNo: 1, DCardDatasID: "card-200"},
		dto.RhythmGameGrandPrixSetDeckData{SlotNo: 3})
	if err != nil {
		t.Fatal(err)
	}
	l := r.DeckCardList
	if len(l) != 2 || l[0].SlotNo != 1 || l[0].DCardDatasID != "card-200" || l[0].IsCenter || l[1].DCardDatasID != "card-100" || !l[1].IsCenter {
		t.Fatalf("deck = %+v", l)
	}
	id100 := l[1].SeriesDeckCardDatasID

	c, err := s.GrandPrixSetCenter(u, &dto.RhythmGameGrandPrixSetCenterRequest{GrandPrixRhythmGameSeriesID: 9001, SlotNo: 1})
	if err != nil || !c.DeckCardList[0].IsCenter || c.DeckCardList[1].IsCenter {
		t.Fatalf("center = %+v, %v", c, err)
	}
	if _, err := s.GrandPrixSetCenter(u, &dto.RhythmGameGrandPrixSetCenterRequest{GrandPrixRhythmGameSeriesID: 9001, SlotNo: 5}); !errors.Is(err, ErrBadRequest) {
		t.Fatalf("empty slot center: %v", err)
	}

	p, err := s.GrandPrixSetPosition(u, &dto.RhythmGameGrandPrixSetPositionRequest{GrandPrixRhythmGameSeriesID: 9001,
		DeckCardList: []dto.RhythmGameGrandPrixSetPositionData{{SeriesDeckCardDatasID: id100, SlotNo: 6}}})
	if err != nil || len(p.DeckCardList) != 2 || p.DeckCardList[1].SlotNo != 6 || p.DeckCardList[1].SeriesDeckCardDatasID != id100 {
		t.Fatalf("position = %+v, %v", p, err)
	}
	if _, err := s.GrandPrixSetPosition(u, &dto.RhythmGameGrandPrixSetPositionRequest{GrandPrixRhythmGameSeriesID: 9001,
		DeckCardList: []dto.RhythmGameGrandPrixSetPositionData{{SeriesDeckCardDatasID: id100, SlotNo: 1}}}); !errors.Is(err, ErrBadRequest) {
		t.Fatalf("two cards in a slot: %v", err)
	}

	top, err := s.GrandPrixTop(u, &dto.RhythmGameGrandPrixTopRequest{GrandPrixID: 900})
	if err != nil {
		t.Fatal(err)
	}
	if len(top.SeriesList) != 2 || top.SeriesList[0].GrandPrixRhythmGameSeriesID != 9001 || len(top.SeriesList[0].DeckCardList) != 2 ||
		len(top.SeriesList[1].DeckCardList) != 0 || top.Status != enums.GrandPrixStatusOpen || top.RankDisplayType != enums.GrandPrixRankDisplayTypeNotPlay {
		t.Fatalf("top = %+v", top)
	}

	if _, err := s.GrandPrixSetReset(u, &dto.RhythmGameGrandPrixSetResetRequest{GrandPrixID: 900}); err != nil {
		t.Fatal(err)
	}
	if top, _ := s.GrandPrixTop(u, &dto.RhythmGameGrandPrixTopRequest{GrandPrixID: 900}); len(top.SeriesList[0].DeckCardList) != 0 {
		t.Fatalf("after reset = %+v", top)
	}
	if _, err := s.GrandPrixTop(u, &dto.RhythmGameGrandPrixTopRequest{GrandPrixID: 1}); !errors.Is(err, ErrBadRequest) {
		t.Fatalf("unknown grand prix: %v", err)
	}
}

func TestGrandPrixLive(t *testing.T) {
	s, users, u := grandPrixTest(t)
	start := func(series, music int) error {
		_, err := s.GrandPrixSetStartLive(u, &dto.RhythmGameGrandPrixSetStartLiveRequest{
			GrandPrixRhythmGameSeriesID: series, MusicID: music, MusicScoreDifficulty: enums.MusicScoreDifficultyNormal})
		return err
	}
	if err := start(9001, 1); !errors.Is(err, ErrBadRequest) {
		t.Fatalf("no deck: %v", err)
	}
	if _, err := s.GrandPrixSetDeck(u, &dto.RhythmGameGrandPrixSetDeckRequest{GrandPrixRhythmGameSeriesID: 9001,
		DeckCardList: []dto.RhythmGameGrandPrixSetDeckData{{SlotNo: 1, DCardDatasID: "card-100"}, {SlotNo: 2, DCardDatasID: "card-200"}}}); err != nil {
		t.Fatal(err)
	}
	if err := start(9001, 2); !errors.Is(err, ErrBadRequest) {
		t.Fatalf("not the theme song: %v", err)
	}
	// The theme song needs no learning.
	if err := start(9001, 1); err != nil {
		t.Fatal(err)
	}
	// A normal set_finish does not end a grand prix live.
	if _, err := s.SetFinish(u, &dto.RhythmGameLiveSetFinishRequest{}); !errors.Is(err, ErrBadRequest) {
		t.Fatalf("normal finish: %v", err)
	}
	score, mental := int64(10000), 5
	finish := func() dto.RhythmGameGrandPrixSetFinishLiveResponse {
		t.Helper()
		r, err := s.GrandPrixSetFinishLive(u, &dto.RhythmGameGrandPrixSetFinishLiveRequest{
			Score: &score, RemainMental: &mental, NotesResultList: notes(enums.NotesJudgementTypePerfect)})
		if err != nil {
			t.Fatal(err)
		}
		return r
	}
	// Card 100: rarity 3 broken twice (x1.15); card 200 and fan levels add nothing.
	r := finish()
	if p := r.GrandPrixPointInfo; p.Point != 11500 || p.BeforePoint != 0 || len(p.PointBonusList) != 3 ||
		r.ClearStatus != enums.RhythmGameLiveClearStatusAllPerfect || r.MusicScoreMissionResult.HighScoreAfter != 10000 {
		t.Fatalf("finish = %+v", r)
	}
	if _, err := s.GrandPrixSetFinishLive(u, &dto.RhythmGameGrandPrixSetFinishLiveRequest{Score: &score}); !errors.Is(err, ErrBadRequest) {
		t.Fatalf("finish twice: %v", err)
	}
	if err := start(9001, 1); err != nil {
		t.Fatal(err)
	}
	score = 2000
	if r := finish(); r.GrandPrixPointInfo.BeforePoint != 11500 || r.GrandPrixPointInfo.Point != 2300 {
		t.Fatalf("second finish = %+v", r.GrandPrixPointInfo)
	}
	top, err := s.GrandPrixTop(u, &dto.RhythmGameGrandPrixTopRequest{GrandPrixID: 900})
	if err != nil {
		t.Fatal(err)
	}
	if top.SeriesList[0].BestScore != 10000 || top.RankingScore != 13800 || top.Ranking != 1 ||
		top.PersonalRankingInfo != (dto.RhythmGameGrandPrixPersonalInfo{PersonalTotalPoint: 13800, PersonalRanking: 1}) ||
		top.RankDisplayType != enums.GrandPrixRankDisplayTypeRank {
		t.Fatalf("top = %+v", top)
	}

	// Stage 9002 plays learned songs only; retiring ends the live.
	if _, err := s.GrandPrixSetDeck(u, &dto.RhythmGameGrandPrixSetDeckRequest{GrandPrixRhythmGameSeriesID: 9002,
		DeckCardList: []dto.RhythmGameGrandPrixSetDeckData{{SlotNo: 1, DCardDatasID: "card-200"}}}); err != nil {
		t.Fatal(err)
	}
	if err := start(9002, 1); !errors.Is(err, ErrBadRequest) {
		t.Fatalf("unlearned song: %v", err)
	}
	if err := start(9002, 2); err != nil {
		t.Fatal(err)
	}
	if _, err := s.GrandPrixSetRetireLive(u); err != nil {
		t.Fatal(err)
	}
	if _, err := users.CurrentLive(u.ID); !errors.Is(err, userdata.ErrNotFound) {
		t.Fatalf("live after retire: %v", err)
	}
}

func TestGrandPrixRanking(t *testing.T) {
	s, users, u := grandPrixTest(t)
	other, err := users.CreateUser(&userdata.NewUser{User: userdata.User{PlayerID: "PLAYER_C", DeviceSpecificID: "dev-c"}})
	if err != nil {
		t.Fatal(err)
	}
	third, err := users.CreateUser(&userdata.NewUser{User: userdata.User{PlayerID: "PLAYER_D", DeviceSpecificID: "dev-d"}})
	if err != nil {
		t.Fatal(err)
	}
	rank := func(p *userdata.User) (int, enums.GrandPrixRankDisplayType) {
		t.Helper()
		top, err := s.GrandPrixTop(p, &dto.RhythmGameGrandPrixTopRequest{GrandPrixID: 900})
		if err != nil {
			t.Fatal(err)
		}
		if top.PersonalRankingInfo.PersonalRanking != top.Ranking {
			t.Fatalf("rankings differ: %+v", top)
		}
		return top.Ranking, top.RankDisplayType
	}
	// Points on both stages add up; the ended grand prix does not count.
	for _, r := range []struct {
		u      *userdata.User
		series int
		point  int64
	}{{u, 9001, 500}, {u, 9002, 700}, {other, 9001, 3000}, {third, 9002, 1200}, {u, 8001, 99999}} {
		if err := users.AddGrandPrixResult(r.u.ID, r.series, 0, r.point); err != nil {
			t.Fatal(err)
		}
	}
	if r, d := rank(other); r != 1 || d != enums.GrandPrixRankDisplayTypeRank {
		t.Fatalf("other = %d %d", r, d)
	}
	// u and third tie at 1200 behind other.
	if r, _ := rank(u); r != 2 {
		t.Fatalf("u = %d", r)
	}
	if r, _ := rank(third); r != 2 {
		t.Fatalf("third = %d", r)
	}
	fourth, err := users.CreateUser(&userdata.NewUser{User: userdata.User{PlayerID: "PLAYER_E", DeviceSpecificID: "dev-e"}})
	if err != nil {
		t.Fatal(err)
	}
	if r, d := rank(fourth); r != 0 || d != enums.GrandPrixRankDisplayTypeNotPlay {
		t.Fatalf("no points = %d %d", r, d)
	}
}
