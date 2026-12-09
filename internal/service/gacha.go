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
	"link-like-lovelive/internal/util"
)

type GachaService struct {
	store *gamedata.Store
	users userdata.Store
}

func NewGachaService(store *gamedata.Store, users userdata.Store) *GachaService {
	return &GachaService{store: store, users: users}
}

// gachaHistoryDays is how far back gacha/get_history goes.
const gachaHistoryDays = 90

// GetSeriesList lists the gachas u can play now (gachaseries.tsv, by id):
// open ones with a pool (serverdata.db gacha_series_cards, see
// cmd/gachapool); a gacha limited to some hours from the player's start
// only within them. It also lists the select tickets u holds. Campaigns,
// gacha tickets, rotations and exchange point conversion are not
// implemented.
func (s *GachaService) GetSeriesList(u *userdata.User) (dto.GachaGetSeriesListResponse, error) {
	gu, err := s.users.GachaUser(u.ID)
	if err != nil {
		return dto.GachaGetSeriesListResponse{}, err
	}
	list, err := s.seriesList(u, gu, time.Now())
	if err != nil {
		return dto.GachaGetSeriesListResponse{}, err
	}
	tickets, err := s.selectTickets(u, time.Now())
	if err != nil {
		return dto.GachaGetSeriesListResponse{}, err
	}
	return dto.GachaGetSeriesListResponse{
		GachaSeriesList:                        list,
		ConvertExchangePointList:               []dto.ConvertExchangePoint{},
		SelectTicketSeriesList:                 tickets,
		ExpiredLimitedGachaTicketIDConfirmList: []int{},
	}, nil
}

// selectTickets lists the open select tickets u holds (none on sale).
func (s *GachaService) selectTickets(u *userdata.User, now time.Time) ([]dto.SelectTicketSeries, error) {
	out := []dto.SelectTicketSeries{}
	if s.store.SelectTickets == nil {
		return out, nil
	}
	items, err := s.users.Items(u.ID)
	if err != nil {
		return nil, err
	}
	held := map[int]int{}
	for _, it := range items {
		if it.LimitDateTime == nil || it.LimitDateTime.After(now) {
			held[it.ItemID] += it.Num
		}
	}
	for _, t := range s.store.SelectTickets.Values() {
		if n := held[t.ExchangeTicketID]; n > 0 && !now.Before(t.StartTime) && now.Before(t.EndTime) {
			out = append(out, dto.SelectTicketSeries{SelectTicketSeriesID: t.ID, UserExchangeTicketNum: n})
		}
	}
	return out, nil
}

func (s *GachaService) seriesList(u *userdata.User, gu *userdata.GachaUser, now time.Time) ([]dto.GachaSeries, error) {
	list := []dto.GachaSeries{}
	for _, g := range s.playable(u, now) {
		list = append(list, s.seriesInfo(g, u, gu, now))
	}
	slices.SortFunc(list, func(a, b dto.GachaSeries) int { return a.GachaSeriesID - b.GachaSeriesID })
	return list, nil
}

// playable is the gachas u can play at now (see GetSeriesList).
func (s *GachaService) playable(u *userdata.User, now time.Time) []*gamedata.GachaSeriesRecord {
	var out []*gamedata.GachaSeriesRecord
	if s.store.GachaSeries == nil {
		return nil
	}
	for _, g := range s.store.GachaSeries.Values() {
		if now.Before(g.StartTime) || !now.Before(g.EndTime) || len(s.store.GachaPools[g.ID]) == 0 {
			continue
		}
		if end := gachaTimeLimitEnd(g, u); end != nil && !now.Before(*end) {
			continue
		}
		out = append(out, g)
	}
	return out
}

// gachaTimeLimitEnd is when a gacha limited to some hours from the
// player's start closes for u (nil: not limited).
func gachaTimeLimitEnd(g *gamedata.GachaSeriesRecord, u *userdata.User) *time.Time {
	if g.GachaTimeLimitType != 1 {
		return nil
	}
	end := u.CreatedAt.Add(time.Duration(g.AvailableTime) * time.Hour)
	return &end
}

func (s *GachaService) seriesInfo(g *gamedata.GachaSeriesRecord, u *userdata.User, gu *userdata.GachaUser, now time.Time) dto.GachaSeries {
	st := gu.Series[g.ID]
	info := dto.GachaSeries{
		GachaSeriesID:          g.ID,
		UserExchangePointNum:   int(gu.ExchangePoints[g.GachaExchangePointID]),
		UserSeriesExecCount:    st.ExecCount,
		ReceivedGachaPrizeList: []int64{},
		IsSingleEnable:         true,
		IsConsectiveEnable:     true,
		IsPaidEnable:           true,
		CardList:               s.store.GachaPools[g.ID],
		TimeLimitGachaEndTime:  gachaTimeLimitEnd(g, u),
	}
	for _, p := range s.store.GachaPrizes[g.ID] {
		if gu.ReceivedPrizes[p.ID] {
			info.ReceivedGachaPrizeList = append(info.ReceivedGachaPrizeList, p.ID)
		}
	}
	if g.LimitedGachaCount > 0 {
		info.RemainingLimitedGachaCount = max(g.LimitedGachaCount-st.LimitedCount, 0)
	}
	if p := s.store.GachaPrices[g.ID]; p != nil && p.PaidSIsCaOnlyGachaFlag == 1 && p.LimitedPaidGachaCount > 0 {
		used := 0
		if today, _ := gameDay(now); st.PaidDay == today {
			used = st.PaidCount
		}
		info.RemainingLimitedPaidGachaCount = max(p.LimitedPaidGachaCount-used, 0)
	}
	return info
}

// GetHistory lists u's gacha plays of the last 90 days, newest first.
func (s *GachaService) GetHistory(u *userdata.User) (dto.GachaGetHistoryResponse, error) {
	hs, err := s.users.GachaHistory(u.ID, time.Now().AddDate(0, 0, -gachaHistoryDays))
	if err != nil {
		return dto.GachaGetHistoryResponse{}, err
	}
	out := []dto.GachaResultHistory{}
	for _, h := range hs {
		r := dto.GachaResultHistory{
			GachaSeriesID:              h.GachaSeriesID,
			GachaDateTime:              h.PlayedAt,
			GachaPriceType:             enums.GachaPriceType(h.PriceType),
			GachaPriceNum:              h.PriceNum,
			GachaResultHistoryInfoList: []dto.GachaResultHistoryInfo{},
		}
		for i, c := range h.Results {
			info := dto.GachaResultHistoryInfo{OrderID: int64(i + 1), CardDatasID: c.CardDatasID, GachaBonusResultHistoryList: []dto.GachaBonusResultHistory{}}
			for _, b := range c.Bonus {
				info.GachaBonusResultHistoryList = append(info.GachaBonusResultHistoryList,
					dto.GachaBonusResultHistory{ItemType: enums.ItemType(b.Type), ItemID: b.ItemID, ItemNum: b.Num})
			}
			r.GachaResultHistoryInfoList = append(r.GachaResultHistoryInfoList, info)
		}
		out = append(out, r)
	}
	return dto.GachaGetHistoryResponse{GachaResultHistoryList: out}, nil
}

// exchangeRates is the exchanges (exchangepointrate.tsv, id order) of
// exchange point pointID open at now; gachaSeriesID 0 means any gacha.
func (s *GachaService) exchangeRates(pointID, gachaSeriesID int, now time.Time) []gamedata.ExchangePointRateRecord {
	var out []gamedata.ExchangePointRateRecord
	for _, r := range s.store.ExchangePointRates {
		if r.ExchangePointID != pointID || (gachaSeriesID != 0 && r.GachaSeriesID != gachaSeriesID) {
			continue
		}
		if now.Before(r.StartTime) || !now.Before(r.EndTime) {
			continue
		}
		out = append(out, r)
	}
	return out
}

// GetGuaranteePointList lists what exchange point exchange_point_id buys
// in gacha gacha_series_id: how many more times (-1: no limit) and whether
// u already has the card.
func (s *GachaService) GetGuaranteePointList(u *userdata.User, req *dto.GachaGetGuaranteePointListRequest) (dto.GachaGetGuaranteePointListResponse, error) {
	gu, err := s.users.GachaUser(u.ID)
	if err != nil {
		return dto.GachaGetGuaranteePointListResponse{}, err
	}
	owned, err := s.ownedSeries(u)
	if err != nil {
		return dto.GachaGetGuaranteePointListResponse{}, err
	}
	items := []dto.GachaGuaranteePointExchangeItem{}
	for _, r := range s.exchangeRates(req.ExchangePointID, req.GachaSeriesID, time.Now()) {
		remaining := -1
		if r.LimitedCount > 0 {
			remaining = max(r.LimitedCount-gu.ExchangedRates[r.ID], 0)
		}
		items = append(items, dto.GachaGuaranteePointExchangeItem{
			ExchangePointRateID:  r.ID,
			RemainingExchangeNum: remaining,
			IsHaving:             r.ExchangeItemType == int(enums.ItemTypeCard) && owned[s.cardSeries(r.ExchangeItemID)],
		})
	}
	return dto.GachaGetGuaranteePointListResponse{ExchangeItemList: items}, nil
}

// ownedSeries is the card series u has a card of (a card keeps its series
// through evolution).
func (s *GachaService) ownedSeries(u *userdata.User) (map[int]bool, error) {
	cards, err := s.users.Cards(u.ID)
	if err != nil {
		return nil, err
	}
	out := map[int]bool{}
	for _, c := range cards {
		if cs := s.cardSeries(c.CardDatasID); cs != 0 {
			out[cs] = true
		}
	}
	return out, nil
}

func (s *GachaService) cardSeries(cardDatasID int) int {
	if c := s.store.CardData(cardDatasID); c != nil {
		return c.CardSeriesID
	}
	return 0
}

// SetGuaranteePointExchange spends exchange points on one exchange (open,
// within its limit): a card u does not have yet is added; a card u has
// gives its limit break material (limitbreakmaterialrate.tsv) as a
// duplicate gacha card does; items are added.
func (s *GachaService) SetGuaranteePointExchange(u *userdata.User, req *dto.GachaSetGuaranteePointExchangeRequest) (dto.GachaReceiptResponse, error) {
	i := slices.IndexFunc(s.store.ExchangePointRates, func(r gamedata.ExchangePointRateRecord) bool { return r.ID == req.ExchangePointRateID })
	now := time.Now()
	if i < 0 {
		return dto.GachaReceiptResponse{}, fmt.Errorf("no exchange %d: %w", req.ExchangePointRateID, ErrBadRequest)
	}
	r := s.store.ExchangePointRates[i]
	if now.Before(r.StartTime) || !now.Before(r.EndTime) {
		return dto.GachaReceiptResponse{}, fmt.Errorf("exchange %d is closed: %w", r.ID, ErrBadRequest)
	}
	g, item, err := s.exchangeGrant(u, r.ExchangeItemType, r.ExchangeItemID, r.ExchangeItemQuantity)
	if err != nil {
		return dto.GachaReceiptResponse{}, err
	}
	err = s.users.ExchangeGachaPoint(u.ID, r.ExchangePointID, int64(r.ExchangePrice), r.ID, r.LimitedCount, g)
	if errors.Is(err, userdata.ErrNotEnough) {
		return dto.GachaReceiptResponse{}, fmt.Errorf("%v: %w", err, ErrBadRequest)
	}
	if err != nil {
		return dto.GachaReceiptResponse{}, err
	}
	return dto.GachaReceiptResponse{ReceiptItems: []dto.GachaReceiptItem{item}}, nil
}

// exchangeGrant is what exchanging for num of itemID (an enums.ItemType
// itemType) gives u (see SetGuaranteePointExchange).
func (s *GachaService) exchangeGrant(u *userdata.User, itemType, itemID, num int) (*userdata.Grant, dto.GachaReceiptItem, error) {
	g := &userdata.Grant{}
	item := dto.GachaReceiptItem{GetItemType: enums.ItemType(itemType), GetID: itemID, GetNum: int64(num)}
	if itemType != int(enums.ItemTypeCard) {
		addReward(s.store, g, itemType, itemID, num, fmt.Sprintf("exchange for item %d", itemID))
		if len(g.Items) == 0 && g.JewelFree == 0 {
			return nil, item, fmt.Errorf("item %d (type %d) cannot be granted: %w", itemID, itemType, ErrBadRequest)
		}
		return g, item, nil
	}
	card := s.store.CardData(itemID)
	if card == nil {
		return nil, item, fmt.Errorf("no card %d: %w", itemID, ErrBadRequest)
	}
	owned, err := s.ownedSeries(u)
	if err != nil {
		return nil, item, err
	}
	if !owned[card.CardSeriesID] {
		g.Cards = append(g.Cards, userdata.Card{CardDatasID: itemID})
		item.IsNew = true
		return g, item, nil
	}
	if m, ok := s.store.LimitBreakMaterials[card.CardSeriesID]; ok && m.LimitBreakMaterialQuantity > 0 {
		g.Items = append(g.Items, userdata.Item{ID: util.NewUUID(), ItemID: m.LimitBreakMaterialID, Num: m.LimitBreakMaterialQuantity})
	}
	return g, item, nil
}

// SetPrizeReceive takes a prize of gacha gacha_series_id (gachaprizes.tsv)
// once u has played it as many times; its items are added.
func (s *GachaService) SetPrizeReceive(u *userdata.User, req *dto.GachaSetPrizeReceiveRequest) (dto.GachaSetPrizeReceiveResponse, error) {
	i := slices.IndexFunc(s.store.GachaPrizes[req.GachaSeriesID], func(p gamedata.GachaPrizesRecord) bool { return p.ID == req.GachaPrizeID })
	if i < 0 {
		return dto.GachaSetPrizeReceiveResponse{}, fmt.Errorf("gacha %d has no prize %d: %w", req.GachaSeriesID, req.GachaPrizeID, ErrBadRequest)
	}
	p := s.store.GachaPrizes[req.GachaSeriesID][i]
	gu, err := s.users.GachaUser(u.ID)
	if err != nil {
		return dto.GachaSetPrizeReceiveResponse{}, err
	}
	if n := gu.Series[req.GachaSeriesID].ExecCount; n < p.GachaPlayCount {
		return dto.GachaSetPrizeReceiveResponse{}, fmt.Errorf("prize %d needs %d plays, not %d: %w", p.ID, p.GachaPlayCount, n, ErrBadRequest)
	}
	g := &userdata.Grant{}
	for _, d := range s.store.GachaPrizeDatas[p.ID] {
		addReward(s.store, g, d.ItemType, d.ItemID, d.ItemNum, fmt.Sprintf("gacha prize %d", p.ID))
	}
	err = s.users.ReceiveGachaPrize(u.ID, p.ID, g)
	if errors.Is(err, userdata.ErrNotEnough) {
		return dto.GachaSetPrizeReceiveResponse{}, fmt.Errorf("%v: %w", err, ErrBadRequest)
	}
	if err != nil {
		return dto.GachaSetPrizeReceiveResponse{}, err
	}
	return dto.GachaSetPrizeReceiveResponse{Result: true}, nil
}

// exchangeCards lists the cards an exchange offers: exchange point
// exchange_id (guarantee point) or select ticket series exchange_id.
func (s *GachaService) exchangeCards(t enums.GachaExchangeType, id int) ([]int, error) {
	now := time.Now()
	var out []int
	switch t {
	case enums.GachaExchangeTypeGuaranteePoint:
		for _, r := range s.exchangeRates(id, 0, now) {
			if r.ExchangeItemType == int(enums.ItemTypeCard) && !slices.Contains(out, r.ExchangeItemID) {
				out = append(out, r.ExchangeItemID)
			}
		}
	case enums.GachaExchangeTypeSelectTicket:
		for _, r := range s.selectTicketRates(id, now) {
			if r.ExchangeItemType == int(enums.ItemTypeCard) && !slices.Contains(out, r.ExchangeItemID) {
				out = append(out, r.ExchangeItemID)
			}
		}
	default:
		return nil, fmt.Errorf("bad exchange type %d: %w", t, ErrBadRequest)
	}
	return out, nil
}

// selectTicketRates is what select ticket series id exchanges for at now.
func (s *GachaService) selectTicketRates(id int, now time.Time) []gamedata.SelectTicketExchangeRateRecord {
	var out []gamedata.SelectTicketExchangeRateRecord
	for _, r := range s.store.SelectTicketRates {
		if r.SelectTicketSeriesID == id && !now.Before(r.StartTime) && now.Before(r.EndTime) {
			out = append(out, r)
		}
	}
	return out
}

func (s *GachaService) cardRarityName(c *gamedata.CardDatasRecord) string {
	return s.rarityName(c.Rarity)
}

func (s *GachaService) rarityName(rarity int) string {
	if s.store.CardRarities != nil {
		if r, ok := s.store.CardRarities.Get(rarity); ok {
			return r.Name
		}
	}
	return ""
}

// GetExchangeCardList lists the cards of an exchange (see exchangeCards).
func (s *GachaService) GetExchangeCardList(u *userdata.User, req *dto.GachaGetExchangeCardListRequest) (dto.GachaGetExchangeCardListResponse, error) {
	ids, err := s.exchangeCards(req.ExchangeType, req.ExchangeID)
	if err != nil {
		return dto.GachaGetExchangeCardListResponse{}, err
	}
	out := []dto.GachaExchangeCard{}
	for _, id := range ids {
		if c := s.store.CardData(id); c != nil {
			out = append(out, dto.GachaExchangeCard{CardDatasID: id, CardRarity: s.cardRarityName(c), CardName: c.Name})
		}
	}
	return dto.GachaGetExchangeCardListResponse{ExchangeCardList: out}, nil
}

// GetExchangeCardHavingList lists the cards of an exchange and whether u
// has each.
func (s *GachaService) GetExchangeCardHavingList(u *userdata.User, req *dto.GachaGetExchangeCardListRequest) (dto.GachaGetExchangeCardHavingListResponse, error) {
	ids, err := s.exchangeCards(req.ExchangeType, req.ExchangeID)
	if err != nil {
		return dto.GachaGetExchangeCardHavingListResponse{}, err
	}
	owned, err := s.ownedSeries(u)
	if err != nil {
		return dto.GachaGetExchangeCardHavingListResponse{}, err
	}
	out := []dto.GachaExchangeCardHavingInfo{}
	for _, id := range ids {
		if c := s.store.CardData(id); c != nil {
			out = append(out, dto.GachaExchangeCardHavingInfo{CardDatasID: id, CardRarity: s.cardRarityName(c), CardName: c.Name, IsHaving: owned[c.CardSeriesID]})
		}
	}
	return dto.GachaGetExchangeCardHavingListResponse{ExchangeCardList: out}, nil
}

// SetSelectTicketExchange spends one select ticket on one of its open
// exchanges (selectticketexchangerate.tsv), granted as a guarantee point
// exchange is.
func (s *GachaService) SetSelectTicketExchange(u *userdata.User, req *dto.GachaSetSelectTicketExchangeRequest) (dto.GachaReceiptResponse, error) {
	now := time.Now()
	i := slices.IndexFunc(s.store.SelectTicketRates, func(r gamedata.SelectTicketExchangeRateRecord) bool { return r.ID == req.SelectTicketExchangeRateID })
	if i < 0 {
		return dto.GachaReceiptResponse{}, fmt.Errorf("no select ticket exchange %d: %w", req.SelectTicketExchangeRateID, ErrBadRequest)
	}
	r := s.store.SelectTicketRates[i]
	ticket, ok := s.store.SelectTickets.Get(r.SelectTicketSeriesID)
	if !ok || now.Before(r.StartTime) || !now.Before(r.EndTime) || now.Before(ticket.StartTime) || !now.Before(ticket.EndTime) {
		return dto.GachaReceiptResponse{}, fmt.Errorf("select ticket exchange %d is closed: %w", r.ID, ErrBadRequest)
	}
	g, item, err := s.exchangeGrant(u, r.ExchangeItemType, r.ExchangeItemID, r.ExchangeItemQuantity)
	if err != nil {
		return dto.GachaReceiptResponse{}, err
	}
	err = s.users.SpendAndGrant(u.ID, ticket.ExchangeTicketID, 1, g)
	if errors.Is(err, userdata.ErrNotEnough) {
		return dto.GachaReceiptResponse{}, fmt.Errorf("%v: %w", err, ErrBadRequest)
	}
	if err != nil {
		return dto.GachaReceiptResponse{}, err
	}
	return dto.GachaReceiptResponse{ReceiptItems: []dto.GachaReceiptItem{item}}, nil
}

// ConfirmTicketExpiredTime acknowledges a gacha ticket expiry notice;
// nothing is recorded.
func (s *GachaService) ConfirmTicketExpiredTime(u *userdata.User, req *dto.GachaConfirmTicketExpiredTimeRequest) (dto.Empty, error) {
	return dto.Empty{}, nil
}

// SelectCardList is the select ticket page (webview): the cards select
// ticket series id exchanges for.
func (s *GachaService) SelectCardList(id int) (dto.GetSelectCardListResponse, error) {
	ticket, ok := s.store.SelectTickets.Get(id)
	if !ok {
		return dto.GetSelectCardListResponse{}, fmt.Errorf("no select ticket series %d: %w", id, ErrBadRequest)
	}
	cards := []dto.SelectCard{}
	for _, r := range s.selectTicketRates(id, time.Now()) {
		c := s.store.CardData(r.ExchangeItemID)
		if r.ExchangeItemType != int(enums.ItemTypeCard) || c == nil {
			continue
		}
		cards = append(cards, dto.SelectCard{Rarity: s.cardRarityName(c), Name: c.Name, Description: c.Description, Quantity: r.ExchangeItemQuantity})
	}
	return dto.GetSelectCardListResponse{
		Cards:            cards,
		SelectTicketList: []dto.SelectTicket{{ExchangeTicketName: ticket.ExchangeTicketName, Cards: cards}},
	}, nil
}
