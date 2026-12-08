package dto

import "time"

type UserStamina struct {
	StaminaNow          int64      `json:"stamina_now"`
	StaminaMax          int64      `json:"stamina_max"`
	StaminaRecoveryTime *time.Time `json:"stamina_recovery_time"`
}

type OutQuestLiveStaminaRecoveryItem struct {
	DItemDatasID  string     `json:"d_item_datas_id"`
	ItemID        int        `json:"item_id"`
	ItemNum       int64      `json:"item_num"`
	LimitDateTime *time.Time `json:"limit_date_time"`
}

type StaminaUseJewelSetting struct {
	JewelStRecoveryCountLimit int64 `json:"jewel_st_recovery_count_limit"`
	Price                     int64 `json:"price"`
	EffectValue               int64 `json:"effect_value"`
}

type GetStaminaRecoveryInfoResponse struct {
	UserStamina          UserStamina                       `json:"user_stamina"`
	ItemList             []OutQuestLiveStaminaRecoveryItem `json:"item_list"`
	UseJewelSettings     []StaminaUseJewelSetting          `json:"use_jewel_settings"`
	JewelStRecoveryCount int64                             `json:"jewel_st_recovery_count"`
	StaminaLimit         int64                             `json:"stamina_limit"`
	MaxStRecoveryCount   int64                             `json:"max_st_recovery_count"`
}
