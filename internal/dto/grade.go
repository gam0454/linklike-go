package dto

// Grade and Grade Quest (/v1/out_quest_live/grade).

type PointBonusInfo struct {
	BonusType    int   `json:"bonus_type"`
	TargetDetail int   `json:"target_detail"`
	TargetNum    int64 `json:"target_num"`
	BonusValue   int64 `json:"bonus_value"`
}

type GradeQuestReward struct {
	GradeQuestRewardsID int  `json:"grade_quest_rewards_id"`
	IsReceived          bool `json:"is_received"`
}

type GradeQuestSeriesInfo struct {
	GradeQuestSeriesID int                `json:"grade_quest_series_id"`
	PlayStatus         int                `json:"play_status"`
	IsLock             bool               `json:"is_lock"`
	ClearStatus        int                `json:"clear_status"`
	RewardList         []GradeQuestReward `json:"reward_list"`
}

type GradeSeasonInfo struct {
	GradeQuestSeasonID int                    `json:"grade_quest_season_id"`
	PlayStatus         int                    `json:"play_status"`
	IsLock             bool                   `json:"is_lock"`
	ClearNum           int                    `json:"clear_num"`
	QuestSeriesList    []GradeQuestSeriesInfo `json:"quest_series_list"`
}

type GradeGetQuestListResponse struct {
	QuestSeasonList   []GradeSeasonInfo `json:"quest_season_list"`
	PointBonusList    []PointBonusInfo  `json:"point_bonus_list"`
	IsUpdateGradeLive bool              `json:"is_update_grade_live"`
}

type GradeQuestSquare struct {
	GradeQuestSquareID int   `json:"grade_quest_square_id"`
	Status             int   `json:"status"`
	LivePoint          int64 `json:"live_point"`
}

type GradeSeriesRequest struct {
	GradeQuestSeriesID int `json:"grade_quest_series_id"`
}

type GradeSetQuestStartResponse struct {
	CharacterID          int                `json:"character_id"`
	CurrentSquareID      int                `json:"current_square_id"`
	ActionPoint          int                `json:"action_point"`
	QuestSquareList      []GradeQuestSquare `json:"quest_square_list"`
	ActiveAddSkillIDList []int64            `json:"active_add_skill_id_list"`
	LotAddSkillIDList    []int64            `json:"lot_add_skill_id_list"`
	RewardList           []GradeQuestReward `json:"reward_list"`
	PointBonusList       []PointBonusInfo   `json:"point_bonus_list"`
}

type GradeSquareRequest struct {
	GradeQuestSquareID int `json:"grade_quest_square_id"`
}

type GradeSetQuestActionResponse struct {
	ActionPoint    int     `json:"action_point"`
	SquareType     int     `json:"square_type"`
	AddSkillIDList []int64 `json:"add_skill_id_list"`
}

type GradeSetQuestAddSkillRequest struct {
	GradeQuestSquareID int   `json:"grade_quest_square_id"`
	GradeAddSkillsID   int64 `json:"grade_add_skills_id"`
}

type GradeSetQuestAddSkillResponse struct {
	ActionPoint int `json:"action_point"`
}

type GradeSetQuestRetireResponse struct {
	ClearGradeQuestRewardsIDList []int              `json:"clear_grade_quest_rewards_id_list"`
	LivePoint                    int64              `json:"live_point"`
	RewardList                   []GradeQuestReward `json:"reward_list"`
	GradeUpData                  *GradeUpData       `json:"grade_up_data"`
}

type GradeGetStageDataResponse struct {
	LivePoint int64        `json:"live_point"`
	MusicList []StageMusic `json:"music_list"`
}

type GradeGoalClearData struct {
	CharacterID                  int                `json:"character_id"`
	CurrentSquareID              int                `json:"current_square_id"`
	QuestSquareList              []GradeQuestSquare `json:"quest_square_list"`
	ClearGradeQuestRewardsIDList []int              `json:"clear_grade_quest_rewards_id_list"`
	RewardList                   []GradeQuestReward `json:"reward_list"`
	GradeUpData                  *GradeUpData       `json:"grade_up_data"`
	IsNotReceivedGradeReward     bool               `json:"is_not_received_grade_reward"`
}

type GradeGetResultRequest struct {
	QuestLiveID string `json:"quest_live_id"`
}

type GradeGetResultResponse struct {
	QuestLiveType   int64               `json:"quest_live_type"`
	QuestStageID    int                 `json:"quest_stage_id"`
	QuestResult     bool                `json:"quest_result"`
	ResultLove      int64               `json:"result_love"`
	PlayReport      string              `json:"play_report"`
	AddLivePoint    int64               `json:"add_live_point"`
	BeforeLivePoint int64               `json:"before_live_point"`
	PointBonusList  []PointBonusInfo    `json:"point_bonus_list"`
	ActionPoint     int                 `json:"action_point"`
	GoalClearData   *GradeGoalClearData `json:"goal_clear_data"`
}

type GradeSetRewardResponse struct {
	GradeRewards []QuestGradeReward `json:"grade_rewards"`
}

// The grade live lists (get_live_list, get_rank_list, get_stage_list) are
// of a mode no masterdata table fills.

type GradeLiveInfo struct {
	QuestID     string `json:"quest_id"`
	CurrentRank int64  `json:"current_rank"`
	IsLock      bool   `json:"is_lock"`
	IsTry       bool   `json:"is_try"`
	IsComplete  bool   `json:"is_complete"`
}

type GradeGetLiveListResponse struct {
	GradeLiveList []GradeLiveInfo `json:"grade_live_list"`
}

type GradeGetRankListRequest struct {
	QuestID string `json:"quest_id"`
}

type GradeLiveRankInfo struct {
	Rank     int64  `json:"rank"`
	RankName string `json:"rank_name"`
	IsClear  bool   `json:"is_clear"`
}

type GradeGetRankListResponse struct {
	QuestID     string              `json:"quest_id"`
	RankList    []GradeLiveRankInfo `json:"rank_list"`
	CurrentRank int64               `json:"current_rank"`
	NextRank    int64               `json:"next_rank"`
}

type GradeGetStageListRequest struct {
	QuestID string `json:"quest_id"`
	Rank    int64  `json:"rank"`
}

type GradeLiveNormalStageInfo struct {
	StageID     string `json:"stage_id"`
	ClearStatus int    `json:"clear_status"`
	IsLock      bool   `json:"is_lock"`
}

type GradeLiveBossStageInfo struct {
	StageID         string        `json:"stage_id"`
	IsLock          bool          `json:"is_lock"`
	StarNum         int64         `json:"star_num"`
	StageRewardList []StageReward `json:"stage_reward_list"`
}

type GradeGetStageListResponse struct {
	NormalStageList []GradeLiveNormalStageInfo `json:"normal_stage_list"`
	BossStage       GradeLiveBossStageInfo     `json:"boss_stage"`
}

type GradeGetRankingListRequest struct {
	SeasonGradeID int  `json:"season_grade_id"`
	GetRankType   int  `json:"get_rank_type"`
	TargetRank    *int `json:"target_rank"`
}

type GradePointRanking struct {
	PlayerID             string `json:"player_id"`
	Name                 string `json:"name"`
	UserType             int    `json:"user_type"`
	ProfileIconPartsInfo string `json:"profile_icon_parts_info"`
	Rank                 int    `json:"rank"`
	Point                int64  `json:"point"`
	IsMutePlayer         bool   `json:"is_mute_player"`
}

type GradeGetRankingListResponse struct {
	Status        int                 `json:"status"`
	MyRank        int                 `json:"my_rank"`
	PointRankings []GradePointRanking `json:"point_rankings"`
}
