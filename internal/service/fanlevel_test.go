package service

import (
	"encoding/json"
	"errors"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	_ "modernc.org/sqlite"

	"link-like-lovelive/internal/dto"
	"link-like-lovelive/internal/enums"
	"link-like-lovelive/internal/gamedata"
	"link-like-lovelive/internal/userdata"
)

// fanTestStore is a tiny masterdata: two fan-level characters and one guest,
// member levels 2 at 100 / 3 at 240 exp, season levels (default table) 2 at
// 200 exp, and season 99 running now.
func fanTestStore() *gamedata.Store {
	chars := gamedata.NewOrderedMap[int, *gamedata.CharactersRecord]()
	chars.Put(1021, &gamedata.CharactersRecord{ID: 1021, IsExistFanLv: enums.IsExistFanLvTrue})
	chars.Put(1022, &gamedata.CharactersRecord{ID: 1022, IsExistFanLv: enums.IsExistFanLvTrue})
	chars.Put(1931, &gamedata.CharactersRecord{ID: 1931, IsExistFanLv: enums.IsExistFanLvFalse})
	seasons := gamedata.NewOrderedMap[int, *gamedata.SeasonsRecord]()
	now := time.Now().UTC()
	seasons.Put(50, &gamedata.SeasonsRecord{ID: 50, StartTime: now.AddDate(-2, 0, 0), EndTime: now.AddDate(-1, 0, 0)})
	seasons.Put(99, &gamedata.SeasonsRecord{ID: 99, StartTime: now.AddDate(0, -1, 0), EndTime: now.AddDate(1, 0, 0)})
	return &gamedata.Store{
		Characters: chars,
		Seasons:    seasons,
		Musics:     gamedata.NewOrderedMap[int, *gamedata.MusicsRecord](),
		MemberFanLevels: []gamedata.MemberFanLevelsRecord{
			{Level: 2, Exp: 100, TotalExp: 100},
			{Level: 3, Exp: 140, TotalExp: 240},
		},
		SeasonFanLevels: map[int][]gamedata.SeasonFanLevelsRecord{
			0: {{SeasonID: 0, Level: 2, Exp: 200, TotalExp: 200}},
		},
	}
}

func TestFanLevels(t *testing.T) {
	users, err := userdata.OpenSQLite(filepath.Join(t.TempDir(), "user.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer users.Close()
	a, err := users.CreateUser(&userdata.NewUser{User: userdata.User{PlayerID: "PLAYER_A", DeviceSpecificID: "dev-a", Name: "A"}})
	if err != nil {
		t.Fatal(err)
	}
	b, err := users.CreateUser(&userdata.NewUser{User: userdata.User{PlayerID: "PLAYER_B", DeviceSpecificID: "dev-b", Name: "B"}})
	if err != nil {
		t.Fatal(err)
	}
	store := fanTestStore()
	fan := NewFanLevelService(store, users)
	profiles := NewProfileService(store, users, fan)

	if got := fan.CurrentSeasonID(); got != 99 {
		t.Fatalf("current season = %d, want 99", got)
	}

	// No points: level 1 everywhere.
	fans, _, err := fan.Levels(a)
	if err != nil {
		t.Fatal(err)
	}
	if f := fans[1021]; f.MemberLevel != 1 || f.SeasonLevel != 1 {
		t.Fatalf("fresh levels = %+v", f)
	}

	if err := fan.AddPoint(a, 1931, enums.FanlevelPointEarnTypeNewCard, 10, ""); !errors.Is(err, ErrBadRequest) {
		t.Fatalf("points for a guest character: got %v, want ErrBadRequest", err)
	}
	if err := fan.AddPoint(a, 1021, enums.FanlevelPointEarnTypeNewCard, 150, "new card"); err != nil {
		t.Fatal(err)
	}
	if err := fan.AddPoint(a, 1021, enums.FanlevelPointEarnTypeWithMeets, 100, "with meets"); err != nil {
		t.Fatal(err)
	}
	// A grant from a past season counts for the member level only.
	if err := users.AddFanPoint(a.ID, &userdata.FanPoint{CharacterID: 1021, SeasonID: 50, EarnType: int(enums.FanlevelPointEarnTypeNewCard), Point: 1000}); err != nil {
		t.Fatal(err)
	}

	fans, _, err = fan.Levels(a)
	if err != nil {
		t.Fatal(err)
	}
	want := CharacterFan{MemberLevel: 3, MemberExp: 1250, SeasonLevel: 2, SeasonExp: 250}
	if f := fans[1021]; !reflect.DeepEqual(f, want) {
		t.Fatalf("levels after points = %+v, want %+v", f, want)
	}
	if f := fans[1022]; f.MemberLevel != 1 || f.MemberExp != 0 {
		t.Fatalf("other character changed: %+v", f)
	}
	// The fan level sums the member levels: 3 (1021) + 1 (1022), guests not counted.
	if got, err := fan.TotalLevel(a); err != nil || got != 4 {
		t.Fatalf("total level = %d, %v; want 4", got, err)
	}

	info, err := profiles.GetFanLevelInfo(a, &dto.ProfileGetFanLevelInfoRequest{PlayerID: "PLAYER_A"})
	if err != nil {
		t.Fatal(err)
	}
	if info.SeasonID != 99 {
		t.Fatalf("season_id = %d", info.SeasonID)
	}
	c := info.FanLevelInfoList[0]
	if c.CharacterID != 1021 || c.MemberFanLevel != 3 || c.MemberFanExperience != 1250 || c.DSeasonFanLevel != 2 || c.DSeasonFanExperience != 250 {
		t.Fatalf("fan level info = %+v", c)
	}
	// Earn types 1-5 always listed (an empty one has a null history); new
	// card (3) spans seasons 50 and 99.
	ep := c.EarnProgressList
	if len(ep) != 5 || ep[0].EarnType != enums.FanlevelPointEarnTypeWithMeets || ep[0].TotalPoint != 100 ||
		ep[1].EarnType != enums.FanlevelPointEarnTypeFesLive || ep[1].TotalPoint != 0 || ep[1].SeasonPointHistoryList != nil ||
		ep[2].EarnType != enums.FanlevelPointEarnTypeNewCard || ep[2].TotalPoint != 1150 ||
		len(ep[2].SeasonPointHistoryList) != 2 || ep[2].SeasonPointHistoryList[0].SeasonID != 50 ||
		ep[2].SeasonPointHistoryList[1].PointHistoryList[0].Message != "new card" ||
		ep[4].EarnType != enums.FanlevelPointEarnTypeLimitBreak {
		t.Fatalf("earn progress = %+v", ep)
	}

	rank, err := profiles.GetFanLevelRanking(b, &dto.ProfileGetFanLevelRankingRequest{CharacterID: 1021})
	if err != nil {
		t.Fatal(err)
	}
	if rank.MyRank != 2 || rank.MyMemberFanLevel != 1 || len(rank.Rankings) != 2 ||
		rank.Rankings[0].PlayerID != "PLAYER_A" || rank.Rankings[0].MemberFanLevel != 3 || rank.Rankings[0].Rank != 1 ||
		rank.Rankings[1].PlayerID != "PLAYER_B" || rank.Rankings[1].Rank != 2 {
		t.Fatalf("ranking = %+v", rank)
	}
}

// The official history is newest first.
func TestEarnProgressNewestFirst(t *testing.T) {
	t0 := time.Date(2026, 6, 29, 13, 25, 0, 0, time.UTC)
	ep := earnProgress([]userdata.FanPoint{
		{SeasonID: 1, EarnType: 3, Point: 10, Message: "old", CreatedAt: t0},
		{SeasonID: 1, EarnType: 3, Point: 200, Message: "new", CreatedAt: t0.Add(time.Minute)},
	})
	h := ep[2].SeasonPointHistoryList[0].PointHistoryList
	if len(ep) != 5 || ep[2].TotalPoint != 210 || h[0].Message != "new" || h[1].Message != "old" {
		t.Fatalf("earn progress = %+v", ep)
	}
	if b, _ := json.Marshal(ep[0]); string(b) != `{"earn_type":1,"total_point":0,"season_point_history_list":null}` {
		t.Fatalf("empty type = %s", b)
	}
}

// Getting a card for the first time grants its series' obtain points.
func TestAddObtainFanPoints(t *testing.T) {
	store := &gamedata.Store{
		CardSeries: gamedata.NewOrderedMap[int, *gamedata.CardSeriesRecord](),
		Characters: gamedata.NewOrderedMap[int, *gamedata.CharactersRecord](),
		CardDatas:  gamedata.NewOrderedMap[int, *gamedata.CardDatasRecord](),
		Seasons:    gamedata.NewOrderedMap[int, *gamedata.SeasonsRecord](),
	}
	store.CardSeries.Put(1, &gamedata.CardSeriesRecord{ID: 1, Evolution0ID: 11, ObtainFanLvPt: 200})
	store.CardSeries.Put(2, &gamedata.CardSeriesRecord{ID: 2, Evolution0ID: 21, ObtainFanLvPt: 100})
	store.Characters.Put(1021, &gamedata.CharactersRecord{ID: 1021, IsExistFanLv: enums.IsExistFanLvTrue})
	store.Characters.Put(9001, &gamedata.CharactersRecord{ID: 9001})
	store.CardDatas.Put(11, &gamedata.CardDatasRecord{ID: 11, CardSeriesID: 1, CharactersID: 1021, Name: "Grace Phrase"})
	store.CardDatas.Put(21, &gamedata.CardDatasRecord{ID: 21, CardSeriesID: 2, CharactersID: 9001, Name: "guest"})
	g := &userdata.Grant{Cards: []userdata.Card{{CardDatasID: 11}, {CardDatasID: 21}}}
	addObtainFanPoints(store, g, time.Now())
	if len(g.FanPoints) != 1 || g.FanPoints[0].Point != 200 || g.FanPoints[0].Message != "Grace Phrase" ||
		g.FanPoints[0].EarnType != int(enums.FanlevelPointEarnTypeNewCard) || g.FanPoints[0].CharacterID != 1021 {
		t.Fatalf("fan points = %+v", g.FanPoints)
	}
}
