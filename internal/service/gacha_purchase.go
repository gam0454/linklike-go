package service

import (
	"errors"
	"fmt"
	"math"
	"math/rand/v2"
	"slices"
	"time"

	"link-like-lovelive/internal/dto"
	"link-like-lovelive/internal/enums"
	"link-like-lovelive/internal/gamedata"
	"link-like-lovelive/internal/userdata"
	"link-like-lovelive/internal/util"
)

// Gacha odds. They are in no data source: the rarity rates are the
// published ones (UR 3%, SR 18%, R 79%; a gacha with mSR cards, such as
// DREAM INTERLUDE COLLECTION, has mUR 3%, SR 9%, mSR 9%, R 79%). LR and the
// other rarities above UR share the UR rate, mUR is UR. Within a rarity a
// card is as likely as any other, except that pick up cards (the gacha's
// PickUpCardSeriesID1-6) share half of the rate between them. The last card
// of a 10-card play is SR or better: the R rate is left out there.
const (
	gachaRateTop = 3.0  // UR and above (mUR)
	gachaRateSR  = 18.0 // SR, or SR and mSR when the pool has mSR
	gachaRateR   = 79.0
	// gachaPickupShare is the part of a rarity's rate its pick up cards get.
	gachaPickupShare = 0.5
	// gachaGuaranteeDraws is the play size whose last card is SR or better.
	gachaGuaranteeDraws = 10
	// gachaOddsScale is the unit of the odds the client is sent:
	// thousandths of a percent (3% is 3000).
	gachaOddsScale = 1000
	// petalCoinItemID is ペタルコイン, given for a duplicate card.
	petalCoinItemID = 3007001
)

// gachaTier is a group of rarities drawn at one rate.
type gachaTier int

const (
	gachaTierR gachaTier = iota
	gachaTierSR
	gachaTierMSR
	gachaTierTop
)

func cardGachaTier(rarity int) gachaTier {
	switch enums.Rarity(rarity) {
	case enums.RarityR, enums.RarityUC, enums.RarityC:
		return gachaTierR
	case enums.RaritySR:
		return gachaTierSR
	case enums.RarityMSR:
		return gachaTierMSR
	}
	return gachaTierTop
}

// duplicateCoins is the petal coins a duplicate card of tier t gives.
func duplicateCoins(t gachaTier) int {
	switch t {
	case gachaTierR:
		return 1
	case gachaTierSR, gachaTierMSR:
		return 3
	}
	return 20
}

// gachaGiftGrade is a gift bonus grade: Prob percent of cards get Num of a
// gift of item rarity ItemRarity (items.tsv: 1 is 100 pt … 4 is 10000 pt).
type gachaGiftGrade struct {
	Grade, Prob, ItemRarity, Num int
}

// Gift bonus odds, as published: per card, and for the last card of a
// 10-card play (3rd grade or better).
var (
	gachaGiftGrades = []gachaGiftGrade{
		{1, 1, 4, 1}, {2, 3, 3, 5}, {3, 5, 3, 3}, {4, 9, 2, 3}, {5, 22, 2, 2}, {6, 60, 1, 5},
	}
	gachaGiftGradesLast = []gachaGiftGrade{
		{1, 1, 4, 1}, {2, 3, 3, 5}, {3, 96, 3, 3},
	}
)

// gachaOdds is the chance (percent) of one card.
type gachaOdds struct {
	CardDatasID int
	Card        *gamedata.CardDatasRecord
	Tier        gachaTier
	Pickup      bool
	Prob        float64
}

// odds is the chance of each card of gacha g's pool (pool order), for any
// card (guaranteed false) or the last card of a 10-card play.
func (s *GachaService) odds(g *gamedata.GachaSeriesRecord, guaranteed bool) []gachaOdds {
	pickup := map[int]bool{}
	for _, id := range []int{g.PickUpCardSeriesID1, g.PickUpCardSeriesID2, g.PickUpCardSeriesID3,
		g.PickUpCardSeriesID4, g.PickUpCardSeriesID5, g.PickUpCardSeriesID6} {
		if id != 0 {
			pickup[id] = true
		}
	}
	var out []gachaOdds
	type group struct{ cards, pickups int }
	groups := map[gachaTier]*group{}
	for _, id := range s.store.GachaPools[g.ID] {
		c := s.store.CardData(id)
		if c == nil {
			continue
		}
		o := gachaOdds{CardDatasID: id, Card: c, Tier: cardGachaTier(c.Rarity), Pickup: pickup[c.CardSeriesID]}
		if guaranteed && o.Tier == gachaTierR {
			continue
		}
		if groups[o.Tier] == nil {
			groups[o.Tier] = &group{}
		}
		groups[o.Tier].cards++
		if o.Pickup {
			groups[o.Tier].pickups++
		}
		out = append(out, o)
	}
	rates := map[gachaTier]float64{gachaTierTop: gachaRateTop, gachaTierSR: gachaRateSR, gachaTierR: gachaRateR}
	if groups[gachaTierMSR] != nil {
		rates[gachaTierSR], rates[gachaTierMSR] = gachaRateSR/2, gachaRateSR/2
	}
	total := 0.0
	for t, r := range rates {
		if groups[t] == nil {
			delete(rates, t)
			continue
		}
		total += r
	}
	for i := range out {
		o := &out[i]
		gr, rate := groups[o.Tier], rates[o.Tier]*100/total
		switch {
		case gr.pickups == 0 || gr.pickups == gr.cards:
			o.Prob = rate / float64(gr.cards)
		case o.Pickup:
			o.Prob = rate * gachaPickupShare / float64(gr.pickups)
		default:
			o.Prob = rate * (1 - gachaPickupShare) / float64(gr.cards-gr.pickups)
		}
	}
	return out
}

func drawCard(odds []gachaOdds) gachaOdds {
	total := 0.0
	for _, o := range odds {
		total += o.Prob
	}
	x := rand.Float64() * total
	for _, o := range odds {
		if x < o.Prob {
			return o
		}
		x -= o.Prob
	}
	return odds[len(odds)-1]
}

// giftItems is the gifts of each item rarity a gift bonus gives now: those
// that one member at school (the three newest classes; a class's year
// starts in April) likes best.
func (s *GachaService) giftItems(now time.Time) map[int][]*gamedata.ItemsRecord {
	jst := now.In(gameDayZone)
	year := jst.Year()
	if jst.Month() < time.April {
		year--
	}
	generation := 103 + year - 2023 // 103期 is the class of 2023
	best := map[int][]int{}         // item: characters liking it best
	for _, f := range s.store.FavoriteGifts {
		if f.FavoriteRank == 2 {
			best[f.ItemsID] = append(best[f.ItemsID], f.CharactersID)
		}
	}
	out := map[int][]*gamedata.ItemsRecord{}
	for id, chars := range best {
		if len(chars) != 1 || s.store.Characters == nil {
			continue
		}
		c, ok := s.store.Characters.Get(chars[0])
		if !ok || c.GenerationsID < generation-2 || c.GenerationsID > generation {
			continue
		}
		if it, ok := s.store.Items.Get(id); ok {
			out[it.Rarity] = append(out[it.Rarity], it)
		}
	}
	for _, list := range out {
		slices.SortFunc(list, func(a, b *gamedata.ItemsRecord) int { return a.ID - b.ID })
	}
	return out
}

func drawGift(grades []gachaGiftGrade, gifts map[int][]*gamedata.ItemsRecord) (gachaGiftGrade, *gamedata.ItemsRecord) {
	total := 0
	for _, g := range grades {
		if len(gifts[g.ItemRarity]) > 0 {
			total += g.Prob
		}
	}
	if total == 0 {
		return gachaGiftGrade{}, nil
	}
	x := rand.IntN(total)
	for _, g := range grades {
		list := gifts[g.ItemRarity]
		if len(list) == 0 {
			continue
		}
		if x < g.Prob {
			return g, list[rand.IntN(len(list))]
		}
		x -= g.Prob
	}
	return gachaGiftGrade{}, nil
}

// gachaPlay is what a play of gacha g of one purchase type costs and draws.
type gachaPlay struct {
	draws     int
	price     userdata.GachaPurchase
	priceType enums.GachaPriceType
	priceNum  int64
	points    bool
}

func (s *GachaService) gachaPlay(g *gamedata.GachaSeriesRecord, t enums.GachaSetPurchaseType, now time.Time) (gachaPlay, error) {
	p := s.store.GachaPrices[g.ID]
	var play gachaPlay
	switch t {
	case enums.GachaSetPurchaseTypeSingle, enums.GachaSetPurchaseTypeConsective:
		if p == nil {
			return play, fmt.Errorf("gacha %d has no SIsCa price: %w", g.ID, ErrBadRequest)
		}
		play.draws, play.priceNum = 1, int64(p.SingleGachaPrice)
		if t == enums.GachaSetPurchaseTypeConsective {
			play.draws, play.priceNum = p.ConsectiveGachaTimes, int64(p.ConsectiveGachaPrice)
		}
		play.price.Jewel, play.priceType, play.points = play.priceNum, enums.GachaPriceTypeAllJewel, true
	case enums.GachaSetPurchaseTypePaidSiscaOnly:
		if p == nil || p.PaidSIsCaOnlyGachaFlag != 1 {
			return play, fmt.Errorf("gacha %d has no paid SIsCa play: %w", g.ID, ErrBadRequest)
		}
		play.draws, play.priceNum = p.PaidSIsCaOnlyGachaTimes, int64(p.PaidSIsCaOnlyGachaPrice)
		play.price.PaidJewel, play.priceType, play.points = play.priceNum, enums.GachaPriceTypePaidJewel, p.PaidSIsCaOnlyGachaPointFlag == 1
		if p.LimitedPaidGachaCount > 0 {
			play.price.PaidDay, _ = gameDay(now)
			play.price.PaidLimit = p.LimitedPaidGachaCount
		}
	case enums.GachaSetPurchaseTypeSingleTicket, enums.GachaSetPurchaseTypeConsectiveTicket:
		tk := s.store.TicketOnlyGachas[g.ID]
		if tk == nil {
			return play, fmt.Errorf("gacha %d has no ticket play: %w", g.ID, ErrBadRequest)
		}
		play.draws, play.priceNum = max(tk.ConsectiveGachaTimes, 1), int64(tk.TicketNum)
		play.price.TicketItemID, play.price.TicketNum = tk.GachaTicketID, play.priceNum
		play.priceType, play.points = enums.GachaPriceTypeCommonTicket, true
	default:
		return play, fmt.Errorf("bad purchase type %d: %w", t, ErrBadRequest)
	}
	if play.draws <= 0 {
		return play, fmt.Errorf("gacha %d: purchase type %d draws no card: %w", g.ID, t, ErrBadRequest)
	}
	return play, nil
}

// SetPurchase plays gacha gacha_series_id: pays its price, draws its cards
// (see odds), adds new cards and, for a duplicate, petal coins and the
// card's limit break material (limitbreakmaterialrate.tsv, plus the
// gacha's PickUpCardBonusItemQuantity for a pick up card); one exchange
// point per card, a gift bonus per card on a gift bonus gacha, and the play
// goes to the history. Campaigns are not implemented.
func (s *GachaService) SetPurchase(u *userdata.User, req *dto.GachaSetPurchaseRequest) (dto.GachaSetPurchaseResponse, error) {
	now := time.Now()
	g := s.playableSeries(u, req.GachaSeriesID, now)
	if g == nil {
		return dto.GachaSetPurchaseResponse{}, fmt.Errorf("gacha %d is not open: %w", req.GachaSeriesID, ErrBadRequest)
	}
	play, err := s.gachaPlay(g, req.GachaSetPurchaseType, now)
	if err != nil {
		return dto.GachaSetPurchaseResponse{}, err
	}
	owned, err := s.ownedSeries(u)
	if err != nil {
		return dto.GachaSetPurchaseResponse{}, err
	}
	normal, last := s.odds(g, false), s.odds(g, true)
	if len(normal) == 0 {
		return dto.GachaSetPurchaseResponse{}, fmt.Errorf("gacha %d has no cards: %w", g.ID, ErrBadRequest)
	}
	var gifts map[int][]*gamedata.ItemsRecord
	if p := s.store.GachaPrices[g.ID]; p != nil && p.GiftBonus {
		gifts = s.giftItems(now)
	}

	grant := &userdata.Grant{}
	resp := dto.GachaSetPurchaseResponse{
		GachaResultList:       []dto.GachaResult{},
		GachaBonusResultList:  []dto.GachaBonusResult{},
		GachaCampaignInfoList: []dto.GachaCampaignInfo{},
	}
	history := userdata.GachaHistory{GachaSeriesID: g.ID, PlayedAt: now, PriceType: int(play.priceType), PriceNum: play.priceNum}
	coins := 0
	for i := 1; i <= play.draws; i++ {
		lastCard := play.draws >= gachaGuaranteeDraws && i == play.draws
		odds := normal
		if lastCard && len(last) > 0 {
			odds = last
		}
		o := drawCard(odds)
		r := dto.GachaResult{OrderID: i, CardDatasID: o.CardDatasID, IsNew: !owned[o.Card.CardSeriesID]}
		m, hasMaterial := s.store.LimitBreakMaterials[o.Card.CardSeriesID]
		if hasMaterial {
			r.MaterialLimitbreakItemID = m.LimitBreakMaterialID
		}
		if r.IsNew {
			owned[o.Card.CardSeriesID] = true
			grant.Cards = append(grant.Cards, userdata.Card{CardDatasID: o.CardDatasID})
		} else {
			r.CoinNum = int64(duplicateCoins(o.Tier))
			coins += int(r.CoinNum)
			if n := m.LimitBreakMaterialQuantity + pickupBonus(g, o.Card.CardSeriesID); hasMaterial && n > 0 {
				r.MaterialLimitbreakNum = n
				grant.Items = append(grant.Items, userdata.Item{ID: util.NewUUID(), ItemID: m.LimitBreakMaterialID, Num: n})
			}
		}
		resp.GachaResultList = append(resp.GachaResultList, r)
		card := userdata.GachaHistoryCard{CardDatasID: o.CardDatasID}
		if gifts != nil {
			grades := gachaGiftGrades
			if lastCard {
				grades = gachaGiftGradesLast
			}
			if grade, item := drawGift(grades, gifts); item != nil {
				resp.GachaBonusResultList = append(resp.GachaBonusResultList, dto.GachaBonusResult{
					OrderID: i, Grade: grade.Grade,
					GachaBonusItemResultList: []dto.GachaBonusItemResult{{ItemType: enums.ItemTypeItem, ItemID: item.ID, ItemNum: grade.Num}},
				})
				card.Bonus = []userdata.GachaBonusItem{{Type: int(enums.ItemTypeItem), ItemID: item.ID, Num: grade.Num}}
				grant.Items = append(grant.Items, userdata.Item{ID: util.NewUUID(), ItemID: item.ID, Num: grade.Num})
			}
		}
		history.Results = append(history.Results, card)
	}
	if coins > 0 {
		grant.Items = append(grant.Items, userdata.Item{ID: util.NewUUID(), ItemID: petalCoinItemID, Num: coins})
	}

	p := play.price
	p.GachaSeriesID, p.Draws, p.LimitedMax = g.ID, play.draws, g.LimitedGachaCount
	p.ExchangePointID = g.GachaExchangePointID
	if play.points {
		p.Points = int64(play.draws)
	}
	p.Grant, p.History = grant, history
	before, err := s.users.PurchaseGacha(u.ID, &p)
	if errors.Is(err, userdata.ErrNotEnough) {
		return dto.GachaSetPurchaseResponse{}, fmt.Errorf("%v: %w", err, ErrBadRequest)
	}
	if err != nil {
		return dto.GachaSetPurchaseResponse{}, err
	}
	resp.GachaGuaranteePoint = dto.GachaGuaranteePoint{ExchangePointID: g.GachaExchangePointID}
	if g.GachaExchangePointID != 0 {
		resp.GachaGuaranteePoint.UserGuaranteePointNumBefore = before
		resp.GachaGuaranteePoint.UserGuaranteePointNumAfter = before + p.Points
	}
	gu, err := s.users.GachaUser(u.ID)
	if err != nil {
		return dto.GachaSetPurchaseResponse{}, err
	}
	if resp.GachaSeriesList, err = s.seriesList(u, gu, now); err != nil {
		return dto.GachaSetPurchaseResponse{}, err
	}
	return resp, nil
}

// pickupBonus is the extra limit break material a duplicate of pick up card
// series cardSeriesID gives in gacha g.
func pickupBonus(g *gamedata.GachaSeriesRecord, cardSeriesID int) int {
	for _, p := range [][2]int{
		{g.PickUpCardSeriesID1, g.PickUpCardBonusItemQuantity1}, {g.PickUpCardSeriesID2, g.PickUpCardBonusItemQuantity2},
		{g.PickUpCardSeriesID3, g.PickUpCardBonusItemQuantity3}, {g.PickUpCardSeriesID4, g.PickUpCardBonusItemQuantity4},
		{g.PickUpCardSeriesID5, g.PickUpCardBonusItemQuantity5}, {g.PickUpCardSeriesID6, g.PickUpCardBonusItemQuantity6},
	} {
		if p[0] != 0 && p[0] == cardSeriesID {
			return p[1]
		}
	}
	return 0
}

// playableSeries is gacha id if u can play it now, else nil.
func (s *GachaService) playableSeries(u *userdata.User, id int, now time.Time) *gamedata.GachaSeriesRecord {
	for _, g := range s.playable(u, now) {
		if g.ID == id {
			return g
		}
	}
	return nil
}

func oddsUnits(prob float64) int { return int(math.Round(prob * gachaOddsScale)) }

// rarityOdds sums odds by card rarity, highest rarity first.
func (s *GachaService) rarityOdds(odds []gachaOdds) []dto.GachaProbRarity {
	sum := map[int]float64{}
	var rarities []int
	for _, o := range odds {
		if _, ok := sum[o.Card.Rarity]; !ok {
			rarities = append(rarities, o.Card.Rarity)
		}
		sum[o.Card.Rarity] += o.Prob
	}
	slices.SortFunc(rarities, func(a, b int) int {
		ta, tb := cardGachaTier(a), cardGachaTier(b)
		if ta != tb {
			return int(tb - ta)
		}
		return b - a
	})
	out := []dto.GachaProbRarity{}
	for _, r := range rarities {
		out = append(out, dto.GachaProbRarity{Rarity: s.rarityName(r), Prob: oddsUnits(sum[r])})
	}
	return out
}

// sortedOdds is odds highest rarity first, pick up cards first, then pool
// order.
func sortedOdds(odds []gachaOdds) []gachaOdds {
	out := slices.Clone(odds)
	slices.SortStableFunc(out, func(a, b gachaOdds) int {
		if a.Tier != b.Tier {
			return int(b.Tier - a.Tier)
		}
		if a.Pickup != b.Pickup {
			if a.Pickup {
				return -1
			}
			return 1
		}
		return 0
	})
	return out
}

// gachaOddsSection is a gacha's odds: any card, and for a gacha with a
// 10-card play the last card of it (min, max: the cards they apply to).
type gachaOddsSection struct {
	title      string
	min, max   int
	odds       []gachaOdds
	giftGrades []gachaGiftGrade
}

func (s *GachaService) oddsSections(g *gamedata.GachaSeriesRecord) []gachaOddsSection {
	draws := 1
	if p := s.store.GachaPrices[g.ID]; p != nil {
		draws = max(draws, p.ConsectiveGachaTimes)
	}
	if draws < gachaGuaranteeDraws {
		return []gachaOddsSection{{title: "", min: 1, max: draws, odds: s.odds(g, false), giftGrades: gachaGiftGrades}}
	}
	return []gachaOddsSection{
		{title: fmt.Sprintf("1～%d枚目", draws-1), min: 1, max: draws - 1, odds: s.odds(g, false), giftGrades: gachaGiftGrades},
		{title: fmt.Sprintf("%d枚目", draws), min: draws, max: draws, odds: s.odds(g, true), giftGrades: gachaGiftGradesLast},
	}
}

func (s *GachaService) openSeries(id int, now time.Time) (*gamedata.GachaSeriesRecord, error) {
	if s.store.GachaSeries != nil {
		if g, ok := s.store.GachaSeries.Get(id); ok && !now.Before(g.StartTime) && now.Before(g.EndTime) && len(s.store.GachaPools[id]) > 0 {
			return g, nil
		}
	}
	return nil, fmt.Errorf("gacha %d is not open: %w", id, ErrBadRequest)
}

// GetLotteryChance is the odds of gacha gacha_series_id's cards and gift
// bonus (see odds and gachaGiftGrades), in thousandths of a percent.
func (s *GachaService) GetLotteryChance(u *userdata.User, req *dto.GachaGetLotteryChanceRequest) (dto.GachaGetLotteryChanceResponse, error) {
	now := time.Now()
	g, err := s.openSeries(req.GachaSeriesID, now)
	if err != nil {
		return dto.GachaGetLotteryChanceResponse{}, err
	}
	resp := dto.GachaGetLotteryChanceResponse{GachaProbList: []dto.GachaProb{}, GachaBonusProbList: []dto.GachaBonusProb{}}
	var gifts map[int][]*gamedata.ItemsRecord
	if p := s.store.GachaPrices[g.ID]; p != nil && p.GiftBonus {
		gifts = s.giftItems(now)
	}
	order := map[int]int{}
	for i, id := range s.store.GachaPools[g.ID] {
		order[id] = i + 1
	}
	for _, sec := range s.oddsSections(g) {
		prob := dto.GachaProb{Title: sec.title, GachaProbRarityList: s.rarityOdds(sec.odds), GachaProbCardList: []dto.GachaProbCard{}}
		for _, o := range sortedOdds(sec.odds) {
			prob.GachaProbCardList = append(prob.GachaProbCardList, dto.GachaProbCard{
				CardDatasID: o.CardDatasID, CardRarity: s.cardRarityName(o.Card), CardName: o.Card.Name,
				Prob: oddsUnits(o.Prob), OrderID: order[o.CardDatasID],
			})
		}
		resp.GachaProbList = append(resp.GachaProbList, prob)
		if gifts != nil {
			bonus := dto.GachaBonusProb{Title: sec.title, GachaBonusList: []dto.GachaBonus{}}
			for _, gr := range sec.giftGrades {
				b := dto.GachaBonus{Grade: gr.Grade, Prob: gr.Prob * gachaOddsScale, GachaBonusItemList: []dto.GachaBonusItem{}}
				for _, it := range gifts[gr.ItemRarity] {
					b.GachaBonusItemList = append(b.GachaBonusItemList, dto.GachaBonusItem{ItemType: enums.ItemTypeItem, ItemID: it.ID, ItemName: it.Name, ItemNum: gr.Num})
				}
				bonus.GachaBonusList = append(bonus.GachaBonusList, b)
			}
			resp.GachaBonusProbList = append(resp.GachaBonusProbList, bonus)
		}
	}
	return resp, nil
}

// Detail is the gacha detail page (webview) of gacha id: its odds as
// GetLotteryChance gives them.
func (s *GachaService) Detail(id int) (dto.GetGachaDetailResponse, error) {
	now := time.Now()
	g, err := s.openSeries(id, now)
	if err != nil {
		return dto.GetGachaDetailResponse{}, err
	}
	p := s.store.GachaPrices[g.ID]
	giftless := p == nil || !p.GiftBonus
	paidLimited := p != nil && p.PaidSIsCaOnlyGachaFlag == 1
	resp := dto.GetGachaDetailResponse{Title: g.GachaSeriesName, Giftless: &giftless, Paidlimited: &paidLimited, Notice: g.NoticeText, Rates: []dto.Rate{}}
	var gifts map[int][]*gamedata.ItemsRecord
	if !giftless {
		gifts = s.giftItems(now)
	}
	for _, sec := range s.oddsSections(g) {
		rate := dto.Rate{Min: sec.min, Max: sec.max, Rarities: []dto.RarityOdds{}, Cards: []dto.CardOdds{}, Items: []dto.ItemOdds{}}
		for _, r := range s.rarityOdds(sec.odds) {
			rate.Rarities = append(rate.Rarities, dto.RarityOdds{Name: r.Rarity, Odds: r.Prob})
		}
		for _, o := range sortedOdds(sec.odds) {
			pickup := o.Pickup
			rate.Cards = append(rate.Cards, dto.CardOdds{
				Rarity: s.cardRarityName(o.Card), Name: o.Card.Name, Description: o.Card.Description,
				Pickup: &pickup, Odds: oddsUnits(o.Prob),
			})
		}
		for _, gr := range sec.giftGrades {
			list := gifts[gr.ItemRarity]
			for _, it := range list {
				rate.Items = append(rate.Items, dto.ItemOdds{Rank: gr.Grade, Name: it.Name, Quantity: gr.Num,
					Odds: oddsUnits(float64(gr.Prob) / float64(len(list)))})
			}
		}
		resp.Rates = append(resp.Rates, rate)
	}
	return resp, nil
}
