package service

import (
	"fmt"
	"slices"
	"time"

	"link-like-lovelive/internal/dto"
	"link-like-lovelive/internal/enums"
	"link-like-lovelive/internal/gamedata"
	"link-like-lovelive/internal/userdata"
)

type RhythmGameService struct {
	store *gamedata.Store
	users userdata.Store
	fan   *FanLevelService
	rng   func(n int) int // rand.IntN when nil; tests replace it
}

func NewRhythmGameService(store *gamedata.Store, users userdata.Store, fan *FanLevelService) *RhythmGameService {
	return &RhythmGameService{store: store, users: users, fan: fan}
}

const (
	// musics.tsv release_condition_type: 0 = learned from the start
	// (初めから習得), 2 = learned with Music Pt. (rhythm_game/set_music).
	musicReleaseFromStart = 0

	autoPlayTicketMax = 10 // auto play tickets per day
)

// Home returns the rhythm game top screen from u's saved state: learned songs
// with their scores and mastery, decks, class missions, star total, member
// fan levels and today's auto play tickets.
func (s *RhythmGameService) Home(u *userdata.User) (dto.RhythmGameHomeGetResponse, error) {
	fans, _, err := s.fan.Levels(u)
	if err != nil {
		return dto.RhythmGameHomeGetResponse{}, err
	}
	decks, cardData, err := s.decks(u, fans)
	if err != nil {
		return dto.RhythmGameHomeGetResponse{}, err
	}
	musics, err := s.musicList(u)
	if err != nil {
		return dto.RhythmGameHomeGetResponse{}, err
	}
	missions, err := s.classMissions(u)
	if err != nil {
		return dto.RhythmGameHomeGetResponse{}, err
	}
	state, err := s.users.RhythmGameState(u.ID)
	if err != nil {
		return dto.RhythmGameHomeGetResponse{}, err
	}

	fanLevels := []dto.MemberFanlevelInfo{}
	for _, id := range s.fan.Characters() {
		fanLevels = append(fanLevels, dto.MemberFanlevelInfo{CharactersID: id, MemberFanlevel: fans[id].MemberLevel})
	}

	friendCards, err := followCards(s.store, s.users, s.fan, u, enums.FollowCardTypeRhythmGame)
	if err != nil {
		return dto.RhythmGameHomeGetResponse{}, err
	}
	return dto.RhythmGameHomeGetResponse{
		MusicList:                 musics,
		RhythmGameDeckList:        decks,
		CardDataList:              withoutMasteryLists(cardData),
		ClassMissionList:          missions,
		ReceivedTotalMissionOrder: state.ReceivedTotalMissionOrder,
		RhythmGameStarTotalCount:  state.StarTotalCount,
		MemberFanlevelList:        fanLevels,
		FriendCardList:            friendCards,
		AutoPlayTicketInfo:        autoPlayTicket(state, time.Now()),
	}, nil
}

// musicList lists the rhythm game songs (musicscores.tsv, masterdata order)
// u has learned: every song learned from the start, plus those u learned with
// Music Pt.
func (s *RhythmGameService) musicList(u *userdata.User) ([]dto.RhythmGameMusic, error) {
	saved, err := s.users.RhythmGameMusics(u.ID)
	if err != nil {
		return nil, err
	}
	out := []dto.RhythmGameMusic{}
	for _, sc := range s.store.MusicScores.Values() {
		rec := saved[sc.ID]
		if rec == nil || !rec.Learned {
			m, ok := s.store.Musics.Get(sc.ID)
			if !ok || m.ReleaseConditionType != musicReleaseFromStart {
				continue
			}
		}
		out = append(out, rhythmGameMusic(sc.ID, rec))
	}
	return out, nil
}

// rhythmGameMusic is a song's entry; rec is nil for a song never played.
func rhythmGameMusic(musicID int, rec *userdata.RhythmGameMusic) dto.RhythmGameMusic {
	m := dto.RhythmGameMusic{
		MusicID:                    musicID,
		MusicScores:                []dto.MusicScore{},
		HighScoreAchievementStatus: enums.RhythmGameAchievementStatusNone,
		MusicMasteryLevel:          1,
	}
	if rec == nil {
		return m
	}
	m.HighScore = rec.HighScore
	m.HighScoreAchievementStatus = enums.RhythmGameAchievementStatus(rec.HighScoreStatus)
	m.MusicMasteryLevel = int64(rec.MasteryLevel)
	for _, sc := range rec.Scores {
		m.MusicScores = append(m.MusicScores, dto.MusicScore{
			Difficulty:             enums.MusicScoreDifficulty(sc.Difficulty),
			BestCombo:              sc.BestCombo,
			ComboAchievementStatus: enums.RhythmGameAchievementStatus(sc.ComboStatus),
			ClearLamp:              enums.MusicScoreClearLamp(sc.ClearLamp),
		})
	}
	return m
}

// classMissions returns every class mission with u's progress (0 if none).
func (s *RhythmGameService) classMissions(u *userdata.User) ([]dto.RhythmGameClassMissionInfo, error) {
	saved, err := s.users.ClassMissions(u.ID)
	if err != nil {
		return nil, err
	}
	out := make([]dto.RhythmGameClassMissionInfo, 0, len(enums.AllRhythmGameConditionTypes))
	for _, t := range enums.AllRhythmGameConditionTypes {
		m := saved[int(t)]
		out = append(out, dto.RhythmGameClassMissionInfo{ConditionType: t, ProgressNum: m.Progress, ReceivedOrder: m.ReceivedOrder})
	}
	return out, nil
}

// The game day starts at 04:00 JST: daily counters such as the auto play
// tickets reset then.
var gameDayZone = time.FixedZone("JST", 9*60*60)

const gameDayStartHour = 4

// gameDay is the game day (YYYY-MM-DD) t falls on, and when the next one
// starts.
func gameDay(t time.Time) (string, time.Time) {
	shifted := t.In(gameDayZone).Add(-gameDayStartHour * time.Hour)
	next := time.Date(shifted.Year(), shifted.Month(), shifted.Day()+1, gameDayStartHour, 0, 0, 0, gameDayZone)
	return shifted.Format(time.DateOnly), next
}

// autoPlayTicket is today's auto play ticket count; tickets used on an
// earlier game day no longer count.
func autoPlayTicket(state *userdata.RhythmGameState, now time.Time) dto.RhythmGameHomeGetResponseAutoPlayTicketInfo {
	today, next := gameDay(now)
	used := 0
	if state.AutoPlayDay == today {
		used = min(state.AutoPlayUsed, autoPlayTicketMax)
	}
	return dto.RhythmGameHomeGetResponseAutoPlayTicketInfo{
		Num:           int64(autoPlayTicketMax - used),
		Max:           autoPlayTicketMax,
		NextResetTime: next,
	}
}

// decks returns u's decks with the card data of every card u owns (the
// client edits decks from this list, so it is not limited to deck members).
func (s *RhythmGameService) decks(u *userdata.User, fans map[int]CharacterFan) ([]dto.RhythmGameDeckInfo, []dto.UserCardData, error) {
	stored, err := s.users.Decks(u.ID)
	if err != nil {
		return nil, nil, err
	}
	cardData, err := ownedCardData(s.store, s.users, u, fans)
	if err != nil {
		return nil, nil, err
	}
	uids := make(map[int]string, len(cardData)) // card_datas id -> d_card_datas_id
	for _, c := range cardData {
		uids[c.CardDatasID] = c.DCardDatasID
	}

	decks := make([]dto.RhythmGameDeckInfo, 0, len(stored))
	for _, d := range stored {
		deckCards := make([]dto.RhythmGameDeckCardInfo, 0, len(d.Cards))
		for _, c := range d.Cards {
			id, ok := uids[c.CardDatasID]
			if !ok {
				return nil, nil, fmt.Errorf("deck %d slot %d: card %d is not owned", d.DeckNo, c.SlotNo, c.CardDatasID)
			}
			deckCards = append(deckCards, dto.RhythmGameDeckCardInfo{
				RhythmGameDeckCardsID: c.DeckCardID,
				DCardDatasID:          id,
				SlotNo:                c.SlotNo,
			})
		}
		decks = append(decks, dto.RhythmGameDeckInfo{
			RhythmGameDeckID: d.DeckID,
			Name:             d.Name,
			DeckNo:           d.DeckNo,
			DeckCardList:     deckCards,
		})
	}
	return decks, cardData, nil
}

// SetStart starts a live: the song must be one u has learned, with a chart
// for the difficulty, played with one of u's decks (use_slot_no is the deck
// number). The live is remembered for set_finish. A rate of
// consume_stamina_magnification (0-10) spends rate x 10 quest stamina
// (プレイPt.); too little is a bad request.
func (s *RhythmGameService) SetStart(u *userdata.User, req *dto.RhythmGameLiveSetStartRequest) (*dto.Empty, error) {
	musics, err := s.musicList(u)
	if err != nil {
		return nil, err
	}
	if !slices.ContainsFunc(musics, func(m dto.RhythmGameMusic) bool { return m.MusicID == req.MusicID }) {
		return nil, fmt.Errorf("music %d is not learned: %w", req.MusicID, ErrBadRequest)
	}
	if !req.MusicScoreDifficulty.Valid() {
		return nil, fmt.Errorf("bad difficulty %d: %w", req.MusicScoreDifficulty, ErrBadRequest)
	}
	decks, err := s.users.Decks(u.ID)
	if err != nil {
		return nil, err
	}
	if !slices.ContainsFunc(decks, func(d userdata.Deck) bool { return d.DeckNo == req.UseSlotNo }) {
		return nil, fmt.Errorf("no deck %d: %w", req.UseSlotNo, ErrBadRequest)
	}
	mag := 0
	if req.ConsumeStaminaMagnification != nil {
		mag = *req.ConsumeStaminaMagnification
	}
	if mag < 0 || mag > rhythmGameMaxRate {
		return nil, fmt.Errorf("bad stamina magnification %d: %w", mag, ErrBadRequest)
	}
	if err := checkFollowCard(s.store, s.users, s.fan, u, enums.FollowCardTypeRhythmGame, req.FriendCardPlayerID, req.FriendCardID); err != nil {
		return nil, err
	}
	// The rate's play points are the quest stamina (プレイPt.).
	var stamina *userdata.Stamina
	need := int64(mag * rhythmGamePointsPerRate)
	if need > 0 {
		now := time.Now()
		cur, err := currentStamina(s.users, u, now)
		if err != nil {
			return nil, err
		}
		if cur.Now < need {
			return nil, fmt.Errorf("rate %d needs %d stamina, u has %d: %w", mag, need, cur.Now, ErrBadRequest)
		}
		spent := cur.spent(need, now)
		stamina = &spent
	}
	if err := s.users.StartLive(u.ID, &userdata.Live{
		MusicID:              req.MusicID,
		Difficulty:           int(req.MusicScoreDifficulty),
		DeckNo:               req.UseSlotNo,
		StaminaMagnification: mag,
		FriendCardPlayerID:   req.FriendCardPlayerID,
		FriendCardID:         req.FriendCardID,
	}, stamina); err != nil {
		return nil, err
	}
	if need > 0 {
		if err := addChapterProgress(s.store, s.users, u, chapterConditionUsePlayPoint, need); err != nil {
			return nil, err
		}
	}
	return nil, nil
}
