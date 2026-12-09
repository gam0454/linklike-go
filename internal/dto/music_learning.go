package dto

// GetMusicSelectResponse is /v1/out_quest_live/music_learning/get_music_select.
type GetMusicSelectResponse struct {
	MusicList          []MusicLearningListInfo `json:"music_list"`
	MusicPoint         int64                   `json:"music_point"`
	LatestMusicID      int                     `json:"latest_music_id"`
	CharacterBonusList []CharacterBonus        `json:"character_bonus_list"`
}

// MusicLearningListInfo is one music's learning lives.
type MusicLearningListInfo struct {
	LearningLiveSeriesID int                  `json:"learning_live_series_id"`
	MusicID              int                  `json:"music_id"`
	EarnedMusicExp       int                  `json:"earned_music_exp"`
	MusicExpLevel        int                  `json:"music_exp_level"`
	IsMastery            bool                 `json:"is_mastery"`
	StageList            []MusicLearningStage `json:"stage_list"`
}

// MusicLearningStage is one learning stage of a music.
type MusicLearningStage struct {
	LearningLiveStagesID int  `json:"learning_live_stages_id"`
	QuestRank            int  `json:"quest_rank"`
	QuestLevel           int  `json:"quest_level"`
	IsLock               bool `json:"is_lock"`
	IsClear              bool `json:"is_clear"`
	GainMusicExp         int  `json:"gain_music_exp"`
	Page                 int  `json:"page"`
}

type MusicLearningSetMusicRequest struct {
	MusicID int `json:"music_id"`
}

type MusicLearningSetMusicResponse struct {
	MusicInfo  MusicLearningListInfo `json:"music_info"`
	MusicPoint int64                 `json:"music_point"`
}

type MusicLearningGetResultRequest struct {
	QuestLiveID string `json:"quest_live_id"`
}

type MusicLearningGetResultResponse struct {
	StageID                           int    `json:"stage_id"`
	QuestLiveType                     int64  `json:"quest_live_type"`
	IsClear                           bool   `json:"is_clear"`
	IsMastery                         bool   `json:"is_mastery"`
	ResultLove                        int64  `json:"result_love"`
	BestLove                          int64  `json:"best_love"`
	BeforeBestLove                    int64  `json:"before_best_love"`
	MusicID                           int    `json:"music_id"`
	PlayReport                        string `json:"play_report"`
	MastaryLevelBefore                int    `json:"mastary_level_before"`
	MastaryLevelAfter                 int    `json:"mastary_level_after"`
	MastaryLevelExperience            int    `json:"mastary_level_experience"`
	MastaryLevelTotalExperienceBefore int    `json:"mastary_level_total_experience_before"`
	StylePoint                        int    `json:"style_point"`
	BeforeEarnedMusicExp              int    `json:"before_earned_music_exp"`
	EarnedMusicExp                    int    `json:"earned_music_exp"`
	FirstClearFlag                    bool   `json:"first_clear_flag"`
	IsLimitOverStylePoint             bool   `json:"is_limit_over_style_point"`
	IsExStageOpen                     bool   `json:"is_ex_stage_open"`
}
