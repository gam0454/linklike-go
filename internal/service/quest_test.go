package service

import (
	"errors"
	"testing"
	"time"

	"link-like-lovelive/internal/dto"
	"link-like-lovelive/internal/gamedata"
	"link-like-lovelive/internal/userdata"
)

func questTest(t *testing.T) (*QuestService, userdata.Store, *userdata.User, string) {
	t.Helper()
	deck, store, u := deckTest(t)
	past, end := time.Now().Add(-time.Hour), time.Now().AddDate(10, 0, 0)
	store.StandardAreas = gamedata.NewOrderedMap[int, *gamedata.StandardQuestAreasRecord]()
	store.StandardAreas.Put(2, &gamedata.StandardQuestAreasRecord{ID: 2, StartTime: past, EndTime: end})
	store.StandardAreas.Put(1, &gamedata.StandardQuestAreasRecord{ID: 1, StartTime: past, EndTime: end})
	store.StandardStages = gamedata.NewOrderedMap[int, *gamedata.StandardQuestStagesRecord]()
	for _, st := range []*gamedata.StandardQuestStagesRecord{
		{ID: 102, StandardQuestAreasID: 1, QuestMusicsType: questMusicsAll, QuestMusicsDetail: 102, Score1: 10, Score2: 20, Score3: 30, GainStylePoint: 1000, UseType: stageUseStamina, UseNum: 10},
		{ID: 101, StandardQuestAreasID: 1, QuestMusicsType: questMusicsThemeNoLearning, QuestMusicsDetail: 7, Score1: 10, Score2: 20, Score3: 30, GainStylePoint: 1000, UseType: stageUseStamina, UseNum: 10},
		{ID: 201, StandardQuestAreasID: 2, QuestMusicsType: questMusicsThemeNoLearning, QuestMusicsDetail: 7, Score1: 10, Score2: 20, Score3: 30},
	} {
		store.StandardStages.Put(st.ID, st)
	}
	store.AreaReleaseConditions = map[int][]gamedata.QuestAreaReleaseConditionsRecord{
		1: {{ConditionsType: questReleaseAlways, StartTime: past, EndTime: end}},
		2: {{ConditionsType: questReleaseStageClear, ConditionsValue: 102, StartTime: past, EndTime: end}},
	}
	store.StageReleaseConditions = map[int][]gamedata.QuestLiveReleaseConditionsRecord{
		102: {{ConditionsType: questReleaseStageClear, ConditionsValue: 101, StartTime: past, EndTime: end}},
	}
	store.QuestSections = map[int][]gamedata.QuestSectionsRecord{101: {{SectionNo: 0, SectionSkillsID: 1010}, {SectionNo: 1, SectionSkillsID: 1011}}}
	store.Musics = gamedata.NewOrderedMap[int, *gamedata.MusicsRecord]()
	store.Musics.Put(7, &gamedata.MusicsRecord{ID: 7, GenerationsID: 102, CenterCharacterID: 1022, StartTime: past})
	store.Musics.Put(8, &gamedata.MusicsRecord{ID: 8, GenerationsID: 103, StartTime: past})
	store.Items = gamedata.NewOrderedMap[int, *gamedata.ItemsRecord]()
	for _, id := range append(standardFixedDrops, standardRandomDrops...) {
		store.Items.Put(id, &gamedata.ItemsRecord{ID: id})
	}
	store.Items.Put(3001002, &gamedata.ItemsRecord{ID: 3001002, ItemCategory: staminaItemCategory, EffectValue: 100})
	q := NewQuestService(store, deck.users, deck.fan)
	list, err := deck.GetList(u)
	if err != nil {
		t.Fatal(err)
	}
	return q, deck.users, u, list.DeckList[1].DDeckDatasID
}

func TestQuestSelect(t *testing.T) {
	q, _, u, _ := questTest(t)
	top, err := q.GetQuestTop(u)
	if err != nil {
		t.Fatal(err)
	}
	if a := top.StandardAreaSelect.AreaList; len(a) != 2 || a[0].AreaID != 1 || a[0].IsLock || !a[1].IsLock {
		t.Fatalf("areas = %+v", a)
	}
	sel, err := q.GetStageSelect(u, &dto.GetStageSelectRequest{AreaID: 1})
	if err != nil {
		t.Fatal(err)
	}
	if s := sel.StageList; len(s) != 2 || s[0].StageID != 101 || s[0].IsLock || !s[1].IsLock {
		t.Fatalf("stages = %+v", s)
	}
	data, err := q.GetStageData(u, &dto.GetStageDataRequest{AreaID: 1, StageID: 101})
	if err != nil {
		t.Fatal(err)
	}
	if len(data.StageDetailList) != 1 || len(data.MusicList) != 1 || data.MusicList[0].MMusicsID != 7 ||
		len(data.StageDetailList[0].StageRewardList) != len(standardFixedDrops)+len(standardRandomDrops) {
		t.Fatalf("stage data = %+v", data)
	}
	// Locked stages cannot be set up.
	if _, err := q.GetLiveSetting(u, &dto.GetLiveSettingRequest{StageID: 102, QuestLiveType: questTypeStandard}); !errors.Is(err, ErrBadRequest) {
		t.Fatal(err)
	}
}

func TestQuestLive(t *testing.T) {
	q, users, u, deckID := questTest(t)
	setting, err := q.GetLiveSetting(u, &dto.GetLiveSettingRequest{StageID: 101, QuestLiveType: questTypeStandard})
	if err != nil {
		t.Fatal(err)
	}
	// 105期BGP (1059) is left out of the decks.
	if len(setting.DeckData) != 1 || setting.DeckData[0].GenerationsID != 102 || len(setting.MusicList) != 1 || len(setting.RentalDeckData) != 1 {
		t.Fatalf("setting = %+v", setting)
	}
	bad := 8
	if _, err := q.SetLiveSetting(u, &dto.SetLiveSettingRequest{StageID: 101, QuestLiveType: questTypeStandard, DeckID: deckID, MusicID: &bad}); !errors.Is(err, ErrBadRequest) {
		t.Fatalf("wrong music: %v", err)
	}
	info, err := q.SetLiveSetting(u, &dto.SetLiveSettingRequest{StageID: 101, QuestLiveType: questTypeStandard, DeckID: deckID})
	if err != nil {
		t.Fatal(err)
	}
	if info.QuestLiveID != "1_101" || info.MusicID != 7 || info.DeckData.DDeckDatasID != deckID ||
		info.CharacterBonus.CharacterID != 1022 || len(info.SectionSkillList) != 2 {
		t.Fatalf("info = %+v", info)
	}
	if _, err := q.SetStart(u, &dto.SetStartRequest{QuestLiveID: "1_999"}); !errors.Is(err, ErrBadRequest) {
		t.Fatal(err)
	}
	if _, err := q.SetStart(u, &dto.SetStartRequest{QuestLiveID: info.QuestLiveID}); err != nil {
		t.Fatal(err)
	}
	if _, err := q.GetResult(u, &dto.QuestLiveIDRequest{QuestLiveID: info.QuestLiveID}); !errors.Is(err, ErrBadRequest) {
		t.Fatalf("result before finish: %v", err)
	}

	score := int64(25)
	fin, err := q.SetFinish(u, &dto.SetFinishRequest{QuestLiveID: info.QuestLiveID, Score: &score, PlayReport: "report"})
	if err != nil || !fin.QuestResult {
		t.Fatal(fin, err)
	}
	if _, err := q.SetFinish(u, &dto.SetFinishRequest{QuestLiveID: info.QuestLiveID, Score: &score}); !errors.Is(err, ErrBadRequest) {
		t.Fatalf("finished twice: %v", err)
	}
	res, err := q.GetResult(u, &dto.QuestLiveIDRequest{QuestLiveID: info.QuestLiveID})
	if err != nil {
		t.Fatal(err)
	}
	if !res.QuestResult || !res.FirstClearFlag || res.FirstCompleteClearFlag || res.BestLove != 25 || res.AddStylePoint != 1000 ||
		len(res.RewardList) != 2 || res.RewardList[1].ItemID != standardFixedDrops[0] {
		t.Fatalf("result = %+v", res)
	}
	if n, _ := itemCount(users, u, stylePointItemID); n != 1000 {
		t.Fatalf("style points = %d", n)
	}
	// A clear spends the stage's stamina.
	if st, _ := users.Stamina(u.ID); st == nil || st.Now != 90 {
		t.Fatalf("stamina = %+v", st)
	}
	if r, _ := q.GetPlayReport(u, &dto.QuestLiveIDRequest{QuestLiveID: "1_101"}); r.PlayReport != "report" {
		t.Fatalf("play report = %+v", r)
	}
	// Two stars open the next stage; skipping needs three.
	sel, _ := q.GetStageSelect(u, &dto.GetStageSelectRequest{AreaID: 1})
	if sel.StageList[0].ClearStatus != 2 || sel.StageList[1].IsLock {
		t.Fatalf("stages = %+v", sel.StageList)
	}
	if _, err := q.SkipQuest(u, &dto.SkipQuestRequest{QuestLiveType: questTypeStandard, StageID: 101, SkipCount: 1}); !errors.Is(err, ErrBadRequest) {
		t.Fatalf("skip at two stars: %v", err)
	}

	// A failed live keeps the best; a three-star one completes it.
	if _, err := q.SetLiveSetting(u, &dto.SetLiveSettingRequest{StageID: 101, QuestLiveType: questTypeStandard, DeckID: deckID}); err != nil {
		t.Fatal(err)
	}
	score = 5
	if fin, err := q.SetFinish(u, &dto.SetFinishRequest{QuestLiveID: "1_101", Score2: "5"}); err != nil || fin.QuestResult {
		t.Fatal(fin, err)
	}
	if res, _ := q.GetResult(u, &dto.QuestLiveIDRequest{QuestLiveID: "1_101"}); res.BestLove != 25 || res.BeforeBestLove != 25 || len(res.RewardList) != 0 {
		t.Fatalf("failed result = %+v", res)
	}
	if st, _ := users.Stamina(u.ID); st.Now != 90 {
		t.Fatalf("stamina after a failed live = %+v", st)
	}
	if _, err := q.SetLiveSetting(u, &dto.SetLiveSettingRequest{StageID: 101, QuestLiveType: questTypeStandard, DeckID: deckID}); err != nil {
		t.Fatal(err)
	}
	score = 30
	if _, err := q.SetFinish(u, &dto.SetFinishRequest{QuestLiveID: "1_101", Score: &score}); err != nil {
		t.Fatal(err)
	}
	if res, _ := q.GetResult(u, &dto.QuestLiveIDRequest{QuestLiveID: "1_101"}); res.FirstClearFlag || !res.FirstCompleteClearFlag {
		t.Fatalf("complete result = %+v", res)
	}

	// Ten skips cost 100 stamina; 80 is left.
	if _, err := q.SkipQuest(u, &dto.SkipQuestRequest{QuestLiveType: questTypeStandard, StageID: 101, SkipCount: 10}); !errors.Is(err, ErrBadRequest) {
		t.Fatalf("skip without stamina: %v", err)
	}
	skip, err := q.SkipQuest(u, &dto.SkipQuestRequest{QuestLiveType: questTypeStandard, StageID: 101, SkipCount: 3})
	if err != nil {
		t.Fatal(err)
	}
	total := int64(0)
	for _, r := range skip.TotalSkipRewardList {
		total += r.ItemNum
	}
	if len(skip.SkipRewardList) != 3 || total != 6 || skip.AddStylePoint != 3000 || skip.UserStamina.StaminaNow != 50 {
		t.Fatalf("skip = %+v", skip)
	}
	if n, _ := itemCount(users, u, stylePointItemID); n != 5000 {
		t.Fatalf("style points = %d", n)
	}
	if stages, _ := users.QuestStages(u.ID, questTypeStandard); stages[101].PlayCount != 6 || stages[101].ClearStatus != 3 {
		t.Fatalf("record = %+v", stages[101])
	}

	// Retire drops the live.
	if _, err := q.SetLiveSetting(u, &dto.SetLiveSettingRequest{StageID: 101, QuestLiveType: questTypeStandard, RentalDeckID: 10}); err != nil {
		t.Fatal(err)
	}
	if _, err := q.SetRetire(u, &dto.SetRetireRequest{QuestLiveID: "1_101"}); err != nil {
		t.Fatal(err)
	}
	if _, err := q.GetLiveInfo(u, &dto.QuestLiveIDRequest{QuestLiveID: "1_101"}); !errors.Is(err, ErrBadRequest) {
		t.Fatal(err)
	}
}

func TestStaminaRecovery(t *testing.T) {
	q, users, u, _ := questTest(t)
	now := time.Now()
	setStamina := func(n int64, at time.Time) {
		t.Helper()
		if err := users.FinishQuest(u.ID, nil, userdata.QuestStage{QuestType: questTypeStandard, StageID: 101}, userdata.QuestCost{Stamina: &userdata.Stamina{Now: n, UpdatedAt: at}}, nil); err != nil {
			t.Fatal(err)
		}
	}
	if st, err := currentStamina(users, u, now); err != nil || st.Now != staminaBase || st.Max != staminaBase {
		t.Fatalf("new player = %+v, %v", st, err)
	} else if rt := staminaDTO(st).StaminaRecoveryTime; rt == nil || !rt.Equal(u.CreatedAt) {
		t.Fatalf("new player stamina_recovery_time = %v, want creation time %v", rt, u.CreatedAt)
	}

	// 1 every 6 minutes: 61 minutes after 5 is 15, counting on from the
	// tenth point.
	at := now.Add(-61 * time.Minute)
	setStamina(5, at)
	if st, _ := currentStamina(users, u, now); st.Now != 15 || !st.UpdatedAt.Equal(at.Truncate(time.Millisecond).Add(60*time.Minute)) {
		t.Fatalf("after an hour = %+v", st)
	}
	setStamina(95, now.Add(-2*time.Hour))
	if st, _ := currentStamina(users, u, now); st.Now != 100 {
		t.Fatalf("recovery past the max = %+v", st)
	}
	// プレイPt.上限アップ raises the max.
	if err := users.AddItem(u.ID, &userdata.Item{ID: "up", ItemID: staminaMaxUpItemID, Num: 3}); err != nil {
		t.Fatal(err)
	}
	if st, _ := currentStamina(users, u, now); st.Now != 103 || st.Max != 103 {
		t.Fatalf("raised max = %+v", st)
	}

	// Too little stamina for a live.
	setStamina(5, now)
	if _, err := q.SetLiveSetting(u, &dto.SetLiveSettingRequest{StageID: 101, QuestLiveType: questTypeStandard, RentalDeckID: 10}); !errors.Is(err, ErrBadRequest) {
		t.Fatalf("live without stamina: %v", err)
	}

	// SIsCa: 3 x 50 + 75, each +100.
	if err := users.FinishQuest(u.ID, nil, userdata.QuestStage{QuestType: questTypeStandard, StageID: 101}, userdata.QuestCost{}, &userdata.Grant{JewelFree: 290}); err != nil {
		t.Fatal(err)
	}
	four := int64(4)
	r, err := q.RecoveryStamina(u, &dto.RecoveryStaminaRequest{UseRecoveryType: useRecoveryJewel, RecoveryCount: &four})
	if err != nil || r.UserStamina.StaminaNow != 405 {
		t.Fatal(r, err)
	}
	if fresh, _ := users.UserByPlayerID(u.PlayerID); fresh.JewelFree != 65 {
		t.Fatalf("SIsCa left = %d", fresh.JewelFree)
	}
	// The fifth costs 75.
	if _, err := q.RecoveryStamina(u, &dto.RecoveryStaminaRequest{UseRecoveryType: useRecoveryJewel}); !errors.Is(err, ErrBadRequest) {
		t.Fatalf("recovery without SIsCa: %v", err)
	}
	info, _ := NewOutQuestLiveService(q.store, users).GetStaminaRecoveryInfo(u)
	if info.JewelStRecoveryCount != 4 || info.UserStamina.StaminaNow != 405 {
		t.Fatalf("recovery info = %+v", info)
	}
	thirtySeven := int64(37)
	if _, err := q.RecoveryStamina(u, &dto.RecoveryStaminaRequest{UseRecoveryType: useRecoveryJewel, RecoveryCount: &thirtySeven}); !errors.Is(err, ErrBadRequest) {
		t.Fatalf("41 recoveries: %v", err)
	}

	// Tickets, up to 999.
	if err := users.AddItem(u.ID, &userdata.Item{ID: "t", ItemID: 3001002, Num: 7}); err != nil {
		t.Fatal(err)
	}
	if info, _ = NewOutQuestLiveService(q.store, users).GetStaminaRecoveryInfo(u); len(info.ItemList) != 2 || info.ItemList[0].ItemNum != 7 ||
		info.ItemList[1] != (dto.OutQuestLiveStaminaRecoveryItem{ItemID: dailyTicketItemID, ItemNum: dailyTicketMax}) {
		t.Fatalf("recovery items = %+v", info.ItemList)
	}
	r, err = q.RecoveryStamina(u, &dto.RecoveryStaminaRequest{UseRecoveryType: useRecoveryItem, UseItemList: []dto.StaminaRecoveryItem{{ItemID: 3001002, ItemNum: 7}}})
	if err != nil || r.UserStamina.StaminaNow != staminaLimit {
		t.Fatal(r, err)
	}
	if n, _ := itemCount(users, u, 3001002); n != 0 {
		t.Fatalf("tickets left = %d", n)
	}
	if _, err := q.RecoveryStamina(u, &dto.RecoveryStaminaRequest{UseRecoveryType: useRecoveryItem, UseItemList: []dto.StaminaRecoveryItem{{ItemID: 3001002, ItemNum: 1}}}); !errors.Is(err, ErrBadRequest) {
		t.Fatalf("recovery at 999: %v", err)
	}
}

// TestStaminaDTORecoveryTime checks stamina_recovery_time against the
// official one: a live finished at 15:39:37 spending 10 of a full 100 sent
// 90 with 16:39:37, and stamina over the max is sent with null.
func TestStaminaDTORecoveryTime(t *testing.T) {
	finish := time.Date(2026, 6, 22, 15, 39, 37, 947235697, time.UTC)
	full := staminaState{Stamina: userdata.Stamina{Now: 100, UpdatedAt: finish.Add(-time.Hour)}, Max: 100}
	got := staminaDTO(staminaState{Stamina: full.spent(10, finish), Max: 100})
	if want := finish.Add(time.Hour); got.StaminaNow != 90 || got.StaminaRecoveryTime == nil || !got.StaminaRecoveryTime.Equal(want) {
		t.Fatalf("after a live = %+v, want 90 full at %v", got, want)
	}
	if got := staminaDTO(full); got.StaminaRecoveryTime == nil || !got.StaminaRecoveryTime.Equal(full.UpdatedAt) {
		t.Fatalf("full = %+v", got)
	}
	over := staminaState{Stamina: userdata.Stamina{Now: 313, UpdatedAt: finish}, Max: 100}
	if got := staminaDTO(over); got.StaminaRecoveryTime != nil {
		t.Fatalf("over the max = %+v, want null", got)
	}
}
