package service

import (
	"strings"
	"time"

	"link-like-lovelive/internal/gamedata"
	"link-like-lovelive/internal/userdata"
)

// Sticker requirement types (stickers.tsv requirement_type) whose progress
// this server counts; the others (serial codes, present box only) stay at 0
// until owned.
const (
	stickerReqLoginCount   = 1
	stickerReqMissionCount = 3
	stickerReqLimitBreak   = 5 // requirement_value is a card series
	stickerReqMusicMastery = 7 // requirement_value is a music
	stickerReqSkillLevelUp = 9 // the sticker's character's special appeal and skill level-ups
	stickerReqSerial       = 0 // requirement_value is a serial code
)

// stickerRequirementNum is what a sticker's requirement counts to: 1 when
// its value names what to reach (a serial, card series or music), else
// the value.
func stickerRequirementNum(st *gamedata.StickersRecord) int64 {
	switch st.RequirementType {
	case stickerReqSerial, stickerReqLimitBreak, stickerReqMusicMastery:
		return 1
	}
	return int64(st.RequirementValue)
}

// grantEarnedStickers gives u every sticker whose requirement this server
// counts, is met by progress and can be earned at now (within its
// available period) that u does not own yet.
func grantEarnedStickers(store *gamedata.Store, users userdata.Store, u *userdata.User, progress func(*gamedata.StickersRecord) int64, now time.Time) error {
	if store.Stickers == nil {
		return nil
	}
	owned, err := users.Stickers(u.ID)
	if err != nil {
		return err
	}
	for _, st := range store.Stickers.Values() {
		switch st.RequirementType {
		case stickerReqLoginCount, stickerReqMissionCount, stickerReqLimitBreak, stickerReqMusicMastery, stickerReqSkillLevelUp:
		default:
			continue
		}
		if _, ok := owned[st.ID]; ok || now.Before(st.AvailableStartTime) || !now.Before(st.AvailableEndTime) {
			continue
		}
		if progress(st) >= stickerRequirementNum(st) {
			if err := users.AddSticker(u.ID, st.ID); err != nil {
				return err
			}
		}
	}
	return nil
}

// awardStickers gives u the stickers u has earned by now.
func awardStickers(store *gamedata.Store, users userdata.Store, u *userdata.User, now time.Time) error {
	progress, err := stickerProgressOf(store, users, u)
	if err != nil {
		return err
	}
	return grantEarnedStickers(store, users, u, progress, now)
}

// stickerProgressOf returns how far u is toward a sticker's requirement.
func stickerProgressOf(store *gamedata.Store, users userdata.Store, u *userdata.User) (func(*gamedata.StickersRecord) int64, error) {
	missions, err := users.Missions(u.ID)
	if err != nil {
		return nil, err
	}
	var cleared int64
	for _, m := range missions {
		if m.Received {
			cleared++
		}
	}
	cards, err := users.Cards(u.ID)
	if err != nil {
		return nil, err
	}
	limitBreaks := map[int]int{} // card series -> most limit breaks
	// Character -> special appeal and skill level-ups so far: levels never
	// go down and start at 1, so the levels above 1 are the level-ups.
	skillLevelUps := map[int]int64{}
	for _, c := range cards {
		if card := store.CardData(c.CardDatasID); card != nil {
			limitBreaks[card.CardSeriesID] = max(limitBreaks[card.CardSeriesID], c.LimitBreakTimes)
			skillLevelUps[card.CharactersID] += int64(cardSkillLevel(c, cardSkillSpecialAppeal)-1) + int64(cardSkillLevel(c, cardSkillSkill)-1)
		}
	}
	musics, err := users.RhythmGameMusics(u.ID)
	if err != nil {
		return nil, err
	}
	loginDays, err := users.LoginDays(u.ID)
	if err != nil {
		return nil, err
	}
	return func(st *gamedata.StickersRecord) int64 {
		switch st.RequirementType {
		case stickerReqLoginCount:
			return int64(loginDays)
		case stickerReqMissionCount:
			return cleared
		case stickerReqLimitBreak:
			need := cardMaxLimitBreakTimes
			if strings.HasPrefix(st.RequirementDetail, "1_") {
				need = 1
			}
			if limitBreaks[st.RequirementValue] >= need {
				return 1
			}
		case stickerReqSkillLevelUp:
			return skillLevelUps[st.CharactersID]
		case stickerReqMusicMastery:
			levels := store.MusicMasteryLevels[st.RequirementValue]
			if m := musics[st.RequirementValue]; m != nil && len(levels) > 0 && m.MasteryLevel >= levels[len(levels)-1].Level {
				return 1
			}
		}
		return 0
	}, nil
}
