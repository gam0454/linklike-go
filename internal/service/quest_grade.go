package service

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"math/rand/v2"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"

	"link-like-lovelive/internal/dto"
	"link-like-lovelive/internal/enums"
	"link-like-lovelive/internal/gamedata"
	"link-like-lovelive/internal/userdata"
)

// Grade Quest (per the fan wiki and the masterdata): a series (stage rank)
// is a board of squares. A run starts with the series' action points (AP);
// opening a square next to an open one costs its AP (moving between open
// squares is free). Live squares open once their lives earn the stage's
// live points; each live spends 1 to max AP, and live Pt. = √LOVE × the
// Grade bonus × the add effect bonus × the deck bonus × AP spent. Reaching
// the main live stage's live points clears the series. A run ends on a
// clear or a give up; the series' missions achieved for the first time
// then pay their rewards (Grade Pt. among them). Nothing else is spent.
// The Grade is the step of gradedatas.tsv the total Grade Pt. reaches.
const (
	questTypeGrade = 4

	// Grade record kinds (userdata.GradeRecord).
	gradeRecordSeries  = 1 // series id -> clear status
	gradeRecordMission = 2 // mission id got
	gradeRecordChest   = 3 // live Pt. bonus square got -> its percent
	gradeRecordReward  = 4 // grade reward id received

	// GradeQuestSquareType values.
	squareStart          = 1
	squareNothing        = 2
	squareLive           = 3
	squareGoodEffect     = 4
	squareClearBadEffect = 5
	squareLivePointBonus = 6
	squareGoal           = 7

	// GradeQuestSquareStatus values.
	squareInactive     = 0
	squareInactiveMove = 1
	squareActive       = 2
	squareReceived     = 3

	gradePlayNone    = 0
	gradePlayPlaying = 1

	gradeClearYet       = 0
	gradeClearCleared   = 1
	gradeClearCompleted = 2

	// Mission condition types (gradequestrewards.tsv).
	missionMainRate   = 1  // main live stage's live Pt. rate (%)
	missionAP         = 2  // AP left at the clear
	missionLiveStages = 14 // live stages at 100%
	missionAcquired   = 15 // add effects got
	missionRemoved    = 16 // add effects removed
	missionAtMost     = 3  // ConditionsValue2: at most (else at least)

	// GradePointBonusType values.
	bonusGrade       = 1
	bonusEffect      = 2
	bonusDeck        = 3
	bonusActionPoint = 4
	// GradePointBonusTargetDetailType Season.
	bonusTargetSeason = 2

	// gradequestlivepointbonus.tsv condition types.
	deckBonusLimited = 1
	deckBonusRarity  = 2

	seasonGradeStatusNotice = 1 // SeasonGradeStatus: as quest_top has it

	gradeRewardUnachieved  = 1
	gradeRewardAchieved    = 2
	gradeRewardReceivedSts = 3

	gradeLotSize    = 3 // add effects offered on an add effect square
	gradeRetryMax   = 1 // retries of a live in a run
	gradeSkillGood  = 4 // gradeaddskills.tsv ids 4xxxxxxx are good effects
	gradeChestPerID = 1000
)

var percentRe = regexp.MustCompile(`\+(\d+)%`)

// gradeSquare is a square's state in a run.
type gradeSquare struct {
	Status    int   `json:"status"`
	LivePoint int64 `json:"live_point,omitempty"`
}

// gradeRun is a Grade Quest run in progress.
type gradeRun struct {
	SeriesID    int                  `json:"series_id"`
	CharacterID int                  `json:"character_id"`
	Current     int                  `json:"current"`
	AP          int                  `json:"ap"`
	Squares     map[int]*gradeSquare `json:"squares"`
	Skills      []int64              `json:"skills"`
	Lot         []int64              `json:"lot,omitempty"`
	LotSquare   int                  `json:"lot_square,omitempty"`
	Acquired    int                  `json:"acquired"`
	Removed     int                  `json:"removed"`
	Chests      []int                `json:"chests,omitempty"`
	PendingAP   int                  `json:"pending_ap,omitempty"`
	Retries     int                  `json:"retries"`
}

// gradeState is u's Grade with the run in progress (nil if none).
type gradeState struct {
	*userdata.Grade
	run *gradeRun
}

func (s *QuestService) gradeState(u *userdata.User) (*gradeState, error) {
	g, err := s.users.Grade(u.ID)
	if err != nil {
		return nil, err
	}
	st := &gradeState{Grade: g}
	if g.Run != "" {
		st.run = &gradeRun{}
		if err := json.Unmarshal([]byte(g.Run), st.run); err != nil {
			return nil, err
		}
	}
	return st, nil
}

func (g *gradeState) record(kind, id int) (int, bool) {
	v, ok := g.Records[kind][id]
	return v, ok
}

// gradeNum is the Grade total Grade Pt. reach.
func (s *QuestService) gradeNum(total int64) int {
	n := 1
	for num, step := range s.store.GradeSteps {
		if int64(step.RequireGradePoints) <= total && num > n {
			n = num
		}
	}
	return n
}

// userGradeNum is u's Grade.
func (s *QuestService) userGradeNum(u *userdata.User) (int, error) {
	g, err := s.users.Grade(u.ID)
	if err != nil {
		return 0, err
	}
	return s.gradeNum(g.TotalPoint), nil
}

// gradeRewards is the grade prizes with their status for u.
func (s *QuestService) gradeRewards(g *gradeState) ([]dto.QuestGradeReward, bool) {
	out := []dto.QuestGradeReward{}
	pending := false
	if s.store.GradeRewards == nil {
		return out, false
	}
	num := s.gradeNum(g.TotalPoint)
	rewards := s.store.GradeRewards.Values()
	sort.SliceStable(rewards, func(i, j int) bool { return rewards[i].ID < rewards[j].ID })
	for _, r := range rewards {
		status := gradeRewardUnachieved
		if _, ok := g.record(gradeRecordReward, r.ID); ok {
			status = gradeRewardReceivedSts
		} else if num >= r.GradeNum {
			status = gradeRewardAchieved
			pending = true
		}
		out = append(out, dto.QuestGradeReward{GradeRewardsID: r.ID, RewardStatus: status})
	}
	return out, pending
}

// gradeDetail is quest_top's grade_detail. Term (season) Grade Pt. and its
// ranking are not kept.
func (s *QuestService) gradeDetail(u *userdata.User) (dto.QuestGradeDetail, error) {
	g, err := s.gradeState(u)
	if err != nil {
		return dto.QuestGradeDetail{}, err
	}
	rewards, pending := s.gradeRewards(g)
	return dto.QuestGradeDetail{
		GradeNum:                 s.gradeNum(g.TotalPoint),
		TotalGradePoint:          g.TotalPoint,
		IsNotReceivedGradeReward: pending,
		GradeRewards:             rewards,
		Status:                   seasonGradeStatusNotice,
	}, nil
}

// gradeCondMet tells whether a season or series release condition holds.
func gradeCondMet(g *gradeState, typ, value int, start, end, now time.Time) bool {
	if now.Before(start) || !now.Before(end) {
		return false
	}
	switch typ {
	case 0:
		return true
	case 1:
		v, _ := g.record(gradeRecordSeries, value)
		return v >= gradeClearCleared
	}
	return false
}

func (s *QuestService) gradeSeasonOpen(g *gradeState, se *gamedata.GradeQuestSeasonRecord, now time.Time) bool {
	if now.Before(se.StartTime) || !now.Before(se.EndTime) {
		return false
	}
	for _, c := range s.store.GradeSeasonConditions[se.ID] {
		if !gradeCondMet(g, c.ConditionsType, c.ConditionsValue, c.StartTime, c.EndTime, now) {
			return false
		}
	}
	return true
}

func (s *QuestService) gradeSeriesOpen(g *gradeState, se *gamedata.GradeQuestSeriesRecord, now time.Time) bool {
	if now.Before(se.StartTime) || !now.Before(se.EndTime) {
		return false
	}
	season, ok := s.store.GradeSeasons.Get(se.GradeQuestSeasonID)
	if !ok || !s.gradeSeasonOpen(g, season, now) {
		return false
	}
	for _, c := range s.store.GradeSeriesConditions[se.ID] {
		if !gradeCondMet(g, c.ConditionsType, c.ConditionsValue, c.StartTime, c.EndTime, now) {
			return false
		}
	}
	return true
}

// gradeMissions is the missions of series seriesID with whether u got them.
func (s *QuestService) gradeMissions(g *gradeState, seriesID int) []dto.GradeQuestReward {
	out := []dto.GradeQuestReward{}
	for _, m := range s.store.GradeMissions[seriesID] {
		_, got := g.record(gradeRecordMission, m.ID)
		out = append(out, dto.GradeQuestReward{GradeQuestRewardsID: m.ID, IsReceived: got})
	}
	return out
}

// seriesGeneration is the generation of series seriesID's season.
func (s *QuestService) seriesGeneration(seriesID int) int {
	if se, ok := s.store.GradeSeries.Get(seriesID); ok {
		if season, ok := s.store.GradeSeasons.Get(se.GradeQuestSeasonID); ok {
			return season.Generation
		}
	}
	return 0
}

// chestPercent is the live Pt. bonus of square data d ("103期 獲得ライブPt.
// +5%"), and the generation it is for (its target id / 1000).
func chestPercent(d *gamedata.GradeQuestSquareDatasRecord) (int, int) {
	m := percentRe.FindStringSubmatch(d.Name)
	if m == nil {
		return 0, 0
	}
	n, _ := strconv.Atoi(m[1])
	return n, int(d.TargetID / gradeChestPerID)
}

// effectBonuses is u's add effect (live Pt. bonus square) percent by
// generation.
func (s *QuestService) effectBonuses(g *gradeState) map[int]int {
	out := map[int]int{}
	for id, pct := range g.Records[gradeRecordChest] {
		if d, ok := s.store.GradeSquareDatas.Get(id); ok {
			_, gen := chestPercent(d)
			out[gen] += pct
		}
	}
	return out
}

func (s *QuestService) gradeBonusPercent(g *gradeState) int {
	return s.store.GradeSteps[s.gradeNum(g.TotalPoint)].GradeLiveBonus
}

// pointBonusList is the live Pt. bonuses u has outside a live: the
// Grade's and the add effects of each generation.
func (s *QuestService) pointBonusList(g *gradeState) []dto.PointBonusInfo {
	out := []dto.PointBonusInfo{{BonusType: bonusGrade, BonusValue: int64(s.gradeBonusPercent(g))}}
	effects := s.effectBonuses(g)
	gens := make([]int, 0, len(effects))
	for gen := range effects {
		gens = append(gens, gen)
	}
	slices.Sort(gens)
	for _, gen := range gens {
		out = append(out, dto.PointBonusInfo{BonusType: bonusEffect, TargetDetail: bonusTargetSeason, TargetNum: int64(gen), BonusValue: int64(effects[gen])})
	}
	return out
}

// GetGradeQuestList lists the Grade Quest seasons and their series.
func (s *QuestService) GetGradeQuestList(u *userdata.User) (dto.GradeGetQuestListResponse, error) {
	g, err := s.gradeState(u)
	if err != nil {
		return dto.GradeGetQuestListResponse{}, err
	}
	now := time.Now()
	out := dto.GradeGetQuestListResponse{QuestSeasonList: []dto.GradeSeasonInfo{}, PointBonusList: s.pointBonusList(g)}
	if s.store.GradeSeasons == nil {
		return out, nil
	}
	seasons := slices.Clone(s.store.GradeSeasons.Values())
	sort.SliceStable(seasons, func(i, j int) bool { return seasons[i].OrderID < seasons[j].OrderID })
	series := slices.Clone(s.store.GradeSeries.Values())
	sort.SliceStable(series, func(i, j int) bool { return series[i].OrderID < series[j].OrderID })
	for _, season := range seasons {
		if now.Before(season.StartTime) || !now.Before(season.EndTime) {
			continue
		}
		info := dto.GradeSeasonInfo{GradeQuestSeasonID: season.ID, IsLock: !s.gradeSeasonOpen(g, season, now), QuestSeriesList: []dto.GradeQuestSeriesInfo{}}
		for _, se := range series {
			if se.GradeQuestSeasonID != season.ID || now.Before(se.StartTime) || !now.Before(se.EndTime) {
				continue
			}
			clear, _ := g.record(gradeRecordSeries, se.ID)
			si := dto.GradeQuestSeriesInfo{
				GradeQuestSeriesID: se.ID, IsLock: !s.gradeSeriesOpen(g, se, now), ClearStatus: clear, RewardList: s.gradeMissions(g, se.ID),
			}
			if g.run != nil && g.run.SeriesID == se.ID {
				si.PlayStatus, info.PlayStatus = gradePlayPlaying, gradePlayPlaying
			}
			if clear >= gradeClearCleared {
				info.ClearNum++
			}
			info.QuestSeriesList = append(info.QuestSeriesList, si)
		}
		out.QuestSeasonList = append(out.QuestSeasonList, info)
	}
	return out, nil
}

// squareData is square id's data; nil if there is none.
func (s *QuestService) squareData(id int) *gamedata.GradeQuestSquareDatasRecord {
	if s.store.GradeSquareDatas == nil {
		return nil
	}
	d, _ := s.store.GradeSquareDatas.Get(id)
	return d
}

// boardSquare is square id of series seriesID's board; nil if it is not
// on it.
func (s *QuestService) boardSquare(seriesID, id int) *gamedata.GradeQuestSquareRecord {
	for i, q := range s.store.GradeSquares[seriesID] {
		if q.SquareID == id {
			return &s.store.GradeSquares[seriesID][i]
		}
	}
	return nil
}

func (r *gradeRun) opened(id int) bool {
	q := r.Squares[id]
	return q != nil && (q.Status == squareActive || q.Status == squareReceived)
}

// reachable tells whether square q can be opened: one of the squares it
// opens from is open.
func (r *gradeRun) reachable(q *gamedata.GradeQuestSquareRecord) bool {
	for _, f := range strings.Split(q.OpenGradeQuestSquareIDs, ",") {
		if id, err := strconv.Atoi(strings.TrimSpace(f)); err == nil && r.opened(id) {
			return true
		}
	}
	return false
}

func (s *QuestService) squaresDTO(r *gradeRun) []dto.GradeQuestSquare {
	out := []dto.GradeQuestSquare{}
	for i := range s.store.GradeSquares[r.SeriesID] {
		q := &s.store.GradeSquares[r.SeriesID][i]
		sq := dto.GradeQuestSquare{GradeQuestSquareID: q.SquareID, Status: squareInactive}
		if st := r.Squares[q.SquareID]; st != nil {
			sq.Status, sq.LivePoint = st.Status, st.LivePoint
		}
		if sq.Status == squareInactive && r.reachable(q) {
			sq.Status = squareInactiveMove
		}
		out = append(out, sq)
	}
	return out
}

func (s *QuestService) saveRun(u *userdata.User, r *gradeRun) error {
	body := ""
	if r != nil {
		b, err := json.Marshal(r)
		if err != nil {
			return err
		}
		body = string(b)
	}
	return s.users.SaveGrade(u.ID, nil, 0, &body, nil, nil)
}

// gradeRunOf is u's run of series seriesID; ErrBadRequest if u is not
// playing it.
func (s *QuestService) gradeRunOf(g *gradeState, seriesID int) (*gradeRun, error) {
	if g.run == nil || (seriesID != 0 && g.run.SeriesID != seriesID) {
		return nil, fmt.Errorf("no grade quest run of series %d: %w", seriesID, ErrBadRequest)
	}
	return g.run, nil
}

// mapCharacter is the member shown on the board: the one with the highest
// fan level.
func (s *QuestService) mapCharacter(u *userdata.User) (int, error) {
	fans, _, err := s.fan.Levels(u)
	if err != nil {
		return 0, err
	}
	best, lv := 0, -1
	for id, f := range fans {
		if f.MemberLevel > lv || (f.MemberLevel == lv && id < best) {
			best, lv = id, f.MemberLevel
		}
	}
	return best, nil
}

// SetGradeQuestStart starts a run of series grade_quest_series_id, ending
// any run in progress.
func (s *QuestService) SetGradeQuestStart(u *userdata.User, req *dto.GradeSeriesRequest) (dto.GradeSetQuestStartResponse, error) {
	g, err := s.gradeState(u)
	if err != nil {
		return dto.GradeSetQuestStartResponse{}, err
	}
	now := time.Now()
	se, ok := s.store.GradeSeries.Get(req.GradeQuestSeriesID)
	if !ok || !s.gradeSeriesOpen(g, se, now) {
		return dto.GradeSetQuestStartResponse{}, fmt.Errorf("grade quest series %d is not open: %w", req.GradeQuestSeriesID, ErrBadRequest)
	}
	char, err := s.mapCharacter(u)
	if err != nil {
		return dto.GradeSetQuestStartResponse{}, err
	}
	r := &gradeRun{SeriesID: se.ID, CharacterID: char, AP: se.DefaultActionPoint, Squares: map[int]*gradeSquare{}, Skills: []int64{}}
	for _, q := range s.store.GradeSquares[se.ID] {
		if d := s.squareData(q.SquareID); d != nil && d.SquareType == squareStart {
			r.Squares[q.SquareID] = &gradeSquare{Status: squareActive}
			r.Current = q.SquareID
		}
	}
	for _, f := range strings.Split(se.DefaultGradeAddSkillsID, ",") {
		if id, err := strconv.ParseInt(strings.TrimSpace(f), 10, 64); err == nil {
			r.Skills = append(r.Skills, id)
		}
	}
	if err := s.saveRun(u, r); err != nil {
		return dto.GradeSetQuestStartResponse{}, err
	}
	return dto.GradeSetQuestStartResponse{
		CharacterID:          r.CharacterID,
		CurrentSquareID:      r.Current,
		ActionPoint:          r.AP,
		QuestSquareList:      s.squaresDTO(r),
		ActiveAddSkillIDList: r.Skills,
		LotAddSkillIDList:    []int64{},
		RewardList:           s.gradeMissions(g, se.ID),
		PointBonusList:       s.pointBonusList(g),
	}, nil
}

// lotSkills is the add effects offered on an add effect square: the one it
// names, or three good effects at random that the run does not have.
func (s *QuestService) lotSkills(r *gradeRun, target int64) []int64 {
	if _, ok := s.store.GradeAddSkills[target]; ok {
		return []int64{target}
	}
	var pool []int64
	for id := range s.store.GradeAddSkills {
		if id/10000000 == gradeSkillGood && !slices.Contains(r.Skills, id) {
			pool = append(pool, id)
		}
	}
	slices.Sort(pool)
	rand.Shuffle(len(pool), func(i, j int) { pool[i], pool[j] = pool[j], pool[i] })
	return pool[:min(gradeLotSize, len(pool))]
}

// SetGradeQuestAction moves to square grade_quest_square_id of u's run,
// opening it first (for its AP) if it is not open. A live square is opened
// by its lives instead; moving onto it costs nothing.
func (s *QuestService) SetGradeQuestAction(u *userdata.User, req *dto.GradeSquareRequest) (dto.GradeSetQuestActionResponse, error) {
	g, err := s.gradeState(u)
	if err != nil {
		return dto.GradeSetQuestActionResponse{}, err
	}
	r, err := s.gradeRunOf(g, 0)
	if err != nil {
		return dto.GradeSetQuestActionResponse{}, err
	}
	q, d := s.boardSquare(r.SeriesID, req.GradeQuestSquareID), s.squareData(req.GradeQuestSquareID)
	if q == nil || d == nil {
		return dto.GradeSetQuestActionResponse{}, fmt.Errorf("square %d is not on series %d: %w", req.GradeQuestSquareID, r.SeriesID, ErrBadRequest)
	}
	out := dto.GradeSetQuestActionResponse{SquareType: d.SquareType, AddSkillIDList: []int64{}}
	if !r.opened(q.SquareID) {
		if !r.reachable(q) {
			return dto.GradeSetQuestActionResponse{}, fmt.Errorf("square %d cannot be reached: %w", q.SquareID, ErrBadRequest)
		}
		if d.SquareType != squareLive && d.SquareType != squareGoal {
			if r.AP < d.MinActionPoint {
				return dto.GradeSetQuestActionResponse{}, fmt.Errorf("square %d needs %d AP, the run has %d: %w", q.SquareID, d.MinActionPoint, r.AP, ErrBadRequest)
			}
			r.AP -= d.MinActionPoint
			r.Squares[q.SquareID] = &gradeSquare{Status: squareActive}
			switch d.SquareType {
			case squareGoodEffect:
				r.Lot, r.LotSquare = s.lotSkills(r, d.TargetID), q.SquareID
				out.AddSkillIDList = r.Lot
			case squareClearBadEffect:
				if i := slices.Index(r.Skills, d.TargetID); i >= 0 {
					r.Skills = slices.Delete(r.Skills, i, i+1)
					r.Removed++
				}
				r.Squares[q.SquareID].Status = squareReceived
			case squareLivePointBonus:
				r.Chests = append(r.Chests, q.SquareID)
				r.Squares[q.SquareID].Status = squareReceived
			}
		}
	}
	r.Current = q.SquareID
	if err := s.saveRun(u, r); err != nil {
		return dto.GradeSetQuestActionResponse{}, err
	}
	out.ActionPoint = r.AP
	return out, nil
}

// SetGradeQuestAddSkill takes add effect grade_add_skills_id of those
// offered on add effect square grade_quest_square_id.
func (s *QuestService) SetGradeQuestAddSkill(u *userdata.User, req *dto.GradeSetQuestAddSkillRequest) (dto.GradeSetQuestAddSkillResponse, error) {
	g, err := s.gradeState(u)
	if err != nil {
		return dto.GradeSetQuestAddSkillResponse{}, err
	}
	r, err := s.gradeRunOf(g, 0)
	if err != nil {
		return dto.GradeSetQuestAddSkillResponse{}, err
	}
	if r.LotSquare != req.GradeQuestSquareID || !slices.Contains(r.Lot, req.GradeAddSkillsID) {
		return dto.GradeSetQuestAddSkillResponse{}, fmt.Errorf("add effect %d is not offered on square %d: %w", req.GradeAddSkillsID, req.GradeQuestSquareID, ErrBadRequest)
	}
	r.Skills = append(r.Skills, req.GradeAddSkillsID)
	r.Acquired++
	r.Lot, r.LotSquare = nil, 0
	if sq := r.Squares[req.GradeQuestSquareID]; sq != nil {
		sq.Status = squareReceived
	}
	if err := s.saveRun(u, r); err != nil {
		return dto.GradeSetQuestAddSkillResponse{}, err
	}
	return dto.GradeSetQuestAddSkillResponse{ActionPoint: r.AP}, nil
}

// gradeStageOf is the live stage of square id; nil if it has none.
func (s *QuestService) gradeStageOf(d *gamedata.GradeQuestSquareDatasRecord) *gamedata.GradeQuestStagesRecord {
	if d == nil || (d.SquareType != squareLive && d.SquareType != squareGoal) || s.store.GradeStages == nil {
		return nil
	}
	st, _ := s.store.GradeStages.Get(int(d.TargetID))
	return st
}

// GetGradeStageData is the live Pt. live square grade_quest_square_id needs
// and its musics.
func (s *QuestService) GetGradeStageData(u *userdata.User, req *dto.GradeSquareRequest) (dto.GradeGetStageDataResponse, error) {
	st := s.gradeStageOf(s.squareData(req.GradeQuestSquareID))
	if st == nil {
		return dto.GradeGetStageDataResponse{}, fmt.Errorf("square %d has no live: %w", req.GradeQuestSquareID, ErrBadRequest)
	}
	learned, err := s.musicsLearned(u)
	if err != nil {
		return dto.GradeGetStageDataResponse{}, err
	}
	return dto.GradeGetStageDataResponse{LivePoint: st.LivePoint, MusicList: s.stageMusics(st.QuestMusicsType, st.QuestMusicsDetail, learned, time.Now())}, nil
}

// gradeQuestStage is square id as a stage to play (the id may also be its
// live stage's).
func (s *QuestService) gradeQuestStage(id int) (*questStage, error) {
	d := s.squareData(id)
	if d == nil && s.store.GradeSquareDatas != nil {
		for _, c := range s.store.GradeSquareDatas.Values() {
			if c.TargetID == int64(id) && (c.SquareType == squareLive || c.SquareType == squareGoal) {
				d = c
				break
			}
		}
	}
	st := s.gradeStageOf(d)
	if st == nil {
		return nil, fmt.Errorf("no grade quest live square %d: %w", id, ErrBadRequest)
	}
	return &questStage{Type: questTypeGrade, ID: d.ID, MusicsType: st.QuestMusicsType, MusicsDetail: st.QuestMusicsDetail, gradeSquare: d, gradeStage: st}, nil
}

// gradeStageOpen tells whether u can play square st in u's run.
func (s *QuestService) gradeStageOpen(u *userdata.User, st *questStage) (bool, error) {
	g, err := s.gradeState(u)
	if err != nil || g.run == nil {
		return false, err
	}
	q := s.boardSquare(g.run.SeriesID, st.ID)
	return q != nil && (g.run.opened(q.SquareID) || g.run.reachable(q)), nil
}

// gradeSetting checks and keeps the AP a live of square st spends.
func (s *QuestService) gradeSetting(u *userdata.User, st *questStage, ap int) error {
	g, err := s.gradeState(u)
	if err != nil {
		return err
	}
	r, err := s.gradeRunOf(g, 0)
	if err != nil {
		return err
	}
	if ap < max(st.gradeSquare.MinActionPoint, 1) || ap > st.gradeSquare.MaxActionPoint || ap > r.AP {
		return fmt.Errorf("square %d cannot be played for %d AP (run has %d): %w", st.ID, ap, r.AP, ErrBadRequest)
	}
	r.PendingAP = ap
	return s.saveRun(u, r)
}

// deckBonusPercent is the live Pt. bonus of the cards of u's deck deckID
// for series se, up to its cap.
func (s *QuestService) deckBonusPercent(u *userdata.User, se *gamedata.GradeQuestSeriesRecord, deckID string, now time.Time) (int, error) {
	if deckID == "" {
		return 0, nil
	}
	decks, err := s.decks.decks(u, now)
	if err != nil {
		return 0, err
	}
	i := slices.IndexFunc(decks, func(d userdata.StageDeck) bool { return d.ID == deckID })
	if i < 0 {
		return 0, nil
	}
	owned, err := s.users.Cards(u.ID)
	if err != nil {
		return 0, err
	}
	byUID := map[string]int{}
	for _, c := range owned {
		byUID[c.ID] = c.CardDatasID
	}
	sum, limit := 0, se.LivePointBonusLimit
	for _, slot := range decks[i].Cards {
		for _, uid := range []string{slot.CardID, slot.Side1ID, slot.Side2ID} {
			card := s.store.CardData(byUID[uid])
			if uid == "" || card == nil {
				continue
			}
			limited := enums.LimitedType(-1)
			if cs, ok := s.store.CardSeries.Get(card.CardSeriesID); ok {
				limited = cs.LimitedType
			}
			for _, b := range s.store.GradeLivePointBonuses[se.ID] {
				if (b.ConditionsType == deckBonusLimited && enums.LimitedType(b.ConditionsValue) == limited) ||
					(b.ConditionsType == deckBonusRarity && b.ConditionsValue == card.Rarity) {
					sum += b.BonusNum
					limit += b.BonusLimitUp
				}
			}
		}
	}
	return min(sum, limit), nil
}

// gradeFinish ends u's live of a Grade Quest square: its live Pt. go to
// the square (opening it once they reach the stage's), the AP set for it
// is spent, and reaching the main live stage's clears the series.
func (s *QuestService) gradeFinish(u *userdata.User, live *userdata.QuestLive, love int64, report string) (dto.SetFinishResponse, error) {
	now := time.Now()
	g, err := s.gradeState(u)
	if err != nil {
		return dto.SetFinishResponse{}, err
	}
	r, err := s.gradeRunOf(g, 0)
	if err != nil {
		return dto.SetFinishResponse{}, err
	}
	st, err := s.gradeQuestStage(live.StageID)
	if err != nil {
		return dto.SetFinishResponse{}, err
	}
	se, ok := s.store.GradeSeries.Get(r.SeriesID)
	if !ok || s.boardSquare(r.SeriesID, st.ID) == nil {
		return dto.SetFinishResponse{}, fmt.Errorf("square %d is not on the run's board: %w", st.ID, ErrBadRequest)
	}
	ap := max(r.PendingAP, 1)
	deck, err := s.deckBonusPercent(u, se, live.DeckID, now)
	if err != nil {
		return dto.SetFinishResponse{}, err
	}
	gradePct, effectPct := s.gradeBonusPercent(g), s.effectBonuses(g)[s.seriesGeneration(se.ID)]
	cleared := love > 0
	var add int64
	if cleared {
		add = int64(math.Sqrt(float64(love)) * (1 + float64(gradePct)/100) * (1 + float64(effectPct)/100) * (1 + float64(deck)/100) * float64(ap))
	}
	sq := r.Squares[st.ID]
	if sq == nil {
		sq = &gradeSquare{}
		r.Squares[st.ID] = sq
	}
	result := dto.GradeGetResultResponse{
		QuestLiveType: questTypeGrade, QuestStageID: st.ID, QuestResult: cleared, ResultLove: love, PlayReport: report,
		AddLivePoint: add, BeforeLivePoint: sq.LivePoint,
		PointBonusList: []dto.PointBonusInfo{
			{BonusType: bonusGrade, BonusValue: int64(gradePct)},
			{BonusType: bonusEffect, TargetDetail: bonusTargetSeason, TargetNum: int64(s.seriesGeneration(se.ID)), BonusValue: int64(effectPct)},
			{BonusType: bonusDeck, BonusValue: int64(deck)},
			{BonusType: bonusActionPoint, BonusValue: int64(ap)},
		},
	}
	if cleared {
		r.AP -= ap
	}
	r.PendingAP = 0
	sq.LivePoint += add
	if sq.LivePoint >= st.gradeStage.LivePoint && sq.Status < squareActive {
		sq.Status = squareActive
	}
	result.ActionPoint = r.AP
	r.Current = st.ID

	var end *gradeEnd
	run := r
	if st.gradeSquare.SquareType == squareGoal && sq.LivePoint >= st.gradeStage.LivePoint {
		end = s.endRun(g, r, true)
		result.GoalClearData = &dto.GradeGoalClearData{
			CharacterID: r.CharacterID, CurrentSquareID: r.Current, QuestSquareList: s.squaresDTO(r),
			ClearGradeQuestRewardsIDList: end.cleared, RewardList: end.missions, GradeUpData: end.gradeUp, IsNotReceivedGradeReward: end.pendingReward,
		}
		run = nil
	}
	body, err := json.Marshal(result)
	if err != nil {
		return dto.SetFinishResponse{}, err
	}
	live.Result, live.PlayReport = string(body), report
	runBody := ""
	if run != nil {
		b, err := json.Marshal(run)
		if err != nil {
			return dto.SetFinishResponse{}, err
		}
		runBody = string(b)
	}
	if end == nil {
		end = &gradeEnd{grant: &userdata.Grant{}}
	}
	err = s.users.SaveGrade(u.ID, live, end.addPoint, &runBody, end.records, end.grant)
	if errors.Is(err, userdata.ErrNotFound) {
		return dto.SetFinishResponse{}, fmt.Errorf("quest live %q is already finished: %w", live.ID, ErrBadRequest)
	}
	if err != nil {
		return dto.SetFinishResponse{}, err
	}
	return dto.SetFinishResponse{QuestLiveType: questTypeGrade, QuestResult: cleared, AppliedCampaignTypes: []int{}}, nil
}

// gradeEnd is what ending a run gives.
type gradeEnd struct {
	cleared       []int
	missions      []dto.GradeQuestReward
	gradeUp       *dto.GradeUpData
	pendingReward bool
	mainPoint     int64
	addPoint      int64
	records       []userdata.GradeRecord
	grant         *userdata.Grant
}

// endRun ends run r (a clear or a give up): the missions it achieves for
// the first time pay their rewards, and on a clear the series is marked
// cleared and its live Pt. bonus squares kept.
func (s *QuestService) endRun(g *gradeState, r *gradeRun, clear bool) *gradeEnd {
	out := &gradeEnd{cleared: []int{}, grant: &userdata.Grant{}}
	var mainPoint, mainTarget int64
	full := 0
	for _, q := range s.store.GradeSquares[r.SeriesID] {
		d := s.squareData(q.SquareID)
		st := s.gradeStageOf(d)
		if st == nil {
			continue
		}
		pt := int64(0)
		if sq := r.Squares[q.SquareID]; sq != nil {
			pt = sq.LivePoint
		}
		switch d.SquareType {
		case squareGoal:
			mainPoint, mainTarget = pt, st.LivePoint
		case squareLive:
			if pt >= st.LivePoint {
				full++
			}
		}
	}
	out.mainPoint = mainPoint
	rate := int64(0)
	if mainTarget > 0 {
		rate = mainPoint * 100 / mainTarget
	}
	cmp := func(m gamedata.GradeQuestRewardsRecord, v int) bool {
		if m.ConditionsValue2 == missionAtMost {
			return v <= m.ConditionsValue
		}
		return v >= m.ConditionsValue
	}
	got := map[int]bool{}
	for id := range g.Records[gradeRecordMission] {
		got[id] = true
	}
	for _, m := range s.store.GradeMissions[r.SeriesID] {
		if got[m.ID] {
			continue
		}
		ok := false
		switch m.ConditionsType {
		case missionMainRate:
			ok = rate >= int64(m.ConditionsValue)
		case missionAP:
			ok = clear && cmp(m, r.AP)
		case missionLiveStages:
			ok = clear && cmp(m, full)
		case missionAcquired:
			ok = clear && cmp(m, r.Acquired)
		case missionRemoved:
			ok = clear && cmp(m, r.Removed)
		}
		if !ok {
			continue
		}
		got[m.ID] = true
		out.cleared = append(out.cleared, m.ID)
		out.records = append(out.records, userdata.GradeRecord{Kind: gradeRecordMission, ID: m.ID, Value: 1})
		for _, rw := range s.store.GradeMissionRewards[m.ID] {
			if enums.ItemType(rw.RewardType) == enums.ItemTypeGradePt {
				out.addPoint += int64(rw.RewardNum)
				continue
			}
			addReward(s.store, out.grant, rw.RewardType, rw.RewardItemID, rw.RewardNum, fmt.Sprintf("grade quest mission %d", m.ID))
		}
	}
	out.missions = []dto.GradeQuestReward{}
	all := true
	for _, m := range s.store.GradeMissions[r.SeriesID] {
		out.missions = append(out.missions, dto.GradeQuestReward{GradeQuestRewardsID: m.ID, IsReceived: got[m.ID]})
		all = all && got[m.ID]
	}
	status, _ := g.record(gradeRecordSeries, r.SeriesID)
	next := status
	if clear {
		next = max(next, gradeClearCleared)
	}
	if next >= gradeClearCleared && all {
		next = gradeClearCompleted
	}
	if next != status {
		out.records = append(out.records, userdata.GradeRecord{Kind: gradeRecordSeries, ID: r.SeriesID, Value: next})
	}
	if clear {
		for _, id := range r.Chests {
			if d := s.squareData(id); d != nil {
				pct, _ := chestPercent(d)
				out.records = append(out.records, userdata.GradeRecord{Kind: gradeRecordChest, ID: id, Value: pct})
			}
		}
	}
	before, after := s.gradeNum(g.TotalPoint), s.gradeNum(g.TotalPoint+out.addPoint)
	if after != before {
		out.gradeUp = &dto.GradeUpData{BeforeGradeNum: before, AfterGradeNum: after}
	}
	after2 := &gradeState{Grade: &userdata.Grade{TotalPoint: g.TotalPoint + out.addPoint, Records: g.Records}}
	_, out.pendingReward = s.gradeRewards(after2)
	return out
}

// SetGradeQuestRetire gives up u's run of series grade_quest_series_id;
// the missions it achieved still pay.
func (s *QuestService) SetGradeQuestRetire(u *userdata.User, req *dto.GradeSeriesRequest) (dto.GradeSetQuestRetireResponse, error) {
	g, err := s.gradeState(u)
	if err != nil {
		return dto.GradeSetQuestRetireResponse{}, err
	}
	r, err := s.gradeRunOf(g, req.GradeQuestSeriesID)
	if err != nil {
		return dto.GradeSetQuestRetireResponse{}, err
	}
	end := s.endRun(g, r, false)
	empty := ""
	if err := s.users.SaveGrade(u.ID, nil, end.addPoint, &empty, end.records, end.grant); err != nil {
		return dto.GradeSetQuestRetireResponse{}, err
	}
	return dto.GradeSetQuestRetireResponse{
		ClearGradeQuestRewardsIDList: end.cleared, LivePoint: end.mainPoint, RewardList: end.missions, GradeUpData: end.gradeUp,
	}, nil
}

// gradeRetire gives up u's live of a Grade Quest square: the AP set for it
// is not spent.
func (s *QuestService) gradeRetire(u *userdata.User) (int64, error) {
	g, err := s.gradeState(u)
	if err != nil || g.run == nil {
		return 0, err
	}
	ap := g.run.PendingAP
	g.run.PendingAP = 0
	g.run.Retries++
	return int64(ap), s.saveRun(u, g.run)
}

// GetGradeResult is the result of u's finished Grade Quest live.
func (s *QuestService) GetGradeResult(u *userdata.User, req *dto.GradeGetResultRequest) (dto.GradeGetResultResponse, error) {
	live, err := s.finishedLive(u, req.QuestLiveID)
	if err != nil {
		return dto.GradeGetResultResponse{}, err
	}
	if live.QuestType != questTypeGrade {
		return dto.GradeGetResultResponse{}, fmt.Errorf("quest live %q is not a grade quest live: %w", live.ID, ErrBadRequest)
	}
	var out dto.GradeGetResultResponse
	if err := json.Unmarshal([]byte(live.Result), &out); err != nil {
		return dto.GradeGetResultResponse{}, err
	}
	return out, nil
}

// SetGradeReward receives every grade prize u reached and has not
// received; they go to u directly, not through the present box.
func (s *QuestService) SetGradeReward(u *userdata.User) (dto.GradeSetRewardResponse, error) {
	g, err := s.gradeState(u)
	if err != nil {
		return dto.GradeSetRewardResponse{}, err
	}
	rewards, _ := s.gradeRewards(g)
	grant := &userdata.Grant{}
	var records []userdata.GradeRecord
	var addPoint int64
	for i, r := range rewards {
		if r.RewardStatus != gradeRewardAchieved {
			continue
		}
		for _, d := range s.store.GradeRewardDatas[r.GradeRewardsID] {
			if enums.ItemType(d.RewardType) == enums.ItemTypeGradePt {
				addPoint += int64(d.RewardNum)
				continue
			}
			addReward(s.store, grant, d.RewardType, d.RewardItemID, d.RewardNum, fmt.Sprintf("grade reward %d", r.GradeRewardsID))
		}
		records = append(records, userdata.GradeRecord{Kind: gradeRecordReward, ID: r.GradeRewardsID, Value: 1})
		rewards[i].RewardStatus = gradeRewardReceivedSts
	}
	if err := s.users.SaveGrade(u.ID, nil, addPoint, nil, records, grant); err != nil {
		return dto.GradeSetRewardResponse{}, err
	}
	return dto.GradeSetRewardResponse{GradeRewards: rewards}, nil
}

// The grade live mode (get_live_list, get_rank_list, get_stage_list) has
// no masterdata: it is empty. Term rankings are not kept.

func (s *QuestService) GetGradeLiveList(u *userdata.User) (dto.GradeGetLiveListResponse, error) {
	return dto.GradeGetLiveListResponse{GradeLiveList: []dto.GradeLiveInfo{}}, nil
}

func (s *QuestService) GetGradeRankList(u *userdata.User, req *dto.GradeGetRankListRequest) (dto.GradeGetRankListResponse, error) {
	return dto.GradeGetRankListResponse{QuestID: req.QuestID, RankList: []dto.GradeLiveRankInfo{}}, nil
}

func (s *QuestService) GetGradeStageList(u *userdata.User, req *dto.GradeGetStageListRequest) (dto.GradeGetStageListResponse, error) {
	return dto.GradeGetStageListResponse{
		NormalStageList: []dto.GradeLiveNormalStageInfo{},
		BossStage:       dto.GradeLiveBossStageInfo{StageRewardList: []dto.StageReward{}},
	}, nil
}

func (s *QuestService) GetGradeRankingList(u *userdata.User, req *dto.GradeGetRankingListRequest) (dto.GradeGetRankingListResponse, error) {
	return dto.GradeGetRankingListResponse{Status: seasonGradeStatusNotice, PointRankings: []dto.GradePointRanking{}}, nil
}
