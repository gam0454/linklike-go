package service

import (
	"database/sql"
	"encoding/json"
	"errors"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"link-like-lovelive/internal/dto"
	"link-like-lovelive/internal/enums"
	"link-like-lovelive/internal/gamedata"
	"link-like-lovelive/internal/userdata"
)

func openMiscTest(t *testing.T, cards ...userdata.Card) (*userdata.SQLiteStore, *userdata.User) {
	t.Helper()
	users, _, u := openMiscTestDB(t, cards...)
	return users, u
}

// openMiscTestDB is openMiscTest, also with a raw connection to the
// database.
func openMiscTestDB(t *testing.T, cards ...userdata.Card) (*userdata.SQLiteStore, *sql.DB, *userdata.User) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "user.db")
	users, err := userdata.OpenSQLite(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { users.Close() })
	u, err := users.CreateUser(&userdata.NewUser{User: userdata.User{PlayerID: "P", DeviceSpecificID: "d", Name: "A"}, Cards: cards})
	if err != nil {
		t.Fatal(err)
	}
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	return users, db, u
}

func TestSimpleTutorialsOnHome(t *testing.T) {
	users, u := openMiscTest(t)
	store := fanTestStore()
	us := NewUserService(store, nil, users)
	for _, id := range []int64{309, 109, 109} {
		if _, err := us.SetSimpleTutorialFinish(u, &dto.UserSetSimpleTutorialFinishRequest{ContentsID: id}); err != nil {
			t.Fatal(err)
		}
	}
	if r, err := us.SetContentsReleaseEffectHistory(u, &dto.UserSetContentsReleaseEffectHistoryRequest{ContentsID: 303}); err != nil || r.Status != enums.ContentsReleaseEffectTypeReleased || r.ContentsID != 303 {
		t.Fatal(r, err)
	}
	h := NewHomeService(NewProfileService(store, users, NewFanLevelService(store, users)), nil)
	got, err := h.finishedSimpleTutorials(u, []any{json.Number("203"), json.Number("302"), json.Number("501")})
	if err != nil || !slices.Equal(got, []int{109, 203, 302, 309, 501}) {
		t.Fatal(got, err)
	}
}

func TestCardDisplay(t *testing.T) {
	users, u := openMiscTest(t, userdata.Card{CardDatasID: 102, StyleLevel: 1})
	store := &gamedata.Store{CardDatas: gamedata.NewOrderedMap[int, *gamedata.CardDatasRecord]()}
	for e := range 5 {
		store.CardDatas.Put(100+e, &gamedata.CardDatasRecord{ID: 100 + e, CardSeriesID: 10, EvolveTimes: e})
	}
	store.CardDatas.Put(200, &gamedata.CardDatasRecord{ID: 200, CardSeriesID: 20})
	s := NewCardService(store, users, nil)

	if r, err := s.GetDisplayData(u, &dto.CardGetInfoRequest{BaseCardSeriesID: 10}); err != nil || r.DisplayCardID != 102 {
		t.Fatal(r, err)
	}
	if _, err := s.GetDisplayData(u, &dto.CardGetInfoRequest{BaseCardSeriesID: 20}); !errors.Is(err, ErrBadRequest) {
		t.Fatal("unowned series:", err)
	}
	if _, err := s.SetDisplayData(u, &dto.CardSetInfoRequest{BaseCardSeriesID: 10, DisplayCardID: 103}); !errors.Is(err, ErrBadRequest) {
		t.Fatal("unreached evolution shown:", err)
	}
	if _, err := s.SetDisplayData(u, &dto.CardSetInfoRequest{BaseCardSeriesID: 10, DisplayCardID: 200}); !errors.Is(err, ErrBadRequest) {
		t.Fatal("other series shown:", err)
	}
	r, err := s.SetDisplayData(u, &dto.CardSetInfoRequest{BaseCardSeriesID: 10, DisplayCardID: 100})
	if err != nil || r.BeforeDisplayCardID != 102 || r.AfterDisplayCardID != 100 {
		t.Fatal(r, err)
	}
	if r, _ := s.GetDisplayData(u, &dto.CardGetInfoRequest{BaseCardSeriesID: 10}); r.DisplayCardID != 100 {
		t.Fatal("display not saved", r)
	}
}

func TestCommonMissions(t *testing.T) {
	users, db, u := openMiscTestDB(t)
	now := time.Now().UTC()
	store := &gamedata.Store{
		Items: gamedata.NewOrderedMap[int, *gamedata.ItemsRecord](),
		CommonMissions: []gamedata.CommonMissionsRecord{
			{ID: 1001, ClearConditionNum: 3, RewardType: 3, ItemsID: 1002001, RewardNum: 1000, OrderID: 1, StartTime: now.AddDate(-1, 0, 0), EndTime: now.AddDate(1, 0, 0)},
			{ID: 1002, ClearConditionNum: 5, RewardType: 3, ItemsID: 1002001, RewardNum: 1000, OrderID: 2, StartTime: now.AddDate(-1, 0, 0), EndTime: now.AddDate(1, 0, 0)},
			{ID: 1003, ClearConditionNum: 9, RewardType: 3, ItemsID: 1002001, RewardNum: 1000, OrderID: 3, StartTime: now.AddDate(-1, 0, 0), EndTime: now.AddDate(1, 0, 0)},
		},
	}
	s := NewMissionService(store, users)
	if r, err := s.ReceiveCommonMissionReward(u); err != nil || len(r.ReceivedCommonMissionIDs) != 0 {
		t.Fatal(r, err)
	}
	// 2 + 3 stars on standard stages and 1 rhythm game star: 6.
	for id, stars := range map[int]int{1: 2, 2: 3} {
		if _, err := db.Exec(`INSERT INTO user_quest_stages (user_id, quest_type, stage_id, clear_status) VALUES (?, ?, ?, ?)`, u.ID, questTypeStandard, id, stars); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := db.Exec(`INSERT INTO user_rhythm_game (user_id, star_total_count) VALUES (?, 1)`, u.ID); err != nil {
		t.Fatal(err)
	}
	before, _ := users.UserByPlayerID("P")
	r, err := s.ReceiveCommonMissionReward(u)
	if err != nil || !slices.Equal(r.ReceivedCommonMissionIDs, []int{1001, 1002}) {
		t.Fatal(r, err)
	}
	after, _ := users.UserByPlayerID("P")
	if after.JewelFree != before.JewelFree+2000 {
		t.Fatal("SIsCa", before.JewelFree, after.JewelFree)
	}
	if r, _ := s.ReceiveCommonMissionReward(u); len(r.ReceivedCommonMissionIDs) != 0 {
		t.Fatal("received twice", r)
	}
	if o, _ := users.CommonMissionOrder(u.ID); o != 2 {
		t.Fatal("order", o)
	}
}

func TestAccountConnectData(t *testing.T) {
	users, u := openMiscTest(t)
	s := NewAccountService(nil, users)
	if r, err := s.GetConnectData(u); err != nil || len(r.AccountConnectDataList) != 0 {
		t.Fatal(r, err)
	}
	if err := s.SetTransferPassword(u, "secret"); err != nil {
		t.Fatal(err)
	}
	r, err := s.GetConnectData(u)
	if err != nil || len(r.AccountConnectDataList) != 1 || r.AccountConnectDataList[0].Provider != enums.ProviderAuthcode || r.AccountConnectDataList[0].UpdateTime == nil {
		t.Fatal(r, err)
	}
	var apiErr *APIError
	if _, err := s.GetConnectUser(nil, &dto.GetConnectUserRequest{Provider: enums.ProviderAuthcode, PlayerID: "P", IDToken: "wrong"}); !errors.As(err, &apiErr) {
		t.Fatal("wrong password:", err)
	}
	if c, err := s.GetConnectUser(nil, &dto.GetConnectUserRequest{Provider: enums.ProviderAuthcode, PlayerID: "P", IDToken: "secret"}); err != nil || c.PlayerName != "A" {
		t.Fatal(c, err)
	}
	// get_connect_user does not move the account.
	if got, _ := users.UserByPlayerID("P"); got.DeviceSpecificID != "d" {
		t.Fatal("device changed", got.DeviceSpecificID)
	}
	if _, err := s.DeleteConnectData(u, &dto.DeleteConnectDataRequest{Provider: enums.ProviderAuthcode}); err != nil {
		t.Fatal(err)
	}
	if r, _ := s.GetConnectData(u); len(r.AccountConnectDataList) != 0 {
		t.Fatal("still connected", r)
	}

	s.SetTransferPassword(u, "secret")
	if _, err := s.Delete(u); err != nil {
		t.Fatal(err)
	}
	got, _ := users.UserByPlayerID("P")
	if !strings.HasPrefix(got.DeviceSpecificID, "deleted-") {
		t.Fatal("device kept", got.DeviceSpecificID)
	}
	if _, err := s.GetConnectUser(nil, &dto.GetConnectUserRequest{Provider: enums.ProviderAuthcode, PlayerID: "P", IDToken: "secret"}); err == nil {
		t.Fatal("deleted account can still be taken over")
	}
}

func TestEmojiList(t *testing.T) {
	users, u := openMiscTest(t)
	now := time.Now().UTC()
	store := &gamedata.Store{
		EmojiCategories: []gamedata.EmojiCategoryRecord{
			{ID: 1001, StartTime: now.AddDate(-1, 0, 0), EndTime: now.AddDate(1, 0, 0)},
			{ID: 3001, StartTime: now.AddDate(-1, 0, 0), EndTime: now.AddDate(1, 0, 0)},
			{ID: 9, StartTime: now.AddDate(1, 0, 0), EndTime: now.AddDate(2, 0, 0)},
		},
		Emojis: []gamedata.EmojisRecord{
			{ID: 1, Category: 1001, RequirementType: 999},
			{ID: 2, Category: 3001, RequirementType: emojiJoinMembership},
			{ID: 3, Category: 9, RequirementType: 999},
		},
	}
	r, err := NewCollectionService(store, users).GetEmojiList(u)
	if err != nil || len(r.EmojiInfoList) != 2 || !r.EmojiInfoList[0].IsRelease || r.EmojiInfoList[1].IsRelease || !slices.Equal(r.EmojiList, []int{1}) {
		t.Fatal(r, err)
	}
}
