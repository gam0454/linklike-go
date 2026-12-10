package dto

import "link-like-lovelive/internal/enums"

// Raid events (/v1/out_quest_live/raid_event).

type RaidEventIDRequest struct {
	RaidEventID int `json:"raid_event_id"`
}

type RaidEventGetTopInfoResponse struct {
	Status                     enums.RaidEventStatus       `json:"status"`
	RaidStamina                RaidStamina                 `json:"raid_stamina"`
	TotalPoint                 int64                       `json:"total_point"`
	PersonalTotalPoint         int64                       `json:"personal_total_point"`
	IsNotReceivedPointReward   bool                        `json:"is_not received_point_reward"`
	Stages                     []RaidEventQuestSeries      `json:"stages"`
	PointRewards               []RaidEventPointReward      `json:"point_rewards"`
	PersonalPointRewards       []RaidEventPointReward      `json:"personal_point_rewards"`
	PieceRaidQuestDropRateUpID int                         `json:"piece_raid_quest_drop_rate_up_id"`
	CharmRaidQuestDropRateUpID int                         `json:"charm_raid_quest_drop_rate_up_id"`
	IsJoin                     bool                        `json:"is_join"`
	JoinMessage                string                      `json:"join_message"`
	StagePointRewards          []RaidEventStagePointReward `json:"stage_point_rewards"`
	PersonalStagePointRewards  []RaidEventStagePointReward `json:"personal_stage_point_rewards"`
}

type RaidEventQuestSeries struct {
	QuestSeriesID           int                            `json:"quest_series_id"`
	QuestTotalPoint         int64                          `json:"quest_total_point"`
	PersonalQuestTotalPoint int64                          `json:"personal_quest_total_point"`
	LockStatus              enums.RaidEventQuestLockStatus `json:"lock_status"`
}

type RaidEventPointReward struct {
	RaidEventPointRewardsID int                         `json:"raid_event_point_rewards_id"`
	RequiredPoint           int64                       `json:"required_point"`
	RewardStatus            enums.RaidEventRewardStatus `json:"reward_status"`
	RewardDatas             []RaidEventPointRewardData  `json:"reward_datas"`
}

type RaidEventPointRewardData struct {
	RaidEventPointRewardDatasID int64          `json:"raid_event_point_reward_datas_id"`
	ItemType                    enums.ItemType `json:"item_type"`
	ItemID                      int            `json:"item_id"`
	Num                         int            `json:"num"`
}

type RaidEventStagePointReward struct {
	QuestSeriesID int                    `json:"quest_series_id"`
	PointRewards  []RaidEventPointReward `json:"point_rewards"`
}

type RaidEventGetStageListRequest struct {
	QuestSeriesID int `json:"quest_series_id"`
}

type RaidEventGetStageListResponse struct {
	StageList []RaidEventQuestStage `json:"stage_list"`
}

type RaidEventQuestStage struct {
	QuestStageID int   `json:"quest_stage_id"`
	ClearStatus  int64 `json:"clear_status"`
	IsLock       bool  `json:"is_lock"`
	HighScore    int64 `json:"high_score"`
}

type RaidEventGetStageDataRequest struct {
	QuestStageID int `json:"quest_stage_id"`
}

type RaidEventGetStageDataResponse struct {
	IsSkip          bool          `json:"is_skip"`
	ClearStatus     int64         `json:"clear_status"`
	BestLoveMusicID int           `json:"best_love_music_id"`
	StageRewardList []StageReward `json:"stage_reward_list"`
	RaidStamina     RaidStamina   `json:"raid_stamina"`
	MusicList       []StageMusic  `json:"music_list"`
}

type RaidEventGetResultRequest struct {
	QuestLiveID string `json:"quest_live_id"`
}

type RaidEventGetResultResponse struct {
	QuestLiveType                     int64              `json:"quest_live_type"`
	QuestStageID                      int                `json:"quest_stage_id"`
	QuestResult                       bool               `json:"quest_result"`
	ResultLove                        int64              `json:"result_love"`
	BestLove                          int64              `json:"best_love"`
	BeforeBestLove                    int64              `json:"before_best_love"`
	AddStylePoint                     int64              `json:"add_style_point"`
	MusicID                           int                `json:"music_id"`
	RewardList                        []QuestReward      `json:"reward_list"`
	PlayReport                        string             `json:"play_report"`
	MastaryLevelBefore                int64              `json:"mastary_level_before"`
	MastaryLevelAfter                 int64              `json:"mastary_level_after"`
	MastaryLevelExperience            int64              `json:"mastary_level_experience"`
	MastaryLevelTotalExperienceBefore int64              `json:"mastary_level_total_experience_before"`
	AddPoint                          int64              `json:"add_point"`
	PersonalTotalPoint                int64              `json:"personal_total_point"`
	EventPointRewardList              []EventPointReward `json:"event_point_reward_list"`
	FirstClearFlag                    bool               `json:"first_clear_flag"`
	FirstCompleteClearFlag            bool               `json:"first_complete_clear_flag"`
	IsLimitOverStylePoint             bool               `json:"is_limit_over_style_point"`
	RaidEventID                       int                `json:"raid_event_id"`
}

type RaidEventStaminaResponse struct {
	RaidStamina          RaidStamina `json:"raid_stamina"`
	JewelStRecoveryCount int         `json:"jewel_st_recovery_count"`
}

type RaidEventRecoveryStaminaRequest struct {
	RaidEventID   int `json:"raid_event_id"`
	RecoveryCount int `json:"recovery_count"`
}

type RaidEventSetJoinMessageRequest struct {
	RaidEventID int    `json:"raid_event_id"`
	Message     string `json:"message,omitempty"`
}

type RaidEventSetRewardRequest struct {
	RaidEventID   int   `json:"raid_event_id"`
	QuestSeriesID *int  `json:"quest_series_id"`
	TotalPoint    int64 `json:"total_point"`
}

type RaidEventSetRewardResponse struct {
	PointRewards      []RaidEventPointReward      `json:"point_rewards"`
	StagePointRewards []RaidEventStagePointReward `json:"stage_point_rewards"`
}

type RaidEventGetDreamRequest struct {
	RaidID int `json:"raid_Id"`
}

type RaidEventGetDreamResponse struct {
	Dream []GroupPool `json:"dream,omitempty"`
}

type GroupPool struct {
	Type       string          `json:"type"`
	Candidates []RaidUserDream `json:"Candidates,omitempty"`
	Weight     int64           `json:"weight"`
}

type RaidUserDream struct {
	UserID     string `json:"user_id"`
	PlayerName string `json:"player_name"`
	RaidID     int64  `json:"raid_id"`
	Message    string `json:"message"`
}

type RaidEventSetUserDreamRequest struct {
	RaidID     int    `json:"raid_Id"`
	PlayerName string `json:"player_name"`
	Message    string `json:"message"`
}
