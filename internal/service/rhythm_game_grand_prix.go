package service

import (
	"fmt"
	"slices"
	"time"

	"link-like-lovelive/internal/dto"
	"link-like-lovelive/internal/enums"
	"link-like-lovelive/internal/gamedata"
	"link-like-lovelive/internal/userdata"
	"link-like-lovelive/internal/util"
)

// grandPrixStatus is the phase of gp at now: noticed until StartTime, open
// until EndTime, then ended. Ranking tallies are not run, so there is no
// tally phase.
func grandPrixStatus(gp *gamedata.GrandPrixRecord, now time.Time) enums.GrandPrixStatus {
	switch {
	case now.Before(gp.StartTime):
		return enums.GrandPrixStatusNotice
	case now.Before(gp.EndTime):
		return enums.GrandPrixStatusOpen
	}
	return enums.GrandPrixStatusEnd
}

// GrandPrixTop is the rhythm game top of grand prix grand_prix_id: each
// stage with u's deck and best score, and u's points with u's rank among
// the players on this server (unranked without points). There is no
// circle, daily points or usage statistics.
func (s *RhythmGameService) GrandPrixTop(u *userdata.User, req *dto.RhythmGameGrandPrixTopRequest) (dto.RhythmGameGrandPrixTopResponse, error) {
	gp, ok := s.grandPrix(req.GrandPrixID)
	if !ok {
		return dto.RhythmGameGrandPrixTopResponse{}, fmt.Errorf("no grand prix %d: %w", req.GrandPrixID, ErrBadRequest)
	}
	decks, err := s.users.GrandPrixDecks(u.ID)
	if err != nil {
		return dto.RhythmGameGrandPrixTopResponse{}, err
	}
	results, err := s.users.GrandPrixResults(u.ID)
	if err != nil {
		return dto.RhythmGameGrandPrixTopResponse{}, err
	}
	cards, err := s.users.Cards(u.ID)
	if err != nil {
		return dto.RhythmGameGrandPrixTopResponse{}, err
	}
	var total int64
	series := []dto.RhythmGameGrandPrixSeries{}
	for _, st := range s.store.GrandPrixSeries[gp.ID] {
		r := results[st.ID]
		total += r.TotalPoint
		series = append(series, dto.RhythmGameGrandPrixSeries{
			GrandPrixRhythmGameSeriesID: st.ID,
			DeckCardList:                grandPrixDeckInfo(decks[st.ID], cards),
			BestScore:                   r.BestScore,
			TopUsedList:                 []dto.RhythmGameGrandPrixCardUsedInfo{},
		})
	}
	resp := dto.RhythmGameGrandPrixTopResponse{
		SeriesList:                 series,
		RankingScore:               total,
		RankDisplayType:            enums.GrandPrixRankDisplayTypeNotPlay,
		PersonalRankingInfo:        dto.RhythmGameGrandPrixPersonalInfo{PersonalTotalPoint: total},
		Status:                     grandPrixStatus(gp, time.Now()),
		PredicatedRankingScoreInfo: dto.GrandPrixRankingScoreInfo{RankingScore: total, ContentsType: enums.GameContentsTypeRhythmGame},
		GetPoints:                  []dto.GrandPrixGetPoint{},
	}
	if total > 0 {
		rank, err := s.grandPrixRank(gp, total)
		if err != nil {
			return dto.RhythmGameGrandPrixTopResponse{}, err
		}
		resp.Ranking, resp.PersonalRankingInfo.PersonalRanking = rank, rank
		resp.RankDisplayType = enums.GrandPrixRankDisplayTypeRank
	}
	return resp, nil
}

// grandPrixRank is the rank of total points in gp among every player on
// this server: one more than the players with more points (ties share a
// rank).
func (s *RhythmGameService) grandPrixRank(gp *gamedata.GrandPrixRecord, total int64) (int, error) {
	var ids []int
	for _, st := range s.store.GrandPrixSeries[gp.ID] {
		ids = append(ids, st.ID)
	}
	totals, err := s.users.GrandPrixTotals(ids)
	if err != nil {
		return 0, err
	}
	rank := 1
	for _, t := range totals {
		if t > total {
			rank++
		}
	}
	return rank, nil
}

func (s *RhythmGameService) grandPrix(id int) (*gamedata.GrandPrixRecord, bool) {
	if s.store.GrandPrix == nil {
		return nil, false
	}
	return s.store.GrandPrix.Get(id)
}

// grandPrixDeckInfo lists a stage deck's cards (slot order) with their
// d_card_datas_id; cards no longer owned are left out.
func grandPrixDeckInfo(deck []userdata.GrandPrixDeckCard, cards []userdata.Card) []dto.RhythmGameGrandPrixDeckCardInfo {
	out := []dto.RhythmGameGrandPrixDeckCardInfo{}
	for _, c := range deck {
		i := slices.IndexFunc(cards, func(o userdata.Card) bool { return o.CardDatasID == c.CardDatasID })
		if i < 0 {
			continue
		}
		out = append(out, dto.RhythmGameGrandPrixDeckCardInfo{
			SeriesDeckCardDatasID: c.ID,
			DCardDatasID:          cards[i].ID,
			SlotNo:                c.SlotNo,
			IsCenter:              c.IsCenter,
		})
	}
	return out
}

// openStage is grand prix stage seriesID, which must be of a grand prix
// open now.
func (s *RhythmGameService) openStage(seriesID int) (*gamedata.GrandPrixRhythmGameSeriesRecord, *gamedata.GrandPrixRecord, error) {
	st, gp := s.store.GrandPrixStage(seriesID)
	if st == nil {
		return nil, nil, fmt.Errorf("no grand prix stage %d: %w", seriesID, ErrBadRequest)
	}
	if grandPrixStatus(gp, time.Now()) != enums.GrandPrixStatusOpen {
		return nil, nil, fmt.Errorf("grand prix %d is not open: %w", gp.ID, ErrBadRequest)
	}
	return st, gp, nil
}

// GrandPrixSetDeck replaces the deck of an open grand prix stage, as
// rhythm_game_deck/modify_deck_list does a deck: slots 1-6 each once, cards
// u owns, one card per character, an empty d_card_datas_id leaves the slot
// empty; at most one card is the center. A card kept in its slot keeps its
// series_deck_card_datas_id.
func (s *RhythmGameService) GrandPrixSetDeck(u *userdata.User, req *dto.RhythmGameGrandPrixSetDeckRequest) (dto.RhythmGameGrandPrixDeckResponse, error) {
	if _, _, err := s.openStage(req.GrandPrixRhythmGameSeriesID); err != nil {
		return dto.RhythmGameGrandPrixDeckResponse{}, err
	}
	cards, err := memberCards(s.store, s.users, u)
	if err != nil {
		return dto.RhythmGameGrandPrixDeckResponse{}, err
	}
	decks, err := s.users.GrandPrixDecks(u.ID)
	if err != nil {
		return dto.RhythmGameGrandPrixDeckResponse{}, err
	}
	old := decks[req.GrandPrixRhythmGameSeriesID]
	var deck []userdata.GrandPrixDeckCard
	seenSlot, seenChar := map[int]bool{}, map[int]bool{}
	centers := 0
	for _, c := range req.DeckCardList {
		if c.SlotNo < 1 || c.SlotNo > deckSlotNum || seenSlot[c.SlotNo] {
			return dto.RhythmGameGrandPrixDeckResponse{}, fmt.Errorf("bad slot_no %d: %w", c.SlotNo, ErrBadRequest)
		}
		seenSlot[c.SlotNo] = true
		if c.DCardDatasID == "" {
			continue
		}
		oc, ok := matchOwnedCard(cards, c.DCardDatasID)
		card := s.store.CardData(oc.CardDatasID)
		if !ok || card == nil {
			return dto.RhythmGameGrandPrixDeckResponse{}, fmt.Errorf("slot %d: card %q is not owned: %w", c.SlotNo, c.DCardDatasID, ErrBadRequest)
		}
		if seenChar[card.CharactersID] {
			return dto.RhythmGameGrandPrixDeckResponse{}, fmt.Errorf("slot %d: character %d is already in the deck: %w", c.SlotNo, card.CharactersID, ErrBadRequest)
		}
		seenChar[card.CharactersID] = true
		if c.IsCenter {
			centers++
		}
		id := util.NewUUID()
		if i := slices.IndexFunc(old, func(o userdata.GrandPrixDeckCard) bool {
			return o.SlotNo == c.SlotNo && o.CardDatasID == oc.CardDatasID
		}); i >= 0 {
			id = old[i].ID
		}
		deck = append(deck, userdata.GrandPrixDeckCard{ID: id, SlotNo: c.SlotNo, CardDatasID: oc.CardDatasID, IsCenter: c.IsCenter})
	}
	if centers > 1 {
		return dto.RhythmGameGrandPrixDeckResponse{}, fmt.Errorf("%d centers: %w", centers, ErrBadRequest)
	}
	return s.saveGrandPrixDeck(u, req.GrandPrixRhythmGameSeriesID, deck)
}

// GrandPrixSetCenter makes the card in slot_no the center of an open grand
// prix stage's deck (and no other card).
func (s *RhythmGameService) GrandPrixSetCenter(u *userdata.User, req *dto.RhythmGameGrandPrixSetCenterRequest) (dto.RhythmGameGrandPrixDeckResponse, error) {
	if _, _, err := s.openStage(req.GrandPrixRhythmGameSeriesID); err != nil {
		return dto.RhythmGameGrandPrixDeckResponse{}, err
	}
	decks, err := s.users.GrandPrixDecks(u.ID)
	if err != nil {
		return dto.RhythmGameGrandPrixDeckResponse{}, err
	}
	deck := decks[req.GrandPrixRhythmGameSeriesID]
	if !slices.ContainsFunc(deck, func(c userdata.GrandPrixDeckCard) bool { return c.SlotNo == req.SlotNo }) {
		return dto.RhythmGameGrandPrixDeckResponse{}, fmt.Errorf("slot %d is empty: %w", req.SlotNo, ErrBadRequest)
	}
	for i := range deck {
		deck[i].IsCenter = deck[i].SlotNo == req.SlotNo
	}
	return s.saveGrandPrixDeck(u, req.GrandPrixRhythmGameSeriesID, deck)
}

// GrandPrixSetPosition moves cards of an open grand prix stage's deck (by
// series_deck_card_datas_id) to other slots; afterwards every slot holds at
// most one card.
func (s *RhythmGameService) GrandPrixSetPosition(u *userdata.User, req *dto.RhythmGameGrandPrixSetPositionRequest) (dto.RhythmGameGrandPrixDeckResponse, error) {
	if _, _, err := s.openStage(req.GrandPrixRhythmGameSeriesID); err != nil {
		return dto.RhythmGameGrandPrixDeckResponse{}, err
	}
	decks, err := s.users.GrandPrixDecks(u.ID)
	if err != nil {
		return dto.RhythmGameGrandPrixDeckResponse{}, err
	}
	deck := decks[req.GrandPrixRhythmGameSeriesID]
	for _, p := range req.DeckCardList {
		i := slices.IndexFunc(deck, func(c userdata.GrandPrixDeckCard) bool { return c.ID == p.SeriesDeckCardDatasID })
		if i < 0 {
			return dto.RhythmGameGrandPrixDeckResponse{}, fmt.Errorf("card %q is not in the deck: %w", p.SeriesDeckCardDatasID, ErrBadRequest)
		}
		if p.SlotNo < 1 || p.SlotNo > deckSlotNum {
			return dto.RhythmGameGrandPrixDeckResponse{}, fmt.Errorf("bad slot_no %d: %w", p.SlotNo, ErrBadRequest)
		}
		deck[i].SlotNo = p.SlotNo
	}
	seen := map[int]bool{}
	for _, c := range deck {
		if seen[c.SlotNo] {
			return dto.RhythmGameGrandPrixDeckResponse{}, fmt.Errorf("two cards in slot %d: %w", c.SlotNo, ErrBadRequest)
		}
		seen[c.SlotNo] = true
	}
	return s.saveGrandPrixDeck(u, req.GrandPrixRhythmGameSeriesID, deck)
}

func (s *RhythmGameService) saveGrandPrixDeck(u *userdata.User, seriesID int, deck []userdata.GrandPrixDeckCard) (dto.RhythmGameGrandPrixDeckResponse, error) {
	slices.SortFunc(deck, func(a, b userdata.GrandPrixDeckCard) int { return a.SlotNo - b.SlotNo })
	if err := s.users.SetGrandPrixDecks(u.ID, map[int][]userdata.GrandPrixDeckCard{seriesID: deck}); err != nil {
		return dto.RhythmGameGrandPrixDeckResponse{}, err
	}
	cards, err := s.users.Cards(u.ID)
	if err != nil {
		return dto.RhythmGameGrandPrixDeckResponse{}, err
	}
	return dto.RhythmGameGrandPrixDeckResponse{DeckCardList: grandPrixDeckInfo(deck, cards)}, nil
}

// GrandPrixSetReset empties the deck of every stage of grand prix
// grand_prix_id. The response has no body fields.
func (s *RhythmGameService) GrandPrixSetReset(u *userdata.User, req *dto.RhythmGameGrandPrixSetResetRequest) (dto.Empty, error) {
	gp, ok := s.grandPrix(req.GrandPrixID)
	if !ok {
		return dto.Empty{}, fmt.Errorf("no grand prix %d: %w", req.GrandPrixID, ErrBadRequest)
	}
	decks := map[int][]userdata.GrandPrixDeckCard{}
	for _, st := range s.store.GrandPrixSeries[gp.ID] {
		decks[st.ID] = nil
	}
	return dto.Empty{}, s.users.SetGrandPrixDecks(u.ID, decks)
}

// eQuestMusicsType values whose stage plays one song (QuestMusicsDetail);
// with ThemeMusicsRequiredLearning u must have learned it.
const (
	questMusicsThemeLearned = 1
	questMusicsTheme        = 2
)

// GrandPrixSetStartLive starts a live on an open grand prix stage with its
// deck (which must have a card): the stage's theme song if it has one, else
// a song u has learned. It is ended with set_finish_live.
func (s *RhythmGameService) GrandPrixSetStartLive(u *userdata.User, req *dto.RhythmGameGrandPrixSetStartLiveRequest) (dto.Empty, error) {
	st, _, err := s.openStage(req.GrandPrixRhythmGameSeriesID)
	if err != nil {
		return dto.Empty{}, err
	}
	if !req.MusicScoreDifficulty.Valid() {
		return dto.Empty{}, fmt.Errorf("bad difficulty %d: %w", req.MusicScoreDifficulty, ErrBadRequest)
	}
	theme := st.QuestMusicsType == questMusicsTheme || st.QuestMusicsType == questMusicsThemeLearned
	if theme && req.MusicID != st.QuestMusicsDetail {
		return dto.Empty{}, fmt.Errorf("stage %d plays music %d, not %d: %w", st.ID, st.QuestMusicsDetail, req.MusicID, ErrBadRequest)
	}
	if st.QuestMusicsType != questMusicsTheme {
		musics, err := s.musicList(u)
		if err != nil {
			return dto.Empty{}, err
		}
		if !slices.ContainsFunc(musics, func(m dto.RhythmGameMusic) bool { return m.MusicID == req.MusicID }) {
			return dto.Empty{}, fmt.Errorf("music %d is not learned: %w", req.MusicID, ErrBadRequest)
		}
	} else if _, ok := s.store.MusicScores.Get(req.MusicID); !ok {
		return dto.Empty{}, fmt.Errorf("music %d has no chart: %w", req.MusicID, ErrBadRequest)
	}
	decks, err := s.users.GrandPrixDecks(u.ID)
	if err != nil {
		return dto.Empty{}, err
	}
	if len(decks[st.ID]) == 0 {
		return dto.Empty{}, fmt.Errorf("stage %d has no deck: %w", st.ID, ErrBadRequest)
	}
	if err := checkFollowCard(s.store, s.users, s.fan, u, enums.FollowCardTypeRhythmGame, req.FriendCardPlayerID, req.FriendCardID); err != nil {
		return dto.Empty{}, err
	}
	return dto.Empty{}, s.users.StartLive(u.ID, &userdata.Live{
		MusicID:              req.MusicID,
		Difficulty:           int(req.MusicScoreDifficulty),
		StaminaMagnification: 1,
		FriendCardPlayerID:   req.FriendCardPlayerID,
		FriendCardID:         req.FriendCardID,
		GrandPrixSeriesID:    st.ID,
	}, nil)
}

// GrandPrixSetFinishLive ends the grand prix live started with
// set_start_live: the song's result is saved as rhythm_game_live/set_finish
// saves it, and the play earns grand prix points on its stage, added to u's
// total:
//
//	point = score x (10000 + sum of (bonus - 10000)) / 10000
//
// over the grand prix's point bonuses (grandprixpointbonuses.tsv, 10000 =
// x1) that apply: each deck card's limit break count for its rarity, and
// each deck member's season fan level. The best score only goes up.
func (s *RhythmGameService) GrandPrixSetFinishLive(u *userdata.User, req *dto.RhythmGameGrandPrixSetFinishLiveRequest) (dto.RhythmGameGrandPrixSetFinishLiveResponse, error) {
	var resp dto.RhythmGameGrandPrixSetFinishLiveResponse
	live, err := s.currentLive(u, true)
	if err != nil {
		return resp, err
	}
	_, gp := s.store.GrandPrixStage(live.GrandPrixSeriesID)
	if gp == nil {
		return resp, fmt.Errorf("no grand prix stage %d: %w", live.GrandPrixSeriesID, ErrBadRequest)
	}
	// Bonuses come from the deck played with, read before the result is saved.
	bonuses, err := s.grandPrixBonuses(u, gp, live.GrandPrixSeriesID)
	if err != nil {
		return resp, err
	}
	results, err := s.users.GrandPrixResults(u.ID)
	if err != nil {
		return resp, err
	}
	var before int64
	for _, st := range s.store.GrandPrixSeries[gp.ID] {
		before += results[st.ID].TotalPoint
	}

	r, err := s.finish(u, live, &dto.RhythmGameLiveSetFinishRequest{
		Score:           req.Score,
		TechnicalScore:  req.TechnicalScore,
		NotesResultList: req.NotesResultList,
		RemainMental:    req.RemainMental,
		PlayData:        req.PlayData,
	})
	if err != nil {
		return resp, err
	}
	score := max(deref(req.Score), 0)
	rate := int64(10000)
	for _, b := range bonuses {
		rate += int64(b.BonusValue) - 10000
	}
	point := score * rate / 10000
	if err := s.users.AddGrandPrixResult(u.ID, live.GrandPrixSeriesID, score, point); err != nil {
		return resp, err
	}
	return dto.RhythmGameGrandPrixSetFinishLiveResponse{
		MusicScoreMissionResult:  r.MusicScoreMissionResult,
		ClearStatus:              r.ClearStatus,
		ClassMissionProgressList: r.ClassMissionProgressList,
		RhythmGameStarTotalCount: r.RhythmGameStarTotalCount,
		GrandPrixPointInfo: dto.GrandPrixPointInfo{
			Point:          point,
			PointBonusList: bonuses,
			BeforePoint:    before,
		},
	}, nil
}

// grandPrixBonuses lists gp's point bonuses that apply to u's deck on stage
// seriesID (see GrandPrixSetFinishLive).
func (s *RhythmGameService) grandPrixBonuses(u *userdata.User, gp *gamedata.GrandPrixRecord, seriesID int) ([]dto.GrandPrixPointBonus, error) {
	decks, err := s.users.GrandPrixDecks(u.ID)
	if err != nil {
		return nil, err
	}
	cards, err := s.users.Cards(u.ID)
	if err != nil {
		return nil, err
	}
	fans, _, err := s.fan.Levels(u)
	if err != nil {
		return nil, err
	}
	type key struct{ t, detail, num int }
	table := map[key]int{}
	for _, b := range s.store.GrandPrixPointBonuses[gp.ID] {
		table[key{b.TargetType, b.TargetDetail, b.TargetNum}] = b.BonusValue
	}
	out := []dto.GrandPrixPointBonus{}
	add := func(t enums.GrandPrixPointBonusType, detail, num int) {
		if v, ok := table[key{int(t), detail, num}]; ok {
			out = append(out, dto.GrandPrixPointBonus{TargetType: t, TargetDetail: detail, TargetNum: num, BonusValue: v})
		}
	}
	seenChar := map[int]bool{}
	for _, c := range decks[seriesID] {
		card := s.store.CardData(c.CardDatasID)
		i := slices.IndexFunc(cards, func(o userdata.Card) bool { return o.CardDatasID == c.CardDatasID })
		if card == nil || i < 0 {
			continue
		}
		add(enums.GrandPrixPointBonusTypeLimitBreak, card.Rarity, cards[i].LimitBreakTimes)
		if !seenChar[card.CharactersID] {
			seenChar[card.CharactersID] = true
			add(enums.GrandPrixPointBonusTypeSeasonFanLevel, card.CharactersID, fans[card.CharactersID].SeasonLevel)
		}
	}
	return out, nil
}

// GrandPrixSetRetireLive abandons the grand prix live in progress, as
// rhythm_game_live/set_retire does.
func (s *RhythmGameService) GrandPrixSetRetireLive(u *userdata.User) (dto.Empty, error) {
	return dto.Empty{}, s.users.EndLive(u.ID)
}
