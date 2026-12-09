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

// Music 7 (from the start, center 1022) has stages 71 (rank 1), 72 (rank
// 2, after 71) and 75 (EX, at mastery level 2); music 9 (learned with one
// Music Pt.) has stage 91, open once it is learned.
func learningTest(t *testing.T) (*QuestService, userdata.Store, *userdata.User, string) {
	t.Helper()
	q, users, u, deckID := questTest(t)
	store := q.store
	past, end := time.Now().Add(-time.Hour), time.Now().AddDate(10, 0, 0)
	store.Musics.Put(9, &gamedata.MusicsRecord{ID: 9, CenterCharacterID: 1021, ReleaseConditionType: musicReleaseMusicPt, ReleaseConditionDetail: 1, StartTime: past})
	store.MusicLevels = []gamedata.MusicLevelsRecord{{Level: 2, Exp: 400, TotalExp: 400}, {Level: 3, Exp: 610, TotalExp: 1010}}
	store.LearningSeries = gamedata.NewOrderedMap[int, *gamedata.MusicLearningQuestSeriesRecord]()
	store.LearningSeries.Put(9, &gamedata.MusicLearningQuestSeriesRecord{ID: 9, MusicsID: 9, StartTime: past, EndTime: end, ExReleaseConditionsLevel: 2})
	store.LearningSeries.Put(7, &gamedata.MusicLearningQuestSeriesRecord{ID: 7, MusicsID: 7, StartTime: past.Add(-time.Hour), EndTime: end, ExReleaseConditionsLevel: 2})
	store.LearningStages = gamedata.NewOrderedMap[int, *gamedata.MusicLearningQuestStagesRecord]()
	for _, st := range []*gamedata.MusicLearningQuestStagesRecord{
		{ID: 71, LearningLiveSeriesID: 7, QuestRank: 1, QuestLevel: 10, UseType: stageUseStamina, UseNum: 5, QuestMusicsType: questMusicsThemeNoLearning, QuestMusicsDetail: 7, Score1: 10, GainStylePoint: 200, GainMusicExp: 400},
		{ID: 72, LearningLiveSeriesID: 7, QuestRank: 2, QuestLevel: 20, UseType: stageUseStamina, UseNum: 5, QuestMusicsType: questMusicsThemeNoLearning, QuestMusicsDetail: 7, Score1: 10, GainMusicExp: 100},
		{ID: 75, LearningLiveSeriesID: 7, QuestRank: 5, QuestLevel: 80, UseType: stageUseStamina, UseNum: 100, QuestMusicsType: questMusicsThemeNoLearning, QuestMusicsDetail: 7, Score1: 10, GainMusicExp: 7200, SkipRestrictedType: 1},
		{ID: 91, LearningLiveSeriesID: 9, QuestRank: 1, QuestLevel: 10, UseType: stageUseStamina, UseNum: 5, QuestMusicsType: questMusicsThemeNoLearning, QuestMusicsDetail: 9, Score1: 10, GainMusicExp: 30},
	} {
		st.StartTime, st.EndTime = past, end
		store.LearningStages.Put(st.ID, st)
	}
	store.LearningReleaseConditions = map[int][]gamedata.LearningLiveReleaseConditionsRecord{
		71: {{ConditionsType: learningReleaseAlways, StartTime: past, EndTime: end}},
		72: {{ConditionsType: learningReleaseStageClear, ConditionsValue: 71, StartTime: past, EndTime: end}},
		75: {{ConditionsType: learningReleaseAlways, StartTime: past, EndTime: end}},
		91: {{ConditionsType: learningReleaseMusicLearned, ConditionsValue: 9, StartTime: past, EndTime: end}},
	}
	store.MusicMasteryLevels = map[int][]gamedata.MusicMasteryLevelsRecord{7: {{MusicsID: 7, Level: 2, MusicMasterySkillsID: 4}, {MusicsID: 7, Level: 3, MusicMasterySkillsID: 4}}}
	store.Items.Put(musicPtItemID, &gamedata.ItemsRecord{ID: musicPtItemID})
	return q, users, u, deckID
}

func stageLocks(info dto.MusicLearningListInfo) map[int]bool {
	out := map[int]bool{}
	for _, st := range info.StageList {
		out[st.LearningLiveStagesID] = st.IsLock
	}
	return out
}

func bonusOf(list []dto.CharacterBonus, id int) dto.CharacterBonus {
	for _, b := range list {
		if b.CharacterID == id {
			return b
		}
	}
	return dto.CharacterBonus{}
}

func TestMusicLearning(t *testing.T) {
	q, users, u, deckID := learningTest(t)
	sel, err := q.GetMusicSelect(u)
	if err != nil {
		t.Fatal(err)
	}
	// Series by start time: music 7's first.
	if len(sel.MusicList) != 2 || sel.MusicList[0].MusicID != 7 || sel.MusicList[1].MusicID != 9 {
		t.Fatalf("musics = %+v", sel.MusicList)
	}
	m7, m9 := sel.MusicList[0], sel.MusicList[1]
	if !m7.IsMastery || m7.MusicExpLevel != 1 || m9.IsMastery || m9.MusicExpLevel != 0 {
		t.Fatalf("musics = %+v", sel.MusicList)
	}
	if l := stageLocks(m7); l[71] || !l[72] || !l[75] || !stageLocks(m9)[91] {
		t.Fatalf("locks = %v %v", l, stageLocks(m9))
	}
	if m7.StageList[2].Page != 2 || m7.StageList[0].Page != 1 {
		t.Fatalf("pages = %+v", m7.StageList)
	}
	if b := bonusOf(sel.CharacterBonusList, 1022); b.MusicMasteryBonus != 1 || b.LoveCorrectionValue != 5 || len(b.MusicMasteryBonusList) != 0 {
		t.Fatalf("bonus 1022 = %+v", b)
	}
	if len(sel.CharacterBonusList) != 3 || bonusOf(sel.CharacterBonusList, 1021).MusicMasteryBonus != 0 {
		t.Fatalf("bonuses = %+v", sel.CharacterBonusList)
	}

	// A locked stage cannot be played.
	if _, err := q.SetLiveSetting(u, &dto.SetLiveSettingRequest{StageID: 72, QuestLiveType: questTypeLearning, DeckID: deckID}); !errors.Is(err, ErrBadRequest) {
		t.Fatalf("locked stage: %v", err)
	}
	info, err := q.SetLiveSetting(u, &dto.SetLiveSettingRequest{StageID: 71, QuestLiveType: questTypeLearning, DeckID: deckID})
	if err != nil {
		t.Fatal(err)
	}
	if info.MusicID != 7 || info.CharacterBonus.MusicMasteryBonus != 1 {
		t.Fatalf("info = %+v", info)
	}
	if _, err := q.SetStart(u, &dto.SetStartRequest{QuestLiveID: info.QuestLiveID}); err != nil {
		t.Fatal(err)
	}
	score := int64(15)
	fin, err := q.SetFinish(u, &dto.SetFinishRequest{QuestLiveID: info.QuestLiveID, Score: &score, PlayReport: "r"})
	if err != nil || !fin.QuestResult || len(fin.AppliedCampaignTypes) != 0 {
		t.Fatal(fin, err)
	}
	res, err := q.GetLearningResult(u, &dto.MusicLearningGetResultRequest{QuestLiveID: info.QuestLiveID})
	if err != nil {
		t.Fatal(err)
	}
	if !res.IsClear || !res.IsMastery || !res.FirstClearFlag || res.MastaryLevelBefore != 1 || res.MastaryLevelAfter != 2 ||
		res.MastaryLevelExperience != 400 || res.BeforeEarnedMusicExp != 0 || res.EarnedMusicExp != 400 || !res.IsExStageOpen ||
		res.StylePoint != 200 || res.BestLove != 15 || res.QuestLiveType != questTypeLearning {
		t.Fatalf("result = %+v", res)
	}
	if r, err := q.GetResult(u, &dto.QuestLiveIDRequest{QuestLiveID: info.QuestLiveID}); err != nil || r.MastaryLevelAfter != 2 || r.AddStylePoint != 200 {
		t.Fatalf("quest result = %+v, %v", r, err)
	}
	if n, _ := itemCount(users, u, stylePointItemID); n != 200 {
		t.Fatalf("style points = %d", n)
	}
	if st, _ := users.Stamina(u.ID); st == nil || st.Now != 95 {
		t.Fatalf("stamina = %+v", st)
	}

	sel, _ = q.GetMusicSelect(u)
	m7 = sel.MusicList[0]
	if m7.MusicExpLevel != 2 || m7.EarnedMusicExp != 400 || !m7.StageList[0].IsClear {
		t.Fatalf("music 7 = %+v", m7)
	}
	if l := stageLocks(m7); l[71] || l[72] || l[75] {
		t.Fatalf("locks after level 2 = %v", l)
	}
	b := bonusOf(sel.CharacterBonusList, 1022)
	if b.MusicMasteryBonus != 2 || b.LoveCorrectionValue != 10 ||
		len(b.MusicMasteryBonusList) != 1 || b.MusicMasteryBonusList[0] != (dto.MusicMasteryBonus{BonusID: enums.MusicMasteryBonusId(4), Level: 1}) {
		t.Fatalf("bonus 1022 = %+v", b)
	}

	// A standard live with the music reports its mastery level.
	live, err := q.SetLiveSetting(u, &dto.SetLiveSettingRequest{StageID: 101, QuestLiveType: questTypeStandard, DeckID: deckID})
	if err != nil {
		t.Fatal(err)
	}
	q.SetStart(u, &dto.SetStartRequest{QuestLiveID: live.QuestLiveID})
	if _, err := q.SetFinish(u, &dto.SetFinishRequest{QuestLiveID: live.QuestLiveID, Score: &score}); err != nil {
		t.Fatal(err)
	}
	if r, _ := q.GetResult(u, &dto.QuestLiveIDRequest{QuestLiveID: live.QuestLiveID}); r.MastaryLevelBefore != 2 || r.MastaryLevelAfter != 2 || r.MastaryLevelTotalExperienceBefore != 400 {
		t.Fatalf("standard result = %+v", r)
	}

	// Skips: twice 400 experience stops at the highest level's 1010; EX
	// stages cannot be skipped.
	skip, err := q.SkipQuest(u, &dto.SkipQuestRequest{QuestLiveType: questTypeLearning, StageID: 71, SkipCount: 2})
	if err != nil {
		t.Fatal(err)
	}
	if skip.MasteryLevelBefore != 2 || skip.MasteryLevelAfter != 3 || skip.BeforeEarnedMusicExp != 400 || skip.EarnedMusicExp != 1010 ||
		skip.MasteryLevelExperience != 610 || skip.AddStylePoint != 400 {
		t.Fatalf("skip = %+v", skip)
	}
	if _, err := q.SkipQuest(u, &dto.SkipQuestRequest{QuestLiveType: questTypeLearning, StageID: 75, SkipCount: 1}); !errors.Is(err, ErrBadRequest) {
		t.Fatalf("EX skip: %v", err)
	}

	// Learning music 9 takes one Music Pt. and opens its stage.
	if _, err := q.SetLearningMusic(u, &dto.MusicLearningSetMusicRequest{MusicID: 9}); !errors.Is(err, ErrBadRequest) {
		t.Fatalf("learn without Music Pt.: %v", err)
	}
	if _, err := q.SetLearningMusic(u, &dto.MusicLearningSetMusicRequest{MusicID: 7}); !errors.Is(err, ErrBadRequest) {
		t.Fatalf("learn a music from the start: %v", err)
	}
	if err := users.AddItem(u.ID, &userdata.Item{ID: "mp", ItemID: musicPtItemID, Num: 3}); err != nil {
		t.Fatal(err)
	}
	set, err := q.SetLearningMusic(u, &dto.MusicLearningSetMusicRequest{MusicID: 9})
	if err != nil {
		t.Fatal(err)
	}
	if set.MusicPoint != 2 || !set.MusicInfo.IsMastery || set.MusicInfo.MusicExpLevel != 1 || stageLocks(set.MusicInfo)[91] {
		t.Fatalf("set music = %+v", set)
	}
	if _, err := q.SetLearningMusic(u, &dto.MusicLearningSetMusicRequest{MusicID: 9}); !errors.Is(err, ErrBadRequest) {
		t.Fatalf("learned twice: %v", err)
	}
	sel, _ = q.GetMusicSelect(u)
	if sel.MusicPoint != 2 || bonusOf(sel.CharacterBonusList, 1021).MusicMasteryBonus != 1 {
		t.Fatalf("select = %+v", sel)
	}
}

func TestLearningCampaign(t *testing.T) {
	q, _, _, _ := learningTest(t)
	now := time.Now()
	q.store.Campaigns = []gamedata.CampaignRecord{{CampaignType: int(enums.CampaignTypeLearningLiveExpUp), TargetContents: campaignTargetLearning,
		EffectValue: 300, StartTime: now.Add(-time.Hour), EndTime: now.Add(time.Hour)}}
	normal, _ := q.store.LearningStages.Get(71)
	ex, _ := q.store.LearningStages.Get(75)
	if g := q.learningGain(normal, now); g != 1200 {
		t.Fatalf("normal gain = %d", g)
	}
	if g := q.learningGain(ex, now); g != 7200 {
		t.Fatalf("EX gain = %d", g)
	}
	if g := q.learningGain(normal, now.Add(2*time.Hour)); g != 400 {
		t.Fatalf("gain after the campaign = %d", g)
	}
}
