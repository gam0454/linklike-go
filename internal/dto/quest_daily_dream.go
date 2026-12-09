package dto

import "time"

// Daily live (/v1/out_quest_live/daily) and dream live
// (/v1/out_quest_live/dream).

type UserDailyTicketInfo struct {
	Num           int64     `json:"num"`
	Max           int64     `json:"max"`
	NextResetTime time.Time `json:"next_reset_time"`
}

type DailyGetStageSelectResponse struct {
	UserDailyTicketInfo                    UserDailyTicketInfo `json:"user_daily_ticket_info"`
	TemporaryReleaseDailyQuestSeriesIDList []int               `json:"temporary_release_daily_quest_series_id_list"`
}

type DailyGetStageListRequest struct {
	QuestID int `json:"quest_id"`
}

type DailyGetStageListResponse struct {
	UserDailyTicketInfo *UserDailyTicketInfo `json:"user_daily_ticket_info,omitempty"`
	StageList           []QuestStage         `json:"stage_list,omitempty"`
}

type DailyGetStageDataRequest struct {
	StageID int `json:"stage_id"`
}

type DailyGetStageDataResponse struct {
	StageID             int                 `json:"stage_id"`
	ClearStatus         int64               `json:"clear_status"`
	BestLoveMusicID     int                 `json:"best_love_music_id"`
	UserDailyTicketInfo UserDailyTicketInfo `json:"user_daily_ticket_info"`
	StageRewardList     []StageReward       `json:"stage_reward_list"`
	MusicList           []StageMusic        `json:"music_list"`
}

type DailySeriesCommonRequest struct {
	DailyQuestSeriesID int `json:"daily_quest_series_id"`
}

type DailyGetReleaseTicketResponse struct {
	ItemsID int `json:"items_id"`
	ItemNum int `json:"item_num"`
}

type DailySetReleaseResponse struct {
	Result bool `json:"result"`
}

type DailyGetRecoveryChallengeCountResponse struct {
	ChallengeCount   int64 `json:"challenge_count"`
	RecoveryCount    int64 `json:"recovery_count"`
	MaxRecoveryCount int64 `json:"max_recovery_count"`
	Price            int64 `json:"price"`
}

type DailyRecoveryChallengeCountRequest struct {
	RecoveryCount int64 `json:"recovery_count"`
}

type DailyRecoveryChallengeCountResponse struct {
	ChallengeCount int64 `json:"challenge_count"`
}

type GetMemberSelectResponse struct {
	QuestLives []DreamLiveInfo `json:"quest_lives"`
}

type DreamGetResultRequest struct {
	QuestLiveID string `json:"quest_live_id"`
}

type DreamGetResultResponse struct {
	StageID        int    `json:"stage_id"`
	QuestLiveType  int64  `json:"quest_live_type"`
	IsClear        bool   `json:"is_clear"`
	ResultLove     int64  `json:"result_love"`
	GetCardID      int    `json:"get_card_id"`
	MusicID        int    `json:"music_id"`
	PlayReport     string `json:"play_report"`
	FirstClearFlag bool   `json:"first_clear_flag"`
}

type DreamSetCardRequest struct {
	DreamQuestStagesID int `json:"dream_quest_stages_id"`
}

type DreamSetCardResponse struct {
	CardID int `json:"card_id"`
}
