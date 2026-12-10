package dto

import (
	"time"

	"link-like-lovelive/internal/enums"
)

type StepUpBeginnerMission struct {
	MissionID   int   `json:"mission_id"`
	AchievedNum int64 `json:"achieved_num"`
	IsAchieved  bool  `json:"is_achieved"`
	IsReceived  bool  `json:"is_received"`
}

type StepUpBeginnerMissionGetListResponse struct {
	StepUpMissionList []StepUpBeginnerMission `json:"step_up_mission_list"`
}

type StepUpBeginnerMissionSetRewardRequest struct {
	MissionID int `json:"mission_id"`
}

type StepUpBeginnerMissionSetRewardResponse struct {
	ReceivedRewardList []RhythmGameReward `json:"received_reward_list"`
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

type MissionRewardInfo struct {
	RewardType enums.MissionRewardType `json:"reward_type"`
	ItemType   enums.ItemType          `json:"item_type"`
	ItemID     int                     `json:"item_id"`
	RewardNum  int64                   `json:"reward_num"`
}

type MissionInfo struct {
	MissionID            int                 `json:"mission_id"`
	Name                 string              `json:"name"`
	Description          string              `json:"description"`
	ConditionAchieveNum  int64               `json:"condition_achieve_num"`
	AchievedNum          int64               `json:"achieved_num"`
	TransitionContentsID int                 `json:"transition_contents_id"`
	IsAchieved           bool                `json:"is_achieved"`
	RewardList           []MissionRewardInfo `json:"reward_list"`
}

type MissionAchieveRewardInfo struct {
	AchievedNum int64               `json:"achieved_num"`
	TargetNum   int64               `json:"target_num"`
	IsAchieved  bool                `json:"is_achieved"`
	RewardList  []MissionRewardInfo `json:"reward_list"`
}

// MissionGroupInfo is one mission tab. StartDate and EndDate are nullable
// (Nullable<DateTime>).
type MissionGroupInfo struct {
	MissionType       enums.MissionType          `json:"mission_type"`
	SeriesName        string                     `json:"series_name"`
	SeriesDescription string                     `json:"series_description"`
	StartDate         *time.Time                 `json:"start_date"`
	EndDate           *time.Time                 `json:"end_date"`
	MissionList       []MissionInfo              `json:"mission_list"`
	AchieveRewardList []MissionAchieveRewardInfo `json:"achieve_reward_list"`
}

type CommonMission struct {
	SchoolStageStar int `json:"school_stage_star"`
	RhythmGameStar  int `json:"rhythm_game_star"`
	ReceivedOrder   int `json:"received_order"`
}

type MissionGetListResponse struct {
	MissionList       []MissionGroupInfo `json:"mission_list"`
	CommonMissionInfo CommonMission      `json:"common_mission_info"`
}

type BeginnerMissionSetRewardRequest struct {
	MissionID int `json:"mission_id"`
}

type BeginnerMissionSetRewardAllRequest struct {
	MissionType enums.MissionType `json:"mission_type"`
}

type BeginnerMissionSetRewardAllResponse struct {
	MissionIDList []int `json:"mission_id_list"`
}

type BeginnerMissionSetBannerRewardRequest struct {
	MissionType enums.MissionType `json:"mission_type"`
}
