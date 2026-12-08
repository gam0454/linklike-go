package dto

import (
	"time"

	"link-like-lovelive/internal/enums"
)

type RhythmGameGrandPrixTopRequest struct {
	GrandPrixID int `json:"grand_prix_id"`
}

type RhythmGameGrandPrixTopResponse struct {
	SeriesList                 []RhythmGameGrandPrixSeries     `json:"series_list"`
	Ranking                    int                             `json:"ranking"`
	RankingScore               int64                           `json:"ranking_score"`
	RankDisplayType            enums.GrandPrixRankDisplayType  `json:"rank_display_type"`
	DailyTotalGrandPrixPoint   int64                           `json:"daily_total_grand_prix_point"`
	PersonalRankingInfo        RhythmGameGrandPrixPersonalInfo `json:"personal_ranking_info"`
	CircleRankingInfo          RhythmGameGrandPrixCircleInfo   `json:"circle_ranking_info"`
	Status                     enums.GrandPrixStatus           `json:"status"`
	PredicatedRankingScoreInfo GrandPrixRankingScoreInfo       `json:"predicated_ranking_score_info"`
	GetPoints                  []GrandPrixGetPoint             `json:"get_points"`
}

type RhythmGameGrandPrixSeries struct {
	GrandPrixRhythmGameSeriesID int                               `json:"grand_prix_rhythm_game_series_id"`
	DeckCardList                []RhythmGameGrandPrixDeckCardInfo `json:"deck_card_list"`
	BestScore                   int64                             `json:"best_score"`
	CurrentDailyPoint           int64                             `json:"current_daily_point"`
	IsLocked                    bool                              `json:"is_locked"`
	TopUsedList                 []RhythmGameGrandPrixCardUsedInfo `json:"top_used_list"`
}

type RhythmGameGrandPrixDeckCardInfo struct {
	SeriesDeckCardDatasID string `json:"series_deck_card_datas_id"`
	DCardDatasID          string `json:"d_card_datas_id"`
	SlotNo                int    `json:"slot_no"`
	IsCenter              bool   `json:"is_center"`
}

type RhythmGameGrandPrixCardUsedInfo struct {
	CardSeriesID int `json:"card_series_id"`
	UsedRate     int `json:"used_rate"`
}

type RhythmGameGrandPrixPersonalInfo struct {
	PersonalTotalPoint int64 `json:"personal_total_point"`
	PersonalRanking    int   `json:"personal_ranking"`
}

type RhythmGameGrandPrixCircleInfo struct {
	SearchGuildKey     string `json:"search_guild_key"`
	GuildName          string `json:"guild_name"`
	GuildTotalPoint    int64  `json:"guild_total_point"`
	GuildRanking       int    `json:"guild_ranking"`
	WithinGuildRanking int    `json:"within_guild_ranking"`
}

type GrandPrixRankingScoreInfo struct {
	RankingScore int64                  `json:"ranking_score"`
	ContentsType enums.GameContentsType `json:"contents_type"`
}

type GrandPrixGetPoint struct {
	QuestID      int                         `json:"quest_id"`
	GetPointType enums.GrandPrixGetPointType `json:"get_point_type"`
	Point        int64                       `json:"point"`
	GetPointTime time.Time                   `json:"get_point_time"`
}

type RhythmGameGrandPrixSetDeckRequest struct {
	GrandPrixRhythmGameSeriesID int                              `json:"grand_prix_rhythm_game_series_id"`
	DeckCardList                []RhythmGameGrandPrixSetDeckData `json:"deck_card_list"`
}

type RhythmGameGrandPrixSetDeckData struct {
	SlotNo       int    `json:"slot_no"`
	DCardDatasID string `json:"d_card_datas_id,omitempty"`
	IsCenter     bool   `json:"is_center,omitempty"`
}

// RhythmGameGrandPrixDeckResponse is the response of set_deck, set_center
// and set_position: the stage deck as saved.
type RhythmGameGrandPrixDeckResponse struct {
	DeckCardList []RhythmGameGrandPrixDeckCardInfo `json:"deck_card_list"`
}

type RhythmGameGrandPrixSetCenterRequest struct {
	GrandPrixRhythmGameSeriesID int `json:"grand_prix_rhythm_game_series_id"`
	SlotNo                      int `json:"slot_no"`
}

type RhythmGameGrandPrixSetPositionRequest struct {
	GrandPrixRhythmGameSeriesID int                                  `json:"grand_prix_rhythm_game_series_id"`
	DeckCardList                []RhythmGameGrandPrixSetPositionData `json:"deck_card_list"`
}

type RhythmGameGrandPrixSetPositionData struct {
	SeriesDeckCardDatasID string `json:"series_deck_card_datas_id"`
	SlotNo                int    `json:"slot_no"`
}

type RhythmGameGrandPrixSetResetRequest struct {
	GrandPrixID int `json:"grand_prix_id"`
}

type RhythmGameGrandPrixSetStartLiveRequest struct {
	GrandPrixRhythmGameSeriesID int                        `json:"grand_prix_rhythm_game_series_id"`
	MusicID                     int                        `json:"music_id"`
	MusicScoreDifficulty        enums.MusicScoreDifficulty `json:"music_score_difficulty"`
	FriendCardPlayerID          string                     `json:"friend_card_player_id,omitempty"`
	FriendCardID                string                     `json:"friend_card_id,omitempty"`
}

type RhythmGameGrandPrixSetFinishLiveRequest struct {
	Score           *int64             `json:"score"`
	TechnicalScore  *int               `json:"technical_score"`
	NotesResultList []NotesResultInfo  `json:"notes_result_list"`
	RemainMental    *int               `json:"remain_mental"`
	PlayData        RhythmGamePlayData `json:"play_data"`
}

type RhythmGameGrandPrixSetFinishLiveResponse struct {
	MusicScoreMissionResult  MusicScoreMissionInfo           `json:"music_score_mission_result"`
	ClearStatus              enums.RhythmGameLiveClearStatus `json:"clear_status"`
	ClassMissionProgressList []ClassMissionProgressInfo      `json:"class_mission_progress_list"`
	RhythmGameStarTotalCount int                             `json:"rhythm_game_star_total_count"`
	GrandPrixPointInfo       GrandPrixPointInfo              `json:"grand_prix_point_info"`
}

type GrandPrixPointInfo struct {
	Point          int64                 `json:"point"`
	PointBonusList []GrandPrixPointBonus `json:"point_bonus_list"`
	BeforePoint    int64                 `json:"before_point"`
}

type GrandPrixPointBonus struct {
	TargetType   enums.GrandPrixPointBonusType `json:"target_type"`
	TargetDetail int                           `json:"target_detail"`
	TargetNum    int                           `json:"target_num"`
	BonusValue   int                           `json:"bonus_value"`
}
