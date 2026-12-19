package service

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"time"

	"link-like-lovelive/internal/dto"
	"link-like-lovelive/internal/enums"
	"link-like-lovelive/internal/gamedata"
	"link-like-lovelive/internal/userdata"
)

// Raid events (quest type 9): every player plays the event's stages (its
// series: tanks, plans, flowers, each of ranks 1-3) together. A cleared
// live costs one of the event's plays (given on a schedule, bought with
// SIsCa) and earns event points for its series: the players' totals open
// the whole rewards (claimed with set_reward), a player's own total gives
// the personal rewards at once. The official point formula and stage
// drops are unknown (docs/guesses.md); see raidPoint and raidDrops.
const (
	questTypeRaid = 9

	raidReleaseAlways     = 0
	raidReleaseStageClear = 1

	raidRewardWhole    = 1 // raidrewards.tsv reward_type: on all the players' points
	raidRewardPersonal = 2 // on the player's own

	// Reward types of a raid stage's rewards (the client's eRewardType).
	raidRewardNormal     = 1
	raidRewardRare       = 2
	raidRewardFirstClear = 3
	raidRewardGet3Stars  = 4

	// raidClearJewel is the SIsCa of a stage's first clear and of its first
	// three-star clear.
	raidClearJewel = 100

	// raidPointPerLevelStar is the event points of a clear per quest level
	// and star.
	raidPointPerLevelStar = 20

	// raidSkipLoveRate is the love a skip is counted with, in percent of
	// the stage's best.
	raidSkipLoveRate = 80

	raidDropRateUpPiece = 1 // raidquestdroprateup.tsv flame
	raidDropRateUpCharm = 2
)

// raidSkillBooks is the skill book a clear of rank 1, 2 and 3 gives.
var raidSkillBooks = []int{3006001, 3006002, 3006003}

// raidEventOf is raid event id if it has stages.
func (s *QuestService) raidEventOf(id int) (*gamedata.RaidEventsRecord, error) {
	if s.store.RaidEvents != nil {
		if ev, ok := s.store.RaidEvents.Get(id); ok && len(s.store.RaidQuestSeries[id]) > 0 {
			return ev, nil
		}
	}
	return nil, fmt.Errorf("no raid event %d: %w", id, ErrBadRequest)
}

// raidStatus is the phase of raid event ev at now; 0 outside its notice.
func raidStatus(ev *gamedata.RaidEventsRecord, now time.Time) enums.RaidEventStatus {
	switch {
	case now.Before(ev.InfoStartTime) || !now.Before(ev.InfoEndTime):
		return 0
	case now.Before(ev.StartTime):
		return enums.RaidEventStatusNotice
	case now.Before(ev.EndTime):
		return enums.RaidEventStatusOpen
	}
	return enums.RaidEventStatusEnd
}

// currentRaidEvent is the raid event announced at now (the latest to
// start), or nil.
func (s *QuestService) currentRaidEvent(now time.Time) *gamedata.RaidEventsRecord {
	if s.store.RaidEvents == nil {
		return nil
	}
	var cur *gamedata.RaidEventsRecord
	for _, ev := range s.store.RaidEvents.Values() {
		if len(s.store.RaidQuestSeries[ev.ID]) == 0 || raidStatus(ev, now) == 0 {
			continue
		}
		if cur == nil || ev.StartTime.After(cur.StartTime) {
			cur = ev
		}
	}
	return cur
}

// raidState is a raid event as u sees it at now: every player's points,
// u's stages, plays and received rewards.
type raidState struct {
	ev       *gamedata.RaidEventsRecord
	series   []gamedata.RaidQuestSeriesRecord
	points   []userdata.RaidPoint
	stages   map[int]userdata.QuestStage
	ru       userdata.RaidEventUser
	received map[int]bool
	user     int64
	now      time.Time
}

func (s *QuestService) raidState(u *userdata.User, ev *gamedata.RaidEventsRecord, now time.Time) (*raidState, error) {
	points, err := s.users.RaidPoints(ev.ID)
	if err != nil {
		return nil, err
	}
	stages, err := s.users.QuestStages(u.ID, questTypeRaid)
	if err != nil {
		return nil, err
	}
	ru, err := s.users.RaidEventUser(u.ID, ev.ID)
	if err != nil {
		return nil, err
	}
	received, err := s.users.RaidRewardsReceived(u.ID)
	if err != nil {
		return nil, err
	}
	return &raidState{ev: ev, series: s.store.RaidQuestSeries[ev.ID], points: points, stages: stages, ru: ru, received: received, user: u.ID, now: now}, nil
}

// total is the points of series seriesID (all series when 0) of player
// userID (all players when 0).
func (r *raidState) total(seriesID int, userID int64) int64 {
	var sum int64
	for _, p := range r.points {
		if (seriesID == 0 || p.SeriesID == seriesID) && (userID == 0 || p.UserID == userID) {
			sum += p.Point
		}
	}
	return sum
}

// stamina is u's plays now and when the next ones come, and the SIsCa
// recoveries u made today.
func (s *QuestService) raidStamina(r *raidState) (dto.RaidStamina, int) {
	out := dto.RaidStamina{StaminaRecoveredTime: r.ev.EndTime.In(gameDayZone)}
	res := s.store.RaidResources[r.ev.ID]
	if res == nil {
		return out, 0
	}
	added := 0
	next := time.Time{}
	for _, a := range s.store.RaidResourceAddDates[res.ID] {
		if !r.now.Before(a.AddTime) {
			added += a.AddNum
		} else if next.IsZero() {
			next = a.AddTime
		}
	}
	if !next.IsZero() {
		out.StaminaRecoveredTime = next.In(gameDayZone)
	}
	out.StaminaNow = max(min(res.DefaultNum+added+r.ru.Recovered, res.Limit)-r.ru.Used, 0)
	today := 0
	if r.ru.RecoveryDay == gameDayOf(r.now) {
		today = r.ru.RecoveryCount
	}
	return out, today
}

// raidStageOf is raid stage stageID with its series and event.
func (s *QuestService) raidStageOf(stageID int) (*gamedata.RaidQuestStagesRecord, *gamedata.RaidQuestSeriesRecord, *gamedata.RaidEventsRecord, error) {
	if s.store.RaidQuestStages != nil {
		if st, ok := s.store.RaidQuestStages.Get(stageID); ok {
			if se := s.store.RaidQuestSeriesByID(st.RaidQuestSeriesID); se != nil {
				if ev, ok := s.store.RaidEvents.Get(se.RaidEventID); ok {
					return st, se, ev, nil
				}
			}
		}
	}
	return nil, nil, nil, fmt.Errorf("no raid stage %d: %w", stageID, ErrBadRequest)
}

// raidQuestStage is raid stage stageID as a questStage (its plays are
// checked apart).
func (s *QuestService) raidQuestStage(stageID int) (*questStage, error) {
	st, _, _, err := s.raidStageOf(stageID)
	if err != nil {
		return nil, err
	}
	return &questStage{
		Type: questTypeRaid, ID: st.ID, MusicsType: st.QuestMusicsType, MusicsDetail: st.QuestMusicsDetail,
		Scores: []int64{st.Score1, st.Score2, st.Score3}, GainStylePoint: st.StylePoint, raid: st,
	}, nil
}

// seriesOpen tells whether series se can be played now.
func (r *raidState) seriesOpen(se *gamedata.RaidQuestSeriesRecord) bool {
	return raidStatus(r.ev, r.now) == enums.RaidEventStatusOpen && !r.now.Before(se.StartTime) && r.now.Before(se.EndTime)
}

// stageOpen tells whether u can play raid stage st now: its series runs
// and each release condition running now is met (the stage before
// cleared).
func (s *QuestService) raidStageOpen(r *raidState, se *gamedata.RaidQuestSeriesRecord, st *gamedata.RaidQuestStagesRecord) bool {
	if !r.seriesOpen(se) {
		return false
	}
	for _, c := range s.store.RaidReleaseConditions[st.ID] {
		if r.now.Before(c.StartTime) || !r.now.Before(c.EndTime) {
			continue
		}
		switch c.ConditionsType {
		case raidReleaseAlways:
		case raidReleaseStageClear:
			if r.stages[c.ConditionsValue].ClearStatus == 0 {
				return false
			}
		default:
			return false
		}
	}
	return true
}

// raidOpenStage tells whether u can play raid stage st now.
func (s *QuestService) raidOpenStage(u *userdata.User, st *gamedata.RaidQuestStagesRecord, now time.Time) (bool, error) {
	_, se, ev, err := s.raidStageOf(st.ID)
	if err != nil {
		return false, err
	}
	r, err := s.raidState(u, ev, now)
	if err != nil {
		return false, err
	}
	return s.raidStageOpen(r, se, st), nil
}

// raidCheckPlayable rejects a raid live of st when u has no plays left.
func (s *QuestService) raidCheckPlayable(u *userdata.User, st *questStage, n int, now time.Time) (*raidState, error) {
	_, _, ev, err := s.raidStageOf(st.ID)
	if err != nil {
		return nil, err
	}
	r, err := s.raidState(u, ev, now)
	if err != nil {
		return nil, err
	}
	if stamina, _ := s.raidStamina(r); stamina.StaminaNow < n {
		return nil, fmt.Errorf("raid stage %d needs %d plays, u has %d: %w", st.ID, n, stamina.StaminaNow, ErrBadRequest)
	}
	return r, nil
}

// raidPoint is the event points of a live of st with stars stars.
func raidPoint(st *gamedata.RaidQuestStagesRecord, stars int) int64 {
	return int64(st.QuestLevel) * raidPointPerLevelStar * int64(stars)
}

// raidDropRateUps is the piece and charm (raidquestdroprateup.tsv ids)
// whose drops ev raises at now: one of each, in turn by event day.
func (s *QuestService) raidDropRateUps(ev *gamedata.RaidEventsRecord, now time.Time) (piece, charm int) {
	day := max(int(now.Sub(ev.StartTime)/(24*time.Hour)), 0)
	var pieces, charms []int
	for _, d := range s.store.RaidDropRateUps {
		switch d.Flame {
		case raidDropRateUpPiece:
			pieces = append(pieces, d.ID)
		case raidDropRateUpCharm:
			charms = append(charms, d.ID)
		}
	}
	if len(pieces) > 0 {
		piece = pieces[day%len(pieces)]
	}
	if len(charms) > 0 {
		charm = charms[day%len(charms)]
	}
	return piece, charm
}

// raidDrops is one clear's drops of st at now: ペタルコイン and a skill book
// by rank, and the raised piece and charm (DropNumUp% of one each).
func (s *QuestService) raidDrops(ev *gamedata.RaidEventsRecord, st *gamedata.RaidQuestStagesRecord, now time.Time) []dto.QuestReward {
	rank := min(max(st.QuestRank, 1), len(raidSkillBooks))
	out := []dto.QuestReward{
		{ItemID: petalCoinItemID, ItemNum: int64(100 * rank), RewardType: raidRewardNormal},
		{ItemID: raidSkillBooks[rank-1], ItemNum: 3, RewardType: raidRewardNormal},
	}
	num := int64(max(ev.DropNumUp/100, 1))
	piece, charm := s.raidDropRateUps(ev, now)
	if piece != 0 {
		// pieces 101-110 are 3006011-3006104 (kind, rarity R1-R4)
		out = append(out, dto.QuestReward{ItemID: 3006000 + (piece-100)*10 + min(rank+1, 4), ItemNum: num, RewardType: raidRewardRare})
	}
	if charm != 0 {
		rarity := 3 // charms 201-203 are 3006213-3006234 (R3, R4)
		if rank >= 3 {
			rarity = 4
		}
		out = append(out, dto.QuestReward{ItemID: 3006200 + (charm-200)*10 + rarity, ItemNum: num, RewardType: raidRewardRare})
	}
	return out
}

// raidStageRewards is what a clear of st can give, with the one-time
// rewards u already got marked received.
func (s *QuestService) raidStageRewards(ev *gamedata.RaidEventsRecord, st *gamedata.RaidQuestStagesRecord, rec userdata.QuestStage, now time.Time) []dto.StageReward {
	out := []dto.StageReward{
		{ItemID: freeSiscaItemID, IsReceived: rec.ClearStatus > 0, RewardType: raidRewardFirstClear, ItemNum: raidClearJewel},
		{ItemID: freeSiscaItemID, IsReceived: rec.ClearStatus >= 3, RewardType: raidRewardGet3Stars, ItemNum: raidClearJewel},
	}
	for _, d := range s.raidDrops(ev, st, now) {
		out = append(out, dto.StageReward{ItemID: d.ItemID, RewardType: d.RewardType, ItemNum: d.ItemNum})
	}
	return out
}

// raidRewardList is ev's rewards of reward type typ and series seriesID
// (0: the event's) with their status for total points.
func (s *QuestService) raidRewardList(r *raidState, typ, seriesID int, total int64) []dto.RaidEventPointReward {
	out := []dto.RaidEventPointReward{}
	for _, rw := range s.store.RaidRewards[r.ev.ID] {
		if rw.RewardType != typ || rw.QuestSeriesID != seriesID {
			continue
		}
		e := dto.RaidEventPointReward{
			RaidEventPointRewardsID: rw.ID, RequiredPoint: rw.RequirePointAmount,
			RewardStatus: enums.RaidEventRewardStatusUnachieved, RewardDatas: []dto.RaidEventPointRewardData{},
		}
		switch {
		case r.received[rw.ID]:
			e.RewardStatus = enums.RaidEventRewardStatusAchievedReceived
		case total >= rw.RequirePointAmount:
			e.RewardStatus = enums.RaidEventRewardStatusAchievedNotReceived
		}
		for _, d := range s.store.RaidRewardDatas[rw.ID] {
			e.RewardDatas = append(e.RewardDatas, dto.RaidEventPointRewardData{
				RaidEventPointRewardDatasID: d.ID, ItemType: enums.ItemType(d.RewardType), ItemID: d.RewardItemID, Num: d.RewardNum,
			})
		}
		out = append(out, e)
	}
	return out
}

// raidStageRewardLists is ev's rewards of reward type typ by series, for
// the players' (user 0) or u's points.
func (s *QuestService) raidStageRewardLists(r *raidState, typ int, userID int64) []dto.RaidEventStagePointReward {
	out := []dto.RaidEventStagePointReward{}
	for _, se := range r.series {
		list := s.raidRewardList(r, typ, se.ID, r.total(se.ID, userID))
		if len(list) > 0 {
			out = append(out, dto.RaidEventStagePointReward{QuestSeriesID: se.ID, PointRewards: list})
		}
	}
	return out
}

// raidPersonalRewards is u's personal rewards not received yet that
// add more points to series seriesID reach, and their items granted to g.
func (s *QuestService) raidPersonalRewards(r *raidState, seriesID int, add int64, g *userdata.Grant) ([]int, []dto.EventPointReward) {
	ids := []int{}
	items := []dto.EventPointReward{}
	for _, rw := range s.store.RaidRewards[r.ev.ID] {
		if rw.RewardType != raidRewardPersonal || r.received[rw.ID] || (rw.QuestSeriesID != 0 && rw.QuestSeriesID != seriesID) {
			continue
		}
		total := r.total(rw.QuestSeriesID, r.user) + add
		if total < rw.RequirePointAmount {
			continue
		}
		ids = append(ids, rw.ID)
		for _, d := range s.store.RaidRewardDatas[rw.ID] {
			items = append(items, dto.EventPointReward{ItemType: d.RewardType, ItemID: d.RewardItemID, Num: d.RewardNum})
			addReward(s.store, g, d.RewardType, d.RewardItemID, d.RewardNum, fmt.Sprintf("raid reward %d", rw.ID))
		}
	}
	return ids, items
}

// raidClearRewards is the rewards of a clear of st with stars stars after
// u's record before: drops, and SIsCa for a first clear and a first three
// stars.
func (s *QuestService) raidClearRewards(ev *gamedata.RaidEventsRecord, st *gamedata.RaidQuestStagesRecord, before userdata.QuestStage, stars int, now time.Time) []dto.QuestReward {
	out := s.raidDrops(ev, st, now)
	if before.ClearStatus == 0 {
		out = append(out, dto.QuestReward{ItemID: freeSiscaItemID, ItemNum: raidClearJewel, RewardType: raidRewardFirstClear})
	}
	if stars >= 3 && before.ClearStatus < 3 {
		out = append(out, dto.QuestReward{ItemID: freeSiscaItemID, ItemNum: raidClearJewel, RewardType: raidRewardGet3Stars})
	}
	return out
}

// raidFinish ends u's raid live with love: a clear (one star or more)
// spends a play, adds its points to the series and pays the stage's
// rewards, style points and the personal rewards reached.
func (s *QuestService) raidFinish(u *userdata.User, live *userdata.QuestLive, love int64, playReport string) (dto.SetFinishResponse, error) {
	now := time.Now()
	qs, err := s.raidQuestStage(live.StageID)
	if err != nil {
		return dto.SetFinishResponse{}, err
	}
	st := qs.raid
	_, se, ev, err := s.raidStageOf(st.ID)
	if err != nil {
		return dto.SetFinishResponse{}, err
	}
	r, err := s.raidState(u, ev, now)
	if err != nil {
		return dto.SetFinishResponse{}, err
	}
	stars := qs.stars(love)
	cleared := stars > 0
	before := r.stages[st.ID]
	rec := before
	rec.QuestType, rec.StageID = questTypeRaid, st.ID
	rec.PlayCount++
	rec.ClearStatus = max(rec.ClearStatus, stars)
	if love > rec.BestLove {
		rec.BestLove, rec.BestLoveMusicID, rec.BestPlayReport = love, live.MusicID, playReport
	}
	level, exp, err := s.musicMasteryOf(u, live.MusicID)
	if err != nil {
		return dto.SetFinishResponse{}, err
	}
	result := dto.RaidEventGetResultResponse{
		QuestLiveType:                     questTypeRaid,
		QuestStageID:                      st.ID,
		QuestResult:                       cleared,
		ResultLove:                        love,
		BestLove:                          rec.BestLove,
		BeforeBestLove:                    before.BestLove,
		MusicID:                           live.MusicID,
		RewardList:                        []dto.QuestReward{},
		PlayReport:                        playReport,
		MastaryLevelBefore:                int64(level),
		MastaryLevelAfter:                 int64(level),
		MastaryLevelTotalExperienceBefore: exp,
		PersonalTotalPoint:                r.total(0, u.ID),
		EventPointRewardList:              []dto.EventPointReward{},
		FirstClearFlag:                    cleared && before.ClearStatus == 0,
		FirstCompleteClearFlag:            stars >= 3 && before.ClearStatus < 3,
		RaidEventID:                       ev.ID,
	}
	g := &userdata.Grant{}
	play := userdata.RaidPlay{EventID: ev.ID, SeriesID: se.ID}
	if cleared {
		if stamina, _ := s.raidStamina(r); stamina.StaminaNow < 1 {
			return dto.SetFinishResponse{}, fmt.Errorf("raid stage %d: no plays left: %w", st.ID, ErrBadRequest)
		}
		play.Used, play.Point = 1, raidPoint(st, stars)
		result.AddPoint = play.Point
		result.PersonalTotalPoint += play.Point
		result.RewardList = s.raidClearRewards(ev, st, before, stars, now)
		result.AddStylePoint = int64(st.StylePoint)
		s.grantDrops(g, result.RewardList, st.StylePoint, fmt.Sprintf("raid stage %d", st.ID))
		play.Rewards, result.EventPointRewardList = s.raidPersonalRewards(r, se.ID, play.Point, g)
	}
	body, err := json.Marshal(result)
	if err != nil {
		return dto.SetFinishResponse{}, err
	}
	live.Result, live.PlayReport = string(body), playReport
	err = s.users.FinishRaidQuest(u.ID, live, rec, play, g)
	if errors.Is(err, userdata.ErrNotFound) {
		return dto.SetFinishResponse{}, fmt.Errorf("quest live %q is already finished: %w", live.ID, ErrBadRequest)
	}
	if errors.Is(err, userdata.ErrNotEnough) {
		return dto.SetFinishResponse{}, fmt.Errorf("quest live %q: %v: %w", live.ID, err, ErrBadRequest)
	}
	if err != nil {
		return dto.SetFinishResponse{}, err
	}
	return dto.SetFinishResponse{QuestLiveType: questTypeRaid, QuestResult: cleared, AppliedCampaignTypes: []int{}}, nil
}

// raidSkip clears a raid stage cleared with three stars skip_count times
// without playing: each counts as a live of 80% of the stage's best love,
// spends a play and pays a clear's points, drops and style points.
func (s *QuestService) raidSkip(u *userdata.User, qs *questStage, req *dto.SkipQuestRequest, now time.Time) (dto.SkipQuestResponse, error) {
	st := qs.raid
	if req.SkipCount < 1 || req.SkipCount > questMaxSkipCount {
		return dto.SkipQuestResponse{}, fmt.Errorf("bad skip count %d: %w", req.SkipCount, ErrBadRequest)
	}
	r, err := s.raidCheckPlayable(u, qs, int(req.SkipCount), now)
	if err != nil {
		return dto.SkipQuestResponse{}, err
	}
	_, se, ev, err := s.raidStageOf(st.ID)
	if err != nil {
		return dto.SkipQuestResponse{}, err
	}
	rec := r.stages[st.ID]
	if rec.ClearStatus < qs.starMax() {
		return dto.SkipQuestResponse{}, fmt.Errorf("raid stage %d is not cleared with every star: %w", st.ID, ErrBadRequest)
	}
	stars := max(qs.stars(rec.BestLove*raidSkipLoveRate/100), 1)
	point := raidPoint(st, stars)
	out := dto.SkipQuestResponse{
		QuestLiveType:        req.QuestLiveType,
		QuestLiveID:          questLiveID(questTypeRaid, st.ID),
		SkipRewardList:       []dto.SkipRewardList{},
		TotalSkipRewardList:  []dto.QuestReward{},
		AddOnceEventPoint:    point,
		EventPointRewardList: []dto.EventPointReward{},
		AppliedCampaignTypes: []int{},
	}
	if out.UserStamina, err = s.stamina(u, now); err != nil {
		return dto.SkipQuestResponse{}, err
	}
	g := &userdata.Grant{}
	for range req.SkipCount {
		rewards := s.raidDrops(ev, st, now)
		out.SkipRewardList = append(out.SkipRewardList, dto.SkipRewardList{RewardList: rewards})
		for _, rw := range rewards {
			i := slices.IndexFunc(out.TotalSkipRewardList, func(t dto.QuestReward) bool {
				return t.ItemID == rw.ItemID && t.RewardType == rw.RewardType
			})
			if i < 0 {
				out.TotalSkipRewardList = append(out.TotalSkipRewardList, rw)
			} else {
				out.TotalSkipRewardList[i].ItemNum += rw.ItemNum
			}
		}
		out.AddStylePoint += int64(st.StylePoint)
		s.grantDrops(g, rewards, st.StylePoint, fmt.Sprintf("raid stage %d skip", st.ID))
	}
	if err := s.skipMastery(u, qs, req.SkipCount, now, &out, g); err != nil {
		return dto.SkipQuestResponse{}, err
	}
	play := userdata.RaidPlay{EventID: ev.ID, SeriesID: se.ID, Point: point * req.SkipCount, Used: int(req.SkipCount)}
	play.Rewards, out.EventPointRewardList = s.raidPersonalRewards(r, se.ID, play.Point, g)
	out.EventPersonalTotalPoint = r.total(0, u.ID) + play.Point
	rec.QuestType, rec.StageID = questTypeRaid, st.ID
	rec.PlayCount += int(req.SkipCount)
	if err := s.users.FinishRaidQuest(u.ID, nil, rec, play, g); err != nil {
		return dto.SkipQuestResponse{}, err
	}
	r.ru.Used += play.Used
	out.RaidStamina, _ = s.raidStamina(r)
	return out, nil
}

// GetRaidEventResult is the result of u's finished raid live.
func (s *QuestService) GetRaidEventResult(u *userdata.User, req *dto.RaidEventGetResultRequest) (dto.RaidEventGetResultResponse, error) {
	live, err := s.finishedLive(u, req.QuestLiveID)
	if err != nil {
		return dto.RaidEventGetResultResponse{}, err
	}
	if live.QuestType != questTypeRaid {
		return dto.RaidEventGetResultResponse{}, fmt.Errorf("quest live %q is not a raid live: %w", live.ID, ErrBadRequest)
	}
	var out dto.RaidEventGetResultResponse
	err = json.Unmarshal([]byte(live.Result), &out)
	return out, err
}

// raidEventState is raid event id as u sees it now.
func (s *QuestService) raidEventState(u *userdata.User, id int) (*raidState, error) {
	ev, err := s.raidEventOf(id)
	if err != nil {
		return nil, err
	}
	return s.raidState(u, ev, time.Now())
}

// GetRaidEventTopInfo is raid event raid_event_id's top for u: its phase,
// u's plays, the players' and u's points by series and the rewards.
func (s *QuestService) GetRaidEventTopInfo(u *userdata.User, req *dto.RaidEventIDRequest) (dto.RaidEventGetTopInfoResponse, error) {
	r, err := s.raidEventState(u, req.RaidEventID)
	if err != nil {
		return dto.RaidEventGetTopInfoResponse{}, err
	}
	out := dto.RaidEventGetTopInfoResponse{
		Status:                    raidStatus(r.ev, r.now),
		TotalPoint:                r.total(0, 0),
		PersonalTotalPoint:        r.total(0, u.ID),
		Stages:                    []dto.RaidEventQuestSeries{},
		IsJoin:                    r.ru.Joined,
		JoinMessage:               r.ru.JoinMessage,
		StagePointRewards:         s.raidStageRewardLists(r, raidRewardWhole, 0),
		PersonalStagePointRewards: s.raidStageRewardLists(r, raidRewardPersonal, u.ID),
	}
	out.RaidStamina, _ = s.raidStamina(r)
	out.PointRewards = s.raidRewardList(r, raidRewardWhole, 0, out.TotalPoint)
	out.PersonalPointRewards = s.raidRewardList(r, raidRewardPersonal, 0, out.PersonalTotalPoint)
	out.PieceRaidQuestDropRateUpID, out.CharmRaidQuestDropRateUpID = s.raidDropRateUps(r.ev, r.now)
	for i := range r.series {
		se := &r.series[i]
		lock := enums.RaidEventQuestLockStatusClose
		if r.seriesOpen(se) {
			lock = enums.RaidEventQuestLockStatusOpen
		}
		out.Stages = append(out.Stages, dto.RaidEventQuestSeries{
			QuestSeriesID: se.ID, QuestTotalPoint: r.total(se.ID, 0), PersonalQuestTotalPoint: r.total(se.ID, u.ID), LockStatus: lock,
		})
	}
	unclaimed := func(list []dto.RaidEventPointReward) bool {
		return slices.ContainsFunc(list, func(p dto.RaidEventPointReward) bool {
			return p.RewardStatus == enums.RaidEventRewardStatusAchievedNotReceived
		})
	}
	out.IsNotReceivedPointReward = unclaimed(out.PointRewards)
	for _, sp := range out.StagePointRewards {
		out.IsNotReceivedPointReward = out.IsNotReceivedPointReward || unclaimed(sp.PointRewards)
	}
	return out, nil
}

// GetRaidEventStageList is the stages of raid series quest_series_id for
// u.
func (s *QuestService) GetRaidEventStageList(u *userdata.User, req *dto.RaidEventGetStageListRequest) (dto.RaidEventGetStageListResponse, error) {
	se := s.store.RaidQuestSeriesByID(req.QuestSeriesID)
	if se == nil {
		return dto.RaidEventGetStageListResponse{}, fmt.Errorf("no raid series %d: %w", req.QuestSeriesID, ErrBadRequest)
	}
	r, err := s.raidEventState(u, se.RaidEventID)
	if err != nil {
		return dto.RaidEventGetStageListResponse{}, err
	}
	out := dto.RaidEventGetStageListResponse{StageList: []dto.RaidEventQuestStage{}}
	for _, st := range s.store.RaidQuestStagesOf(se.ID) {
		rec := r.stages[st.ID]
		out.StageList = append(out.StageList, dto.RaidEventQuestStage{
			QuestStageID: st.ID, ClearStatus: int64(rec.ClearStatus), IsLock: !s.raidStageOpen(r, se, st), HighScore: rec.BestLove,
		})
	}
	return out, nil
}

// GetRaidEventStageData is a raid stage's details for u.
func (s *QuestService) GetRaidEventStageData(u *userdata.User, req *dto.RaidEventGetStageDataRequest) (dto.RaidEventGetStageDataResponse, error) {
	st, _, ev, err := s.raidStageOf(req.QuestStageID)
	if err != nil {
		return dto.RaidEventGetStageDataResponse{}, err
	}
	r, err := s.raidState(u, ev, time.Now())
	if err != nil {
		return dto.RaidEventGetStageDataResponse{}, err
	}
	learned, err := s.musicsLearned(u)
	if err != nil {
		return dto.RaidEventGetStageDataResponse{}, err
	}
	rec := r.stages[st.ID]
	out := dto.RaidEventGetStageDataResponse{
		IsSkip:          rec.ClearStatus >= 3,
		ClearStatus:     int64(rec.ClearStatus),
		BestLoveMusicID: rec.BestLoveMusicID,
		StageRewardList: s.raidStageRewards(ev, st, rec, r.now),
		MusicList:       s.stageMusics(st.QuestMusicsType, st.QuestMusicsDetail, learned, r.now),
	}
	out.RaidStamina, _ = s.raidStamina(r)
	return out, nil
}

// GetRaidEventStaminaRecoveryInfo is u's plays of raid event
// raid_event_id and the SIsCa recoveries u made today.
func (s *QuestService) GetRaidEventStaminaRecoveryInfo(u *userdata.User, req *dto.RaidEventIDRequest) (dto.RaidEventStaminaResponse, error) {
	r, err := s.raidEventState(u, req.RaidEventID)
	if err != nil {
		return dto.RaidEventStaminaResponse{}, err
	}
	var out dto.RaidEventStaminaResponse
	out.RaidStamina, out.JewelStRecoveryCount = s.raidStamina(r)
	return out, nil
}

// RecoveryRaidEventStamina buys recovery_count plays of a running raid
// event with SIsCa, each at that day's price (raidresourcerecoverydatas),
// at most the resource's add limit a day.
func (s *QuestService) RecoveryRaidEventStamina(u *userdata.User, req *dto.RaidEventRecoveryStaminaRequest) (dto.RaidEventStaminaResponse, error) {
	r, err := s.raidEventState(u, req.RaidEventID)
	if err != nil {
		return dto.RaidEventStaminaResponse{}, err
	}
	res := s.store.RaidResources[r.ev.ID]
	if res == nil || raidStatus(r.ev, r.now) != enums.RaidEventStatusOpen {
		return dto.RaidEventStaminaResponse{}, fmt.Errorf("raid event %d plays cannot be bought now: %w", r.ev.ID, ErrBadRequest)
	}
	stamina, today := s.raidStamina(r)
	n := req.RecoveryCount
	if n < 1 || today+n > res.AddLimit || stamina.StaminaNow+n > res.Limit {
		return dto.RaidEventStaminaResponse{}, fmt.Errorf("%d raid play recoveries after %d today (%d plays): %w", n, today, stamina.StaminaNow, ErrBadRequest)
	}
	prices := s.store.RaidResourceRecoveries[res.ID]
	var jewel int64
	for i := range n {
		if j := slices.IndexFunc(prices, func(p gamedata.RaidResourceRecoveryDatasRecord) bool { return p.Order == today+i+1 }); j >= 0 {
			jewel += int64(prices[j].RequireItemNum)
		} else if len(prices) > 0 {
			jewel += int64(prices[len(prices)-1].RequireItemNum)
		}
	}
	day := gameDayOf(r.now)
	err = s.users.RecoverRaidStamina(u.ID, r.ev.ID, day, n, jewel)
	if errors.Is(err, userdata.ErrNotEnough) {
		return dto.RaidEventStaminaResponse{}, fmt.Errorf("raid play recovery: %v: %w", err, ErrBadRequest)
	}
	if err != nil {
		return dto.RaidEventStaminaResponse{}, err
	}
	r.ru.Recovered += n
	r.ru.RecoveryDay, r.ru.RecoveryCount = day, today+n
	var out dto.RaidEventStaminaResponse
	out.RaidStamina, out.JewelStRecoveryCount = s.raidStamina(r)
	return out, nil
}

// SetRaidEventReward claims the whole rewards reached and not received of
// raid event raid_event_id: the event's, or series quest_series_id's.
// The players' total is the server's own, not the client's total_point.
func (s *QuestService) SetRaidEventReward(u *userdata.User, req *dto.RaidEventSetRewardRequest) (dto.RaidEventSetRewardResponse, error) {
	r, err := s.raidEventState(u, req.RaidEventID)
	if err != nil {
		return dto.RaidEventSetRewardResponse{}, err
	}
	if st := raidStatus(r.ev, r.now); st != enums.RaidEventStatusOpen && st != enums.RaidEventStatusEnd {
		return dto.RaidEventSetRewardResponse{}, fmt.Errorf("raid event %d rewards cannot be claimed now: %w", r.ev.ID, ErrBadRequest)
	}
	seriesID := 0
	if req.QuestSeriesID != nil {
		seriesID = *req.QuestSeriesID
	}
	total := r.total(seriesID, 0)
	g := &userdata.Grant{}
	ids := []int{}
	for _, rw := range s.store.RaidRewards[r.ev.ID] {
		if rw.RewardType != raidRewardWhole || rw.QuestSeriesID != seriesID || r.received[rw.ID] || total < rw.RequirePointAmount {
			continue
		}
		ids = append(ids, rw.ID)
		for _, d := range s.store.RaidRewardDatas[rw.ID] {
			addReward(s.store, g, d.RewardType, d.RewardItemID, d.RewardNum, fmt.Sprintf("raid reward %d", rw.ID))
		}
	}
	if len(ids) > 0 {
		err := s.users.GrantRaidRewards(u.ID, ids, g)
		if errors.Is(err, userdata.ErrNotEnough) {
			return dto.RaidEventSetRewardResponse{}, fmt.Errorf("raid rewards: %v: %w", err, ErrBadRequest)
		}
		if err != nil {
			return dto.RaidEventSetRewardResponse{}, err
		}
		for _, id := range ids {
			r.received[id] = true
		}
	}
	return dto.RaidEventSetRewardResponse{
		PointRewards:      s.raidRewardList(r, raidRewardWhole, 0, r.total(0, 0)),
		StagePointRewards: s.raidStageRewardLists(r, raidRewardWhole, 0),
	}, nil
}

// SetRaidEventJoinMessage marks u joined raid event raid_event_id with a
// message. The official response has no body.
func (s *QuestService) SetRaidEventJoinMessage(u *userdata.User, req *dto.RaidEventSetJoinMessageRequest) (*dto.Empty, error) {
	if _, err := s.raidEventOf(req.RaidEventID); err != nil {
		return nil, err
	}
	return nil, s.users.SetRaidJoinMessage(u.ID, req.RaidEventID, req.Message)
}

// raidDreamMaxLen is the longest dream message kept, in characters.
const raidDreamMaxLen = 200

// SetRaidEventUserDream saves u's dream message in raid event raid_Id
// (one per player; a new one replaces it). The official response has no
// body.
func (s *QuestService) SetRaidEventUserDream(u *userdata.User, req *dto.RaidEventSetUserDreamRequest) (*dto.Empty, error) {
	if _, err := s.raidEventOf(req.RaidID); err != nil {
		return nil, err
	}
	if len([]rune(req.Message)) > raidDreamMaxLen || len([]rune(req.PlayerName)) > raidDreamMaxLen {
		return nil, fmt.Errorf("raid dream too long: %w", ErrBadRequest)
	}
	return nil, s.users.SetRaidDream(u.ID, req.RaidID, req.PlayerName, req.Message)
}

// GetRaidEventUserDreams is the players' dream messages in raid event
// raid_Id, latest first, as one pool.
func (s *QuestService) GetRaidEventUserDreams(u *userdata.User, req *dto.RaidEventGetDreamRequest) (dto.RaidEventGetDreamResponse, error) {
	if _, err := s.raidEventOf(req.RaidID); err != nil {
		return dto.RaidEventGetDreamResponse{}, err
	}
	dreams, err := s.users.RaidDreams(req.RaidID)
	if err != nil || len(dreams) == 0 {
		return dto.RaidEventGetDreamResponse{}, err
	}
	pool := dto.GroupPool{Type: "all", Weight: 1}
	for _, d := range dreams {
		pool.Candidates = append(pool.Candidates, dto.RaidUserDream{UserID: d.PlayerID, PlayerName: d.PlayerName, RaidID: int64(req.RaidID), Message: d.Message})
	}
	return dto.RaidEventGetDreamResponse{Dream: []dto.GroupPool{pool}}, nil
}

// raidQuestTop fills the raid event fields of the quest top and list: the
// raid event announced now.
func (s *QuestService) raidQuestTop(now time.Time) (status, id int, start, end *time.Time) {
	ev := s.currentRaidEvent(now)
	if ev == nil {
		return 0, 0, nil, nil
	}
	// raid_event_status is a LiveStatusFlagType like grand_prix_status: 2
	// would show the button under maintenance.
	st, en := ev.StartTime.In(gameDayZone), ev.EndTime.In(gameDayZone)
	return liveStatusAvailable, ev.ID, &st, &en
}
