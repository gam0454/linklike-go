package dto

import (
	"time"

	"link-like-lovelive/internal/enums"
)

// MusicScore is one difficulty's best result in rhythm_game/home. The
// client's MusicScore also has technical_score (EmitDefaultValue false); the
// official server leaves it out, and sending it made the client hang on
// rhythm_game/home, so it is not sent.
type MusicScore struct {
	Difficulty             enums.MusicScoreDifficulty        `json:"difficulty"`
	BestCombo              int                               `json:"best_combo"`
	ComboAchievementStatus enums.RhythmGameAchievementStatus `json:"combo_achievement_status"`
	ClearLamp              enums.MusicScoreClearLamp         `json:"clear_lamp"`
}

type RhythmGameMusic struct {
	MusicID                    int                               `json:"music_id"`
	MusicScores                []MusicScore                      `json:"music_scores"`
	HighScore                  int64                             `json:"high_score"`
	HighScoreAchievementStatus enums.RhythmGameAchievementStatus `json:"high_score_achievement_status"`
	MusicMasteryLevel          int64                             `json:"music_mastery_level"`
}

type RhythmGameDeckCardInfo struct {
	RhythmGameDeckCardsID string `json:"rhythm_game_deck_cards_id"`
	DCardDatasID          string `json:"d_card_datas_id"`
	SlotNo                int    `json:"slot_no"`
}

type RhythmGameDeckInfo struct {
	RhythmGameDeckID string                   `json:"rhythm_game_deck_id"`
	Name             string                   `json:"name"`
	DeckNo           int                      `json:"deck_no"`
	DeckCardList     []RhythmGameDeckCardInfo `json:"deck_card_list"`
}

type RhythmGameClassMissionInfo struct {
	ConditionType enums.RhythmGameConditionType `json:"condition_type"`
	ProgressNum   int64                         `json:"progress_num"`
	ReceivedOrder int                           `json:"received_order"`
}

type MemberFanlevelInfo struct {
	CharactersID   int `json:"characters_id"`
	MemberFanlevel int `json:"member_fanlevel"`
}

type FollowCardInfo struct {
	PlayerID             string                   `json:"player_id"`
	Name                 string                   `json:"name"`
	FanLevel             int64                    `json:"fan_level"`
	ProfileIconPartsInfo string                   `json:"profile_icon_parts_info"`
	FriendStatus         enums.FollowFriendStatus `json:"friend_status"`
	FriendCardInfo       *UserCardData            `json:"friend_card_info"`
}

type RhythmGameHomeGetResponseAutoPlayTicketInfo struct {
	Num           int64     `json:"num"`
	Max           int64     `json:"max"`
	NextResetTime time.Time `json:"next_reset_time"`
}

type RhythmGameHomeGetResponse struct {
	MusicList                 []RhythmGameMusic                           `json:"music_list"`
	RhythmGameDeckList        []RhythmGameDeckInfo                        `json:"rhythm_game_deck_list"`
	CardDataList              []UserCardData                              `json:"card_data_list"`
	ClassMissionList          []RhythmGameClassMissionInfo                `json:"class_mission_list"`
	ReceivedTotalMissionOrder int                                         `json:"received_total_mission_order"`
	RhythmGameStarTotalCount  int                                         `json:"rhythm_game_star_total_count"`
	MemberFanlevelList        []MemberFanlevelInfo                        `json:"member_fanlevel_list"`
	FriendCardList            []FollowCardInfo                            `json:"friend_card_list"`
	AutoPlayTicketInfo        RhythmGameHomeGetResponseAutoPlayTicketInfo `json:"auto_play_ticket_info"`
}

type RhythmGameLiveSetStartRequest struct {
	MusicID                     int                        `json:"music_id"`
	MusicScoreDifficulty        enums.MusicScoreDifficulty `json:"music_score_difficulty"`
	UseSlotNo                   int                        `json:"use_slot_no"`
	ConsumeStaminaMagnification *int                       `json:"consume_stamina_magnification"`
	FriendCardPlayerID          string                     `json:"friend_card_player_id"`
	FriendCardID                string                     `json:"friend_card_id"`
}

type NotesResultInfo struct {
	Order           int                      `json:"order"`
	JudgementResult enums.NotesJudgementType `json:"judgement_result"`
	TimingMsec      *int                     `json:"timing_msec"`
}

type RhythmGamePlayData struct {
	SkillUseCount       int `json:"skill_use_count,omitempty"`
	CenterSkillUseCount int `json:"center_skill_use_count,omitempty"`
	MaxVoltageLevel     int `json:"max_voltage_level,omitempty"`
}

type RhythmGameLiveSetFinishRequest struct {
	Score           *int64             `json:"score"`
	TechnicalScore  *int               `json:"technical_score"`
	NotesResultList []NotesResultInfo  `json:"notes_result_list"`
	RemainMental    *int               `json:"remain_mental"`
	PlayData        RhythmGamePlayData `json:"play_data"`
	EnableAuto      bool               `json:"enable_auto"`
}

type MusicMasteryLevelResultInfo struct {
	MusicID               int                  `json:"music_id"`
	MusicMasteryExpBefore int64                `json:"music_mastery_exp_before"`
	MusicMasteryExpAfter  int64                `json:"music_mastery_exp_after"`
	OwnStatus             enums.MusicOwnStatus `json:"own_status"`
}

type RhythmGameReward struct {
	RewardType   enums.ItemType `json:"reward_type"`
	RewardItemID int            `json:"reward_item_id"`
	RewardNum    int            `json:"reward_num"`
}

type MusicScoreMissionInfo struct {
	HighScoreBefore                  int64                             `json:"high_score_before"`
	HighScoreAfter                   int64                             `json:"high_score_after"`
	HighScoreAchievementStatusBefore enums.RhythmGameAchievementStatus `json:"high_score_achievement_status_before"`
	HighScoreAchievementStatusAfter  enums.RhythmGameAchievementStatus `json:"high_score_achievement_status_after"`
	MaxComboBefore                   int                               `json:"max_combo_before"`
	MaxComboAfter                    int                               `json:"max_combo_after"`
	ComboAchievementStatusBefore     enums.RhythmGameAchievementStatus `json:"combo_achievement_status_before"`
	ComboAchievementStatusAfter      enums.RhythmGameAchievementStatus `json:"combo_achievement_status_after"`
	TechnicalScoreBefore             int                               `json:"technical_score_before,omitempty"` // the official server leaves these out
	TechnicalScoreAfter              int                               `json:"technical_score_after,omitempty"`
	RewardList                       []RhythmGameReward                `json:"reward_list"`
}

type ClassMissionProgressInfo struct {
	ConditionType  enums.RhythmGameConditionType `json:"condition_type"`
	ProgressBefore int64                         `json:"progress_before"`
	ProgressAfter  int64                         `json:"progress_after"`
}

type RhythmGameLiveSetFinishResponse struct {
	MusicMasteryLevelResult  MusicMasteryLevelResultInfo                 `json:"music_mastery_level_result"`
	DropRewardList           []RhythmGameReward                          `json:"drop_reward_list"`
	MusicScoreMissionResult  MusicScoreMissionInfo                       `json:"music_score_mission_result"`
	ClearStatus              enums.RhythmGameLiveClearStatus             `json:"clear_status"`
	ClassMissionProgressList []ClassMissionProgressInfo                  `json:"class_mission_progress_list"`
	AutoPlayTicketInfo       RhythmGameHomeGetResponseAutoPlayTicketInfo `json:"auto_play_ticket_info"`
	RhythmGameStarTotalCount int                                         `json:"rhythm_game_star_total_count"`
	AppliedCampaignTypes     []enums.CampaignType                        `json:"applied_campaign_types"`
}

type ModifyRhythmGameDeckCard struct {
	DCardDatasID string `json:"d_card_datas_id,omitempty"`
	SlotNo       int    `json:"slot_no"`
}

type ModifyRhythmGameDeck struct {
	DeckNo       int                        `json:"deck_no"`
	DeckCardList []ModifyRhythmGameDeckCard `json:"deck_card_list"`
}

type RhythmGameDeckSetResetRequest struct {
	DeckNo int `json:"deck_no"`
}

type RhythmGameDeckModifyDeckListRequest struct {
	ModifyDeckList []ModifyRhythmGameDeck `json:"modify_deck_list"`
}

type RhythmGameDeckSetDeckNameRequest struct {
	Name   string `json:"name"`
	DeckNo int    `json:"deck_no"`
}

type RhythmGameSetMusicRequest struct {
	MusicID int `json:"music_id"`
}

type RhythmGameSetMusicResponse struct {
	MusicInfo    RhythmGameMusic    `json:"music_info"`
	ConsumedItem RhythmGameItemInfo `json:"consumed_item"`
}

// RhythmGameItemInfo is a stack of an item and how many of it the player
// holds.
type RhythmGameItemInfo struct {
	DItemDatasID string         `json:"d_item_datas_id"`
	ItemID       int            `json:"item_id"`
	ItemType     enums.ItemType `json:"item_type"`
	ItemNum      int            `json:"item_num"`
}

type RhythmGameReceiveClassMissionRequest struct {
	TargetConditionType enums.RhythmGameConditionType `json:"target_condition_type"`
}

type RhythmGameReceiveClassMissionResponse struct {
	ReceivedClassDataIDs []int                      `json:"received_class_data_ids"`
	ClassMissionInfo     RhythmGameClassMissionInfo `json:"class_mission_info"`
}

type RhythmGameReceiveTotalMissionResponse struct {
	ReceivedTotalMissionIDs   []int `json:"received_total_mission_ids"`
	ReceivedTotalMissionOrder int   `json:"received_total_mission_order"`
}
