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

type MissionService struct {
	store *gamedata.Store
	users userdata.Store
	fan   *FanLevelService
}

func NewMissionService(store *gamedata.Store, users userdata.Store) *MissionService {
	return &MissionService{store: store, users: users, fan: NewFanLevelService(store, users)}
}

// missionTabs are the mission screen tabs, in display order.
var missionTabs = []enums.MissionType{enums.MissionTypeDaily, enums.MissionTypeWeekly, enums.MissionTypeMain}

// GetList returns the daily, weekly and main missions with u's progress,
// each tab's achievement mark rewards, and the common mission stars, in
// the official server's shape (captures of mission/get_list):
//
//   - start_date and end_date are null on every tab.
//   - A mission chain (next_missions_id) lists its steps up to the first one
//     not achieved; achieved steps stay listed.
//   - A tab's marks are the mark rewards of its achieved missions: missions
//     have no receive API, they pay out when achieved.
//   - Each achievement reward step's target_num is the marks it needs past
//     the previous step, achieved_num the marks toward it; steps already
//     reached come after the open ones.
//
// Main missions about what u owns (unique cards, style levels, member fan
// levels) take their progress from u's data; the rest from the recorded
// progress of the current day or week (daily missions start over at 04:00
// JST, weekly ones on Monday 04:00 JST). Rewards achieved and not yet paid
// out (main missions reached by owning things) go to the present box first.
func (s *MissionService) GetList(u *userdata.User) (dto.MissionGetListResponse, error) {
	now := time.Now()
	if err := settleMissions(s.store, s.users, u, now); err != nil {
		return dto.MissionGetListResponse{}, err
	}
	progress, err := s.users.Missions(u.ID)
	if err != nil {
		return dto.MissionGetListResponse{}, err
	}
	owned, err := s.ownedProgress(u)
	if err != nil {
		return dto.MissionGetListResponse{}, err
	}
	state, err := s.users.RhythmGameState(u.ID)
	if err != nil {
		return dto.MissionGetListResponse{}, err
	}
	achievedOf := func(m *gamedata.MissionsRecord) int64 {
		achieved := currentProgress(progress, m.ID, missionPeriod(enums.MissionType(m.MissionType), now)).AchievedNum
		if v, ok := owned.of(m); ok {
			achieved = v
		}
		return min(achieved, m.MissionConditionNum)
	}
	groups := make([]dto.MissionGroupInfo, 0, len(missionTabs))
	for _, t := range missionTabs {
		g := dto.MissionGroupInfo{MissionType: t, MissionList: []dto.MissionInfo{}, AchieveRewardList: []dto.MissionAchieveRewardInfo{}}
		var marks int64
		for _, m := range s.store.MissionsOfType(int(t)) {
			if now.Before(m.StartTime) || !now.Before(m.EndTime) {
				continue
			}
			achieved := achievedOf(m)
			if achieved >= m.MissionConditionNum {
				for _, r := range s.store.MissionRewards[m.ID] {
					if r.RewardCategory == int(enums.MissionRewardTypeMarks) {
						marks += r.RewardNum
					}
				}
			}
			if m.OpenType != 0 && !s.previousAchieved(m, achievedOf) {
				continue // a later chain step, shown once the one before is achieved
			}
			g.MissionList = append(g.MissionList, dto.MissionInfo{
				MissionID:            m.ID,
				Name:                 m.Name,
				Description:          m.Description,
				ConditionAchieveNum:  m.MissionConditionNum,
				AchievedNum:          achieved,
				TransitionContentsID: m.TransitionContentsID,
				IsAchieved:           achieved >= m.MissionConditionNum,
				RewardList:           s.missionRewards(m.ID),
			})
		}
		var open, reached []dto.MissionAchieveRewardInfo
		var prev int64
		for _, r := range s.store.MissionAchieveRewards[int(t)] {
			target := r.AchieveMarkNum - prev
			info := dto.MissionAchieveRewardInfo{
				AchievedNum: min(max(marks-prev, 0), target),
				TargetNum:   target,
				IsAchieved:  marks >= r.AchieveMarkNum,
				RewardList: []dto.MissionRewardInfo{{
					RewardType: enums.MissionRewardTypeItems,
					ItemType:   enums.ItemType(r.RewardType),
					ItemID:     r.ItemsID,
					RewardNum:  r.RewardNum,
				}},
			}
			if info.IsAchieved {
				reached = append(reached, info)
			} else {
				open = append(open, info)
			}
			prev = r.AchieveMarkNum
		}
		g.AchieveRewardList = append(append(g.AchieveRewardList, open...), reached...)
		groups = append(groups, g)
	}
	school, err := schoolStageStars(s.users, u)
	if err != nil {
		return dto.MissionGetListResponse{}, err
	}
	order, err := s.users.CommonMissionOrder(u.ID)
	if err != nil {
		return dto.MissionGetListResponse{}, err
	}
	return dto.MissionGetListResponse{
		MissionList: groups,
		CommonMissionInfo: dto.CommonMission{
			SchoolStageStar: school,
			RhythmGameStar:  state.StarTotalCount,
			ReceivedOrder:   order,
		},
	}, nil
}

// previousAchieved reports whether the chain step before m (the mission
// whose next_missions_id is m) is achieved.
func (s *MissionService) previousAchieved(m *gamedata.MissionsRecord, achievedOf func(*gamedata.MissionsRecord) int64) bool {
	for _, p := range s.store.MissionsOfType(m.MissionType) {
		if p.NextMissionsID == m.ID {
			return achievedOf(p) >= p.MissionConditionNum
		}
	}
	return false
}

func (s *MissionService) missionRewards(missionID int) []dto.MissionRewardInfo {
	rs := s.store.MissionRewards[missionID]
	out := make([]dto.MissionRewardInfo, 0, len(rs))
	for _, r := range rs {
		out = append(out, dto.MissionRewardInfo{
			RewardType: enums.MissionRewardType(r.RewardCategory),
			ItemType:   enums.ItemType(r.RewardType),
			ItemID:     r.ItemsID,
			RewardNum:  r.RewardNum,
		})
	}
	return out
}

// ownedMissionProgress is what u owns, per character, for the main
// missions measured on it. Character 0 is every member.
type ownedMissionProgress struct {
	cards      map[int]int64 // unique cards
	styleLevel map[int]int64 // style level total
	fanLevel   map[int]int64 // member fan level
}

func (s *MissionService) ownedProgress(u *userdata.User) (ownedMissionProgress, error) {
	o := ownedMissionProgress{cards: map[int]int64{}, styleLevel: map[int]int64{}, fanLevel: map[int]int64{}}
	cards, err := memberCards(s.store, s.users, u)
	if err != nil {
		return o, err
	}
	for _, c := range cards {
		ch := s.store.CardData(c.CardDatasID).CharactersID
		for _, id := range []int{0, ch} {
			o.cards[id]++
			o.styleLevel[id] += int64(c.StyleLevel)
		}
	}
	levels, _, err := s.fan.Levels(u)
	if err != nil {
		return o, err
	}
	for id, f := range levels {
		o.fanLevel[id] = int64(f.MemberLevel)
	}
	return o, nil
}

// of is m's progress from what u owns, if m is a main mission measured on
// it; mission_condition_detail is the character (0: any).
func (o ownedMissionProgress) of(m *gamedata.MissionsRecord) (int64, bool) {
	if m.MissionType != int(enums.MissionTypeMain) {
		return 0, false
	}
	switch enums.MissionConditionType(m.MissionConditionType) {
	case enums.MissionConditionGetUniqueCardCount:
		return o.cards[m.MissionConditionDetail], true
	case enums.MissionConditionTotalStyleLevel:
		return o.styleLevel[m.MissionConditionDetail], true
	case enums.MissionConditionMemberFanLevel:
		return o.fanLevel[m.MissionConditionDetail], true
	}
	return 0, false
}

// GetStepUpBeginnerList returns every step-up beginner mission (missions.tsv
// type 94, in sort order) with u's progress. A mission is achieved once its
// progress reaches mission_condition_num.
func (s *MissionService) GetStepUpBeginnerList(u *userdata.User) (dto.StepUpBeginnerMissionGetListResponse, error) {
	progress, err := s.users.Missions(u.ID)
	if err != nil {
		return dto.StepUpBeginnerMissionGetListResponse{}, err
	}
	missions := s.store.MissionsOfType(int(enums.MissionTypeStepUpBeginnerMissionRhythmGame))
	out := make([]dto.StepUpBeginnerMission, 0, len(missions))
	for _, m := range missions {
		p := progress[m.ID]
		achieved := min(p.AchievedNum, m.MissionConditionNum)
		out = append(out, dto.StepUpBeginnerMission{
			MissionID:   m.ID,
			AchievedNum: achieved,
			IsAchieved:  achieved >= m.MissionConditionNum,
			IsReceived:  p.Received,
		})
	}
	return dto.StepUpBeginnerMissionGetListResponse{StepUpMissionList: out}, nil
}

// SetStepUpBeginnerReward takes the reward of an achieved step-up beginner
// mission: its missionrewards.tsv items are granted and listed.
func (s *MissionService) SetStepUpBeginnerReward(u *userdata.User, req *dto.StepUpBeginnerMissionSetRewardRequest) (dto.StepUpBeginnerMissionSetRewardResponse, error) {
	m, ok := s.store.Missions.Get(req.MissionID)
	if !ok || m.MissionType != int(enums.MissionTypeStepUpBeginnerMissionRhythmGame) {
		return dto.StepUpBeginnerMissionSetRewardResponse{}, fmt.Errorf("mission %d is not a step-up beginner mission: %w", req.MissionID, ErrBadRequest)
	}
	rewards, err := s.receive(u, m)
	if err != nil {
		return dto.StepUpBeginnerMissionSetRewardResponse{}, err
	}
	return dto.StepUpBeginnerMissionSetRewardResponse{ReceivedRewardList: rewards}, nil
}

// receive takes the reward of mission m, which u must have achieved and not
// yet taken: its item rewards (missionrewards.tsv) are granted, and
// returned as listed to the client.
func (s *MissionService) receive(u *userdata.User, m *gamedata.MissionsRecord) ([]dto.RhythmGameReward, error) {
	progress, err := s.users.Missions(u.ID)
	if err != nil {
		return nil, err
	}
	if !missionReceivable(progress[m.ID], m) {
		p := progress[m.ID]
		return nil, fmt.Errorf("mission %d: progress %d/%d, received %v: %w", m.ID, p.AchievedNum, m.MissionConditionNum, p.Received, ErrBadRequest)
	}
	g := &userdata.Grant{}
	rewards := s.missionGrant(g, m)
	if err := s.receiveMissions(u, []int{m.ID}, g); err != nil {
		return nil, err
	}
	return rewards, nil
}

// missionReceivable tells whether the reward of m can be taken with
// progress p: achieved and not taken.
func missionReceivable(p userdata.Mission, m *gamedata.MissionsRecord) bool {
	return !p.Received && p.AchievedNum >= m.MissionConditionNum
}

// missionGrant adds the item rewards of mission m (missionrewards.tsv) to
// g and lists them as the client gets them.
func (s *MissionService) missionGrant(g *userdata.Grant, m *gamedata.MissionsRecord) []dto.RhythmGameReward {
	rewards := []dto.RhythmGameReward{}
	for _, r := range s.store.MissionRewards[m.ID] {
		if r.RewardCategory != int(enums.MissionRewardTypeItems) {
			continue
		}
		items, jewel := len(g.Items), g.JewelFree
		addReward(s.store, g, r.RewardType, r.ItemsID, int(r.RewardNum), fmt.Sprintf("mission %d", m.ID))
		if len(g.Items) > items || g.JewelFree > jewel {
			rewards = append(rewards, dto.RhythmGameReward{RewardType: enums.ItemType(r.RewardType), RewardItemID: r.ItemsID, RewardNum: int(r.RewardNum)})
		}
	}
	return rewards
}

// receiveMissions marks the rewards of ids taken and grants g.
func (s *MissionService) receiveMissions(u *userdata.User, ids []int, g *userdata.Grant) error {
	err := s.users.ReceiveMissions(u.ID, ids, g)
	if errors.Is(err, userdata.ErrNotEnough) {
		return fmt.Errorf("%v: %w", err, ErrBadRequest)
	}
	return err
}

// beginnerMissionTypes are the beginner mission tabs, in display order.
var beginnerMissionTypes = []enums.MissionType{
	enums.MissionTypeBeginnerMissionSchoolConectStory,
	enums.MissionTypeBeginnerMissionSchoolStage,
	enums.MissionTypeBeginnerMissionCustom,
}

// GetBeginnerList returns the beginner missions (missions.tsv types 91-93,
// one category each, in sort order) with u's progress, and whether u took
// each category's banner reward.
func (s *MissionService) GetBeginnerList(u *userdata.User) (dto.BeginnerMissionGetListResponse, error) {
	progress, err := s.users.Missions(u.ID)
	if err != nil {
		return dto.BeginnerMissionGetListResponse{}, err
	}
	banners, err := s.users.MissionBanners(u.ID)
	if err != nil {
		return dto.BeginnerMissionGetListResponse{}, err
	}
	out := make([]dto.BeginnerMissionCategory, 0, len(beginnerMissionTypes))
	for _, t := range beginnerMissionTypes {
		missions := s.store.MissionsOfType(int(t))
		list := make([]dto.BeginnerMissionInfo, 0, len(missions))
		for _, m := range missions {
			p := progress[m.ID]
			achieved := min(p.AchievedNum, m.MissionConditionNum)
			status := enums.BeginnerMissionStatusNotAchieved
			switch {
			case p.Received:
				status = enums.BeginnerMissionStatusCompleted
			case achieved >= m.MissionConditionNum:
				status = enums.BeginnerMissionStatusNotReceived
			}
			list = append(list, dto.BeginnerMissionInfo{MissionID: m.ID, AchievedNum: achieved, Status: status})
		}
		out = append(out, dto.BeginnerMissionCategory{MissionType: t, IsReceived: banners[int(t)], MissionList: list})
	}
	return dto.BeginnerMissionGetListResponse{MissionCategoryList: out}, nil
}

func isBeginnerMissionType(t enums.MissionType) bool {
	return slices.Contains(beginnerMissionTypes, t)
}

// SetBeginnerReward takes the reward of an achieved beginner mission: its
// items are granted at once (not as presents). The response has no body.
func (s *MissionService) SetBeginnerReward(u *userdata.User, req *dto.BeginnerMissionSetRewardRequest) (*dto.Empty, error) {
	m, ok := s.store.Missions.Get(req.MissionID)
	if !ok || !isBeginnerMissionType(enums.MissionType(m.MissionType)) {
		return nil, fmt.Errorf("mission %d is not a beginner mission: %w", req.MissionID, ErrBadRequest)
	}
	if _, err := s.receive(u, m); err != nil {
		return nil, err
	}
	return nil, nil
}

// SetBeginnerRewardAll takes the rewards of every achieved beginner
// mission of tab mission_type not taken yet, in sort order, listing them.
func (s *MissionService) SetBeginnerRewardAll(u *userdata.User, req *dto.BeginnerMissionSetRewardAllRequest) (dto.BeginnerMissionSetRewardAllResponse, error) {
	if !isBeginnerMissionType(req.MissionType) {
		return dto.BeginnerMissionSetRewardAllResponse{}, fmt.Errorf("mission type %d is not a beginner mission tab: %w", req.MissionType, ErrBadRequest)
	}
	progress, err := s.users.Missions(u.ID)
	if err != nil {
		return dto.BeginnerMissionSetRewardAllResponse{}, err
	}
	out := dto.BeginnerMissionSetRewardAllResponse{MissionIDList: []int{}}
	g := &userdata.Grant{}
	for _, m := range s.store.MissionsOfType(int(req.MissionType)) {
		if missionReceivable(progress[m.ID], m) {
			out.MissionIDList = append(out.MissionIDList, m.ID)
			s.missionGrant(g, m)
		}
	}
	if len(out.MissionIDList) == 0 {
		return out, nil
	}
	if err := s.receiveMissions(u, out.MissionIDList, g); err != nil {
		return dto.BeginnerMissionSetRewardAllResponse{}, err
	}
	return out, nil
}

// SetBeginnerBannerReward takes the banner reward of beginner mission tab
// mission_type (beginnermissionbannerrewards.tsv) once every mission of
// the tab was taken. The response has no body.
func (s *MissionService) SetBeginnerBannerReward(u *userdata.User, req *dto.BeginnerMissionSetBannerRewardRequest) (*dto.Empty, error) {
	if !isBeginnerMissionType(req.MissionType) {
		return nil, fmt.Errorf("mission type %d is not a beginner mission tab: %w", req.MissionType, ErrBadRequest)
	}
	progress, err := s.users.Missions(u.ID)
	if err != nil {
		return nil, err
	}
	for _, m := range s.store.MissionsOfType(int(req.MissionType)) {
		if !progress[m.ID].Received {
			return nil, fmt.Errorf("beginner mission %d of tab %d not taken yet: %w", m.ID, req.MissionType, ErrBadRequest)
		}
	}
	g := &userdata.Grant{}
	for _, r := range s.store.BeginnerBannerRewards[int(req.MissionType)] {
		addReward(s.store, g, r.ItemType, r.ItemID, r.Num, fmt.Sprintf("beginner mission banner %d", r.ID))
	}
	err = s.users.ReceiveMissionBanner(u.ID, int(req.MissionType), g)
	if errors.Is(err, userdata.ErrNotEnough) {
		return nil, fmt.Errorf("%v: %w", err, ErrBadRequest)
	}
	return nil, err
}

// countMission adds one to u's progress on every mission with condition
// cond. Missions already reached stay as they are.
func countMission(store *gamedata.Store, users userdata.Store, u *userdata.User, cond enums.MissionConditionType) error {
	return addMissionProgress(store, users, u, cond, 1)
}

// addMissionProgress adds delta to u's progress on every mission with
// condition cond, in the mission's current period (daily and weekly
// progress of an earlier period starts over). Missions already reached stay
// as they are. Rewards of the missions this achieves go to the present box.
func addMissionProgress(store *gamedata.Store, users userdata.Store, u *userdata.User, cond enums.MissionConditionType, delta int64) error {
	return updateMissionProgress(store, users, u, cond, func(m *gamedata.MissionsRecord, cur int64) int64 { return delta })
}

// addMissionProgressOf is addMissionProgress on the missions with
// condition cond whose mission_condition_detail is detail (or 0, any).
func addMissionProgressOf(store *gamedata.Store, users userdata.Store, u *userdata.User, cond enums.MissionConditionType, detail int, delta int64) error {
	return updateMissionProgress(store, users, u, cond, func(m *gamedata.MissionsRecord, cur int64) int64 {
		if m.MissionConditionDetail != 0 && m.MissionConditionDetail != detail {
			return 0
		}
		return delta
	})
}

// raiseMissionProgress raises u's progress on every mission with condition
// cond to value (a highest value reached, such as a card's style level).
func raiseMissionProgress(store *gamedata.Store, users userdata.Store, u *userdata.User, cond enums.MissionConditionType, value int64) error {
	return updateMissionProgress(store, users, u, cond, func(m *gamedata.MissionsRecord, cur int64) int64 { return max(value-cur, 0) })
}

// updateMissionProgress adds delta(mission, its current progress) to u's
// progress on every unreached mission with condition cond, as
// addMissionProgress does.
func updateMissionProgress(store *gamedata.Store, users userdata.Store, u *userdata.User, cond enums.MissionConditionType, delta func(*gamedata.MissionsRecord, int64) int64) error {
	if store.Missions == nil {
		return nil // no mission data loaded
	}
	progress, err := users.Missions(u.ID)
	if err != nil {
		return err
	}
	now := time.Now()
	changed := false
	for _, m := range store.Missions.Values() {
		if m.MissionConditionType != int(cond) {
			continue
		}
		period := missionPeriod(enums.MissionType(m.MissionType), now)
		cur := currentProgress(progress, m.ID, period).AchievedNum
		if cur >= m.MissionConditionNum {
			continue
		}
		d := delta(m, cur)
		if d <= 0 {
			continue
		}
		if err := users.AddMissionProgress(u.ID, m.ID, d, period); err != nil {
			return err
		}
		changed = true
	}
	if !changed {
		return nil
	}
	return settleMissions(store, users, u, now)
}

// missionPeriod is the period daily and weekly progress belongs to: the
// game day (from 04:00 JST), or the week from Monday 04:00 JST ("W" and
// that Monday). Other missions never reset: "".
func missionPeriod(t enums.MissionType, now time.Time) string {
	switch t {
	case enums.MissionTypeDaily:
		day, _ := gameDay(now)
		return day
	case enums.MissionTypeWeekly:
		shifted := now.In(gameDayZone).Add(-gameDayStartHour * time.Hour)
		monday := shifted.AddDate(0, 0, -((int(shifted.Weekday()) + 6) % 7))
		return "W" + monday.Format(time.DateOnly)
	}
	return ""
}

// currentProgress is the saved progress on missionID if it belongs to
// period, else none (an earlier day or week).
func currentProgress(progress map[int]userdata.Mission, missionID int, period string) userdata.Mission {
	p := progress[missionID]
	if p.Period != period {
		return userdata.Mission{MissionID: missionID, Period: period}
	}
	return p
}

// autoMissionTabs are the missions without a receive API: their rewards go
// to the present box when achieved.
var autoMissionTabs = []enums.MissionType{enums.MissionTypeDaily, enums.MissionTypeWeekly, enums.MissionTypeMain}

// Comments of the presents mission rewards come as (official captures; the
// daily one is assumed to follow the weekly one).
const (
	missionPresentComment       = "ミッションで獲得したプレゼントです。"
	dailyMissionPresentComment  = "デイリーミッションで獲得したプレゼントです。"
	weeklyMissionPresentComment = "ウィークリーミッションで獲得したプレゼントです。"
	missionPresentReceiptDays   = 30 // achievement mark rewards must be received within
)

// settleMissions pays out what u has newly achieved on the daily, weekly
// and main missions: each achieved mission's item rewards, and each
// achievement mark reward its tab's marks reach, once per period, as
// presents. Mission rewards (main missions) have no receipt limit; mark
// rewards must be received within 30 days, as on the official server.
func settleMissions(store *gamedata.Store, users userdata.Store, u *userdata.User, now time.Time) error {
	if store.Missions == nil {
		return nil // no mission data loaded
	}
	progress, err := users.Missions(u.ID)
	if err != nil {
		return err
	}
	granted, err := users.MissionAchieveRewards(u.ID)
	if err != nil {
		return err
	}
	var owned ownedMissionProgress
	if len(store.MissionsOfType(int(enums.MissionTypeMain))) > 0 {
		ms := &MissionService{store: store, users: users, fan: NewFanLevelService(store, users)}
		if owned, err = ms.ownedProgress(u); err != nil {
			return err
		}
	}
	g := &userdata.MissionGrant{Missions: map[int]string{}, AchieveRewards: map[int]string{}}
	limit := now.AddDate(0, 0, missionPresentReceiptDays)
	for _, t := range autoMissionTabs {
		period := missionPeriod(t, now)
		var marks int64
		for _, m := range store.MissionsOfType(int(t)) {
			if now.Before(m.StartTime) || !now.Before(m.EndTime) {
				continue
			}
			p := currentProgress(progress, m.ID, period)
			achieved := p.AchievedNum
			if v, ok := owned.of(m); ok {
				achieved = v
			}
			if achieved < m.MissionConditionNum {
				continue
			}
			for _, r := range store.MissionRewards[m.ID] {
				if r.RewardCategory == int(enums.MissionRewardTypeMarks) {
					marks += r.RewardNum
				}
			}
			if p.Received {
				continue
			}
			g.Missions[m.ID] = period
			for _, r := range store.MissionRewards[m.ID] {
				if r.RewardCategory == int(enums.MissionRewardTypeItems) {
					g.Presents = append(g.Presents, userdata.Present{
						ID: util.NewUUID(), ItemType: r.RewardType, ItemID: r.ItemsID, Num: int(r.RewardNum),
						Comment: missionPresentComment,
					})
				}
			}
		}
		comment := weeklyMissionPresentComment
		if t == enums.MissionTypeDaily {
			comment = dailyMissionPresentComment
		}
		for _, r := range store.MissionAchieveRewards[int(t)] {
			if marks < r.AchieveMarkNum {
				continue
			}
			if last, ok := granted[r.ID]; ok && last == period {
				continue
			}
			g.AchieveRewards[r.ID] = period
			g.Presents = append(g.Presents, userdata.Present{
				ID: util.NewUUID(), ItemType: r.RewardType, ItemID: r.ItemsID, Num: int(r.RewardNum),
				Comment: comment, ReceiptLimitTime: &limit,
			})
		}
	}
	if len(g.Missions) == 0 && len(g.AchieveRewards) == 0 {
		return nil
	}
	err = users.GrantMissionRewards(u.ID, g)
	if errors.Is(err, userdata.ErrNotEnough) {
		return nil // another request paid them out meanwhile
	}
	return err
}
