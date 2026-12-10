package service

import (
	"fmt"
	"slices"
	"time"

	"link-like-lovelive/internal/enums"
	"link-like-lovelive/internal/gamedata"
	"link-like-lovelive/internal/userdata"
)

// CharacterFan is a player's fan standing with one character.
type CharacterFan struct {
	MemberLevel int
	MemberExp   int64 // all-time fan points
	SeasonLevel int
	SeasonExp   int64 // fan points of the current season
	Mastery     characterMastery
}

// FanLevelService grants fan points and turns the recorded points into
// levels with the masterdata experience tables (memberfanlevels.tsv,
// seasonfanlevels.tsv). Levels themselves are never stored.
type FanLevelService struct {
	store *gamedata.Store
	users userdata.Store
}

func NewFanLevelService(store *gamedata.Store, users userdata.Store) *FanLevelService {
	return &FanLevelService{store: store, users: users}
}

// Characters returns the ids of the characters that have a fan level, in
// masterdata order.
func (s *FanLevelService) Characters() []int {
	var ids []int
	for _, c := range s.store.Characters.Values() {
		if c.IsExistFanLv == enums.IsExistFanLvTrue {
			ids = append(ids, c.ID)
		}
	}
	return ids
}

// CurrentSeasonID is the season running now (seasons.tsv), or 0.
func (s *FanLevelService) CurrentSeasonID() int {
	if se := s.store.CurrentSeason(time.Now()); se != nil {
		return se.ID
	}
	return 0
}

// Levels returns u's standing with every fan-level character for the
// current season, and that season's id.
func (s *FanLevelService) Levels(u *userdata.User) (map[int]CharacterFan, int, error) {
	seasonID := s.CurrentSeasonID()
	exp, err := s.users.FanExperience(u.ID, seasonID)
	if err != nil {
		return nil, 0, err
	}
	mastery, err := userCharacterMasteries(s.store, s.users, u, time.Now())
	if err != nil {
		return nil, 0, err
	}
	out := make(map[int]CharacterFan)
	for _, id := range s.Characters() {
		e := exp[id]
		out[id] = CharacterFan{
			MemberLevel: s.store.MemberFanLevel(e.Member),
			MemberExp:   e.Member,
			SeasonLevel: s.store.SeasonFanLevel(seasonID, e.Season),
			SeasonExp:   e.Season,
			Mastery:     mastery[id],
		}
	}
	return out, seasonID, nil
}

// TotalLevel is u's fan level: the sum of every member's fan level (the
// fan_level header, the player level of account takeovers).
func (s *FanLevelService) TotalLevel(u *userdata.User) (int, error) {
	if s.store == nil || s.store.Characters == nil {
		return 0, nil
	}
	exp, err := s.users.FanExperience(u.ID, 0)
	if err != nil {
		return 0, err
	}
	total := 0
	for _, id := range s.Characters() {
		total += s.store.MemberFanLevel(exp[id].Member)
	}
	return total, nil
}

// AddPoint grants point fan points with characterID in the current season.
// Nothing calls it yet: wire it into the APIs that earn fan points (With×MEETS,
// Fes×LIVE, new cards, evolution, limit break, point stock) as they are added.
func (s *FanLevelService) AddPoint(u *userdata.User, characterID int, earnType enums.FanLevelPointEarnType, point int64, message string) error {
	if !slices.Contains(s.Characters(), characterID) {
		return fmt.Errorf("character %d has no fan level: %w", characterID, ErrBadRequest)
	}
	if !earnType.Valid() || point <= 0 {
		return fmt.Errorf("invalid fan point grant (type %d, %d points): %w", earnType, point, ErrBadRequest)
	}
	return s.users.AddFanPoint(u.ID, &userdata.FanPoint{
		CharacterID: characterID,
		SeasonID:    s.CurrentSeasonID(),
		EarnType:    int(earnType),
		Point:       point,
		Message:     message,
	})
}

// fanOf returns fans[id], or level 1 with no experience for a character
// without a fan level (e.g. a guest character's card).
func fanOf(fans map[int]CharacterFan, id int) CharacterFan {
	if f, ok := fans[id]; ok {
		return f
	}
	return CharacterFan{MemberLevel: 1, SeasonLevel: 1}
}

// addObtainFanPoints adds to g the fan points of getting each of its cards
// for the first time (cardseries.tsv obtain_fan_lv_pt, earn type NewCard,
// with the card's name as the message) for the characters with a fan level.
func addObtainFanPoints(store *gamedata.Store, g *userdata.Grant, now time.Time) {
	if g == nil || store.CardSeries == nil {
		return
	}
	seasonID := 0
	if se := store.CurrentSeason(now); se != nil {
		seasonID = se.ID
	}
	for _, owned := range g.Cards {
		c := store.CardData(owned.CardDatasID)
		if c == nil {
			continue
		}
		se, ok := store.CardSeries.Get(c.CardSeriesID)
		if !ok || se.ObtainFanLvPt <= 0 {
			continue
		}
		ch, ok := store.Characters.Get(c.CharactersID)
		if !ok || ch.IsExistFanLv != enums.IsExistFanLvTrue {
			continue
		}
		g.FanPoints = append(g.FanPoints, userdata.FanPoint{
			CharacterID: c.CharactersID,
			SeasonID:    seasonID,
			EarnType:    int(enums.FanlevelPointEarnTypeNewCard),
			Point:       int64(se.ObtainFanLvPt),
			Message:     c.Name,
			CreatedAt:   now,
		})
	}
}
