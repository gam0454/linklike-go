package service

import (
	"fmt"
	"strconv"

	"link-like-lovelive/internal/dto"
	"link-like-lovelive/internal/userdata"
	"link-like-lovelive/internal/util"
)

const (
	deckSlotNum = 6  // cards per deck
	deckMaxNum  = 20 // highest deck number accepted
)

// ModifyDeckList replaces the cards of the listed decks. Every slot is 1-6
// and used once, every card is one u owns, and a deck holds at most one card
// per character (so a card is never in a deck twice); a slot
// without a card (empty d_card_datas_id) is left empty. A new deck number
// creates the deck, named デッキN.
func (s *RhythmGameService) ModifyDeckList(u *userdata.User, req *dto.RhythmGameDeckModifyDeckListRequest) (dto.Empty, error) {
	cards, err := s.users.Cards(u.ID)
	if err != nil {
		return dto.Empty{}, err
	}
	owned := make(map[int]bool, len(cards))
	for _, c := range cards {
		owned[c.CardDatasID] = true
	}

	var decks []userdata.Deck
	seenDeck := map[int]bool{}
	for _, md := range req.ModifyDeckList {
		if md.DeckNo < 1 || md.DeckNo > deckMaxNum || seenDeck[md.DeckNo] {
			return dto.Empty{}, fmt.Errorf("bad deck_no %d: %w", md.DeckNo, ErrBadRequest)
		}
		seenDeck[md.DeckNo] = true
		d := userdata.Deck{DeckNo: md.DeckNo, DeckID: util.NewUUID(), Name: fmt.Sprintf("デッキ%d", md.DeckNo)}
		seenSlot, seenChar := map[int]bool{}, map[int]bool{}
		for _, c := range md.DeckCardList {
			if c.SlotNo < 1 || c.SlotNo > deckSlotNum || seenSlot[c.SlotNo] {
				return dto.Empty{}, fmt.Errorf("deck %d: bad slot_no %d: %w", md.DeckNo, c.SlotNo, ErrBadRequest)
			}
			seenSlot[c.SlotNo] = true
			if c.DCardDatasID == "" {
				continue
			}
			id, err := strconv.Atoi(c.DCardDatasID)
			card := s.store.CardData(id)
			if err != nil || !owned[id] || card == nil {
				return dto.Empty{}, fmt.Errorf("deck %d slot %d: card %q is not owned: %w", md.DeckNo, c.SlotNo, c.DCardDatasID, ErrBadRequest)
			}
			if seenChar[card.CharactersID] {
				return dto.Empty{}, fmt.Errorf("deck %d slot %d: character %d is already in the deck: %w", md.DeckNo, c.SlotNo, card.CharactersID, ErrBadRequest)
			}
			seenChar[card.CharactersID] = true
			d.Cards = append(d.Cards, userdata.DeckCard{SlotNo: c.SlotNo, DeckCardID: util.NewUUID(), CardDatasID: id})
		}
		decks = append(decks, d)
	}
	return dto.Empty{}, s.users.SetDeckCards(u.ID, decks)
}
