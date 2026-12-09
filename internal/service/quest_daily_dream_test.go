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

func dailyTest(t *testing.T) (*QuestService, userdata.Store, *userdata.User, string) {
	t.Helper()
	q, users, u, deckID := questTest(t)
	store := q.store
	past, end := time.Now().Add(-time.Hour), time.Now().AddDate(10, 0, 0)
	store.DailySeries = gamedata.NewOrderedMap[int, *gamedata.DailyQuestSeriesRecord]()
	store.DailySeries.Put(3030101, &gamedata.DailyQuestSeriesRecord{ID: 3030101, IsSunday: 1, IsMonday: 1, IsTuesday: 1, IsWednesday: 1,
		IsThursday: 1, IsFriday: 1, IsSaturday: 1, StartTime: past, EndTime: end})
	store.DailyStages = gamedata.NewOrderedMap[int, *gamedata.DailyQuestStagesRecord]()
	for _, st := range []*gamedata.DailyQuestStagesRecord{
		{ID: 303010102, DailyQuestSeriesID: 3030101, QuestRank: 2, UseType: stageUseDailyTicket, UseItem: 1, UseNum: 1, Score1: 10, Score2: 20, Score3: 30, GainStylePoint: 500},
		{ID: 303010101, DailyQuestSeriesID: 3030101, QuestRank: 1, UseType: stageUseDailyTicket, UseItem: 1, UseNum: 1, Score1: 10, Score2: 20, Score3: 30, GainStylePoint: 500},
	} {
		store.DailyStages.Put(st.ID, st)
	}
	store.DailyReleaseConditions = map[int][]gamedata.DailyLiveReleaseConditionsRecord{
		303010101: {{ConditionsType: questReleaseAlways, StartTime: past, EndTime: end}},
		303010102: {{ConditionsType: questReleaseStageClear, ConditionsValue: 303010101, StartTime: past, EndTime: end}},
	}
	for _, id := range []int{3005011, 3005012, 3005013} {
		store.Items.Put(id, &gamedata.ItemsRecord{ID: id})
	}
	return q, users, u, deckID
}

func dailyLive(t *testing.T, q *QuestService, u *userdata.User, deckID string, stage int, score int64) dto.QuestGetResultResponse {
	t.Helper()
	info, err := q.SetLiveSetting(u, &dto.SetLiveSettingRequest{StageID: stage, QuestLiveType: questTypeDaily, DeckID: deckID})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := q.SetFinish(u, &dto.SetFinishRequest{QuestLiveID: info.QuestLiveID, Score: &score}); err != nil {
		t.Fatal(err)
	}
	res, err := q.GetResult(u, &dto.QuestLiveIDRequest{QuestLiveID: info.QuestLiveID})
	if err != nil {
		t.Fatal(err)
	}
	return res
}

func TestDailyLive(t *testing.T) {
	q, users, u, deckID := dailyTest(t)
	sel, err := q.GetDailyStageSelect(u)
	if err != nil || sel.UserDailyTicketInfo.Num != dailyTicketMax || sel.UserDailyTicketInfo.Max != dailyTicketMax ||
		sel.UserDailyTicketInfo.NextResetTime.Hour() != gameDayStartHour {
		t.Fatal(sel, err)
	}
	list, err := q.GetDailyStageList(u, &dto.DailyGetStageListRequest{QuestID: 3030101})
	if err != nil || len(list.StageList) != 2 || list.StageList[0].StageID != 303010101 || list.StageList[0].IsLock || !list.StageList[1].IsLock {
		t.Fatal(list, err)
	}
	data, err := q.GetDailyStageData(u, &dto.DailyGetStageDataRequest{StageID: 303010101})
	if err != nil || len(data.StageRewardList) != 2 || data.StageRewardList[0].ItemID != 3005011 || data.StageRewardList[0].ItemNum != 3 || len(data.MusicList) != 2 {
		t.Fatal(data, err)
	}

	// A clear spends a ticket and gives materials and style points; a
	// failed live costs nothing.
	if res := dailyLive(t, q, u, deckID, 303010101, 25); !res.QuestResult || len(res.RewardList) != 2 || res.AddStylePoint != 500 {
		t.Fatalf("result = %+v", res)
	}
	if n, _ := itemCount(users, u, 3005011); n != 3 {
		t.Fatalf("materials = %d", n)
	}
	if res := dailyLive(t, q, u, deckID, 303010101, 5); res.QuestResult {
		t.Fatalf("failed result = %+v", res)
	}
	if c, _ := q.GetDailyRecoveryChallengeCount(u); c.ChallengeCount != 2 {
		t.Fatalf("tickets = %+v", c)
	}
	// Two stars do not open the next rank; three do.
	if list, _ := q.GetDailyStageList(u, &dto.DailyGetStageListRequest{QuestID: 3030101}); !list.StageList[1].IsLock {
		t.Fatalf("stages = %+v", list.StageList)
	}
	dailyLive(t, q, u, deckID, 303010101, 30)
	if list, _ := q.GetDailyStageList(u, &dto.DailyGetStageListRequest{QuestID: 3030101}); list.StageList[1].IsLock || list.UserDailyTicketInfo.Num != 1 {
		t.Fatalf("stages = %+v", list)
	}
	// Skips spend tickets too.
	if _, err := q.SkipQuest(u, &dto.SkipQuestRequest{QuestLiveType: questTypeDaily, StageID: 303010101, SkipCount: 2}); !errors.Is(err, ErrBadRequest) {
		t.Fatalf("skip past the tickets: %v", err)
	}
	if skip, err := q.SkipQuest(u, &dto.SkipQuestRequest{QuestLiveType: questTypeDaily, StageID: 303010101, SkipCount: 1}); err != nil || skip.QuestLiveID != "2_303010101" {
		t.Fatal(skip, err)
	}
	if _, err := q.SetLiveSetting(u, &dto.SetLiveSettingRequest{StageID: 303010101, QuestLiveType: questTypeDaily, DeckID: deckID}); !errors.Is(err, ErrBadRequest) {
		t.Fatalf("live without tickets: %v", err)
	}

	// SIsCa buys tickets, 3 for 40, three times a day.
	if _, err := q.DailyRecoveryChallengeCount(u, &dto.DailyRecoveryChallengeCountRequest{RecoveryCount: 1}); !errors.Is(err, ErrBadRequest) {
		t.Fatalf("recovery without SIsCa: %v", err)
	}
	if err := users.FinishQuest(u.ID, nil, userdata.QuestStage{QuestType: questTypeStandard, StageID: 999}, userdata.QuestCost{}, &userdata.Grant{JewelFree: 100}); err != nil {
		t.Fatal(err)
	}
	if r, err := q.DailyRecoveryChallengeCount(u, &dto.DailyRecoveryChallengeCountRequest{RecoveryCount: 2}); err != nil || r.ChallengeCount != 6 {
		t.Fatal(r, err)
	}
	if _, err := q.DailyRecoveryChallengeCount(u, &dto.DailyRecoveryChallengeCountRequest{RecoveryCount: 2}); !errors.Is(err, ErrBadRequest) {
		t.Fatalf("four recoveries: %v", err)
	}
	if c, _ := q.GetDailyRecoveryChallengeCount(u); c.ChallengeCount != 6 || c.RecoveryCount != 2 || c.Price != dailyRecoveryPrice {
		t.Fatalf("recovery = %+v", c)
	}
	if user, _ := users.UserByPlayerID(u.PlayerID); user.JewelFree != 20 {
		t.Fatalf("SIsCa = %d", user.JewelFree)
	}

	// Tickets turn into stamina, 50 each.
	r, err := q.RecoveryStamina(u, &dto.RecoveryStaminaRequest{UseRecoveryType: useRecoveryItem, UseItemList: []dto.StaminaRecoveryItem{{ItemID: dailyTicketItemID, ItemNum: 2}}})
	if err != nil || r.UserStamina.StaminaNow != staminaBase+2*dailyTicketStamina {
		t.Fatal(r, err)
	}
	if c, _ := q.GetDailyRecoveryChallengeCount(u); c.ChallengeCount != 4 {
		t.Fatalf("tickets = %+v", c)
	}
	if _, err := q.RecoveryStamina(u, &dto.RecoveryStaminaRequest{UseRecoveryType: useRecoveryItem, UseItemList: []dto.StaminaRecoveryItem{{ItemID: dailyTicketItemID, ItemNum: 5}}}); !errors.Is(err, ErrBadRequest) {
		t.Fatalf("too many tickets: %v", err)
	}

	// A new game day refills to three; extra tickets are kept.
	if err := users.SetDailyTicket(u.ID, userdata.DailyTicket{Day: "2000-01-01", Num: 1, RecoveryCount: 3}, 0); err != nil {
		t.Fatal(err)
	}
	if c, _ := q.GetDailyRecoveryChallengeCount(u); c.ChallengeCount != dailyTicketMax || c.RecoveryCount != 0 {
		t.Fatalf("next day = %+v", c)
	}
}

func dreamTest(t *testing.T) (*QuestService, userdata.Store, *userdata.User, string) {
	t.Helper()
	q, users, u, deckID := questTest(t)
	store := q.store
	past, end := time.Now().Add(-time.Hour), time.Now().AddDate(10, 0, 0)
	store.DreamSeries = gamedata.NewOrderedMap[int, *gamedata.DreamQuestSeriesRecord]()
	store.DreamSeries.Put(61022801, &gamedata.DreamQuestSeriesRecord{ID: 61022801, CharactersID: 1022, Name: "夕霧 綴理", OrderID: 1, DreamLiveSeriesListID: 1001, StartTime: past, EndTime: end})
	store.DreamStages = gamedata.NewOrderedMap[int, *gamedata.DreamQuestStagesRecord]()
	for _, st := range []*gamedata.DreamQuestStagesRecord{
		{ID: 610228010, DreamQuestSeriesID: 61022801, UseType: stageUseItem, UseItem: 3008001, UseNum: 300, QuestMusicsType: questMusicsCenter, QuestMusicsDetail: 1022, Score1: 10},
		{ID: 610228011, DreamQuestSeriesID: 61022801, UseType: stageUseItem, UseItem: 3008001, UseNum: 300, QuestMusicsType: questMusicsCenter, QuestMusicsDetail: 1022, Score1: 20},
	} {
		store.DreamStages.Put(st.ID, st)
	}
	store.DreamReleaseConditions = map[int][]gamedata.DreamLiveReleaseConditionsRecord{
		610228010: {
			{ConditionsType: dreamCondItem, ConditionsValue: 300, StartTime: past, EndTime: end},
			{ConditionsType: 1022, ConditionsValue: 1, StartTime: past, EndTime: end},
		},
		610228011: {
			{ConditionsType: dreamCondItem, ConditionsValue: 300, StartTime: past, EndTime: end},
			{ConditionsType: dreamCondGrade, ConditionsValue: 1, StartTime: past, EndTime: end},
			{ConditionsType: dreamCondStageClear, ConditionsValue: 610228010, StartTime: past, EndTime: end},
		},
	}
	store.Grades = gamedata.NewOrderedMap[int, *gamedata.GradeRecord]()
	store.Grades.Put(1, &gamedata.GradeRecord{ID: 1, Name: "ビギナー"})
	store.GradeSteps = map[int]gamedata.GradeDatasRecord{1: {GradeNum: 1, GradeID: 1, GradeTier: 1}}
	store.Characters.Put(1022, &gamedata.CharactersRecord{ID: 1022, NameLast: "夕霧", NameFirst: "綴理", IsExistFanLv: enums.IsExistFanLvTrue})
	store.Items.Put(3008001, &gamedata.ItemsRecord{ID: 3008001, Name: "ユメノカケラ"})
	store.CardSeries = gamedata.NewOrderedMap[int, *gamedata.CardSeriesRecord]()
	store.CardSeries.Put(1022801, &gamedata.CardSeriesRecord{ID: 1022801, Evolution1ID: 10228011})
	store.CardDatas.Put(10228011, &gamedata.CardDatasRecord{ID: 10228011, CardSeriesID: 1022801, CharactersID: 1022, Rarity: 8, EvolveTimes: 1})
	return q, users, u, deckID
}

func TestDreamLive(t *testing.T) {
	q, users, u, deckID := dreamTest(t)
	sel, err := q.GetDreamMemberSelect(u)
	if err != nil || len(sel.QuestLives) != 1 {
		t.Fatal(sel, err)
	}
	m := sel.QuestLives[0]
	want := []dto.QuestDreamLiveCondition{
		{ConditionText: "ユメノカケラを300個集めよう", IsDisplayProgressNum: true},
		{ConditionText: "夕霧 綴理のファンレベルを1まで上げよう", AchieveCount: 1, IsRelease: true, IsDisplayProgressNum: true},
	}
	if m.DreamQuestStagesID != 610228010 || m.IsClear || m.IsGetCard || m.DreamLiveSeriesID != 1001 || len(m.ConditionList) != 2 ||
		m.ConditionList[0] != want[0] || m.ConditionList[1] != want[1] || len(m.MusicList) != 1 || m.MusicList[0].MMusicsID != 7 {
		t.Fatalf("member = %+v", m)
	}
	// Locked without the items.
	if _, err := q.SetLiveSetting(u, &dto.SetLiveSettingRequest{StageID: 610228010, QuestLiveType: questTypeDream, DeckID: deckID}); !errors.Is(err, ErrBadRequest) {
		t.Fatalf("locked dream live: %v", err)
	}
	if err := users.AddItem(u.ID, &userdata.Item{ID: "dream", ItemID: 3008001, Num: 650}); err != nil {
		t.Fatal(err)
	}

	play := func(stage int, score int64) dto.DreamGetResultResponse {
		t.Helper()
		info, err := q.SetLiveSetting(u, &dto.SetLiveSettingRequest{StageID: stage, QuestLiveType: questTypeDream, DeckID: deckID})
		if err != nil {
			t.Fatal(err)
		}
		if _, err := q.SetFinish(u, &dto.SetFinishRequest{QuestLiveID: info.QuestLiveID, Score: &score}); err != nil {
			t.Fatal(err)
		}
		res, err := q.GetDreamResult(u, &dto.DreamGetResultRequest{QuestLiveID: info.QuestLiveID})
		if err != nil {
			t.Fatal(err)
		}
		return res
	}
	// A failed live keeps the items; a clear spends them and readies the
	// card.
	if res := play(610228010, 5); res.IsClear || res.GetCardID != 0 {
		t.Fatalf("failed = %+v", res)
	}
	if n, _ := itemCount(users, u, 3008001); n != 650 {
		t.Fatalf("items = %d", n)
	}
	if res := play(610228010, 10); !res.IsClear || !res.FirstClearFlag || res.GetCardID != 10228011 || res.QuestLiveType != questTypeDream {
		t.Fatalf("clear = %+v", res)
	}
	if n, _ := itemCount(users, u, 3008001); n != 350 {
		t.Fatalf("items = %d", n)
	}
	if res, err := q.GetResult(u, &dto.QuestLiveIDRequest{QuestLiveID: "5_610228010"}); err != nil || !res.QuestResult || res.StageID != 610228010 {
		t.Fatal(res, err)
	}
	if sel, _ := q.GetDreamMemberSelect(u); !sel.QuestLives[0].IsClear || sel.QuestLives[0].IsGetCard {
		t.Fatalf("ready = %+v", sel.QuestLives[0])
	}
	if _, err := q.SetLiveSetting(u, &dto.SetLiveSettingRequest{StageID: 610228010, QuestLiveType: questTypeDream, DeckID: deckID}); !errors.Is(err, ErrBadRequest) {
		t.Fatalf("replay a ready stage: %v", err)
	}
	if _, err := q.SetDreamCard(u, &dto.DreamSetCardRequest{DreamQuestStagesID: 610228011}); !errors.Is(err, ErrBadRequest) {
		t.Fatalf("card of an uncleared stage: %v", err)
	}

	// set_card gives the DR card, then the next stage limit breaks it.
	if r, err := q.SetDreamCard(u, &dto.DreamSetCardRequest{DreamQuestStagesID: 610228010}); err != nil || r.CardID != 10228011 {
		t.Fatal(r, err)
	}
	if _, err := q.SetDreamCard(u, &dto.DreamSetCardRequest{DreamQuestStagesID: 610228010}); !errors.Is(err, ErrBadRequest) {
		t.Fatalf("card twice: %v", err)
	}
	card := func() userdata.Card {
		cards, _ := users.Cards(u.ID)
		for _, c := range cards {
			if c.CardDatasID == 10228011 {
				return c
			}
		}
		t.Fatal("no DR card")
		return userdata.Card{}
	}
	if c := card(); c.LimitBreakTimes != 0 {
		t.Fatalf("card = %+v", c)
	}
	sel, _ = q.GetDreamMemberSelect(u)
	if m := sel.QuestLives[0]; m.DreamQuestStagesID != 610228011 || m.IsClear || !m.IsGetCard || m.ClearTimes != 1 || len(m.ConditionList) != 2 ||
		m.ConditionList[1] != (dto.QuestDreamLiveCondition{ConditionText: "Gradeをビギナー1まで上げよう", AchieveCount: 1, IsRelease: true}) {
		t.Fatalf("member = %+v", m)
	}
	play(610228011, 20)
	if r, err := q.SetDreamCard(u, &dto.DreamSetCardRequest{DreamQuestStagesID: 610228011}); err != nil || r.CardID != 10228011 {
		t.Fatal(r, err)
	}
	if c := card(); c.LimitBreakTimes != 1 {
		t.Fatalf("card = %+v", c)
	}
	sel, _ = q.GetDreamMemberSelect(u)
	if m := sel.QuestLives[0]; m.DreamQuestStagesID != 610228011 || !m.IsClear || m.LimitBreakTimes != 1 || m.ClearTimes != 2 {
		t.Fatalf("all got = %+v", m)
	}
	// Dream stages cannot be skipped.
	if _, err := q.SkipQuest(u, &dto.SkipQuestRequest{QuestLiveType: questTypeDream, StageID: 610228011, SkipCount: 1}); !errors.Is(err, ErrBadRequest) {
		t.Fatalf("dream skip: %v", err)
	}
}
