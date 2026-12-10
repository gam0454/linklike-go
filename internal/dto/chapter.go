package dto

type ChapterRankInfo struct {
	CurrentRank  int64 `json:"current_rank"`
	CurrentPoint int64 `json:"current_point"`
	IsMaxRank    bool  `json:"is_max_rank"`
}

type ChapterCategoryInfo struct {
	CategoryID   int   `json:"category_id"`
	CurrentPoint int64 `json:"current_point"`
	MaxPoint     int64 `json:"max_point"`
	IsCapped     bool  `json:"is_capped"`
}

type ChapterHomeResponse struct {
	ChapterID    int                   `json:"chapter_id"`
	RankInfo     ChapterRankInfo       `json:"rank_info"`
	CategoryList []ChapterCategoryInfo `json:"category_list"`
}

type ChapterCategoryRequest struct {
	CategoryID int `json:"category_id"`
}

type ChapterCategoryResponse struct {
	CategoryInfo ChapterCategoryInfo  `json:"category_info"`
	MissionList  []ChapterMissionInfo `json:"mission_list"`
}

type ChapterMissionInfo struct {
	MissionID   int    `json:"mission_id"`
	Name        string `json:"name,omitempty"`
	AchieveNum  int64  `json:"achieve_num"`
	AchievedNum int64  `json:"achieved_num"`
	IsAchieved  bool   `json:"is_achieved"`
	IsReceived  bool   `json:"is_received"`
}

type ChapterReceiveRequest struct {
	MissionID int64 `json:"mission_id"`
}

type ChapterReceiveResponse struct {
	UpdatedCategory ChapterCategoryInfo `json:"updated_category"`
}

type ChapterGetPointRewardsListRequest struct {
	ChapterID int `json:"chapter_id"`
}

type ChapterGetPointRewardsRequest struct {
	ChapterID    int `json:"chapter_id"`
	CurrentPoint int `json:"current_point"`
}

type ChapterClaimPointRewardRequest struct {
	ChapterID            int `json:"chapter_id"`
	ChapterPointRewardID int `json:"chapter_point_reward_id"`
}

type ChapterGetPointRewardsListResponse struct {
	PointReward []ChapterPointRewardInfo `json:"point_reward"`
}

type ChapterPointRewardInfo struct {
	ChapterPointRewardsID int64               `json:"chapter_point_rewards_id"`
	RequiredPoint         int64               `json:"required_point"`
	Status                int64               `json:"status"`
	RewardDatas           []ChapterRewardData `json:"reward_datas"`
}

type ChapterRewardData struct {
	ChapterPointRewardDatasID int64 `json:"chapter_point_reward_datas_id"`
	ItemType                  int64 `json:"item_type"`
	ItemID                    int64 `json:"item_id"`
	Num                       int64 `json:"num"`
}
