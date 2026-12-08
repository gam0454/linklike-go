package service

import (
	"link-like-lovelive/internal/dto"
	"link-like-lovelive/internal/userdata"
)

// Stamina is not saved or spent yet: every player is always at full
// stamina, matching the user_stamina header the middleware sends (100/100).
const (
	staminaMax   = 100
	staminaLimit = 999 // most stamina a player can hold above the max (guess)
)

type OutQuestLiveService struct{}

func NewOutQuestLiveService() *OutQuestLiveService { return &OutQuestLiveService{} }

// GetStaminaRecoveryInfo describes the stamina recovery screen: full
// stamina (no recovery pending), no recovery items (items.tsv has none) and
// no jewel recovery offered.
func (s *OutQuestLiveService) GetStaminaRecoveryInfo(u *userdata.User) (dto.GetStaminaRecoveryInfoResponse, error) {
	return dto.GetStaminaRecoveryInfoResponse{
		UserStamina:          dto.UserStamina{StaminaNow: staminaMax, StaminaMax: staminaMax},
		ItemList:             []dto.OutQuestLiveStaminaRecoveryItem{},
		UseJewelSettings:     []dto.StaminaUseJewelSetting{},
		JewelStRecoveryCount: 0,
		StaminaLimit:         staminaLimit,
		MaxStRecoveryCount:   0,
	}, nil
}
