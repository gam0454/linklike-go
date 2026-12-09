package service

import (
	"errors"
	"fmt"
	"path/filepath"
	"testing"
	"time"

	"link-like-lovelive/internal/dto"
	"link-like-lovelive/internal/enums"
	"link-like-lovelive/internal/gamedata"
	"link-like-lovelive/internal/userdata"
)

// gachaTest has gacha 2 (open, pool, prize at 10 plays, paid-SIsCa daily
// discount), gacha 1 (open, no pool), gacha 3 (open for 24 hours from the
// player's start) and gacha 4 (ended), exchange point 50 of gacha 2, and
// select ticket 70 (item 3003000).
func gachaTest(t *testing.T) (*GachaService, userdata.Store, *userdata.User, string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "user.db")
	users, err := userdata.OpenSQLite(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { users.Close() })
	u, err := users.CreateUser(&userdata.NewUser{
		User:  userdata.User{PlayerID: "PLAYER_A", DeviceSpecificID: "dev-a"},
		Cards: []userdata.Card{{CardDatasID: 111, StyleLevel: 1}}, // series 11, evolved
	})
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	st := &gamedata.Store{
		CardDatas:     gamedata.NewOrderedMap[int, *gamedata.CardDatasRecord](),
		CardRarities:  gamedata.NewOrderedMap[int, *gamedata.CardRaritiesRecord](),
		Items:         gamedata.NewOrderedMap[int, *gamedata.ItemsRecord](),
		GachaSeries:   gamedata.NewOrderedMap[int, *gamedata.GachaSeriesRecord](),
		SelectTickets: gamedata.NewOrderedMap[int, *gamedata.SelectTicketSeriesRecord](),
	}
	for _, c := range []*gamedata.CardDatasRecord{
		{ID: 110, CardSeriesID: 11, Rarity: 5, Name: "A"},
		{ID: 111, CardSeriesID: 11, Rarity: 5, Name: "A+"},
		{ID: 120, CardSeriesID: 12, Rarity: 3, Name: "B"},
	} {
		st.CardDatas.Put(c.ID, c)
	}
	st.CardRarities.Put(5, &gamedata.CardRaritiesRecord{ID: 5, Name: "UR"})
	st.CardRarities.Put(3, &gamedata.CardRaritiesRecord{ID: 3, Name: "R"})
	for _, id := range []int{4001100, 3011002, 3003000, freeSiscaItemID, petalCoinItemID} {
		st.Items.Put(id, &gamedata.ItemsRecord{ID: id})
	}
	open := func(g *gamedata.GachaSeriesRecord) *gamedata.GachaSeriesRecord {
		g.StartTime, g.EndTime = now.Add(-time.Hour), now.Add(time.Hour)
		return g
	}
	st.GachaSeries.Put(2, open(&gamedata.GachaSeriesRecord{ID: 2, GachaExchangePointID: 50, PickUpCardSeriesID1: 11, PickUpCardBonusItemQuantity1: 2}))
	st.GachaSeries.Put(1, open(&gamedata.GachaSeriesRecord{ID: 1}))
	st.GachaSeries.Put(3, open(&gamedata.GachaSeriesRecord{ID: 3, GachaTimeLimitType: 1, AvailableTime: 24}))
	st.GachaSeries.Put(4, &gamedata.GachaSeriesRecord{ID: 4, StartTime: now.Add(-2 * time.Hour), EndTime: now.Add(-time.Hour)})
	st.GachaPools = map[int][]int{2: {110, 120}, 3: {120}, 4: {120}}
	st.GachaPrices = map[int]*gamedata.GachaPriceRecord{2: {ID: 2, SingleGachaPrice: 200, ConsectiveGachaPrice: 2000, ConsectiveGachaTimes: 10,
		PaidSIsCaOnlyGachaFlag: 1, PaidSIsCaOnlyGachaPrice: 50, PaidSIsCaOnlyGachaTimes: 1, PaidSIsCaOnlyGachaPointFlag: 1,
		LimitedPaidGachaCount: 1, GiftBonus: true}}
	// gifts: one member at school, one long graduated
	year := now.In(gameDayZone).Year()
	if now.In(gameDayZone).Month() < time.April {
		year--
	}
	st.Characters = gamedata.NewOrderedMap[int, *gamedata.CharactersRecord]()
	st.Characters.Put(9001, &gamedata.CharactersRecord{ID: 9001, GenerationsID: 103 + year - 2023})
	st.Characters.Put(9002, &gamedata.CharactersRecord{ID: 9002, GenerationsID: 90})
	for i, id := range []int{2001, 2002, 2003, 2004, 2005} {
		st.Items.Put(id, &gamedata.ItemsRecord{ID: id, Rarity: min(i+1, 4), Name: fmt.Sprint("gift", id)})
		ch := 9001
		if id == 2005 {
			ch = 9002
		}
		st.FavoriteGifts = append(st.FavoriteGifts, gamedata.CharacterFavoriteGiftsRecord{ID: i, ItemsID: id, CharactersID: ch, FavoriteRank: 2})
	}
	st.GachaPrizes = map[int][]gamedata.GachaPrizesRecord{2: {{ID: 201, GachaSeriesID: 2, GachaPlayCount: 10}}}
	st.GachaPrizeDatas = map[int64][]gamedata.GachaPrizeDatasRecord{201: {{GachaPrizeID: 201, ItemType: 1, ItemID: 3011002, ItemNum: 10}}}
	st.ExchangePointRates = []gamedata.ExchangePointRateRecord{
		{ID: 501, ExchangePointID: 50, ExchangeItemType: 2, ExchangeItemID: 110, ExchangeItemQuantity: 1, ExchangePrice: 200, GachaSeriesID: 2, StartTime: now.Add(-time.Hour), EndTime: now.Add(time.Hour)},
		{ID: 502, ExchangePointID: 50, ExchangeItemType: 2, ExchangeItemID: 120, ExchangeItemQuantity: 1, ExchangePrice: 100, LimitedCount: 1, GachaSeriesID: 2, StartTime: now.Add(-time.Hour), EndTime: now.Add(time.Hour)},
		{ID: 503, ExchangePointID: 50, ExchangeItemType: 2, ExchangeItemID: 120, ExchangePrice: 1, GachaSeriesID: 2, StartTime: now.Add(-2 * time.Hour), EndTime: now.Add(-time.Hour)},
	}
	st.LimitBreakMaterials = map[int]gamedata.LimitBreakMaterialRateRecord{11: {CardSeriesID: 11, LimitBreakMaterialID: 4001100, LimitBreakMaterialQuantity: 5}}
	st.SelectTickets.Put(70, &gamedata.SelectTicketSeriesRecord{ID: 70, ExchangeTicketName: "T", ExchangeTicketID: 3003000, StartTime: now.Add(-time.Hour), EndTime: now.Add(time.Hour)})
	st.SelectTicketRates = []gamedata.SelectTicketExchangeRateRecord{
		{ID: 7001, SelectTicketSeriesID: 70, ExchangeItemType: 2, ExchangeItemID: 120, ExchangeItemQuantity: 1, StartTime: now.Add(-time.Hour), EndTime: now.Add(time.Hour)},
	}
	st.GachaCampaigns = []gamedata.GachaCampaignsRecord{
		{ID: 900, CampaignType: 1, ConsectiveTimesType: 2, ResetType: 1, PerDayCampaignTimes: 1, GachaSeriesID1: 2, StartTime: now.Add(-time.Hour), EndTime: now.Add(time.Hour)},
		{ID: 901, CampaignType: 1, ConsectiveTimesType: 1, ResetType: 1, PerDayCampaignTimes: 1, GachaSeriesID1: 2, StartTime: now.Add(-2 * time.Hour), EndTime: now.Add(-time.Hour)},
	}
	st.ExchangePointConverts = []gamedata.ExchangePointConvertRecord{
		{ID: 60, ConvertItemType: 1, ConvertItemID: petalCoinItemID, ConvertItemQuantity: 1, ConvertTime: now.Add(-time.Hour)},
		{ID: 50, ConvertItemType: 1, ConvertItemID: petalCoinItemID, ConvertItemQuantity: 1, ConvertTime: now.Add(time.Hour)},
	}
	return NewGachaService(st, users), users, u, path
}

func TestGachaSeriesList(t *testing.T) {
	s, users, u, _ := gachaTest(t)
	r, err := s.GetSeriesList(u)
	if err != nil {
		t.Fatal(err)
	}
	l := r.GachaSeriesList
	if len(l) != 2 || l[0].GachaSeriesID != 2 || l[1].GachaSeriesID != 3 {
		t.Fatalf("series = %+v", l)
	}
	if g := l[0]; len(g.CardList) != 2 || g.RemainingLimitedPaidGachaCount != 1 || !g.IsSingleEnable || g.TimeLimitGachaEndTime != nil ||
		g.ReceivedGachaPrizeList == nil {
		t.Fatalf("gacha 2 = %+v", g)
	}
	if end := l[1].TimeLimitGachaEndTime; end == nil || !end.Equal(u.CreatedAt.Add(24*time.Hour)) {
		t.Fatalf("gacha 3 end = %v", end)
	}
	if len(r.SelectTicketSeriesList) != 0 {
		t.Fatalf("tickets = %+v", r.SelectTicketSeriesList)
	}
	if err := users.AddItem(u.ID, &userdata.Item{ID: "t", ItemID: 3003000, Num: 2}); err != nil {
		t.Fatal(err)
	}
	r, _ = s.GetSeriesList(u)
	if tl := r.SelectTicketSeriesList; len(tl) != 1 || tl[0] != (dto.SelectTicketSeries{SelectTicketSeriesID: 70, UserExchangeTicketNum: 2}) {
		t.Fatalf("tickets = %+v", tl)
	}
	if h, err := s.GetHistory(u); err != nil || h.GachaResultHistoryList == nil || len(h.GachaResultHistoryList) != 0 {
		t.Fatalf("history = %+v, %v", h, err)
	}
}

func TestGachaGuaranteePointExchange(t *testing.T) {
	s, users, u, path := gachaTest(t)
	list := func() []dto.GachaGuaranteePointExchangeItem {
		t.Helper()
		r, err := s.GetGuaranteePointList(u, &dto.GachaGetGuaranteePointListRequest{ExchangePointID: 50, GachaSeriesID: 2})
		if err != nil {
			t.Fatal(err)
		}
		return r.ExchangeItemList
	}
	// The evolved card 111 counts as having card 110.
	if l := list(); len(l) != 2 || l[0] != (dto.GachaGuaranteePointExchangeItem{ExchangePointRateID: 501, RemainingExchangeNum: -1, IsHaving: true}) ||
		l[1] != (dto.GachaGuaranteePointExchangeItem{ExchangePointRateID: 502, RemainingExchangeNum: 1}) {
		t.Fatalf("list = %+v", l)
	}
	exchange := func(id int) (dto.GachaReceiptResponse, error) {
		return s.SetGuaranteePointExchange(u, &dto.GachaSetGuaranteePointExchangeRequest{ExchangePointRateID: id})
	}
	if _, err := exchange(502); !errors.Is(err, ErrBadRequest) {
		t.Fatalf("without points: %v", err)
	}
	if _, err := exchange(503); !errors.Is(err, ErrBadRequest) {
		t.Fatalf("closed: %v", err)
	}
	db, err := openRaw(path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.Exec(`INSERT INTO user_exchange_points VALUES (1, 50, 350)`); err != nil {
		t.Fatal(err)
	}
	r, err := exchange(502)
	if err != nil || len(r.ReceiptItems) != 1 || r.ReceiptItems[0] != (dto.GachaReceiptItem{GetItemType: enums.ItemTypeCard, GetID: 120, GetNum: 1, IsNew: true}) {
		t.Fatalf("new card = %+v, %v", r, err)
	}
	if _, err := exchange(502); !errors.Is(err, ErrBadRequest) {
		t.Fatalf("over the limit: %v", err)
	}
	// An owned card gives its limit break material.
	r, err = exchange(501)
	if err != nil || r.ReceiptItems[0].IsNew {
		t.Fatalf("owned card = %+v, %v", r, err)
	}
	items, _ := users.Items(u.ID)
	if len(items) != 1 || items[0].ItemID != 4001100 || items[0].Num != 5 {
		t.Fatalf("items = %+v", items)
	}
	gu, _ := users.GachaUser(u.ID)
	if gu.ExchangePoints[50] != 50 {
		t.Fatalf("points = %+v", gu.ExchangePoints)
	}
	if l := list(); l[1].RemainingExchangeNum != 0 || !l[1].IsHaving {
		t.Fatalf("list after = %+v", l)
	}
	having, err := s.GetExchangeCardHavingList(u, &dto.GachaGetExchangeCardListRequest{ExchangeType: enums.GachaExchangeTypeGuaranteePoint, ExchangeID: 50})
	if err != nil || len(having.ExchangeCardList) != 2 || having.ExchangeCardList[0] != (dto.GachaExchangeCardHavingInfo{CardDatasID: 110, CardRarity: "UR", CardName: "A", IsHaving: true}) {
		t.Fatalf("having = %+v, %v", having, err)
	}
}

func TestGachaPrizeAndSelectTicket(t *testing.T) {
	s, users, u, path := gachaTest(t)
	prize := func() error {
		_, err := s.SetPrizeReceive(u, &dto.GachaSetPrizeReceiveRequest{GachaSeriesID: 2, GachaPrizeID: 201})
		return err
	}
	if err := prize(); !errors.Is(err, ErrBadRequest) {
		t.Fatalf("before 10 plays: %v", err)
	}
	db, err := openRaw(path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.Exec(`INSERT INTO user_gacha_series (user_id, gacha_series_id, exec_count) VALUES (1, 2, 10)`); err != nil {
		t.Fatal(err)
	}
	if err := prize(); err != nil {
		t.Fatal(err)
	}
	if err := prize(); !errors.Is(err, ErrBadRequest) {
		t.Fatalf("twice: %v", err)
	}
	if r, _ := s.GetSeriesList(u); len(r.GachaSeriesList[0].ReceivedGachaPrizeList) != 1 {
		t.Fatalf("received prizes = %+v", r.GachaSeriesList[0])
	}
	cards, err := s.GetExchangeCardList(u, &dto.GachaGetExchangeCardListRequest{ExchangeType: enums.GachaExchangeTypeSelectTicket, ExchangeID: 70})
	if err != nil || len(cards.ExchangeCardList) != 1 || cards.ExchangeCardList[0].CardDatasID != 120 {
		t.Fatalf("select cards = %+v, %v", cards, err)
	}
	exchange := func() (dto.GachaReceiptResponse, error) {
		return s.SetSelectTicketExchange(u, &dto.GachaSetSelectTicketExchangeRequest{SelectTicketExchangeRateID: 7001})
	}
	if _, err := exchange(); !errors.Is(err, ErrBadRequest) {
		t.Fatalf("without a ticket: %v", err)
	}
	if err := users.AddItem(u.ID, &userdata.Item{ID: "t", ItemID: 3003000, Num: 1}); err != nil {
		t.Fatal(err)
	}
	if r, err := exchange(); err != nil || !r.ReceiptItems[0].IsNew {
		t.Fatalf("exchange = %+v, %v", r, err)
	}
	if c, _ := users.Cards(u.ID); len(c) != 2 {
		t.Fatalf("cards = %+v", c)
	}
	page, err := s.SelectCardList(70)
	if err != nil || len(page.Cards) != 1 || page.Cards[0].Rarity != "R" || page.SelectTicketList[0].ExchangeTicketName != "T" {
		t.Fatalf("page = %+v, %v", page, err)
	}
}

func TestGachaPurchase(t *testing.T) {
	s, users, u, _ := gachaTest(t)
	buy := func(typ enums.GachaSetPurchaseType) (dto.GachaSetPurchaseResponse, error) {
		return s.SetPurchase(u, &dto.GachaSetPurchaseRequest{GachaSeriesID: 2, GachaSetPurchaseType: typ})
	}
	if _, err := buy(enums.GachaSetPurchaseTypeSingle); !errors.Is(err, ErrBadRequest) {
		t.Fatalf("without SIsCa: %v", err)
	}
	u.JewelFree, u.JewelPaidApple = 150, 2100
	if err := users.UpdateUser(u); err != nil {
		t.Fatal(err)
	}
	r, err := buy(enums.GachaSetPurchaseTypeConsective)
	if err != nil {
		t.Fatal(err)
	}
	if len(r.GachaResultList) != 10 || len(r.GachaBonusResultList) != 10 || len(r.GachaSeriesList) == 0 {
		t.Fatalf("10 cards = %+v", r)
	}
	last := r.GachaResultList[9]
	// the 10th card is SR or better: only 110, owned (as 111), a pick up
	if last != (dto.GachaResult{OrderID: 10, CardDatasID: 110, CoinNum: 20, MaterialLimitbreakItemID: 4001100, MaterialLimitbreakNum: 7}) {
		t.Fatalf("10th card = %+v", last)
	}
	if b := r.GachaBonusResultList[9]; b.Grade > 3 {
		t.Fatalf("10th gift = %+v", b)
	}
	news := 0
	for _, c := range r.GachaResultList {
		if c.IsNew {
			news++
		}
	}
	for _, b := range r.GachaBonusResultList {
		if it := b.GachaBonusItemResultList[0]; it.ItemID == 2005 || it.ItemID < 2001 || it.ItemID > 2004 {
			t.Fatalf("gift = %+v", b)
		}
	}
	if r.GachaGuaranteePoint != (dto.GachaGuaranteePoint{ExchangePointID: 50, UserGuaranteePointNumBefore: 0, UserGuaranteePointNumAfter: 10}) {
		t.Fatalf("points = %+v", r.GachaGuaranteePoint)
	}
	got, _ := users.UserByDeviceID("dev-a")
	if got.JewelFree != 0 || got.JewelPaidApple != 250 {
		t.Fatalf("SIsCa = %d free, %d paid", got.JewelFree, got.JewelPaidApple)
	}
	if c, _ := users.Cards(u.ID); len(c) != 1+news {
		t.Fatalf("cards = %+v, %d new", c, news)
	}
	if _, err := buy(enums.GachaSetPurchaseTypePaidSiscaOnly); err != nil {
		t.Fatal(err)
	}
	if _, err := buy(enums.GachaSetPurchaseTypePaidSiscaOnly); !errors.Is(err, ErrBadRequest) {
		t.Fatalf("second paid play today: %v", err)
	}
	list, _ := s.GetSeriesList(u)
	if g := list.GachaSeriesList[0]; g.UserSeriesExecCount != 11 || g.UserExchangePointNum != 11 || g.RemainingLimitedPaidGachaCount != 0 {
		t.Fatalf("series = %+v", g)
	}
	if h, _ := s.GetHistory(u); len(h.GachaResultHistoryList) != 2 || h.GachaResultHistoryList[0].GachaPriceType != enums.GachaPriceTypePaidJewel {
		t.Fatalf("history = %+v", h)
	}

	chance, err := s.GetLotteryChance(u, &dto.GachaGetLotteryChanceRequest{GachaSeriesID: 2})
	if err != nil || len(chance.GachaProbList) != 2 || len(chance.GachaBonusProbList) != 2 {
		t.Fatalf("chance = %+v, %v", chance, err)
	}
	if p := chance.GachaProbList[1]; len(p.GachaProbCardList) != 1 || p.GachaProbCardList[0].Prob != 100*gachaOddsScale {
		t.Fatalf("10th odds = %+v", p)
	}
	sum := 0
	for _, c := range chance.GachaProbList[0].GachaProbCardList {
		sum += c.Prob
	}
	if sum < 100*gachaOddsScale-1 || sum > 100*gachaOddsScale+1 {
		t.Fatalf("odds sum to %d: %+v", sum, chance.GachaProbList[0])
	}
	detail, err := s.Detail(2)
	if err != nil || len(detail.Rates) != 2 || *detail.Giftless || detail.Rates[1].Min != 10 || len(detail.Rates[0].Items) != 6 {
		t.Fatalf("detail = %+v, %v", detail, err)
	}
}

func TestGachaCampaignAndConversion(t *testing.T) {
	s, users, u, path := gachaTest(t)
	db, err := openRaw(path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.Exec(`INSERT INTO user_exchange_points (user_id, exchange_point_id, num) VALUES (1, 60, 7), (1, 50, 3)`); err != nil {
		t.Fatal(err)
	}
	if err := users.AddItem(u.ID, &userdata.Item{ID: "c", ItemID: petalCoinItemID, Num: 2}); err != nil {
		t.Fatal(err)
	}
	list, err := s.GetSeriesList(u)
	if err != nil {
		t.Fatal(err)
	}
	want := dto.ConvertExchangePoint{ExchangePointID: 60, UserExchangePointNum: 7, ConvertItemType: enums.ItemTypeItem,
		ConvertItemID: petalCoinItemID, ConvertItemNumBefore: 2, ConvertItemNumAfter: 9}
	if len(list.ConvertExchangePointList) != 1 || list.ConvertExchangePointList[0] != want {
		t.Fatalf("converted = %+v", list.ConvertExchangePointList)
	}
	if again, _ := s.GetSeriesList(u); len(again.ConvertExchangePointList) != 0 {
		t.Fatalf("converted twice: %+v", again.ConvertExchangePointList)
	}
	g := list.GachaSeriesList[0]
	if g.ConsectiveCampaignID != 900 || g.RemainingConsectiveCampaignCount != 1 || g.SingleCampaignID != 0 || g.UserExchangePointNum != 3 {
		t.Fatalf("series = %+v", g)
	}

	buy := func(typ enums.GachaSetPurchaseType, campaign int) (dto.GachaSetPurchaseResponse, error) {
		return s.SetPurchase(u, &dto.GachaSetPurchaseRequest{GachaSeriesID: 2, GachaSetPurchaseType: typ, CampaignID: campaign})
	}
	if _, err := buy(enums.GachaSetPurchaseTypeSingle, 901); !errors.Is(err, ErrBadRequest) {
		t.Fatalf("closed campaign: %v", err)
	}
	r, err := buy(enums.GachaSetPurchaseTypeConsective, 900) // free, without SIsCa
	if err != nil {
		t.Fatal(err)
	}
	if len(r.GachaResultList) != 10 || len(r.GachaCampaignInfoList) != 1 || r.GachaCampaignInfoList[0] != (dto.GachaCampaignInfo{GachaSeriesID: 2, ConsectiveCampaignID: 900}) {
		t.Fatalf("free 10 = %d cards, campaigns %+v", len(r.GachaResultList), r.GachaCampaignInfoList)
	}
	if _, err := buy(enums.GachaSetPurchaseTypeConsective, 900); !errors.Is(err, ErrBadRequest) {
		t.Fatalf("second free play today: %v", err)
	}
	if h, _ := s.GetHistory(u); len(h.GachaResultHistoryList) != 1 || h.GachaResultHistoryList[0].GachaPriceNum != 0 {
		t.Fatalf("history = %+v", h)
	}
}
