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
