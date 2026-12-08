package dto

type StepUpBeginnerMission struct {
	MissionID   int   `json:"mission_id"`
	AchievedNum int64 `json:"achieved_num"`
	IsAchieved  bool  `json:"is_achieved"`
	IsReceived  bool  `json:"is_received"`
}

type StepUpBeginnerMissionGetListResponse struct {
	StepUpMissionList []StepUpBeginnerMission `json:"step_up_mission_list"`
}
