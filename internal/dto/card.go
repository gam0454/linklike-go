package dto

import (
	"link-like-lovelive/internal/enums"
)

type CardGetListRequest struct {
	SearchConditions string `json:"search_conditions"`
}

type CardParameters struct {
	Smile     int64 `json:"smile"`
	Pure      int64 `json:"pure"`
	Cool      int64 `json:"cool"`
	Mental    int64 `json:"mental"`
	BeatPoint int64 `json:"beat_point"`
}

type MusicMasteryBonus struct {
	BonusID enums.MusicMasteryBonusId `json:"bonus_id"`
	Level   int64                     `json:"level"`
}

type CharacterBonus struct {
	CharacterID           int                 `json:"character_id"`
	MusicMasteryBonus     int64               `json:"music_mastery_bonus"`
	LoveCorrectionValue   int64               `json:"love_correction_value"`
	MusicMasteryBonusList []MusicMasteryBonus `json:"music_mastery_bonus_list"`
	SeasonFanLevel        int64               `json:"season_fan_level"`
}

type SkillData struct {
	SkillType         enums.SkillType `json:"skill_type"`
	CardSkillSeriesID int             `json:"card_skill_series_id"`
	SkillLevel        int64           `json:"skill_level"`
	MaxSkillLevel     int64           `json:"max_skill_level"`
}

type RhythmGameSkillData struct {
	RhythmGameSkillType enums.RhythmGameSkillType `json:"rhythm_game_skill_type"`
	SkillLevel          int64                     `json:"skill_level"`
}

type UserCardData struct {
	DCardDatasID        string                `json:"d_card_datas_id"`
	CardDatasID         int                   `json:"card_datas_id"`
	CardName            string                `json:"card_name"`
	StyleLevel          int64                 `json:"style_level"`
	MaxStyleLevel       int64                 `json:"max_style_level"`
	LimitBreakTimes     int64                 `json:"limit_break_times"`
	MaxLimitBreakTimes  int64                 `json:"max_limit_break_times"`
	CardParameters      CardParameters        `json:"card_parameters"`
	SkillList           []SkillData           `json:"skill_list"`
	CharacterID         int                   `json:"character_id"`
	GenerationsID       int                   `json:"generations_id"`
	SeriesType          int64                 `json:"series_type"`
	CardSortOrder       int64                 `json:"card_sort_order"`
	CharacterBonus      CharacterBonus        `json:"character_bonus"`
	IsEvolvePossible    bool                  `json:"is_evolve_possible"`
	IsEvolveMax         bool                  `json:"is_evolve_max"`
	MemberFanLevel      int64                 `json:"member_fan_level"`
	IsLimitBreak        bool                  `json:"is_limit_break"`
	IsStyleLevelUp      bool                  `json:"is_style_level_up"`
	RhythmGameSkillList []RhythmGameSkillData `json:"rhythm_game_skill_list"`
	// @JsonInclude(NON_DEFAULT): omitted while zero.
	DisplayCardID       int64 `json:"display_card_id,omitempty"`
	ParallelCardDatasID int64 `json:"parallel_card_datas_id,omitempty"`
}

type CardGetListResponse struct {
	UserCardDataList []UserCardData `json:"user_card_data_list"`
}

type CheckStyleLevelUpRequest struct {
	DCardDatasID string `json:"d_card_datas_id"`
}

type CheckStyleLevelUpResponse struct {
	IsPossible         bool  `json:"is_possible"`
	CurrentStyleLevel  int64 `json:"current_style_level"`
	SelectableMaxLevel int64 `json:"selectable_max_level"`
	StylePoint         int64 `json:"style_point"`
}

type StyleLevelUpRequest struct {
	DCardDatasID string `json:"d_card_datas_id"`
	StyleLevel   int64  `json:"style_level"`
}

type StyleLevelUpResponse struct {
	Result bool `json:"result"`
}

type RhythmGameSkillLevelUpRequest struct {
	DCardDatasID        string                                 `json:"d_card_datas_id"`
	RhythmGameSkillType enums.LevelUpTargetRhythmGameSkillType `json:"rhythm_game_skill_type"`
	SkillLevel          int64                                  `json:"skill_level"`
}

type RhythmGameSkillLevelUpResponse struct {
	Result bool `json:"result"`
}

type EvolutionRequest struct {
	DCardDatasID string `json:"d_card_datas_id"`
}

type EvolutionResponse struct {
	Result bool `json:"result"`
}

type GetDetailRequest struct {
	DCardDatasID string `json:"d_card_datas_id"`
}

type GetDetailResponse struct {
	UserCardData UserCardData `json:"user_card_data"`
}
