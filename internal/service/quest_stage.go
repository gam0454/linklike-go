package service

import (
	"fmt"
	"sort"
	"time"

	"link-like-lovelive/internal/dto"
	"link-like-lovelive/internal/gamedata"
	"link-like-lovelive/internal/userdata"
)

// Quest types (the client's QuestType) the server plays.
const (
	questTypeDaily = 2
	questTypeDream = 5
)

// A stage's use_type: what a live of it spends (use_num of it, on a
// clear).
const (
	stageUseStamina     = 1 // stamina
	stageUseItem        = 2 // use_item items (dream lives)
	stageUseDailyTicket = 3 // daily live tickets
)

// questStage is a stage of any quest type the server plays.
type questStage struct {
	Type           int
	ID             int
	UseType        int
	UseItem        int
	UseNum         int
	MusicsType     int
	MusicsDetail   int
	Scores         []int64 // love for each star
	GainStylePoint int

	standard    *gamedata.StandardQuestStagesRecord
	daily       *gamedata.DailyQuestStagesRecord
	dream       *gamedata.DreamQuestStagesRecord
	learning    *gamedata.MusicLearningQuestStagesRecord
	grandPrix   *gamedata.GrandPrixQuestStagesRecord
	raid        *gamedata.RaidQuestStagesRecord
	gradeSquare *gamedata.GradeQuestSquareDatasRecord
	gradeStage  *gamedata.GradeQuestStagesRecord
}

// questStage is stage stageID of questType; ErrBadRequest if there is none.
func (s *QuestService) questStage(questType int, stageID int) (*questStage, error) {
	switch questType {
	case questTypeStandard:
		if s.store.StandardStages != nil {
			if st, ok := s.store.StandardStages.Get(stageID); ok {
				return &questStage{
					Type: questType, ID: st.ID, UseType: st.UseType, UseItem: st.UseItem, UseNum: st.UseNum,
					MusicsType: st.QuestMusicsType, MusicsDetail: st.QuestMusicsDetail,
					Scores: []int64{st.Score1, st.Score2, st.Score3}, GainStylePoint: st.GainStylePoint, standard: st,
				}, nil
			}
		}
	case questTypeDaily:
		if s.store.DailyStages != nil {
			if st, ok := s.store.DailyStages.Get(stageID); ok {
				return &questStage{
					Type: questType, ID: st.ID, UseType: st.UseType, UseItem: st.UseItem, UseNum: st.UseNum,
					MusicsType: st.QuestMusicsType, MusicsDetail: st.QuestMusicsDetail,
					Scores: []int64{st.Score1, st.Score2, st.Score3}, GainStylePoint: st.GainStylePoint, daily: st,
				}, nil
			}
		}
	case questTypeDream:
		if s.store.DreamStages != nil {
			if st, ok := s.store.DreamStages.Get(stageID); ok {
				return &questStage{
					Type: questType, ID: st.ID, UseType: st.UseType, UseItem: st.UseItem, UseNum: st.UseNum,
					MusicsType: st.QuestMusicsType, MusicsDetail: st.QuestMusicsDetail,
					Scores: []int64{st.Score1}, dream: st,
				}, nil
			}
		}
	case questTypeGrade:
		return s.gradeQuestStage(stageID)
	case questTypeLearning:
		return s.learningQuestStage(stageID)
	case questTypeGrandPrix:
		return s.gpQuestStage(stageID)
	case questTypeRaid:
		return s.raidQuestStage(stageID)
	case questTypeGradeChallenge:
		return s.gcQuestStage(stageID)
	default:
		return nil, fmt.Errorf("quest type %d is not supported: %w", questType, ErrBadRequest)
	}
	return nil, fmt.Errorf("no stage %d of quest type %d: %w", stageID, questType, ErrBadRequest)
}

// stars is how many of the stage's scores love reaches.
func (st *questStage) stars(love int64) int {
	n := 0
	for _, need := range st.Scores {
		if love >= need {
			n++
		}
	}
	return n
}

// starMax is the most stars the stage gives.
func (st *questStage) starMax() int { return len(st.Scores) }

// musicsLearned is the musics u learned with Music Pt.
func (s *QuestService) musicsLearned(u *userdata.User) (map[int]bool, error) {
	saved, err := s.users.RhythmGameMusics(u.ID)
	if err != nil {
		return nil, err
	}
	out := map[int]bool{}
	for id, m := range saved {
		if m.Learned {
			out[id] = true
		}
	}
	return out, nil
}

// stageMusics is the musics a stage of musicsType/detail can be played
// with; those to learn with Music Pt. are enabled once learned.
func (s *QuestService) stageMusics(musicsType, detail int, learned map[int]bool, now time.Time) []dto.StageMusic {
	switch musicsType {
	case questMusicsThemeRequiredLearning, questMusicsThemeNoLearning:
		return []dto.StageMusic{{MMusicsID: detail, IsEnable: true}}
	}
	out := []dto.StageMusic{}
	if s.store.Musics == nil {
		return out
	}
	var musics []*gamedata.MusicsRecord
	for _, m := range s.store.Musics.Values() {
		if now.Before(m.StartTime) {
			continue
		}
		switch musicsType {
		case questMusicsAll:
			if detail != 0 && m.GenerationsID != detail {
				continue
			}
		case questMusicsCenter:
			if m.CenterCharacterID != detail {
				continue
			}
		case questMusicsMusicType:
			if m.MusicType != detail {
				continue
			}
		}
		musics = append(musics, m)
	}
	sort.SliceStable(musics, func(i, j int) bool { return musics[i].ID < musics[j].ID })
	for _, m := range musics {
		out = append(out, dto.StageMusic{MMusicsID: m.ID, IsEnable: m.ReleaseConditionType == musicReleaseFromStart || learned[m.ID]})
	}
	return out
}

// musicsOf is the musics stage st can be played with by u.
func (s *QuestService) musicsOf(u *userdata.User, st *questStage, now time.Time) ([]dto.StageMusic, error) {
	learned, err := s.musicsLearned(u)
	if err != nil {
		return nil, err
	}
	return s.stageMusics(st.MusicsType, st.MusicsDetail, learned, now), nil
}

// openStage is stage stageID of questType if u can play it now, with u's
// records of the stages of that type.
func (s *QuestService) openStage(u *userdata.User, questType int64, stageID int, now time.Time) (*questStage, map[int]userdata.QuestStage, error) {
	st, err := s.questStage(int(questType), stageID)
	if err != nil {
		return nil, nil, err
	}
	stages, err := s.users.QuestStages(u.ID, st.Type)
	if err != nil {
		return nil, nil, err
	}
	open := false
	switch st.Type {
	case questTypeStandard:
		open = s.stageOpen(st.standard, stages, now)
	case questTypeDaily:
		open = s.dailyStageOpen(st.daily, stages, now)
	case questTypeDream:
		ds, err := s.dreamState(u, now)
		if err != nil {
			return nil, nil, err
		}
		open = ds.playable(st.dream, now)
	case questTypeGrade:
		if open, err = s.gradeStageOpen(u, st); err != nil {
			return nil, nil, err
		}
	case questTypeLearning:
		ls, err := s.learningState(u)
		if err != nil {
			return nil, nil, err
		}
		open = s.learningStageOpen(ls, st.learning, now)
	case questTypeGrandPrix:
		if open, err = s.gpOpenStage(u, st.grandPrix, now); err != nil {
			return nil, nil, err
		}
	case questTypeRaid:
		if open, err = s.raidOpenStage(u, st.raid, now); err != nil {
			return nil, nil, err
		}
	case questTypeGradeChallenge:
		open = s.gcStageOpen(st.ID, now)
	}
	if !open {
		return nil, nil, fmt.Errorf("stage %d of quest type %d is locked: %w", stageID, questType, ErrBadRequest)
	}
	return st, stages, nil
}

// questCost is what n lives of st cost u at now: ErrBadRequest if u has
// too little. Items are checked when spent.
func (s *QuestService) questCost(u *userdata.User, st *questStage, n int64, now time.Time) (userdata.QuestCost, staminaState, error) {
	cur, err := currentStamina(s.users, u, now)
	if err != nil {
		return userdata.QuestCost{}, cur, err
	}
	need := int64(st.UseNum) * n
	var cost userdata.QuestCost
	switch st.UseType {
	case stageUseStamina:
		if cur.Now < need {
			return cost, cur, fmt.Errorf("stage %d needs %d stamina, u has %d: %w", st.ID, need, cur.Now, ErrBadRequest)
		}
		spent := cur.spent(need, now)
		cost.Stamina = &spent
		cur.Stamina = spent
	case stageUseDailyTicket:
		t, err := currentDailyTicket(s.users, u, now)
		if err != nil {
			return cost, cur, err
		}
		if t.Num < need {
			return cost, cur, fmt.Errorf("stage %d needs %d daily tickets, u has %d: %w", st.ID, need, t.Num, ErrBadRequest)
		}
		t.Num -= need
		cost.Daily = &t
	case stageUseItem:
		if need > 0 {
			cost.Items = map[int]int64{st.UseItem: need}
		}
	}
	return cost, cur, nil
}
