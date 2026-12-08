package service

import (
	"link-like-lovelive/internal/dto"
	"link-like-lovelive/internal/enums"
	"link-like-lovelive/internal/gamedata"
	"link-like-lovelive/internal/userdata"
)

type MissionService struct {
	store *gamedata.Store
	users userdata.Store
}

func NewMissionService(store *gamedata.Store, users userdata.Store) *MissionService {
	return &MissionService{store: store, users: users}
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
	progress, err := users.Missions(u.ID)
	if err != nil {
		return err
	}
	for _, m := range store.Missions.Values() {
		if m.MissionConditionType != int(cond) || progress[m.ID].AchievedNum >= m.MissionConditionNum {
			continue
		}
		if err := users.AddMissionProgress(u.ID, m.ID, 1); err != nil {
			return err
		}
	}
	return nil
}
