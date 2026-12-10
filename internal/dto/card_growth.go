package dto

// Card growth checks and level ups (/v1/user/card).

type UserTrainingItem struct {
	ItemID int   `json:"item_id"`
	OwnNum int64 `json:"own_num"`
}

type RequiredItem struct {
	CostItemID1 int `json:"cost_item_id1"`
	CostNum1    int `json:"cost_num1"`
	CostItemID2 int `json:"cost_item_id2"`
	CostNum2    int `json:"cost_num2"`
	CostItemID3 int `json:"cost_item_id3"`
	CostNum3    int `json:"cost_num3"`
}

type CardIDRequest struct {
	DCardDatasID string `json:"d_card_datas_id"`
}

type CheckEvolutionResponse struct {
	IsPossible        bool               `json:"is_possible"`
	UserItemList      []UserTrainingItem `json:"user_item_list"`
	RequiredItemList  []RequiredItem     `json:"required_item_list"`
	NextMaxStyleLevel int64              `json:"next_max_style_level"`
}

type CheckLimitBreakResponse struct {
	IsPossible                bool               `json:"is_possible"`
	CurrentLimitBreakTimes    int64              `json:"current_limit_break_times"`
	SelectableLimitBreakTimes int64              `json:"selectable_limit_break_times"`
	UserItemList              []UserTrainingItem `json:"user_item_list"`
	RequiredItemList          []RequiredItem     `json:"required_item_list"`
}

type CheckSkillLevelUpRequest struct {
	DCardDatasID string `json:"d_card_datas_id"`
	SkillType    int    `json:"skill_type"`
}

type CheckSkillLevelUpResponse struct {
	IsPossible         bool               `json:"is_possible"`
	CurrentSkillLevel  int64              `json:"current_skill_level"`
	SelectableMaxLevel int64              `json:"selectable_max_level"`
	UserItemList       []UserTrainingItem `json:"user_item_list"`
	RequiredItemList   []RequiredItem     `json:"required_item_list"`
}

type SkillLevelUpRequest struct {
	DCardDatasID string `json:"d_card_datas_id"`
	SkillType    int    `json:"skill_type"`
	SkillLevel   int64  `json:"skill_level"`
}

type SkillLevelUpResponse struct {
	Result bool `json:"result"`
}

type LimitBreakRequest struct {
	DCardDatasID   string `json:"d_card_datas_id"`
	LimitBreakStep int64  `json:"limit_break_step"`
}

type LimitBreakResponse struct {
	Result bool `json:"result"`
}

type GetDetailRentalRequest struct {
	RentalCardDatasID int64 `json:"rental_card_datas_id"`
}

type GetDetailRentalResponse struct {
	RentalCardData RentalCardData `json:"rental_card_data"`
}
