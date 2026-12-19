package service

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"

	"link-like-lovelive/internal/dto"
	"link-like-lovelive/internal/enums"
	"link-like-lovelive/internal/gamedata"
	"link-like-lovelive/internal/userdata"
	"link-like-lovelive/internal/util"
)

// The school idol stage Live Grand Prix (quest type 6). Each grand prix
// has three series (ステージA, B, C) of four stages (ranks 1-4). Every live
// earns grand prix points:
//
//	point = score × rank bonus × fan bonus × release bonus × singer count
//	        × play count ÷ 1000
//
// (rates in 1/10000). A series' best point of the day counts; at the end
// of each game day the players are ranked by the sum of their three bests
// and get a ranking score by rank (grandprixdailypoints.tsv). From 105期
// a day's score is never less than a share of the day before's once they
// have played (gpGuaranteeRate); before it a series' best of a day is
// never less than its safety points (セーフティPt., gpSafetyRate). The
// ranking scores add up to the personal total, whose rank gives the rewards when the
// grand prix ends.
const (
	questTypeGrandPrix = 6

	// gpReleaseStageClear opens a stage on the game day after the stage of
	// ConditionsValue was cleared (rank 1 is open from the first day).
	gpReleaseAlways     = 0
	gpReleaseStageClear = 1

	gpRateOne = 10000 // x1 in the grand prix rates

	// gpPointDivisor divides score × rates into points.
	gpPointDivisor = 1000

	// gpSafetyRate is a series' safety points before 105期: in percent of
	// the best single play of the series so far.
	gpSafetyRate = 80

	gpRewardPersonal = 1 // grandprixrewards.tsv grand_prix_reward_type

	gpDailyPointsByRank  = 1 // grandprixdailypoints.tsv calculation_type
	gpDailyPointsByRatio = 2

	// Ranking types (the client's GrandPrixRankingType) the server ranks.
	gpRankingPersonalPoint = 2
	gpRankingDailyStageA   = 10
	gpRankingYesterday     = 20
	gpRankingToday         = 21

	gpRankingListSize = 100
)

// gpSingerCountRates is the point rate by the number of the song's singers
// (index 1-12): 21/(2n+5) rounded down to two decimals, as the official
// 1: ×3.00, 2: ×2.33, 3: ×1.90, 4: ×1.61, 8: ×1.00 and 11: ×0.77 are.
var gpSingerCountRates = []int{0, 30000, 23300, 19000, 16100, 14000, 12300, 11000, 10000, 9100, 8400, 7700, 7200}

// gpPlayCountRate is the point rate of a series' nth counted live of the
// day: ×1.00 for the first three, then ×0.95, ×0.92 and 0.03 less each
// time down to ×0.50.
func gpPlayCountRate(n int) int {
	switch {
	case n <= 3:
		return gpRateOne
	case n == 4:
		return 9500
	}
	return max(9200-300*(n-5), 5000)
}

// questGrandPrix is grand prix id if it has school idol stage series.
func (s *QuestService) questGrandPrix(id int) (*gamedata.GrandPrixRecord, []gamedata.GrandPrixQuestSeriesRecord, error) {
	if s.store.GrandPrix != nil {
		if gp, ok := s.store.GrandPrix.Get(id); ok && len(s.store.GrandPrixQuestSeries[id]) > 0 {
			return gp, s.store.GrandPrixQuestSeries[id], nil
		}
	}
	return nil, nil, fmt.Errorf("no school idol stage grand prix %d: %w", id, ErrBadRequest)
}

// currentQuestGrandPrix is the school idol stage grand prix announced at
// now (the latest to start), or nil.
func (s *QuestService) currentQuestGrandPrix(now time.Time) *gamedata.GrandPrixRecord {
	if s.store.GrandPrix == nil {
		return nil
	}
	var cur *gamedata.GrandPrixRecord
	for _, gp := range s.store.GrandPrix.Values() {
		if len(s.store.GrandPrixQuestSeries[gp.ID]) == 0 || now.Before(gp.InfoStartTime) || !now.Before(gp.InfoEndTime) {
			continue
		}
		if cur == nil || gp.StartTime.After(cur.StartTime) {
			cur = gp
		}
	}
	return cur
}

// gpDays is the game days grand prix gp is played on.
func gpDays(gp *gamedata.GrandPrixRecord) []string {
	var out []string
	last := gameDayOf(gp.EndTime.Add(-time.Nanosecond))
	for t := gp.StartTime; ; t = t.Add(24 * time.Hour) {
		d := gameDayOf(t)
		out = append(out, d)
		if d >= last {
			return out
		}
	}
}

// gpState is a grand prix as u sees it at now: every player's daily
// records and u's stages.
type gpState struct {
	gp     *gamedata.GrandPrixRecord
	series []gamedata.GrandPrixQuestSeriesRecord
	days   []userdata.GrandPrixQuestDay
	stages map[int]userdata.GrandPrixQuestStage
	user   int64
	now    time.Time
	today  string
	safety bool // the series' bests of finished days get safety points
}

func (s *QuestService) gpState(u *userdata.User, gp *gamedata.GrandPrixRecord, now time.Time) (*gpState, error) {
	series := s.store.GrandPrixQuestSeries[gp.ID]
	ids := make([]int, len(series))
	for i, se := range series {
		ids[i] = se.ID
	}
	days, err := s.users.GrandPrixQuestDays(ids)
	if err != nil {
		return nil, err
	}
	stages, err := s.users.GrandPrixQuestStages(u.ID)
	if err != nil {
		return nil, err
	}
	return &gpState{gp: gp, series: series, days: days, stages: stages, user: u.ID, now: now, today: gameDayOf(now),
		safety: s.safetyPoints(gp)}, nil
}

// day is player userID's record of series seriesID on game day day.
func (g *gpState) day(userID int64, seriesID int, day string) userdata.GrandPrixQuestDay {
	for _, d := range g.days {
		if d.UserID == userID && d.SeriesID == seriesID && d.Day == day {
			return d
		}
	}
	return userdata.GrandPrixQuestDay{UserID: userID, SeriesID: seriesID, Day: day}
}

// totals is every player's sum of best points on day (players who
// earned points only), or of series seriesID's best when it is not 0.
// With safety points a finished day's best of a series is at least
// gpSafetyRate% of the player's best play of the series up to that day,
// played that day or not.
func (g *gpState) totals(day string, seriesID int) map[int64]int64 {
	type key struct {
		user   int64
		series int
	}
	bests, safety := map[key]int64{}, map[key]int64{}
	finished := day < g.today || !g.now.Before(g.gp.EndTime)
	for _, d := range g.days {
		if seriesID != 0 && d.SeriesID != seriesID || d.BestPoint <= 0 {
			continue
		}
		k := key{d.UserID, d.SeriesID}
		if d.Day == day {
			bests[k] = d.BestPoint
		}
		if g.safety && finished && d.Day <= day {
			safety[k] = max(safety[k], d.BestPoint*gpSafetyRate/100)
		}
	}
	for k, p := range safety {
		bests[k] = max(bests[k], p)
	}
	out := map[int64]int64{}
	for k, p := range bests {
		if p > 0 {
			out[k.user] += p
		}
	}
	return out
}

// rankIn is userID's rank in totals (ties share a rank; 0 without points)
// and how many players have points.
func rankIn(totals map[int64]int64, userID int64) (int, int) {
	mine, ok := totals[userID]
	if !ok {
		return 0, len(totals)
	}
	rank := 1
	for _, t := range totals {
		if t > mine {
			rank++
		}
	}
	return rank, len(totals)
}

// rankingScore is the ranking score of daily rank rank of players.
func (s *QuestService) rankingScore(rank, players int) int64 {
	if rank <= 0 {
		return 0
	}
	byRank := 0
	for _, r := range s.store.GrandPrixDailyPoints {
		if r.CalculationType != gpDailyPointsByRank {
			continue
		}
		byRank = max(byRank, r.MaxRank)
		if r.MinRank <= rank && rank <= r.MaxRank {
			return r.BasePoint + r.AdditionalPoint*int64(r.MaxRank-rank)
		}
	}
	if rank <= byRank || players <= 0 {
		return 0
	}
	ratio := (rank*gpRateOne + players - 1) / players // top ratio in 1/10000, rounded up
	for _, r := range s.store.GrandPrixDailyPoints {
		if r.CalculationType == gpDailyPointsByRatio && r.MinRank <= ratio && ratio <= r.MaxRank {
			return r.BasePoint + r.AdditionalPoint*int64(r.MaxRank-ratio)
		}
	}
	return 0
}

// The grand prix rules by when they were held (JST): セーフティPt. until
// 104期, then a ranking score floor of 75% of the day before, 90% from
// July 2025.
var (
	gpTerm105Start   = time.Date(2025, 4, 1, 0, 0, 0, 0, gameDayZone)
	gpGuarantee90For = time.Date(2025, 7, 1, 0, 0, 0, 0, gameDayZone)
)

// gpGuaranteeRate is the least ranking score of a day of g, in percent of
// the day before's (0: none).
func (s *QuestService) gpGuaranteeRate(g *gpState) int64 {
	switch held := s.store.GrandPrixHeldAt(g.gp); {
	case held.Before(gpTerm105Start):
		return 0
	case held.Before(gpGuarantee90For):
		return 75
	}
	return 90
}

// safetyPoints tells whether gp pays safety points (before 105期).
func (s *QuestService) safetyPoints(gp *gamedata.GrandPrixRecord) bool {
	return s.store.GrandPrixHeldAt(gp).Before(gpTerm105Start)
}

// gpDayScore is a player's ranking score of one finished game day.
type gpDayScore struct {
	day       string
	score     int64
	guarantee bool
}

// finishedDays is the grand prix days that are over at now.
func (g *gpState) finishedDays() []string {
	var out []string
	for _, d := range gpDays(g.gp) {
		if d < g.today || !g.now.Before(g.gp.EndTime) {
			out = append(out, d)
		}
	}
	return out
}

// dayScores is player userID's ranking scores of the finished days, from
// the first day they played.
func (s *QuestService) dayScores(g *gpState, userID int64) []gpDayScore {
	var out []gpDayScore
	var prev int64
	played := false
	rate := s.gpGuaranteeRate(g)
	for _, day := range g.finishedDays() {
		rank, players := rankIn(g.totals(day, 0), userID)
		score := s.rankingScore(rank, players)
		played = played || rank > 0
		if !played {
			continue
		}
		e := gpDayScore{day: day, score: score}
		if least := prev * rate / 100; score < least {
			e.score, e.guarantee = least, true
		}
		prev = e.score
		out = append(out, e)
	}
	return out
}

// totalScore is player userID's personal total point.
func (s *QuestService) totalScore(g *gpState, userID int64) int64 {
	var sum int64
	for _, d := range s.dayScores(g, userID) {
		sum += d.score
	}
	return sum
}

// personalTotals is every player's personal total point (players with
// one only).
func (s *QuestService) personalTotals(g *gpState) map[int64]int64 {
	out := map[int64]int64{}
	for _, d := range g.days {
		if _, done := out[d.UserID]; !done {
			out[d.UserID] = s.totalScore(g, d.UserID)
		}
	}
	for id, t := range out {
		if t == 0 {
			delete(out, id)
		}
	}
	return out
}

// stageOpen tells whether u can play grand prix stage st now: the grand
// prix and its series run, and each release condition running now is met
// (a stage cleared on an earlier game day).
func (s *QuestService) gpStageOpen(g *gpState, se *gamedata.GrandPrixQuestSeriesRecord, st *gamedata.GrandPrixQuestStagesRecord) bool {
	if grandPrixStatus(g.gp, g.now) != enums.GrandPrixStatusOpen || g.now.Before(se.StartTime) || !g.now.Before(se.EndTime) {
		return false
	}
	for _, c := range s.store.GrandPrixReleaseConditions[st.ID] {
		if g.now.Before(c.StartTime) || !g.now.Before(c.EndTime) {
			continue
		}
		switch c.ConditionsType {
		case gpReleaseAlways:
		case gpReleaseStageClear:
			if rec, ok := g.stages[c.ConditionsValue]; !ok || rec.ClearStatus == 0 || rec.ClearDay >= g.today {
				return false
			}
		default:
			return false
		}
	}
	return true
}

// gpStageOf is grand prix stage stageID with its series and grand prix.
func (s *QuestService) gpStageOf(stageID int) (*gamedata.GrandPrixQuestStagesRecord, *gamedata.GrandPrixQuestSeriesRecord, *gamedata.GrandPrixRecord, error) {
	if s.store.GrandPrixQuestStages != nil {
		if st, ok := s.store.GrandPrixQuestStages.Get(stageID); ok {
			if se := s.store.GrandPrixQuestSeriesByID(st.GrandPrixSeriesID); se != nil {
				if gp, ok := s.store.GrandPrix.Get(se.GrandPrixesID); ok {
					return st, se, gp, nil
				}
			}
		}
	}
	return nil, nil, nil, fmt.Errorf("no grand prix stage %d: %w", stageID, ErrBadRequest)
}

// gpQuestStage is grand prix stage stageID as a questStage (it costs
// nothing).
func (s *QuestService) gpQuestStage(stageID int) (*questStage, error) {
	st, _, _, err := s.gpStageOf(stageID)
	if err != nil {
		return nil, err
	}
	return &questStage{
		Type: questTypeGrandPrix, ID: st.ID, MusicsType: st.QuestMusicsType, MusicsDetail: st.QuestMusicsDetail,
		Scores: []int64{st.Score1, st.Score2, st.Score3}, GainStylePoint: st.StylePoint, grandPrix: st,
	}, nil
}

// gpOpenStage tells whether u can play grand prix stage st now.
func (s *QuestService) gpOpenStage(u *userdata.User, st *gamedata.GrandPrixQuestStagesRecord, now time.Time) (bool, error) {
	_, se, gp, err := s.gpStageOf(st.ID)
	if err != nil {
		return false, err
	}
	g, err := s.gpState(u, gp, now)
	if err != nil {
		return false, err
	}
	return s.gpStageOpen(g, se, st), nil
}

// playCounts is u's counted lives of series se today, how many are left
// (0 without a limit) and the play count rate of the next one.
func (g *gpState) playCounts(se *gamedata.GrandPrixQuestSeriesRecord) (played, playable, rate int) {
	played = g.day(g.user, se.ID, g.today).PlayCount
	if se.PlayLimitCount > 0 {
		playable = max(se.PlayLimitCount-played, 0)
	}
	return played, playable, gpPlayCountRate(played + 1)
}

// todayPlayable tells whether u may play a counted live of se today.
func (g *gpState) todayPlayable(se *gamedata.GrandPrixQuestSeriesRecord) bool {
	played, _, _ := g.playCounts(se)
	return se.PlayLimitCount == 0 || played < se.PlayLimitCount
}

// gpCheckPlayable rejects a counted live of grand prix stage st beyond
// its series' daily limit.
func (s *QuestService) gpCheckPlayable(u *userdata.User, st *questStage, rehearsal bool, now time.Time) error {
	if rehearsal {
		return nil
	}
	_, se, gp, err := s.gpStageOf(st.ID)
	if err != nil {
		return err
	}
	g, err := s.gpState(u, gp, now)
	if err != nil {
		return err
	}
	if !g.todayPlayable(se) {
		return fmt.Errorf("grand prix series %d has no lives left today: %w", se.ID, ErrBadRequest)
	}
	return nil
}

// gpLiveInfo fills a grand prix live's fields of out.
func (s *QuestService) gpLiveInfo(u *userdata.User, live *userdata.QuestLive, out *dto.GetLiveInfoResponse, now time.Time) error {
	_, se, gp, err := s.gpStageOf(live.StageID)
	if err != nil {
		return err
	}
	g, err := s.gpState(u, gp, now)
	if err != nil {
		return err
	}
	out.GrandPrixID = gp.ID
	out.GrandPrixIsRehearsal = live.IsRehearsal
	out.GrandPrixRetryCount = se.RetireLimitCount
	out.PlayCount, out.PlayableCount, _ = g.playCounts(se)
	return nil
}

// gpSingers is the characters singing music musicID.
func (s *QuestService) gpSingers(musicID int) map[int]bool {
	out := map[int]bool{}
	m, ok := s.store.Musics.Get(musicID)
	if !ok {
		return out
	}
	for _, f := range strings.Split(m.SingerCharacterID, ",") {
		if id, err := strconv.Atoi(strings.TrimSpace(f)); err == nil && id != 0 {
			out[id] = true
		}
	}
	return out
}

// gpMainCard is a deck member's main style: its card and limit breaks.
type gpMainCard struct {
	card            *gamedata.CardDatasRecord
	limitBreakTimes int
}

// gpDeckMains is the main styles of live's deck (or rental deck).
func (s *QuestService) gpDeckMains(u *userdata.User, live *userdata.QuestLive, now time.Time) ([]gpMainCard, error) {
	var out []gpMainCard
	if live.RentalDeckID != 0 {
		for _, r := range s.store.RentalDeckCards[live.RentalDeckID] {
			if rc := s.store.RentalCards[r.MainCardID]; rc != nil {
				if card := s.store.CardData(rc.CardDatasID); card != nil {
					out = append(out, gpMainCard{card: card, limitBreakTimes: rc.LimitBreakLevel})
				}
			}
		}
		return out, nil
	}
	decks, err := s.decks.decks(u, now)
	if err != nil {
		return nil, err
	}
	i := slices.IndexFunc(decks, func(d userdata.StageDeck) bool { return d.ID == live.DeckID })
	if i < 0 {
		return out, nil
	}
	owned, err := s.users.Cards(u.ID)
	if err != nil {
		return nil, err
	}
	for _, slot := range decks[i].Cards {
		j := slices.IndexFunc(owned, func(c userdata.Card) bool { return c.ID == slot.CardID })
		if slot.CardID == "" || j < 0 {
			continue
		}
		if card := s.store.CardData(owned[j].CardDatasID); card != nil {
			out = append(out, gpMainCard{card: card, limitBreakTimes: owned[j].LimitBreakTimes})
		}
	}
	return out, nil
}

// gpPoint is the points of a live of st with score and stars, as the
// nth counted live of its series today, with the bonuses that applied.
func (s *QuestService) gpPoint(u *userdata.User, gp *gamedata.GrandPrixRecord, st *gamedata.GrandPrixQuestStagesRecord, live *userdata.QuestLive, score int64, stars, n int, now time.Time) (int64, []dto.GrandPrixPointBonus, error) {
	mains, err := s.gpDeckMains(u, live, now)
	if err != nil {
		return 0, nil, err
	}
	fans, _, err := s.fan.Levels(u)
	if err != nil {
		return 0, nil, err
	}
	type key struct{ t, detail, num int }
	table := map[key]int{}
	for _, b := range s.store.GrandPrixPointBonuses[gp.ID] {
		table[key{b.TargetType, b.TargetDetail, b.TargetNum}] = b.BonusValue
	}
	bonuses := []dto.GrandPrixPointBonus{}
	add := func(t enums.GrandPrixPointBonusType, detail, num, value int) {
		bonuses = append(bonuses, dto.GrandPrixPointBonus{TargetType: t, TargetDetail: detail, TargetNum: num, BonusValue: value})
	}
	singers := s.gpSingers(live.MusicID)
	fan, release := gpRateOne, gpRateOne
	seen := map[int]bool{}
	for _, m := range mains {
		c := m.card.CharactersID
		if singers[c] {
			if v, ok := table[key{int(enums.GrandPrixPointBonusTypeLimitBreak), m.card.Rarity, m.limitBreakTimes}]; ok {
				release += v - gpRateOne
				add(enums.GrandPrixPointBonusTypeLimitBreak, m.card.Rarity, m.limitBreakTimes, v)
			}
		}
		if seen[c] {
			continue
		}
		seen[c] = true
		level := fanOf(fans, c).SeasonLevel
		if v, ok := table[key{int(enums.GrandPrixPointBonusTypeSeasonFanLevel), c, level}]; ok {
			fan += v - gpRateOne
			add(enums.GrandPrixPointBonusTypeSeasonFanLevel, c, level, v)
		}
	}
	rank := st.ScoreBonus(stars)
	add(enums.GrandPrixPointBonusTypeClearStatus, st.QuestRank, stars, rank)
	singerRate := gpRateOne
	if k := len(singers); k > 0 {
		singerRate = gpSingerCountRates[min(k, len(gpSingerCountRates)-1)]
	}
	add(enums.GrandPrixPointBonusTypeSingerCount, 0, len(singers), singerRate)
	playRate := gpPlayCountRate(n)
	add(enums.GrandPrixPointBonusTypePlayCount, 0, n, playRate)

	point := max(score, 0)
	for _, r := range []int{rank, fan, release, singerRate, playRate} {
		point = point * int64(r) / gpRateOne
	}
	return point / gpPointDivisor, bonuses, nil
}

// gpFinish ends u's grand prix live with love: a counted live (not a
// rehearsal) records its points as the series' play of the day and a
// clear (one star or more) clears the stage and pays its style points.
func (s *QuestService) gpFinish(u *userdata.User, live *userdata.QuestLive, love int64, playReport string) (dto.SetFinishResponse, error) {
	now := time.Now()
	st, se, gp, err := s.gpStageOf(live.StageID)
	if err != nil {
		return dto.SetFinishResponse{}, err
	}
	g, err := s.gpState(u, gp, now)
	if err != nil {
		return dto.SetFinishResponse{}, err
	}
	stars := 0
	for _, need := range []int64{st.Score1, st.Score2, st.Score3} {
		if love >= need {
			stars++
		}
	}
	played, _, _ := g.playCounts(se)
	n := played + 1
	if live.IsRehearsal {
		n = max(played, 1)
	}
	point, bonuses, err := s.gpPoint(u, gp, st, live, love, stars, n, now)
	if err != nil {
		return dto.SetFinishResponse{}, err
	}
	level, exp, err := s.musicMasteryOf(u, live.MusicID)
	if err != nil {
		return dto.SetFinishResponse{}, err
	}
	today := g.day(u.ID, se.ID, g.today)
	before := g.stages[st.ID]
	result := dto.GrandPrixGetResultResponse{
		QuestLiveType:                     questTypeGrandPrix,
		StageID:                           st.ID,
		QuestResult:                       stars > 0,
		ResultLove:                        love,
		BestLove:                          max(today.BestScore, love),
		BeforeBestLove:                    today.BestScore,
		IsChallengeMode:                   live.IsChallenge,
		MusicID:                           live.MusicID,
		RewardList:                        []dto.QuestReward{},
		PlayReport:                        playReport,
		MastaryLevelBefore:                int64(level),
		MastaryLevelAfter:                 int64(level),
		MastaryLevelTotalExperienceBefore: exp,
		FirstClearFlag:                    stars > 0 && before.ClearStatus == 0 && !live.IsRehearsal,
		FirstCompleteClearFlag:            stars == 3 && before.ClearStatus < 3 && !live.IsRehearsal,
		DailyScore:                        point,
		BeforeHighScore:                   today.BestPoint,
		IsRehearsal:                       live.IsRehearsal,
		PointBonusList:                    bonuses,
	}
	g2 := &userdata.Grant{}
	var play *userdata.GrandPrixQuestPlay
	if !live.IsRehearsal {
		play = &userdata.GrandPrixQuestPlay{
			SeriesID: se.ID, StageID: st.ID, Day: g.today, Stars: stars, Point: point, Score: love,
			MusicID: live.MusicID, PlayReport: playReport, At: now,
		}
		if stars > 0 {
			result.AddStylePoint = int64(st.StylePoint)
			s.grantDrops(g2, nil, st.StylePoint, fmt.Sprintf("grand prix stage %d", st.ID))
		}
	}
	body, err := json.Marshal(result)
	if err != nil {
		return dto.SetFinishResponse{}, err
	}
	live.Result, live.PlayReport = string(body), playReport
	err = s.users.FinishGrandPrixQuest(u.ID, live, play, g2)
	if errors.Is(err, userdata.ErrNotFound) {
		return dto.SetFinishResponse{}, fmt.Errorf("quest live %q is already finished: %w", live.ID, ErrBadRequest)
	}
	if err != nil {
		return dto.SetFinishResponse{}, err
	}
	return dto.SetFinishResponse{QuestLiveType: questTypeGrandPrix, QuestResult: stars > 0, AppliedCampaignTypes: []int{}}, nil
}

// GetGrandPrixResult is the result of u's finished grand prix live.
func (s *QuestService) GetGrandPrixResult(u *userdata.User, req *dto.GrandPrixGetResultRequest) (dto.GrandPrixGetResultResponse, error) {
	live, err := s.finishedLive(u, req.QuestLiveID)
	if err != nil {
		return dto.GrandPrixGetResultResponse{}, err
	}
	if live.QuestType != questTypeGrandPrix {
		return dto.GrandPrixGetResultResponse{}, fmt.Errorf("quest live %q is not a grand prix live: %w", live.ID, ErrBadRequest)
	}
	var out dto.GrandPrixGetResultResponse
	err = json.Unmarshal([]byte(live.Result), &out)
	return out, err
}

// gpRewards is gp's rewards of reward type typ (all ranks).
func (s *QuestService) gpRewards(gp *gamedata.GrandPrixRecord, typ int) []dto.GrandPrixReward {
	out := []dto.GrandPrixReward{}
	for _, r := range s.store.GrandPrixRewards[gp.ID] {
		if r.GrandPrixRewardType != typ {
			continue
		}
		e := dto.GrandPrixReward{GrandPrixRewardsID: r.ID, MinTargetNum: r.MinTargetNum, MaxTargetNum: r.MaxTargetNum, RewardDatas: []dto.GrandPrixRewardData{}}
		for _, d := range s.store.GrandPrixRewardDatas[r.ID] {
			e.RewardDatas = append(e.RewardDatas, dto.GrandPrixRewardData{GrandPrixRewardDatasID: d.ID, ItemType: enums.ItemType(d.RewardType), ItemID: d.RewardItemID, Num: d.RewardNum})
		}
		out = append(out, e)
	}
	return out
}

// gpPayRewards puts u's personal ranking rewards of gp in u's present box
// once gp has ended (nothing without a ranking score).
func (s *QuestService) gpPayRewards(u *userdata.User, g *gpState) error {
	if g.now.Before(g.gp.EndTime) {
		return nil
	}
	if done, err := s.users.GrandPrixRewarded(u.ID, g.gp.ID); err != nil || done {
		return err
	}
	rank, _ := rankIn(s.personalTotals(g), u.ID)
	if rank == 0 {
		return nil
	}
	var presents []userdata.Present
	for _, r := range s.store.GrandPrixRewards[g.gp.ID] {
		if r.GrandPrixRewardType != gpRewardPersonal || rank < r.MinTargetNum || rank > r.MaxTargetNum {
			continue
		}
		for _, d := range s.store.GrandPrixRewardDatas[r.ID] {
			p := userdata.Present{
				ID: util.NewUUID(), ItemType: d.RewardType, ItemID: d.RewardItemID, Num: d.RewardNum,
				Comment: s.store.PresentTexts[d.RewardTextID],
			}
			if d.LifeTimeDay > 0 {
				days := d.LifeTimeDay
				p.LifeTimeType, p.LifeTimeDays = int(enums.LifeTimeTypeFixedTerm), &days
			}
			presents = append(presents, p)
		}
	}
	err := s.users.GrantGrandPrixRewards(u.ID, g.gp.ID, presents)
	if errors.Is(err, userdata.ErrNotEnough) {
		return nil // paid meanwhile
	}
	return err
}

// GetGrandPrixTopInfo is grand prix grand_prix_id's top: its period, u's
// personal total and rank, u's ranking scores by day and the rewards.
// There are no circles. Once it has ended, u's rewards are paid.
func (s *QuestService) GetGrandPrixTopInfo(u *userdata.User, req *dto.GrandPrixIDRequest) (dto.GrandPrixGetTopInfoResponse, error) {
	now := time.Now()
	gp, _, err := s.questGrandPrix(req.GrandPrixID)
	if err != nil {
		return dto.GrandPrixGetTopInfoResponse{}, err
	}
	g, err := s.gpState(u, gp, now)
	if err != nil {
		return dto.GrandPrixGetTopInfoResponse{}, err
	}
	if err := s.gpPayRewards(u, g); err != nil {
		return dto.GrandPrixGetTopInfoResponse{}, err
	}
	out := dto.GrandPrixGetTopInfoResponse{
		StartDate:       gp.StartTime.In(gameDayZone),
		EndDate:         gp.EndTime.In(gameDayZone),
		GrandPrixType:   gp.GrandPrixType,
		Status:          grandPrixStatus(gp, now),
		GetPoints:       []dto.GrandPrixGetPoint{},
		PersonalRewards: s.gpRewards(gp, gpRewardPersonal),
		CircleRewards:   []dto.GrandPrixReward{},
	}
	for _, d := range s.dayScores(g, u.ID) {
		typ := enums.GrandPrixGetPointTypeQuestClear
		if d.guarantee {
			typ = enums.GrandPrixGetPointTypeGuarantee
		}
		t, _ := time.ParseInLocation(time.DateOnly, d.day, gameDayZone)
		out.GetPoints = append(out.GetPoints, dto.GrandPrixGetPoint{GetPointType: typ, Point: d.score, GetPointTime: t.Add((24 + gameDayStartHour) * time.Hour)})
		out.PersonalTotalPoint += d.score
	}
	out.PersonalRanking, _ = rankIn(s.personalTotals(g), u.ID)
	return out, nil
}

// GetGrandPrixStageSelect is grand prix grand_prix_id's series for u
// today: each series' best of the day and its rank, today's total and the
// ranking score it would get.
func (s *QuestService) GetGrandPrixStageSelect(u *userdata.User, req *dto.GrandPrixIDRequest) (dto.GrandPrixGetStageSelectResponse, error) {
	now := time.Now()
	gp, series, err := s.questGrandPrix(req.GrandPrixID)
	if err != nil {
		return dto.GrandPrixGetStageSelectResponse{}, err
	}
	g, err := s.gpState(u, gp, now)
	if err != nil {
		return dto.GrandPrixGetStageSelectResponse{}, err
	}
	out := dto.GrandPrixGetStageSelectResponse{
		Stages:               []dto.GrandPrixStageSelect{},
		StageRankingInfoList: []dto.GrandPrixStageRankingInfo{},
	}
	for i := range series {
		se := &series[i]
		d := g.day(u.ID, se.ID, g.today)
		rank, _ := rankIn(g.totals(g.today, se.ID), u.ID)
		played, playable, rate := g.playCounts(se)
		out.Stages = append(out.Stages, dto.GrandPrixStageSelect{
			QuestID: se.ID, DailyStageID: d.BestStageID, DailyPoint: d.BestPoint, DailyMusicID: d.BestMusicID, DailyRank: rank,
			HighScore: d.BestScore, HighScoreRank: rank, PlayableCount: playable, PlayCount: played, PlayCountBonusValue: rate,
		})
		info := dto.GrandPrixStageRankingInfo{QuestID: se.ID, RankDisplayType: enums.GrandPrixRankDisplayTypeNotPlay, Rank: rank, Point: d.BestPoint}
		if rank > 0 {
			info.RankDisplayType = enums.GrandPrixRankDisplayTypeRank
		}
		out.StageRankingInfoList = append(out.StageRankingInfoList, info)
		out.DailyTotalPoint += d.BestPoint
	}
	for _, d := range gpDays(gp) {
		out.BestPoint = max(out.BestPoint, g.totals(d, 0)[u.ID])
	}
	rank, players := rankIn(g.totals(g.today, 0), u.ID)
	out.PredicatedRankingScoreInfo = dto.GrandPrixRankingScoreInfo{RankingScore: s.rankingScore(rank, players), ContentsType: enums.GameContentsTypeSchoolStage}
	return out, nil
}

// GetGrandPrixStageList is the stages of grand prix series quest_id for u.
func (s *QuestService) GetGrandPrixStageList(u *userdata.User, req *dto.GrandPrixGetStageListRequest) (dto.GrandPrixGetStageListResponse, error) {
	now := time.Now()
	se := s.store.GrandPrixQuestSeriesByID(req.QuestID)
	if se == nil {
		return dto.GrandPrixGetStageListResponse{}, fmt.Errorf("no grand prix series %d: %w", req.QuestID, ErrBadRequest)
	}
	gp, _, err := s.questGrandPrix(se.GrandPrixesID)
	if err != nil {
		return dto.GrandPrixGetStageListResponse{}, err
	}
	g, err := s.gpState(u, gp, now)
	if err != nil {
		return dto.GrandPrixGetStageListResponse{}, err
	}
	played, playable, rate := g.playCounts(se)
	out := dto.GrandPrixGetStageListResponse{StageList: []dto.GrandPrixStage{}}
	for _, st := range s.store.GrandPrixQuestStagesOf(se.ID) {
		out.StageList = append(out.StageList, dto.GrandPrixStage{
			StageID: st.ID, ClearStatus: int64(g.stages[st.ID].ClearStatus), IsLock: !s.gpStageOpen(g, se, st),
			PlayableCount: playable, PlayCount: played, PlayCountBonusValue: rate,
		})
	}
	return out, nil
}

// GetGrandPrixStageData is a grand prix stage's details for u. It gives no
// rewards and cannot be skipped.
func (s *QuestService) GetGrandPrixStageData(u *userdata.User, req *dto.GrandPrixGetStageDataRequest) (dto.GrandPrixGetStageDataResponse, error) {
	now := time.Now()
	st, se, gp, err := s.gpStageOf(req.StageID)
	if err != nil {
		return dto.GrandPrixGetStageDataResponse{}, err
	}
	g, err := s.gpState(u, gp, now)
	if err != nil {
		return dto.GrandPrixGetStageDataResponse{}, err
	}
	learned, err := s.musicsLearned(u)
	if err != nil {
		return dto.GrandPrixGetStageDataResponse{}, err
	}
	played, playable, rate := g.playCounts(se)
	return dto.GrandPrixGetStageDataResponse{
		StageName:           st.Name,
		ClearStatus:         int64(g.stages[st.ID].ClearStatus),
		StageRewardList:     []dto.StageReward{},
		PlayableCount:       playable,
		PlayCount:           played,
		PlayCountBonusValue: rate,
		MusicList:           s.stageMusics(st.QuestMusicsType, st.QuestMusicsDetail, learned, now),
		IsTodayPlayable:     s.gpStageOpen(g, se, st) && g.todayPlayable(se),
	}, nil
}

// GetGrandPrixHistory lists u's best lives of each series and day, latest
// first.
func (s *QuestService) GetGrandPrixHistory(u *userdata.User, req *dto.GrandPrixIDRequest) (dto.GrandPrixGetHistoryResponse, error) {
	gp, _, err := s.questGrandPrix(req.GrandPrixID)
	if err != nil {
		return dto.GrandPrixGetHistoryResponse{}, err
	}
	g, err := s.gpState(u, gp, time.Now())
	if err != nil {
		return dto.GrandPrixGetHistoryResponse{}, err
	}
	out := dto.GrandPrixGetHistoryResponse{GetPointHistories: []dto.GrandPrixGetPointHistory{}}
	for _, d := range g.days {
		if d.UserID != u.ID || d.BestPoint == 0 {
			continue
		}
		out.GetPointHistories = append(out.GetPointHistories, dto.GrandPrixGetPointHistory{
			PlayerID: d.PlayerID, Name: d.Name, UserType: enums.UserTypeRegisterd, ProfileIconPartsInfo: emptyPartsInfo,
			Point: d.BestPoint, PlayTime: d.BestAt.In(gameDayZone), MusicID: d.BestMusicID, StageID: d.BestStageID, PlayReport: d.BestPlayReport,
		})
	}
	sort.SliceStable(out.GetPointHistories, func(i, j int) bool {
		return out.GetPointHistories[i].PlayTime.After(out.GetPointHistories[j].PlayTime)
	})
	return out, nil
}

// GetGrandPrixRankingList ranks the players of grand prix grand_prix_id:
// by personal total, by today's or yesterday's total, or by a series'
// best today. Circle rankings are empty.
func (s *QuestService) GetGrandPrixRankingList(u *userdata.User, req *dto.GrandPrixGetRankingListRequest) (dto.GrandPrixGetRankingListResponse, error) {
	now := time.Now()
	gp, series, err := s.questGrandPrix(req.GrandPrixID)
	if err != nil {
		return dto.GrandPrixGetRankingListResponse{}, err
	}
	g, err := s.gpState(u, gp, now)
	if err != nil {
		return dto.GrandPrixGetRankingListResponse{}, err
	}
	out := dto.GrandPrixGetRankingListResponse{
		Status:                  grandPrixStatus(gp, now),
		PointRankings:           []dto.GrandPrixPointRanking{},
		CircleHighScoreRankings: []dto.GrandPrixCircleHighScoreRanking{},
	}
	var totals map[int64]int64
	switch t := req.RankingType; {
	case t == gpRankingPersonalPoint:
		totals = s.personalTotals(g)
	case t == gpRankingToday:
		totals = g.totals(g.today, 0)
	case t == gpRankingYesterday:
		yesterday := gameDayOf(now.Add(-24 * time.Hour))
		totals = g.totals(yesterday, 0)
	case t >= gpRankingDailyStageA && t < gpRankingDailyStageA+len(series):
		totals = g.totals(g.today, series[t-gpRankingDailyStageA].ID)
	default:
		return out, nil
	}
	names := map[int64][2]string{}
	for _, d := range g.days {
		names[d.UserID] = [2]string{d.PlayerID, d.Name}
	}
	ids := make([]int64, 0, len(totals))
	for id := range totals {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool {
		if totals[ids[i]] != totals[ids[j]] {
			return totals[ids[i]] > totals[ids[j]]
		}
		return ids[i] < ids[j]
	})
	for _, id := range ids {
		rank, _ := rankIn(totals, id)
		if len(out.PointRankings) < gpRankingListSize {
			out.PointRankings = append(out.PointRankings, dto.GrandPrixPointRanking{
				ID: names[id][0], Name: names[id][1], UserType: enums.UserTypeRegisterd, IconPartsInfo: emptyPartsInfo,
				Rank: rank, Point: totals[id],
			})
		}
		out.LowestRank = rank
	}
	out.MyRank, _ = rankIn(totals, u.ID)
	return out, nil
}

// gpQuestTop fills the grand prix fields of the quest top: the grand prix
// announced now (paying its rewards once it has ended).
func (s *QuestService) gpQuestTop(u *userdata.User, out *dto.GetQuestTopResponse, now time.Time) error {
	gp := s.currentQuestGrandPrix(now)
	if gp == nil {
		return nil
	}
	g, err := s.gpState(u, gp, now)
	if err != nil {
		return err
	}
	if err := s.gpPayRewards(u, g); err != nil {
		return err
	}
	status := grandPrixStatus(gp, now)
	start, end := gp.StartTime.In(gameDayZone), gp.EndTime.In(gameDayZone)
	out.GrandPrixOpen = status == enums.GrandPrixStatusOpen
	// grand_prix_status is a LiveStatusFlagType (0 none, 1 available, 2
	// maintenance: the client shows the button under construction), not a
	// GrandPrixStatus.
	out.GrandPrixStatus = liveStatusAvailable
	out.GrandPrixID = gp.ID
	out.GrandPrixStartDatetime, out.GrandPrixEndDatetime = &start, &end
	return nil
}
