package dto

import (
	"time"

	"link-like-lovelive/internal/enums"
)

// The school idol stage grand prix (/v1/out_quest_live/grand_prix).

type GrandPrixIDRequest struct {
	GrandPrixID int `json:"grand_prix_id"`
}

type GrandPrixGetTopInfoResponse struct {
	StartDate          time.Time             `json:"start_date"`
	EndDate            time.Time             `json:"end_date"`
	GrandPrixType      int                   `json:"grand_prix_type"`
	Status             enums.GrandPrixStatus `json:"status"`
	SearchGuildKey     string                `json:"search_guild_key"`
	GuildName          string                `json:"guild_name"`
	GuildTotalPoint    int64                 `json:"guild_total_point"`
	GuildRanking       int                   `json:"guild_ranking"`
	WithinGuildRanking int                   `json:"within_guild_ranking"`
	PersonalTotalPoint int64                 `json:"personal_total_point"`
	PersonalRanking    int                   `json:"personal_ranking"`
	GetPoints          []GrandPrixGetPoint   `json:"get_points"`
	PersonalRewards    []GrandPrixReward     `json:"personal_rewards"`
	CircleRewards      []GrandPrixReward     `json:"circle_rewards"`
}

type GrandPrixReward struct {
	GrandPrixRewardsID int                   `json:"grand_prix_rewards_id"`
	MinTargetNum       int                   `json:"min_target_num"`
	MaxTargetNum       int                   `json:"max_target_num"`
	RewardDatas        []GrandPrixRewardData `json:"reward_datas"`
}

type GrandPrixRewardData struct {
	GrandPrixRewardDatasID int64          `json:"grand_prix_reward_datas_id"`
	ItemType               enums.ItemType `json:"item_type"`
	ItemID                 int            `json:"item_id"`
	Num                    int            `json:"num"`
}

type GrandPrixGetStageSelectResponse struct {
	DailyTotalPoint            int64                       `json:"daily_total_point"`
	BestPoint                  int64                       `json:"best_point"`
	Stages                     []GrandPrixStageSelect      `json:"stages"`
	StageRankingInfoList       []GrandPrixStageRankingInfo `json:"stage_ranking_info_list"`
	PredicatedRankingScoreInfo GrandPrixRankingScoreInfo   `json:"predicated_ranking_score_info"`
}

type GrandPrixStageSelect struct {
	QuestID             int   `json:"quest_id"`
	DailyStageID        int   `json:"daily_stage_id"`
	DailyPoint          int64 `json:"daily_point"`
	DailyMusicID        int   `json:"daily_music_id"`
	DailyRank           int   `json:"daily_rank"`
	HighScore           int64 `json:"high_score"`
	HighScoreRank       int   `json:"high_score_rank"`
	PlayableCount       int   `json:"playable_count"`
	PlayCount           int   `json:"play_count"`
	PlayCountBonusValue int   `json:"play_count_bonus_value"`
}

type GrandPrixStageRankingInfo struct {
	QuestID         int                            `json:"quest_id"`
	RankDisplayType enums.GrandPrixRankDisplayType `json:"rank_display_type"`
	Rank            int                            `json:"rank"`
	Point           int64                          `json:"point"`
}

type GrandPrixGetStageListRequest struct {
	QuestID int `json:"quest_id"`
}

type GrandPrixGetStageListResponse struct {
	StageList []GrandPrixStage `json:"stage_list"`
}

type GrandPrixStage struct {
	StageID             int   `json:"stage_id"`
	ClearStatus         int64 `json:"clear_status"`
	IsLock              bool  `json:"is_lock"`
	PlayableCount       int   `json:"playable_count"`
	PlayCount           int   `json:"play_count"`
	PlayCountBonusValue int   `json:"play_count_bonus_value"`
}

type GrandPrixGetStageDataRequest struct {
	StageID int `json:"stage_id"`
}

type GrandPrixGetStageDataResponse struct {
	StageName           string        `json:"stage_name"`
	ClearStatus         int64         `json:"clear_status"`
	StageRewardList     []StageReward `json:"stage_reward_list"`
	PlayableCount       int           `json:"playable_count"`
	PlayCount           int           `json:"play_count"`
	PlayCountBonusValue int           `json:"play_count_bonus_value"`
	SkipGuaranteePoint  int64         `json:"skip_guarantee_point"`
	MusicList           []StageMusic  `json:"music_list"`
	IsTodayPlayable     bool          `json:"is_today_playable"`
}

type GrandPrixGetResultRequest struct {
	QuestLiveID string `json:"quest_live_id"`
}

type GrandPrixGetResultResponse struct {
	QuestLiveType                     int64                 `json:"quest_live_type"`
	StageID                           int                   `json:"stage_id"`
	QuestResult                       bool                  `json:"quest_result"`
	ResultLove                        int64                 `json:"result_love"`
	BestLove                          int64                 `json:"best_love"`
	BeforeBestLove                    int64                 `json:"before_best_love"`
	AddStylePoint                     int64                 `json:"add_style_point"`
	IsChallengeMode                   bool                  `json:"is_challenge_mode"`
	MusicID                           int                   `json:"music_id"`
	RewardList                        []QuestReward         `json:"reward_list"`
	PlayReport                        string                `json:"play_report"`
	MastaryLevelBefore                int64                 `json:"mastary_level_before"`
	MastaryLevelAfter                 int64                 `json:"mastary_level_after"`
	MastaryLevelExperience            int64                 `json:"mastary_level_experience"`
	MastaryLevelTotalExperienceBefore int64                 `json:"mastary_level_total_experience_before"`
	FirstClearFlag                    bool                  `json:"first_clear_flag"`
	FirstCompleteClearFlag            bool                  `json:"first_complete_clear_flag"`
	IsLimitOverStylePoint             bool                  `json:"is_limit_over_style_point"`
	DailyScore                        int64                 `json:"daily_score"`
	BeforeHighScore                   int64                 `json:"before_high_score"`
	IsRehearsal                       bool                  `json:"is_rehearsal"`
	IsGuarantee                       bool                  `json:"is_guarantee"`
	PointBonusList                    []GrandPrixPointBonus `json:"point_bonus_list"`
}

type GrandPrixGetHistoryResponse struct {
	GetPointHistories []GrandPrixGetPointHistory `json:"get_point_histories"`
}

type GrandPrixGetPointHistory struct {
	PlayerID             string         `json:"player_id"`
	Name                 string         `json:"name"`
	UserType             enums.UserType `json:"user_type"`
	ProfileIconPartsInfo string         `json:"profile_icon_parts_info"`
	Point                int64          `json:"point"`
	PlayTime             time.Time      `json:"play_time"`
	MusicID              int            `json:"music_id"`
	StageID              int            `json:"stage_id"`
	PlayReport           string         `json:"play_report"`
}

type GrandPrixGetRankingListRequest struct {
	GrandPrixID int  `json:"grand_prix_id"`
	RankingType int  `json:"ranking_type"`
	GetRankType int  `json:"get_rank_type"`
	TargetRank  *int `json:"target_rank"`
}

type GrandPrixGetRankingListResponse struct {
	Status                  enums.GrandPrixStatus             `json:"status"`
	MyRank                  int                               `json:"my_rank"`
	LowestRank              int                               `json:"lowest_rank"`
	PointRankings           []GrandPrixPointRanking           `json:"point_rankings"`
	CircleHighScoreRankings []GrandPrixCircleHighScoreRanking `json:"circle_high_score_rankings"`
}

type GrandPrixPointRanking struct {
	ID            string         `json:"id"`
	Name          string         `json:"name"`
	UserType      enums.UserType `json:"user_type"`
	IconPartsInfo string         `json:"icon_parts_info"`
	Rank          int            `json:"rank"`
	Point         int64          `json:"point"`
	IsMutePlayer  bool           `json:"is_mute_player"`
}

type GrandPrixCircleHighScoreRanking struct {
	StageID                int                              `json:"stage_id"`
	StageHighScoreRankings []GrandPrixStageHighScoreRanking `json:"stage_high_score_rankings"`
}

type GrandPrixStageHighScoreRanking struct {
	PlayerID             string         `json:"player_id"`
	Name                 string         `json:"name"`
	UserType             enums.UserType `json:"user_type"`
	ProfileIconPartsInfo string         `json:"profile_icon_parts_info"`
	Rank                 int64          `json:"rank"`
	HighScore            int64          `json:"high_score"`
	IsMutePlayer         bool           `json:"is_mute_player"`
}
