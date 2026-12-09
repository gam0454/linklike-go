package service

import (
	"slices"
	"time"

	"link-like-lovelive/internal/dto"
	"link-like-lovelive/internal/enums"
	"link-like-lovelive/internal/gamedata"
	"link-like-lovelive/internal/userdata"
)

// loveCorrectionPerMastery is a character's love correction for each
// level of its music mastery bonus (the official get_music_select and
// card lists: love_correction_value is always 5 × music_mastery_bonus).
const loveCorrectionPerMastery = 5

// characterMastery is a character's music mastery: the mastery levels of
// the learned musics it is the center of, added up, and the level of each
// mastery bonus (the mastery skills those musics' levels reached, counted
// by skill).
type characterMastery struct {
	Bonus   int64
	Bonuses map[enums.MusicMasteryBonusId]int64
}

// musicLearned tells whether u has music m: those released from the start
// always, those learned with Music Pt. once learned.
func musicLearned(m *gamedata.MusicsRecord, saved map[int]*userdata.RhythmGameMusic) bool {
	if m.ReleaseConditionType == musicReleaseFromStart {
		return true
	}
	rec := saved[m.ID]
	return rec != nil && rec.Learned
}

// musicLevel is the mastery level and experience of music musicID in
// saved (level 1 without a record).
func musicLevel(saved map[int]*userdata.RhythmGameMusic, musicID int) (int, int64) {
	if rec := saved[musicID]; rec != nil {
		return max(rec.MasteryLevel, 1), rec.MasteryExp
	}
	return 1, 0
}

// characterMasteries is every character's music mastery from the musics
// with a learning live series open at now.
func characterMasteries(store *gamedata.Store, saved map[int]*userdata.RhythmGameMusic, now time.Time) map[int]characterMastery {
	out := map[int]characterMastery{}
	if store.LearningSeries == nil || store.Musics == nil {
		return out
	}
	for _, se := range store.LearningSeries.Values() {
		if now.Before(se.StartTime) || !now.Before(se.EndTime) {
			continue
		}
		m, ok := store.Musics.Get(se.MusicsID)
		if !ok || !musicLearned(m, saved) {
			continue
		}
		level, _ := musicLevel(saved, m.ID)
		c := out[m.CenterCharacterID]
		c.Bonus += int64(level)
		for _, l := range store.MusicMasteryLevels[m.ID] {
			if l.Level <= level {
				if c.Bonuses == nil {
					c.Bonuses = map[enums.MusicMasteryBonusId]int64{}
				}
				c.Bonuses[enums.MusicMasteryBonusId(l.MusicMasterySkillsID)]++
			}
		}
		out[m.CenterCharacterID] = c
	}
	return out
}

// userCharacterMasteries is every character's music mastery for u.
func userCharacterMasteries(store *gamedata.Store, users userdata.Store, u *userdata.User, now time.Time) (map[int]characterMastery, error) {
	saved, err := users.RhythmGameMusics(u.ID)
	if err != nil {
		return nil, err
	}
	return characterMasteries(store, saved, now), nil
}

// characterBonus is a character's live bonuses for u: its music mastery
// and season fan level.
func characterBonus(characterID int, fan CharacterFan) dto.CharacterBonus {
	out := dto.CharacterBonus{
		CharacterID:           characterID,
		MusicMasteryBonus:     fan.Mastery.Bonus,
		LoveCorrectionValue:   fan.Mastery.Bonus * loveCorrectionPerMastery,
		MusicMasteryBonusList: []dto.MusicMasteryBonus{},
		SeasonFanLevel:        int64(fan.SeasonLevel),
	}
	for id, level := range fan.Mastery.Bonuses {
		out.MusicMasteryBonusList = append(out.MusicMasteryBonusList, dto.MusicMasteryBonus{BonusID: id, Level: level})
	}
	slices.SortFunc(out.MusicMasteryBonusList, func(a, b dto.MusicMasteryBonus) int { return int(a.BonusID) - int(b.BonusID) })
	return out
}
