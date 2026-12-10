package dto

import "link-like-lovelive/internal/enums"

type GradeChallengeGetQuestListRequest struct {
	GradeChalSeasonID int `json:"grade_chal_season_id"`
}

type GradeChallengeStageRewardInfo struct {
	GradeChalQuestStagesRewardsID int64 `json:"grade_chal_quest_stages_rewards_id"`
	IsReceived                    bool  `json:"is_received"`
}

type GradeChallengeStageInfo struct {
	QuestStageID int                             `json:"quest_stage_id"`
	HighScore    int64                           `json:"high_score"`
	RewardList   []GradeChallengeStageRewardInfo `json:"reward_list"`
	MusicList    []StageMusic                    `json:"music_list"`
}

type GradeChallengeGetQuestListResponse struct {
	StageList                   []GradeChallengeStageInfo `json:"stage_list"`
	ReceivedTotalScoreRewardsID int                       `json:"received_total_score_rewards_id"`
	SeasonGradePoint            int64                     `json:"season_grade_point"`
	IsUpdateGradeLive           bool                      `json:"is_update_grade_live"`
}

type GradeChallengeGetRankingListRequest struct {
	GradeChalSeasonID      int  `json:"grade_chal_season_id"`
	GradeChalQuestStagesID *int `json:"grade_chal_quest_stages_id"`
}

type GradeChallengeRanking struct {
	PlayerID             string         `json:"player_id"`
	Name                 string         `json:"name"`
	UserType             enums.UserType `json:"user_type"`
	ProfileIconPartsInfo string         `json:"profile_icon_parts_info"`
	Rank                 int            `json:"rank"`
	HighScore            int64          `json:"high_score"`
	IsMutePlayer         bool           `json:"is_mute_player"`
	PlayReport           string         `json:"play_report"`
}

type GradeChallengeGetRankingListResponse struct {
	Rankings []GradeChallengeRanking `json:"rankings"`
}

type GradeChallengeGetResultRequest struct {
	QuestLiveID string `json:"quest_live_id"`
}

type GradeChallengeGetResultResponse struct {
	QuestLiveType    int64                           `json:"quest_live_type"`
	QuestStageID     int                             `json:"quest_stage_id"`
	QuestResult      bool                            `json:"quest_result"`
	ResultLove       int64                           `json:"result_love"`
	AddHighScore     int64                           `json:"add_high_score"`
	TotalHighScore   int64                           `json:"total_high_score"`
	AddGradePoint    int64                           `json:"add_grade_point"`
	SeasonGradePoint int64                           `json:"season_grade_point"`
	RewardList       []GradeChallengeStageRewardInfo `json:"reward_list"`
	PlayReport       string                          `json:"play_report"`
	GradeUpData      *GradeUpData                    `json:"grade_up_data"`
}
