package service

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"time"

	"link-like-lovelive/internal/dto"
	"link-like-lovelive/internal/enums"
	"link-like-lovelive/internal/gamedata"
	"link-like-lovelive/internal/userdata"
)

const (
	questTypeLearning = 3

	// Release condition types of learninglivereleaseconditions.tsv (type 4:
	// the music of ConditionsValue is learned with Music Pt.).
	learningReleaseAlways       = 0
	learningReleaseStageClear   = 1
	learningReleaseMusicLearned = 4

	// learningExRank is the first EX stage's rank: the EX stages (page 2 of
	// the music's stages) open at the series' ExReleaseConditionsLevel.
	learningExRank = 5

	// campaignTargetLearning is campaign.tsv's target_contents of the
	// learning lives (whose campaigns say ラーニングライブ).
	campaignTargetLearning = 104
)

// learningState is what u's learning lives depend on: u's musics (learned,
// mastery) and u's learning stage records.
type learningState struct {
	musics map[int]*userdata.RhythmGameMusic
	stages map[int]userdata.QuestStage
}

func (s *QuestService) learningState(u *userdata.User) (*learningState, error) {
	musics, err := s.users.RhythmGameMusics(u.ID)
	if err != nil {
		return nil, err
	}
	stages, err := s.users.QuestStages(u.ID, questTypeLearning)
	if err != nil {
		return nil, err
	}
	return &learningState{musics: musics, stages: stages}, nil
}

// learned tells whether u has music musicID.
func (s *QuestService) learned(ls *learningState, musicID int) bool {
	m, ok := s.store.Musics.Get(musicID)
	return ok && musicLearned(m, ls.musics)
}

func isExStage(st *gamedata.MusicLearningQuestStagesRecord) bool {
	return st.QuestRank >= learningExRank
}

// learningSeriesOpen tells whether learning series se runs at now.
func learningSeriesOpen(se *gamedata.MusicLearningQuestSeriesRecord, now time.Time) bool {
	return !now.Before(se.StartTime) && now.Before(se.EndTime)
}

// learningStageOpen tells whether u can play learning stage st at now:
// its series and itself run, each of its release conditions running now
// is met, and an EX stage's music has reached the series' EX level.
func (s *QuestService) learningStageOpen(ls *learningState, st *gamedata.MusicLearningQuestStagesRecord, now time.Time) bool {
	se, ok := s.store.LearningSeries.Get(st.LearningLiveSeriesID)
	if !ok || !learningSeriesOpen(se, now) || now.Before(st.StartTime) || !now.Before(st.EndTime) {
		return false
	}
	if isExStage(st) {
		if level, _ := musicLevel(ls.musics, se.MusicsID); level < se.ExReleaseConditionsLevel {
			return false
		}
	}
	for _, c := range s.store.LearningReleaseConditions[st.ID] {
		if now.Before(c.StartTime) || !now.Before(c.EndTime) {
			continue
		}
		switch c.ConditionsType {
		case learningReleaseAlways:
		case learningReleaseStageClear:
			if ls.stages[c.ConditionsValue].ClearStatus == 0 {
				return false
			}
		case learningReleaseMusicLearned:
			if !s.learned(ls, c.ConditionsValue) {
				return false
			}
		default:
			return false
		}
	}
	return true
}

// learningExpRate is the learning lives' experience rate in percent at
// now: the highest running 習得度 campaign's, else 100.
func (s *QuestService) learningExpRate(now time.Time) int {
	rate := 100
	for _, c := range s.store.ActiveCampaigns(int(enums.CampaignTypeLearningLiveExpUp), campaignTargetLearning, now) {
		rate = max(rate, c.EffectValue)
	}
	return rate
}

// learningGain is the mastery experience a clear of st gains at now. The
// campaigns raise the normal stages' only (in the official
// get_music_select during a 3× campaign, the EX stages showed their own
// gain_music_exp).
func (s *QuestService) learningGain(st *gamedata.MusicLearningQuestStagesRecord, now time.Time) int {
	if isExStage(st) {
		return st.GainMusicExp
	}
	return st.GainMusicExp * s.learningExpRate(now) / 100
}

// learningListInfo is music series se's entry for u.
func (s *QuestService) learningListInfo(ls *learningState, se *gamedata.MusicLearningQuestSeriesRecord, now time.Time) dto.MusicLearningListInfo {
	learned := s.learned(ls, se.MusicsID)
	level, exp := musicLevel(ls.musics, se.MusicsID)
	out := dto.MusicLearningListInfo{
		LearningLiveSeriesID: se.ID,
		MusicID:              se.MusicsID,
		EarnedMusicExp:       int(exp),
		IsMastery:            learned,
		StageList:            []dto.MusicLearningStage{},
	}
	if learned {
		out.MusicExpLevel = level
	}
	for _, st := range s.store.LearningSeriesStages(se.ID) {
		page := 1
		if isExStage(st) {
			page = 2
		}
		out.StageList = append(out.StageList, dto.MusicLearningStage{
			LearningLiveStagesID: st.ID,
			QuestRank:            st.QuestRank,
			QuestLevel:           st.QuestLevel,
			IsLock:               !s.learningStageOpen(ls, st, now),
			IsClear:              ls.stages[st.ID].ClearStatus > 0,
			GainMusicExp:         s.learningGain(st, now),
			Page:                 page,
		})
	}
	return out
}

// GetMusicSelect lists the musics' learning lives, u's Music Pt., the
// music of u's last learning live and every character's bonuses.
func (s *QuestService) GetMusicSelect(u *userdata.User) (dto.GetMusicSelectResponse, error) {
	now := time.Now()
	out := dto.GetMusicSelectResponse{MusicList: []dto.MusicLearningListInfo{}, CharacterBonusList: []dto.CharacterBonus{}}
	ls, err := s.learningState(u)
	if err != nil {
		return out, err
	}
	if s.store.LearningSeries != nil {
		// As the official server: by start time, then id.
		series := slices.Clone(s.store.LearningSeries.Values())
		slices.SortStableFunc(series, func(a, b *gamedata.MusicLearningQuestSeriesRecord) int {
			if c := a.StartTime.Compare(b.StartTime); c != 0 {
				return c
			}
			return a.ID - b.ID
		})
		for _, se := range series {
			if learningSeriesOpen(se, now) {
				out.MusicList = append(out.MusicList, s.learningListInfo(ls, se, now))
			}
		}
	}
	if out.MusicPoint, err = itemCount(s.users, u, musicPtItemID); err != nil {
		return out, err
	}
	live, err := s.users.QuestLive(u.ID)
	if err != nil && !errors.Is(err, userdata.ErrNotFound) {
		return out, err
	}
	if live != nil && live.QuestType == questTypeLearning {
		out.LatestMusicID = live.MusicID
	}
	fans, _, err := s.fan.Levels(u)
	if err != nil {
		return out, err
	}
	mastery := characterMasteries(s.store, ls.musics, now)
	for _, c := range s.store.Characters.Values() {
		fan, ok := fans[c.ID]
		if !ok {
			fan = CharacterFan{Mastery: mastery[c.ID]}
		}
		out.CharacterBonusList = append(out.CharacterBonusList, characterBonus(c.ID, fan))
	}
	return out, nil
}

// learningSeriesOf is the learning series of music musicID open at now.
func (s *QuestService) learningSeriesOf(musicID int, now time.Time) (*gamedata.MusicLearningQuestSeriesRecord, bool) {
	if s.store.LearningSeries == nil {
		return nil, false
	}
	for _, se := range s.store.LearningSeries.Values() {
		if se.MusicsID == musicID && learningSeriesOpen(se, now) {
			return se, true
		}
	}
	return nil, false
}

// SetLearningMusic learns a music with Music Pt. (as rhythm_game/set_music):
// the music must be one learned that way, with a learning series, and not
// learned yet. The response has its learning lives and u's Music Pt. left.
func (s *QuestService) SetLearningMusic(u *userdata.User, req *dto.MusicLearningSetMusicRequest) (dto.MusicLearningSetMusicResponse, error) {
	now := time.Now()
	m, ok := s.store.Musics.Get(req.MusicID)
	if !ok || m.ReleaseConditionType != musicReleaseMusicPt {
		return dto.MusicLearningSetMusicResponse{}, fmt.Errorf("music %d is not learned with Music Pt.: %w", req.MusicID, ErrBadRequest)
	}
	se, ok := s.learningSeriesOf(m.ID, now)
	if !ok {
		return dto.MusicLearningSetMusicResponse{}, fmt.Errorf("music %d has no learning lives: %w", m.ID, ErrBadRequest)
	}
	err := s.users.LearnMusic(u.ID, m.ID, musicPtItemID, int64(m.ReleaseConditionDetail))
	if errors.Is(err, userdata.ErrNotEnough) {
		return dto.MusicLearningSetMusicResponse{}, fmt.Errorf("%v: %w", err, ErrBadRequest)
	}
	if err != nil {
		return dto.MusicLearningSetMusicResponse{}, err
	}
	if err := countMission(s.store, s.users, u, enums.MissionConditionMusicReleaseCount); err != nil {
		return dto.MusicLearningSetMusicResponse{}, err
	}
	ls, err := s.learningState(u)
	if err != nil {
		return dto.MusicLearningSetMusicResponse{}, err
	}
	out := dto.MusicLearningSetMusicResponse{MusicInfo: s.learningListInfo(ls, se, now)}
	out.MusicPoint, err = itemCount(s.users, u, musicPtItemID)
	return out, err
}

// learningQuestStage is learning stage stageID as a questStage.
func (s *QuestService) learningQuestStage(stageID int) (*questStage, error) {
	if s.store.LearningStages != nil {
		if st, ok := s.store.LearningStages.Get(stageID); ok {
			return &questStage{
				Type: questTypeLearning, ID: st.ID, UseType: st.UseType, UseItem: st.UseItem, UseNum: st.UseNum,
				MusicsType: st.QuestMusicsType, MusicsDetail: st.QuestMusicsDetail,
				Scores: []int64{st.Score1}, GainStylePoint: st.GainStylePoint, learning: st,
			}, nil
		}
	}
	return nil, fmt.Errorf("no learning stage %d: %w", stageID, ErrBadRequest)
}

// learningMusic is the mastery of the music of learning stage st: before
// and after gaining exp experience (the experience stops at the highest
// level's).
type learningMusic struct {
	musicID                   int
	levelBefore, levelAfter   int
	expBefore, expAfter       int64
	exLevel                   int
	learned                   bool
	maxExp                    int64
	exOpenedBefore, exOpenNow bool
}

func (s *QuestService) learningMusicGain(ls *learningState, st *gamedata.MusicLearningQuestStagesRecord, exp int64) learningMusic {
	se, _ := s.store.LearningSeries.Get(st.LearningLiveSeriesID)
	r := learningMusic{musicID: st.QuestMusicsDetail}
	if se != nil {
		r.musicID, r.exLevel = se.MusicsID, se.ExReleaseConditionsLevel
	}
	r.learned = s.learned(ls, r.musicID)
	r.levelBefore, r.expBefore = musicLevel(ls.musics, r.musicID)
	for _, l := range s.store.MusicLevels {
		r.maxExp = max(r.maxExp, l.TotalExp)
	}
	r.expAfter = r.expBefore + exp
	if len(s.store.MusicLevels) > 0 {
		r.expAfter = min(r.expAfter, max(r.maxExp, r.expBefore))
	}
	r.levelAfter = max(s.store.MusicMasteryLevel(r.expAfter), r.levelBefore)
	r.exOpenedBefore = r.levelBefore >= r.exLevel
	r.exOpenNow = r.levelAfter >= r.exLevel
	return r
}

// grant adds the music's new mastery to g when it gained any.
func (r learningMusic) grant(g *userdata.Grant) {
	if r.expAfter != r.expBefore || r.levelAfter != r.levelBefore {
		g.MusicMastery = append(g.MusicMastery, userdata.MusicMastery{MusicID: r.musicID, Level: r.levelAfter, Exp: r.expAfter})
	}
}

// learningResult is the get_result of a learning live of st with love: a
// clear gains the stage's mastery experience (added to g with its style
// points).
func (s *QuestService) learningResult(u *userdata.User, live *userdata.QuestLive, st *questStage, before, rec userdata.QuestStage, love int64, playReport string, g *userdata.Grant) (dto.MusicLearningGetResultResponse, error) {
	now := time.Now()
	ls, err := s.learningState(u)
	if err != nil {
		return dto.MusicLearningGetResultResponse{}, err
	}
	cleared := st.stars(love) > 0
	var gain int64
	if cleared {
		gain = int64(s.learningGain(st.learning, now))
	}
	r := s.learningMusicGain(ls, st.learning, gain)
	out := dto.MusicLearningGetResultResponse{
		StageID:                           st.ID,
		QuestLiveType:                     questTypeLearning,
		IsClear:                           cleared,
		IsMastery:                         r.learned,
		ResultLove:                        love,
		BestLove:                          rec.BestLove,
		BeforeBestLove:                    before.BestLove,
		MusicID:                           live.MusicID,
		PlayReport:                        playReport,
		MastaryLevelBefore:                r.levelBefore,
		MastaryLevelAfter:                 r.levelAfter,
		MastaryLevelExperience:            int(r.expAfter - r.expBefore),
		MastaryLevelTotalExperienceBefore: int(r.expBefore),
		BeforeEarnedMusicExp:              int(r.expBefore),
		EarnedMusicExp:                    int(r.expAfter),
		FirstClearFlag:                    cleared && before.ClearStatus == 0,
		IsExStageOpen:                     !r.exOpenedBefore && r.exOpenNow,
	}
	if cleared {
		out.StylePoint = st.GainStylePoint
		s.grantDrops(g, nil, st.GainStylePoint, fmt.Sprintf("learning stage %d", st.ID))
		r.grant(g)
	}
	return out, nil
}

// GetLearningResult is the result of u's finished learning live.
func (s *QuestService) GetLearningResult(u *userdata.User, req *dto.MusicLearningGetResultRequest) (dto.MusicLearningGetResultResponse, error) {
	live, err := s.finishedLive(u, req.QuestLiveID)
	if err != nil {
		return dto.MusicLearningGetResultResponse{}, err
	}
	if live.QuestType != questTypeLearning {
		return dto.MusicLearningGetResultResponse{}, fmt.Errorf("quest live %q is not a learning live: %w", live.ID, ErrBadRequest)
	}
	var out dto.MusicLearningGetResultResponse
	if err := json.Unmarshal([]byte(live.Result), &out); err != nil {
		return dto.MusicLearningGetResultResponse{}, err
	}
	return out, nil
}

// musicMasteryOf is the mastery level and experience of u's music musicID.
func (s *QuestService) musicMasteryOf(u *userdata.User, musicID int) (int, int64, error) {
	saved, err := s.users.RhythmGameMusics(u.ID)
	if err != nil {
		return 0, 0, err
	}
	level, exp := musicLevel(saved, musicID)
	return level, exp, nil
}

// learningSkipAllowed is musiclearningqueststages.tsv's skip_restricted_type
// of the stages that can be skipped (the EX stages have 1).
const learningSkipAllowed = 0

// skipMastery fills the mastery of a skip of st n times into out: a
// learning stage's music gains n clears' experience (added to g); other
// stages' music keeps its level.
func (s *QuestService) skipMastery(u *userdata.User, st *questStage, n int64, now time.Time, out *dto.SkipQuestResponse, g *userdata.Grant) error {
	if st.Type != questTypeLearning {
		musicID := 0 // a stage of many musics: level 1
		if st.MusicsType == questMusicsThemeNoLearning || st.MusicsType == questMusicsThemeRequiredLearning {
			musicID = st.MusicsDetail
		}
		level, exp, err := s.musicMasteryOf(u, musicID)
		if err != nil {
			return err
		}
		out.MasteryLevelBefore, out.MasteryLevelAfter, out.MasteryLevelTotalExperienceBefore = int64(level), int64(level), exp
		out.BeforeEarnedMusicExp, out.EarnedMusicExp = exp, exp
		return nil
	}
	ls, err := s.learningState(u)
	if err != nil {
		return err
	}
	r := s.learningMusicGain(ls, st.learning, int64(s.learningGain(st.learning, now))*n)
	out.MasteryLevelBefore, out.MasteryLevelAfter = int64(r.levelBefore), int64(r.levelAfter)
	out.MasteryLevelExperience = r.expAfter - r.expBefore
	out.MasteryLevelTotalExperienceBefore = r.expBefore
	out.BeforeEarnedMusicExp, out.EarnedMusicExp = r.expBefore, r.expAfter
	out.AppliedCampaignTypes = s.appliedCampaigns(st, true, now)
	r.grant(g)
	return nil
}
