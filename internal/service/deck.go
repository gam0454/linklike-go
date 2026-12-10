package service

import (
	"errors"
	"fmt"
	"slices"
	"time"

	"link-like-lovelive/internal/dto"
	"link-like-lovelive/internal/enums"
	"link-like-lovelive/internal/gamedata"
	"link-like-lovelive/internal/userdata"
)

// DeckService is the school idol stage decks (/v1/user/deck). A deck
// belongs to a generation (generations.tsv); its slots are the
// generation's member positions (deckmemberpositions.tsv), each with a
// main style and up to two side styles.
type DeckService struct {
	store *gamedata.Store
	users userdata.Store
	fan   *FanLevelService
}

func NewDeckService(store *gamedata.Store, users userdata.Store, fan *FanLevelService) *DeckService {
	return &DeckService{store: store, users: users, fan: fan}
}

// deckName is the name of a new deck deckNo.
func deckName(deckNo int) string { return fmt.Sprintf("デッキ%dタイトル", deckNo) }

// slotCount is how many slots generation gen's decks have now.
func (s *DeckService) slotCount(gen int, now time.Time) int {
	if p := s.store.DeckPositionsAt(gen, now); len(p) > 0 {
		return p[len(p)-1].OrderID
	}
	n := 0
	for _, p := range s.store.DeckPositions {
		if p.GenerationsID == gen {
			n = max(n, p.OrderID)
		}
	}
	return n
}

// fillSlots gives d a slot for each of its generation's positions it lacks,
// in slot order.
func (s *DeckService) fillSlots(d *userdata.StageDeck, now time.Time) {
	have := map[int]bool{}
	for _, c := range d.Cards {
		have[c.SlotNo] = true
	}
	for slot := 1; slot <= s.slotCount(d.GenerationsID, now); slot++ {
		if !have[slot] {
			d.Cards = append(d.Cards, userdata.StageDeckCard{SlotNo: slot})
		}
	}
	slices.SortFunc(d.Cards, func(a, b userdata.StageDeckCard) int { return a.SlotNo - b.SlotNo })
}

// decks is u's decks; each open generation (by generations.tsv order)
// gets its deck 1, with empty slots, the first time.
func (s *DeckService) decks(u *userdata.User, now time.Time) ([]userdata.StageDeck, error) {
	decks, err := s.users.StageDecks(u.ID)
	if err != nil {
		return nil, err
	}
	if s.store.Generations == nil {
		return decks, nil
	}
	gens := slices.Clone(s.store.Generations.Values())
	slices.SortStableFunc(gens, func(a, b *gamedata.GenerationsRecord) int { return a.OrderID - b.OrderID })
	var added []userdata.StageDeck
	for _, g := range gens {
		if now.Before(g.StartTime) || slices.ContainsFunc(decks, func(d userdata.StageDeck) bool { return d.GenerationsID == g.ID }) {
			continue
		}
		d := userdata.StageDeck{GenerationsID: g.ID, DeckNo: 1, Name: deckName(1)}
		s.fillSlots(&d, now)
		added = append(added, d)
	}
	if len(added) > 0 {
		if err := s.users.SaveStageDecks(u.ID, added); err != nil {
			return nil, err
		}
		decks = append(decks, added...)
	}
	return decks, nil
}

func stageDeckDTO(d userdata.StageDeck) dto.StageDeck {
	out := dto.StageDeck{DDeckDatasID: d.ID, DeckName: d.Name, DeckNo: int64(d.DeckNo), GenerationsID: d.GenerationsID, AceCard: d.AceCard}
	for _, c := range d.Cards {
		out.DeckCardsList = append(out.DeckCardsList, dto.StageDeckCards{
			DDeckCardsID: c.ID, DCardDatasID: c.CardID, SlotNo: int64(c.SlotNo),
			SideStyle1DCardDatasID: c.Side1ID, SideStyle2DCardDatasID: c.Side2ID,
		})
	}
	return out
}

func stageDeckDTOs(decks []userdata.StageDeck) []dto.StageDeck {
	out := make([]dto.StageDeck, 0, len(decks))
	for _, d := range decks {
		out = append(out, stageDeckDTO(d))
	}
	return out
}

// rental is the rental decks open now and every rental card's data.
func (s *DeckService) rental(fans map[int]CharacterFan, now time.Time) ([]dto.RentalDeck, []dto.RentalCardData) {
	decks := []dto.RentalDeck{}
	for _, r := range s.store.RentalDecks {
		if now.Before(r.ReleaseDeckStartTime) || !now.Before(r.ReleaseDeckEndTime) {
			continue
		}
		d := dto.RentalDeck{RentalDeckID: r.ID, RentalDeckCardsList: []dto.RentalDeckCards{}, IsReleased: r.ReleaseConditionsType == 0}
		for _, c := range s.store.RentalDeckCards[r.ID] {
			d.RentalDeckCardsList = append(d.RentalDeckCardsList, dto.RentalDeckCards{RentalDeckCardID: c.ID})
		}
		decks = append(decks, d)
	}
	ids := make([]int64, 0, len(s.store.RentalCards))
	for id := range s.store.RentalCards {
		ids = append(ids, id)
	}
	slices.Sort(ids)
	cards := []dto.RentalCardData{}
	for _, id := range ids {
		r := s.store.RentalCards[id]
		card := s.store.CardData(r.CardDatasID)
		if card == nil {
			continue
		}
		data := userCardData(s.store, card, rentalCard(r), fanOf(fans, card.CharactersID))
		cards = append(cards, dto.RentalCardData{RentalCardDatasID: id, CardParameters: data.CardParameters, CharacterBonus: data.CharacterBonus})
	}
	return decks, cards
}

// GetList lists u's decks, u's cards and the rental decks.
func (s *DeckService) GetList(u *userdata.User) (dto.DeckGetListResponse, error) {
	now := time.Now()
	decks, err := s.decks(u, now)
	if err != nil {
		return dto.DeckGetListResponse{}, err
	}
	fans, _, err := s.fan.Levels(u)
	if err != nil {
		return dto.DeckGetListResponse{}, err
	}
	cards, err := ownedCardData(s.store, s.users, u, fans)
	if err != nil {
		return dto.DeckGetListResponse{}, err
	}
	rentalDecks, rentalCards := s.rental(fans, now)
	return dto.DeckGetListResponse{
		DeckList: stageDeckDTOs(decks), UserCardDataList: withoutMasteryLists(cards),
		RentalDeckList: rentalDecks, RentalCardDataList: rentalCards,
	}, nil
}

// GetCardList lists u's cards that fit position member_order of generation
// generations_id (its member's cards), with the slot's cards as sent.
func (s *DeckService) GetCardList(u *userdata.User, req *dto.DeckGetCardListRequest) (dto.DeckGetCardListResponse, error) {
	fans, _, err := s.fan.Levels(u)
	if err != nil {
		return dto.DeckGetCardListResponse{}, err
	}
	all, err := ownedCardData(s.store, s.users, u, fans)
	if err != nil {
		return dto.DeckGetCardListResponse{}, err
	}
	character := 0
	for _, p := range s.store.DeckPositions {
		if p.GenerationsID == req.GenerationsID && int64(p.OrderID) == req.MemberOrder {
			character = p.CharactersID
		}
	}
	cards := []dto.UserCardData{}
	for _, c := range all {
		if character == 0 || c.CharacterID == character {
			cards = append(cards, c)
		}
	}
	return dto.DeckGetCardListResponse{UserCardDataList: cards, MainDCardDatasID: req.MainDCardDatasID,
		Side1DCardDatasID: req.Side1DCardDatasID, Side2DCardDatasID: req.Side2DCardDatasID}, nil
}

// ownedUIDs is the uids of u's cards.
func (s *DeckService) ownedUIDs(u *userdata.User) (map[string]bool, error) {
	cards, err := s.users.Cards(u.ID)
	if err != nil {
		return nil, err
	}
	out := map[string]bool{}
	for _, c := range cards {
		out[c.ID] = true
	}
	return out, nil
}

// applyDeck writes deck d as sent into u's decks: the deck with its id,
// else the one of its generation and number, else a new one. Slots keep
// their ids.
func (s *DeckService) applyDeck(decks []userdata.StageDeck, owned map[string]bool, d dto.StageDeck, now time.Time) (userdata.StageDeck, error) {
	if d.GenerationsID == 0 || d.DeckNo <= 0 {
		return userdata.StageDeck{}, fmt.Errorf("deck needs a generation and number: %w", ErrBadRequest)
	}
	if g, ok := s.store.Generations.Get(d.GenerationsID); !ok || now.Before(g.StartTime) {
		return userdata.StageDeck{}, fmt.Errorf("generation %d is not open: %w", d.GenerationsID, ErrBadRequest)
	}
	i := slices.IndexFunc(decks, func(x userdata.StageDeck) bool { return d.DDeckDatasID != "" && x.ID == d.DDeckDatasID })
	if i < 0 {
		i = slices.IndexFunc(decks, func(x userdata.StageDeck) bool {
			return x.GenerationsID == d.GenerationsID && int64(x.DeckNo) == d.DeckNo
		})
	}
	out := userdata.StageDeck{GenerationsID: d.GenerationsID, DeckNo: int(d.DeckNo), Name: deckName(int(d.DeckNo))}
	if i >= 0 {
		out = decks[i]
		out.GenerationsID, out.DeckNo = d.GenerationsID, int(d.DeckNo)
	}
	if d.DeckName != "" {
		out.Name = d.DeckName
	}
	out.AceCard = d.AceCard
	slotIDs := map[int]string{}
	for _, c := range out.Cards {
		slotIDs[c.SlotNo] = c.ID
	}
	out.Cards = nil
	for _, c := range d.DeckCardsList {
		for _, id := range []string{c.DCardDatasID, c.SideStyle1DCardDatasID, c.SideStyle2DCardDatasID} {
			if id != "" && !owned[id] {
				return userdata.StageDeck{}, fmt.Errorf("card %s is not owned: %w", id, ErrBadRequest)
			}
		}
		if slices.ContainsFunc(out.Cards, func(x userdata.StageDeckCard) bool { return int64(x.SlotNo) == c.SlotNo }) {
			return userdata.StageDeck{}, fmt.Errorf("slot %d twice: %w", c.SlotNo, ErrBadRequest)
		}
		out.Cards = append(out.Cards, userdata.StageDeckCard{
			ID: slotIDs[int(c.SlotNo)], SlotNo: int(c.SlotNo),
			CardID: c.DCardDatasID, Side1ID: c.SideStyle1DCardDatasID, Side2ID: c.SideStyle2DCardDatasID,
		})
	}
	s.fillSlots(&out, now)
	return out, nil
}

func (s *DeckService) saveDecks(u *userdata.User, in []dto.StageDeck) ([]userdata.StageDeck, error) {
	now := time.Now()
	decks, err := s.decks(u, now)
	if err != nil {
		return nil, err
	}
	owned, err := s.ownedUIDs(u)
	if err != nil {
		return nil, err
	}
	var out []userdata.StageDeck
	aceSet := false
	for _, d := range in {
		saved, err := s.applyDeck(decks, owned, d, now)
		if err != nil {
			return nil, err
		}
		if saved.AceCard != "" {
			i := slices.IndexFunc(decks, func(old userdata.StageDeck) bool { return old.ID == saved.ID })
			aceSet = aceSet || i < 0 || decks[i].AceCard != saved.AceCard
		}
		out = append(out, saved)
	}
	if err := s.users.SaveStageDecks(u.ID, out); err != nil {
		return nil, err
	}
	if aceSet {
		if err := countMission(s.store, s.users, u, enums.MissionConditionAceCardPreference); err != nil {
			return nil, err
		}
	}
	return out, nil
}

// ModifyDeckList saves the decks sent and returns them.
func (s *DeckService) ModifyDeckList(u *userdata.User, req *dto.DeckModifyDeckListRequest) (dto.DeckModifyDeckListResponse, error) {
	decks, err := s.saveDecks(u, req.ModifyDeckList)
	if err != nil {
		return dto.DeckModifyDeckListResponse{}, err
	}
	return dto.DeckModifyDeckListResponse{DeckList: stageDeckDTOs(decks)}, nil
}

// SetDeck saves (creates) one deck.
func (s *DeckService) SetDeck(u *userdata.User, req *dto.DeckSetCreateRequest) (dto.DeckResultResponse, error) {
	if _, err := s.saveDecks(u, []dto.StageDeck{req.DeckData}); err != nil {
		return dto.DeckResultResponse{}, err
	}
	return dto.DeckResultResponse{Result: true}, nil
}

// deck finds u's deck id.
func (s *DeckService) deck(u *userdata.User, id string) ([]userdata.StageDeck, int, error) {
	decks, err := s.decks(u, time.Now())
	if err != nil {
		return nil, 0, err
	}
	i := slices.IndexFunc(decks, func(d userdata.StageDeck) bool { return d.ID == id })
	if i < 0 {
		return nil, 0, fmt.Errorf("no deck %s: %w", id, ErrBadRequest)
	}
	return decks, i, nil
}

// SetCopyDeck copies deck d_deck_datas_id over deck deck_no of its
// generation (made if missing).
func (s *DeckService) SetCopyDeck(u *userdata.User, req *dto.DeckSetCopyDeckRequest) (dto.DeckResultResponse, error) {
	decks, i, err := s.deck(u, req.DDeckDatasID)
	if err != nil {
		return dto.DeckResultResponse{}, err
	}
	if req.DeckNo <= 0 {
		return dto.DeckResultResponse{}, fmt.Errorf("bad deck number %d: %w", req.DeckNo, ErrBadRequest)
	}
	src := decks[i]
	dst := userdata.StageDeck{GenerationsID: src.GenerationsID, DeckNo: int(req.DeckNo), Name: deckName(int(req.DeckNo))}
	if j := slices.IndexFunc(decks, func(d userdata.StageDeck) bool {
		return d.GenerationsID == src.GenerationsID && int64(d.DeckNo) == req.DeckNo
	}); j >= 0 {
		dst = decks[j]
	}
	if dst.ID == src.ID {
		return dto.DeckResultResponse{Result: true}, nil
	}
	dst.AceCard = src.AceCard
	ids := map[int]string{}
	for _, c := range dst.Cards {
		ids[c.SlotNo] = c.ID
	}
	dst.Cards = nil
	for _, c := range src.Cards {
		c.ID = ids[c.SlotNo]
		dst.Cards = append(dst.Cards, c)
	}
	if err := s.users.SaveStageDecks(u.ID, []userdata.StageDeck{dst}); err != nil {
		return dto.DeckResultResponse{}, err
	}
	return dto.DeckResultResponse{Result: true}, nil
}

// SetDeleteDeck deletes deck d_deck_datas_id.
func (s *DeckService) SetDeleteDeck(u *userdata.User, req *dto.DeckSetDeleteRequest) (dto.DeckResultResponse, error) {
	err := s.users.DeleteStageDeck(u.ID, req.DDeckDatasID)
	if errors.Is(err, userdata.ErrNotFound) {
		return dto.DeckResultResponse{}, fmt.Errorf("no deck %s: %w", req.DDeckDatasID, ErrBadRequest)
	}
	if err != nil {
		return dto.DeckResultResponse{}, err
	}
	return dto.DeckResultResponse{Result: true}, nil
}

// SetPosition moves the styles of position position_id
// (deckmemberpositions.tsv) to slot slot_no of deck d_deck_datas_id,
// swapping with what is there.
func (s *DeckService) SetPosition(u *userdata.User, req *dto.DeckSetPositionRequest) (dto.DeckResultResponse, error) {
	decks, i, err := s.deck(u, req.DDeckDatasID)
	if err != nil {
		return dto.DeckResultResponse{}, err
	}
	d := decks[i]
	from := -1
	for _, p := range s.store.DeckPositions {
		if int64(p.ID) == req.PositionID && p.GenerationsID == d.GenerationsID {
			from = slices.IndexFunc(d.Cards, func(c userdata.StageDeckCard) bool { return c.SlotNo == p.OrderID })
		}
	}
	to := slices.IndexFunc(d.Cards, func(c userdata.StageDeckCard) bool { return int64(c.SlotNo) == req.SlotNo })
	if from < 0 || to < 0 {
		return dto.DeckResultResponse{}, fmt.Errorf("deck %s has no position %d or slot %d: %w", d.ID, req.PositionID, req.SlotNo, ErrBadRequest)
	}
	a, b := &d.Cards[from], &d.Cards[to]
	a.CardID, b.CardID = b.CardID, a.CardID
	a.Side1ID, b.Side1ID = b.Side1ID, a.Side1ID
	a.Side2ID, b.Side2ID = b.Side2ID, a.Side2ID
	if err := s.users.SaveStageDecks(u.ID, []userdata.StageDeck{d}); err != nil {
		return dto.DeckResultResponse{}, err
	}
	return dto.DeckResultResponse{Result: true}, nil
}

// deckCard finds u's deck slot id.
func (s *DeckService) deckCard(u *userdata.User, id string) (userdata.StageDeck, int, error) {
	decks, err := s.decks(u, time.Now())
	if err != nil {
		return userdata.StageDeck{}, 0, err
	}
	for _, d := range decks {
		if j := slices.IndexFunc(d.Cards, func(c userdata.StageDeckCard) bool { return c.ID == id }); j >= 0 {
			return d, j, nil
		}
	}
	return userdata.StageDeck{}, 0, fmt.Errorf("no deck slot %s: %w", id, ErrBadRequest)
}

func setSide(c *userdata.StageDeckCard, no int64, id string) error {
	switch no {
	case 1:
		c.Side1ID = id
	case 2:
		c.Side2ID = id
	default:
		return fmt.Errorf("bad side style %d: %w", no, ErrBadRequest)
	}
	return nil
}

// SetSideStyle puts card d_user_cards_id in side style side_style_no (1 or
// 2) of deck slot d_deck_cards_id.
func (s *DeckService) SetSideStyle(u *userdata.User, req *dto.DeckSetSideStyleRequest) (dto.DeckResultResponse, error) {
	d, j, err := s.deckCard(u, req.DDeckCardsID)
	if err != nil {
		return dto.DeckResultResponse{}, err
	}
	owned, err := s.ownedUIDs(u)
	if err != nil {
		return dto.DeckResultResponse{}, err
	}
	if !owned[req.DUserCardsID] {
		return dto.DeckResultResponse{}, fmt.Errorf("card %s is not owned: %w", req.DUserCardsID, ErrBadRequest)
	}
	if err := setSide(&d.Cards[j], req.SideStyleNo, req.DUserCardsID); err != nil {
		return dto.DeckResultResponse{}, err
	}
	if err := s.users.SaveStageDecks(u.ID, []userdata.StageDeck{d}); err != nil {
		return dto.DeckResultResponse{}, err
	}
	return dto.DeckResultResponse{Result: true}, nil
}

// RemoveSideStyle empties side style side_style_no of deck slot
// d_deck_cards_id.
func (s *DeckService) RemoveSideStyle(u *userdata.User, req *dto.DeckRemoveSideStyleRequest) (dto.DeckResultResponse, error) {
	d, j, err := s.deckCard(u, req.DDeckCardsID)
	if err != nil {
		return dto.DeckResultResponse{}, err
	}
	if err := setSide(&d.Cards[j], req.SideStyleNo, ""); err != nil {
		return dto.DeckResultResponse{}, err
	}
	if err := s.users.SaveStageDecks(u.ID, []userdata.StageDeck{d}); err != nil {
		return dto.DeckResultResponse{}, err
	}
	return dto.DeckResultResponse{Result: true}, nil
}
