package service

import (
	"errors"
	"fmt"
	"log"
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
// each tab's achievement mark rewards, and the common mission stars.
//
// A mission chain (next_missions_id) shows its first step u has not
// received; received missions without a next step are left out. Main
// missions about what u owns (unique cards, style levels, member fan
// levels) take their progress from u's data; the rest from the recorded
// progress. Daily and weekly progress is not reset yet: nothing counts
// those conditions so far.
func (s *MissionService) GetList(u *userdata.User) (dto.MissionGetListResponse, error) {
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
	now := time.Now()
	groups := make([]dto.MissionGroupInfo, 0, len(missionTabs))
	for _, t := range missionTabs {
		g := dto.MissionGroupInfo{MissionType: t, MissionList: []dto.MissionInfo{}, AchieveRewardList: []dto.MissionAchieveRewardInfo{}}
		if start, end, ok := missionPeriod(t, now); ok {
			g.StartDate, g.EndDate = &start, &end
		}
		var marks int64
		for _, m := range s.store.MissionsOfType(int(t)) {
			if m.OpenType != 0 || now.Before(m.StartTime) || !now.Before(m.EndTime) {
				continue // later chain steps are reached from their first
			}
			for m.NextMissionsID != 0 && progress[m.ID].Received {
				for _, r := range s.store.MissionRewards[m.ID] {
					if r.RewardCategory == int(enums.MissionRewardTypeMarks) {
						marks += r.RewardNum
					}
				}
				next, ok := s.store.Missions.Get(m.NextMissionsID)
				if !ok {
					break
				}
				m = next
			}
			achieved := progress[m.ID].AchievedNum
			if v, ok := owned.of(m); ok {
				achieved = v
			}
			achieved = min(achieved, m.MissionConditionNum)
			if progress[m.ID].Received {
				for _, r := range s.store.MissionRewards[m.ID] {
					if r.RewardCategory == int(enums.MissionRewardTypeMarks) {
						marks += r.RewardNum
					}
				}
				continue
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
		for _, r := range s.store.MissionAchieveRewards[int(t)] {
			g.AchieveRewardList = append(g.AchieveRewardList, dto.MissionAchieveRewardInfo{
				AchievedNum: min(marks, r.AchieveMarkNum),
				TargetNum:   r.AchieveMarkNum,
				IsAchieved:  marks >= r.AchieveMarkNum,
				RewardList: []dto.MissionRewardInfo{{
					RewardType: enums.MissionRewardTypeItems,
					ItemType:   enums.ItemType(r.RewardType),
					ItemID:     r.ItemsID,
					RewardNum:  r.RewardNum,
				}},
			})
		}
		groups = append(groups, g)
	}
	return dto.MissionGetListResponse{
		MissionList: groups,
		CommonMissionInfo: dto.CommonMission{
			RhythmGameStar: state.StarTotalCount,
		},
	}, nil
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

// missionPeriod is the period the daily or weekly missions running at now
// cover: the game day (from 04:00 JST), or the week from Monday 04:00 JST.
// Other tabs have none.
func missionPeriod(t enums.MissionType, now time.Time) (start, end time.Time, ok bool) {
	_, next := gameDay(now)
	switch t {
	case enums.MissionTypeDaily:
		return next.AddDate(0, 0, -1), next.Add(-time.Second), true
	case enums.MissionTypeWeekly:
		start = next.AddDate(0, 0, -1)
		start = start.AddDate(0, 0, -((int(start.Weekday()) + 6) % 7))
		return start, start.AddDate(0, 0, 7).Add(-time.Second), true
	}
	return time.Time{}, time.Time{}, false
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
	if p := progress[m.ID]; p.Received || p.AchievedNum < m.MissionConditionNum {
		return nil, fmt.Errorf("mission %d: progress %d/%d, received %v: %w", m.ID, p.AchievedNum, m.MissionConditionNum, p.Received, ErrBadRequest)
	}
	rewards := []dto.RhythmGameReward{}
	var items []userdata.Item
	for _, r := range s.store.MissionRewards[m.ID] {
		if r.RewardCategory != int(enums.MissionRewardTypeItems) {
			continue
		}
		if _, ok := s.store.Items.Get(r.ItemsID); !ok {
			log.Printf("mission %d: reward item %d is not in items.tsv; not granted", m.ID, r.ItemsID)
			continue
		}
		rewards = append(rewards, dto.RhythmGameReward{RewardType: enums.ItemType(r.RewardType), RewardItemID: r.ItemsID, RewardNum: int(r.RewardNum)})
		items = append(items, userdata.Item{ID: util.NewUUID(), ItemID: r.ItemsID, Num: int(r.RewardNum)})
	}
	err = s.users.ReceiveMission(u.ID, m.ID, items)
	if errors.Is(err, userdata.ErrNotEnough) {
		return nil, fmt.Errorf("%v: %w", err, ErrBadRequest)
	}
	if err != nil {
		return nil, err
	}
	return rewards, nil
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

// countMission adds one to u's progress on every mission with condition
// cond. Missions already reached stay as they are.
func countMission(store *gamedata.Store, users userdata.Store, u *userdata.User, cond enums.MissionConditionType) error {
	return addMissionProgress(store, users, u, cond, 1)
}

// addMissionProgress adds delta to u's progress on every mission with
// condition cond. Missions already reached stay as they are.
func addMissionProgress(store *gamedata.Store, users userdata.Store, u *userdata.User, cond enums.MissionConditionType, delta int64) error {
	progress, err := users.Missions(u.ID)
	if err != nil {
		return err
	}
	for _, m := range store.Missions.Values() {
		if m.MissionConditionType != int(cond) || progress[m.ID].AchievedNum >= m.MissionConditionNum {
			continue
		}
		if err := users.AddMissionProgress(u.ID, m.ID, delta); err != nil {
			return err
		}
	}
	return nil
}
