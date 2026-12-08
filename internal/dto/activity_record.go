package dto

import (
	"time"

	"link-like-lovelive/internal/enums"
)

type PlayAdvDataRequest struct {
	AdvDataID int `json:"adv_data_id"`
}

type WatchReward struct {
	WatchRewardType enums.ItemType `json:"watch_reward_type"`
	WatchRewardID   int            `json:"watch_reward_id"`
	WatchRewardNum  int64          `json:"watch_reward_num"`
}

type AdventureInfo struct {
	AdvDataID          int                      `json:"adv_data_id"`
	Title              string                   `json:"title"`
	OrderID            int64                    `json:"order_id"`
	Subtitle           string                   `json:"subtitle"`
	Description        string                   `json:"description"`
	WatchableStatus    enums.AdvWatchableStatus `json:"watchable_status"`
	IsNotWatched       bool                     `json:"is_not_watched"`
	OpenSeasonFanLevel int64                    `json:"open_season_fan_level"`
	WatchRewardList    []WatchReward            `json:"watch_reward_list"`
	AdvUnlockItemNum   int64                    `json:"adv_unlock_item_num"`
}

// ActivityRecordMonthlyInfo times are OffsetDateTime in Java (ISO-8601 with
// offset, "Z" for UTC), which is what time.Time marshals to.
type ActivityRecordMonthlyInfo struct {
	AdvSeriesID           int             `json:"adv_series_id"`
	MonthlyTitle          string          `json:"monthly_title"`
	MonthlyDescription    string          `json:"monthly_description"`
	IsMonthlyNotWatched   bool            `json:"is_monthly_not_watched"`
	IsCurrentSeason       bool            `json:"is_current_season"`
	MonthlyStartDate      time.Time       `json:"monthly_start_date"`
	MonthlyEndDate        time.Time       `json:"monthly_end_date"`
	AdvInfoList           []AdventureInfo `json:"adv_info_list"`
	IsNotDisplayedNewPart bool            `json:"is_not_displayed_new_part"`
}

type GetTopResponse struct {
	ActivityRecordMonthlyInfoList []ActivityRecordMonthlyInfo `json:"activity_record_monthly_info_list"`
}

type PlayAdvDataResponse struct {
	WatchRewardList []WatchReward `json:"watch_reward_list"`
}
