package dto

type BoxEventSeriesRequest struct {
	BoxEventSeriesID int `json:"box_event_series_id"`
}

type LimitRewardReceivedCount struct {
	ID    int64 `json:"id"`
	Count int   `json:"count"`
}

type BoxEventGetTopInfoResponse struct {
	AdditionalBoxProgressPoint int                        `json:"additional_box_progress_point"`
	SpecialRewardProgressPoint int                        `json:"special_reward_progress_point"`
	NowDropBoxCount            int                        `json:"now_drop_box_count"`
	ReceivedSpecialRewardIDs   []int                      `json:"received_special_reward_ids"`
	LimitRewardReceivedCount   []LimitRewardReceivedCount `json:"limit_reward_received_count"`
}

type BoxEventDropItemData struct {
	BoxDatasID     int   `json:"box_datas_id"`
	BoxItemDatasID int64 `json:"box_item_datas_id"`
}

type BoxEventSetDropBoxResponse struct {
	AdditionalBoxProgressPoint int                    `json:"additional_box_progress_point"`
	SpecialRewardProgressPoint int                    `json:"special_reward_progress_point"`
	NowDropBoxCount            int                    `json:"now_drop_box_count"`
	ReceivedBoxItemDatas       []BoxEventDropItemData `json:"received_box_item_datas"`
}

type BoxEventSetSpecialRewardResponse struct {
	ReceivedSpecialRewardIDs []int `json:"received_special_reward_ids"`
}
