package dto

import "time"

// School idol stage (/v1/out_quest_live, /v1/in_quest_live).

type QuestArea struct {
	AreaID int  `json:"area_id"`
	IsLock bool `json:"is_lock"`
}

type GetAreaSelectResponse struct {
	Name        string      `json:"name"`
	AreaList    []QuestArea `json:"area_list"`
	UserStamina UserStamina `json:"user_stamina"`
}

type QuestDreamLiveCondition struct {
	ConditionText        string `json:"condition_text"`
	AchieveCount         int64  `json:"achieve_count"`
	IsRelease            bool   `json:"is_release"`
	IsDisplayProgressNum bool   `json:"is_display_progress_num"`
}

type StageMusic struct {
	MMusicsID int  `json:"m_musics_id"`
	IsEnable  bool `json:"is_enable"`
}

type DreamLiveInfo struct {
	DreamQuestSeriesID int                       `json:"dream_quest_series_id"`
	DreamQuestStagesID int                       `json:"dream_quest_stages_id"`
	ClearTimes         int64                     `json:"clear_times"`
	IsClear            bool                      `json:"is_clear"`
	IsGetCard          bool                      `json:"is_get_card"`
	LimitBreakTimes    int64                     `json:"limit_break_times"`
	ConditionList      []QuestDreamLiveCondition `json:"condition_list"`
	MusicList          []StageMusic              `json:"music_list"`
	DreamLiveSeriesID  int                       `json:"dream_live_series_id"`
}

type QuestGradeReward struct {
	GradeRewardsID int `json:"grade_rewards_id"`
	RewardStatus   int `json:"reward_status"`
}

type QuestGradeDetail struct {
	GradeNum                 int                `json:"grade_num"`
	SeasonGradeID            int                `json:"season_grade_id"`
	SeasonGradePoint         int64              `json:"season_grade_point"`
	TotalGradePoint          int64              `json:"total_grade_point"`
	SeasonGradePointRank     int                `json:"season_grade_point_rank"`
	IsNotReceivedGradeReward bool               `json:"is_not_received_grade_reward"`
	GradeRewards             []QuestGradeReward `json:"grade_rewards"`
	Status                   int                `json:"status"`
}

type GetQuestTopResponse struct {
	StandardLiveStatus                int                   `json:"standard_live_status"`
	DailyLiveStatus                   int                   `json:"daily_live_status"`
	MusicLiveStatus                   int                   `json:"music_live_status"`
	GradeLiveStatus                   int                   `json:"grade_live_status"`
	GradeChallengeStatus              int                   `json:"grade_challenge_status"`
	DreamLiveStatus                   int                   `json:"dream_live_status"`
	GrandPrixOpen                     bool                  `json:"grand_prix_open"`
	GrandPrixStatus                   int                   `json:"grand_prix_status"`
	GrandPrixID                       int                   `json:"grand_prix_id"`
	GrandPrixStartDatetime            *time.Time            `json:"grand_prix_start_datetime"`
	GrandPrixEndDatetime              *time.Time            `json:"grand_prix_end_datetime"`
	RaidEventStatus                   int                   `json:"raid_event_status"`
	RaidEventID                       int                   `json:"raid_event_id"`
	RaidEventStartDatetime            *time.Time            `json:"raid_event_start_datetime"`
	RaidEventEndDatetime              *time.Time            `json:"raid_event_end_datetime"`
	StandardAreaSelect                GetAreaSelectResponse `json:"standard_area_select"`
	DreamLiveMemberSelect             []DreamLiveInfo       `json:"dream_live_member_select"`
	GradeDetail                       QuestGradeDetail      `json:"grade_detail"`
	OpenCampaignIDList                []int                 `json:"open_campaign_id_list"`
	GradeChallengeSeasonID            int                   `json:"grade_challenge_season_id"`
	GradeChallengeSeasonStartDatetime *time.Time            `json:"grade_challenge_season_start_datetime"`
	GradeChallengeSeasonEndDatetime   *time.Time            `json:"grade_challenge_season_end_datetime"`
}

type GetQuestListResponse struct {
	StandardLiveStatus     int         `json:"standard_live_status"`
	DailyLiveStatus        int         `json:"daily_live_status"`
	MusicLiveStatus        int         `json:"music_live_status"`
	GradeLiveStatus        int         `json:"grade_live_status"`
	DreamLiveStatus        int         `json:"dream_live_status"`
	GrandPrixStatus        int         `json:"grand_prix_status"`
	GrandPrixID            int         `json:"grand_prix_id"`
	GrandPrixStartDatetime *time.Time  `json:"grand_prix_start_datetime"`
	GrandPrixEndDatetime   *time.Time  `json:"grand_prix_end_datetime"`
	RaidEventStatus        int         `json:"raid_event_status"`
	RaidEventID            int         `json:"raid_event_id"`
	RaidEventStartDatetime *time.Time  `json:"raid_event_start_datetime"`
	RaidEventEndDatetime   *time.Time  `json:"raid_event_end_datetime"`
	UserStamina            UserStamina `json:"user_stamina"`
	OpenCampaignIDList     []int       `json:"open_campaign_id_list"`
}

type GetStageSelectRequest struct {
	AreaID int `json:"area_id"`
}

type QuestStage struct {
	StageID     int   `json:"stage_id"`
	ClearStatus int64 `json:"clear_status"`
	IsLock      bool  `json:"is_lock"`
}

type GetStageSelectResponse struct {
	StageList         []QuestStage `json:"stage_list"`
	UserStamina       UserStamina  `json:"user_stamina"`
	IsUpdateGradeLive bool         `json:"is_update_grade_live"`
}

type GetStageDataRequest struct {
	AreaID  int `json:"area_id"`
	StageID int `json:"stage_id"`
}

type StageReward struct {
	ItemID     int   `json:"item_id"`
	IsReceived bool  `json:"is_received"`
	RewardType int64 `json:"reward_type"`
	ItemNum    int64 `json:"item_num"`
}

type StageDetail struct {
	StageID                  int           `json:"stage_id"`
	IsChallenge              bool          `json:"is_challenge"`
	IsSkip                   bool          `json:"is_skip"`
	ClearStatus              int64         `json:"clear_status"`
	BestLoveMusicID          int           `json:"best_love_music_id"`
	StageRewardList          []StageReward `json:"stage_reward_list"`
	StageChallengeRewardList []StageReward `json:"stage_challenge_reward_list"`
}

type GetStageDataResponse struct {
	ViewStageID     int           `json:"view_stage_id"`
	StageDetailList []StageDetail `json:"stage_detail_list"`
	UserStamina     UserStamina   `json:"user_stamina"`
	MusicList       []StageMusic  `json:"music_list"`
}

type GetLiveSettingRequest struct {
	StageID         int   `json:"stage_id"`
	IsChallengeMode *bool `json:"is_challenge_mode"`
	QuestLiveType   int64 `json:"quest_live_type"`
	IsRehearsal     bool  `json:"is_rehearsal"`
}

type GetLiveSettingResponse struct {
	QuestLiveType      int64            `json:"quest_live_type"`
	StageID            int              `json:"stage_id"`
	DeckData           []StageDeck      `json:"deck_data"`
	BestLoveDeck       StageDeck        `json:"best_love_deck"`
	BestLoveMusicsID   int              `json:"best_love_musics_id"`
	UserStamina        UserStamina      `json:"user_stamina"`
	MusicList          []StageMusic     `json:"music_list"`
	UserCardDataList   []UserCardData   `json:"user_card_data_list"`
	RentalDeckData     []RentalDeck     `json:"rental_deck_data"`
	RentalCardDataList []RentalCardData `json:"rental_card_data_list"`
	FriendCardList     []FollowCardInfo `json:"friend_card_list"`
}

type SetLiveSettingRequest struct {
	StageID            int        `json:"stage_id"`
	DeckID             string     `json:"deck_id"`
	DeckData           *StageDeck `json:"deck_data"`
	MusicID            *int       `json:"music_id"`
	IsChallengeMode    *bool      `json:"is_challenge_mode"`
	QuestLiveType      int64      `json:"quest_live_type"`
	CharacterVoicesID  int        `json:"character_voices_id"`
	IsRehearsal        bool       `json:"is_rehearsal"`
	ResourceValue      int        `json:"resource_value"`
	RentalDeckID       int        `json:"rental_deck_id"`
	FriendCardPlayerID string     `json:"friend_card_player_id"`
	FriendCardID       string     `json:"friend_card_id"`
}

type SectionSkill struct {
	SectionNo       int   `json:"section_no"`
	SectionSkillsID int64 `json:"section_skills_id"`
}

type GetLiveInfoFanLevelInfo struct {
	CharacterID    int   `json:"character_id"`
	MemberFanLevel int64 `json:"member_fan_level"`
}

// GetLiveInfoResponse is also set_live_setting's response.
type GetLiveInfoResponse struct {
	Result               bool                      `json:"result"`
	QuestLiveID          string                    `json:"quest_live_id"`
	QuestLiveType        int64                     `json:"quest_live_type"`
	QuestID              int                       `json:"quest_id"`
	IsChallengeMode      bool                      `json:"is_challenge_mode"`
	MusicID              int                       `json:"music_id"`
	DeckData             StageDeck                 `json:"deck_data"`
	RentalDeckData       RentalDeck                `json:"rental_deck_data"`
	CharacterBonus       CharacterBonus            `json:"character_bonus"`
	SectionSkillList     []SectionSkill            `json:"section_skill_list"`
	InitHandData         string                    `json:"init_hand_data"`
	GrandPrixRetryCount  int                       `json:"grand_prix_retry_count"`
	GrandPrixIsRehearsal bool                      `json:"grand_prix_is_rehearsal"`
	GrandPrixID          int                       `json:"grand_prix_id"`
	GradeRetryCount      int                       `json:"grade_retry_count"`
	GradeAddSkillList    []int64                   `json:"grade_add_skill_list"`
	PlayableCount        int                       `json:"playable_count"`
	PlayCount            int                       `json:"play_count"`
	FanLevelInfoList     []GetLiveInfoFanLevelInfo `json:"fan_level_info_list"`
}

type QuestLiveIDRequest struct {
	QuestLiveID string `json:"quest_live_id"`
}

type SetStartRequest struct {
	QuestLiveID        string `json:"quest_live_id"`
	InitHandData       string `json:"init_hand_data"`
	IsVideoMode        bool   `json:"is_video_mode"`
	CharacterVoicesID  int    `json:"character_voices_id"`
	FriendCardPlayerID string `json:"friend_card_player_id"`
	FriendCardID       string `json:"friend_card_id"`
}

type SetStartResponse struct {
	QuestStartTime time.Time `json:"quest_start_time"`
}

type SetFinishRequest struct {
	QuestLiveID           string `json:"quest_live_id"`
	Score                 *int64 `json:"score"`
	Score2                string `json:"score2"`
	PlayReport            string `json:"play_report"`
	CharacterVoicesIDList []int  `json:"character_voices_id_list"`
}

type SetFinishResponse struct {
	QuestLiveType        int64 `json:"quest_live_type"`
	QuestResult          bool  `json:"quest_result"`
	ReturnResource       int64 `json:"return_resource"`
	AppliedCampaignTypes []int `json:"applied_campaign_types"`
}

type QuestReward struct {
	ItemID     int   `json:"item_id"`
	ItemNum    int64 `json:"item_num"`
	RewardType int64 `json:"reward_type"`
}

type QuestGetResultResponse struct {
	QuestLiveType                     int64         `json:"quest_live_type"`
	StageID                           int           `json:"stage_id"`
	QuestResult                       bool          `json:"quest_result"`
	ResultLove                        int64         `json:"result_love"`
	BestLove                          int64         `json:"best_love"`
	BeforeBestLove                    int64         `json:"before_best_love"`
	AddStylePoint                     int64         `json:"add_style_point"`
	IsChallengeMode                   bool          `json:"is_challenge_mode"`
	MusicID                           int           `json:"music_id"`
	RewardList                        []QuestReward `json:"reward_list"`
	PlayReport                        string        `json:"play_report"`
	MastaryLevelBefore                int64         `json:"mastary_level_before"`
	MastaryLevelAfter                 int64         `json:"mastary_level_after"`
	MastaryLevelExperience            int64         `json:"mastary_level_experience"`
	MastaryLevelTotalExperienceBefore int64         `json:"mastary_level_total_experience_before"`
	FirstClearFlag                    bool          `json:"first_clear_flag"`
	FirstCompleteClearFlag            bool          `json:"first_complete_clear_flag"`
	IsLimitOverStylePoint             bool          `json:"is_limit_over_style_point"`
}

type SetRetireRequest struct {
	QuestLiveID           string `json:"quest_live_id"`
	CharacterVoicesIDList []int  `json:"character_voices_id_list"`
}

type SetRetireResponse struct {
	QuestLiveType  int64 `json:"quest_live_type"`
	ReturnResource int64 `json:"return_resource"`
}

type SkipQuestRequest struct {
	QuestLiveType int64 `json:"quest_live_type"`
	StageID       int   `json:"stage_id"`
	SkipCount     int64 `json:"skip_count"`
}

type SkipRewardList struct {
	RewardList []QuestReward `json:"reward_list"`
}

type RaidStamina struct {
	StaminaNow           int       `json:"stamina_now"`
	StaminaRecoveredTime time.Time `json:"stamina_recovered_time"`
}

type EventPointReward struct {
	ItemType int `json:"item_type"`
	ItemID   int `json:"item_id"`
	Num      int `json:"num"`
}

type SkipQuestResponse struct {
	QuestLiveType                     int64              `json:"quest_live_type"`
	QuestLiveID                       string             `json:"quest_live_id"`
	UserStamina                       UserStamina        `json:"user_stamina"`
	AddStylePoint                     int64              `json:"add_style_point"`
	SkipRewardList                    []SkipRewardList   `json:"skip_reward_list"`
	TotalSkipRewardList               []QuestReward      `json:"total_skip_reward_list"`
	IsLimitOverStylePoint             bool               `json:"is_limit_over_style_point"`
	MasteryLevelBefore                int64              `json:"mastery_level_before"`
	MasteryLevelAfter                 int64              `json:"mastery_level_after"`
	MasteryLevelExperience            int64              `json:"mastery_level_experience"`
	MasteryLevelTotalExperienceBefore int64              `json:"mastery_level_total_experience_before"`
	BeforeEarnedMusicExp              int64              `json:"before_earned_music_exp"`
	EarnedMusicExp                    int64              `json:"earned_music_exp"`
	RaidStamina                       RaidStamina        `json:"raid_stamina"`
	AddOnceEventPoint                 int64              `json:"add_once_event_point"`
	EventPointRewardList              []EventPointReward `json:"event_point_reward_list"`
	EventPersonalTotalPoint           int64              `json:"event_personal_total_point"`
	AppliedCampaignTypes              []int              `json:"applied_campaign_types"`
}

type GetPlayReportResponse struct {
	QuestLiveType int64  `json:"quest_live_type"`
	PlayReport    string `json:"play_report"`
}

type GetQuestClearStatusListRequest struct {
	ItemsID int `json:"items_id"`
}

type QuestClearStatusInfo struct {
	StagesID      int  `json:"stages_id"`
	QuestLiveType int  `json:"quest_live_type"`
	IsLock        bool `json:"is_lock"`
	StarNum       int  `json:"star_num"`
}

type GetQuestClearStatusListResponse struct {
	QuestClearStatusList []QuestClearStatusInfo `json:"quest_clear_status_list"`
}

type StaminaRecoveryItem struct {
	DItemDatasID string `json:"d_item_datas_id"`
	ItemID       int    `json:"item_id"`
	ItemNum      int64  `json:"item_num"`
}

type RecoveryStaminaRequest struct {
	UseRecoveryType int                   `json:"use_recovery_type"`
	RecoveryCount   *int64                `json:"recovery_count"`
	UseItemList     []StaminaRecoveryItem `json:"use_item_list"`
}

type RecoveryStaminaResponse struct {
	UserStamina    UserStamina `json:"user_stamina"`
	StaminaPresent int64       `json:"stamina_present"`
}
