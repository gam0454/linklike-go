package gamedata

// CardParams is a card's four parameters at some style level.
type CardParams struct {
	Smile, Pure, Cool, Mental int
}

// styleLevelBounds is the style levels at which card has its initial and
// its max parameters (RhythmGame.UserOwnCard.GetLevelBoundaries): the
// levels its evolution starts and ends at. Rarities 8, 9 and 99 start
// counting at the first evolution; their unevolved cards (and unknown
// rarities) give (0, 0), which keeps the initial parameters.
func (s *Store) styleLevelBounds(card *CardDatasRecord) (lo, hi int) {
	r, ok := s.CardRarities.Get(card.Rarity)
	if !ok {
		return 0, 0
	}
	e := card.EvolveTimes
	switch card.Rarity {
	case 8, 9, 99:
		if e < 1 || e > 4 {
			return 0, 0
		}
	default:
		if e < 0 || e > 4 {
			return 0, 0
		}
	}
	if e == 0 || (e == 1 && (card.Rarity == 8 || card.Rarity == 9 || card.Rarity == 99)) {
		return 1, r.EvolutionMaxLevel(e)
	}
	return r.EvolutionMaxLevel(e - 1), r.EvolutionMaxLevel(e)
}

// CardMaxStyleLevel is the highest style level card (an evolution of a
// style) reaches: its rarity's max level for its evolution count.
func (s *Store) CardMaxStyleLevel(card *CardDatasRecord) int {
	if _, hi := s.styleLevelBounds(card); hi > 0 {
		return hi
	}
	if r, ok := s.CardRarities.Get(card.Rarity); ok {
		return r.EvolutionMaxLevel(card.EvolveTimes)
	}
	return 30
}

// CardParameters is card's parameters at style level level
// (RhythmGame.UserOwnCard.CalculateParam): the initial ones at the
// evolution's first level, the max ones at its last, and in between
// initial + ceil((max-initial) * (level-lo) / (hi-lo)). The client
// works this out in floating point, where e.g. 2009/59*59 rounds up to
// 2010; the official server's parameters are the exact integer result.
func (s *Store) CardParameters(card *CardDatasRecord, level int) CardParams {
	lo, hi := s.styleLevelBounds(card)
	calc := func(initial, maxValue int) int {
		if lo == hi {
			return initial
		}
		n, d := (maxValue-initial)*(level-lo), hi-lo
		q := n / d
		if n%d != 0 && (n < 0) == (d < 0) {
			q++
		}
		return initial + q
	}
	return CardParams{
		Smile:  calc(card.InitialSmile, card.MaxSmile),
		Pure:   calc(card.InitialPure, card.MaxPure),
		Cool:   calc(card.InitialCool, card.MaxCool),
		Mental: calc(card.InitialMental, card.MaxMental),
	}
}
