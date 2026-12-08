package dto

import "link-like-lovelive/internal/enums"

type StepUpBeginnerMission struct {
	MissionID   int   `json:"mission_id"`
	AchievedNum int64 `json:"achieved_num"`
	IsAchieved  bool  `json:"is_achieved"`
	IsReceived  bool  `json:"is_received"`
}

type StepUpBeginnerMissionGetListResponse struct {
	StepUpMissionList []StepUpBeginnerMission `json:"step_up_mission_list"`
}

type BeginnerMissionInfo struct {
	MissionID   int                         `json:"mission_id"`
	AchievedNum int64                       `json:"achieved_num"`
	Status      enums.BeginnerMissionStatus `json:"status"`
}

type BeginnerMissionCategory struct {
	MissionType enums.MissionType     `json:"mission_type"`
	IsReceived  bool                  `json:"is_received"`
	MissionList []BeginnerMissionInfo `json:"mission_list"`
}

type BeginnerMissionGetListResponse struct {
	MissionCategoryList []BeginnerMissionCategory `json:"mission_category_list"`
}
