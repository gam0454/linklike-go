package service

import (
	"errors"
	"fmt"
	"slices"
	"unicode/utf8"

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
	cards, err := memberCards(s.store, s.users, u)
	if err != nil {
		return dto.Empty{}, err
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
			oc, ok := matchOwnedCard(cards, c.DCardDatasID)
			id := oc.CardDatasID
			card := s.store.CardData(id)
			if !ok || card == nil {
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

// SetResetDeck empties every slot of u's deck deck_no; the deck keeps its id
// and name. The response has no body fields.
func (s *RhythmGameService) SetResetDeck(u *userdata.User, req *dto.RhythmGameDeckSetResetRequest) (dto.Empty, error) {
	decks, err := s.users.Decks(u.ID)
	if err != nil {
		return dto.Empty{}, err
	}
	if !slices.ContainsFunc(decks, func(d userdata.Deck) bool { return d.DeckNo == req.DeckNo }) {
		return dto.Empty{}, fmt.Errorf("no deck %d: %w", req.DeckNo, ErrBadRequest)
	}
	return dto.Empty{}, s.users.SetDeckCards(u.ID, []userdata.Deck{{DeckNo: req.DeckNo}})
}

// deckNameMaxLen is the longest deck name accepted, in characters.
const deckNameMaxLen = 100

// SetDeckName renames u's deck deck_no. The response has no body fields.
func (s *RhythmGameService) SetDeckName(u *userdata.User, req *dto.RhythmGameDeckSetDeckNameRequest) (dto.Empty, error) {
	if n := utf8.RuneCountInString(req.Name); n == 0 || n > deckNameMaxLen {
		return dto.Empty{}, fmt.Errorf("bad deck name %q: %w", req.Name, ErrBadRequest)
	}
	err := s.users.SetDeckName(u.ID, req.DeckNo, req.Name)
	if errors.Is(err, userdata.ErrNotFound) {
		return dto.Empty{}, fmt.Errorf("no deck %d: %w", req.DeckNo, ErrBadRequest)
	}
	return dto.Empty{}, err
}
