package service

import (
	"time"

	"link-like-lovelive/internal/dto"
	"link-like-lovelive/internal/gamedata"
	"link-like-lovelive/internal/userdata"
)

// School idol stage stamina (プレイPt., per the fan wiki): lives spend it
// (a stage's use_num on a clear, as the official server does on
// set_finish) and it recovers 1 every 6 minutes up to the max: 100 plus
// one per プレイPt.上限アップ held. SIsCa (40 times a game day, 100 each,
// at rising prices) and the charge tickets recover it past the max, up
// to 999.
const (
	staminaBase          = 100
	staminaLimit         = 999
	staminaRecoverEvery  = 6 * time.Minute
	staminaMaxUpItemID   = 3001100
	staminaItemCategory  = 3 // items.tsv category of the charge tickets
	staminaJewelEffect   = 100
	staminaJewelMaxTimes = 40
)

// staminaJewelPrices is the SIsCa price of a recovery by how many were
// bought that game day (the price holds up to jewel_st_recovery_count_limit).
var staminaJewelPrices = []dto.StaminaUseJewelSetting{
	{JewelStRecoveryCountLimit: 3, Price: 50, EffectValue: staminaJewelEffect},
	{JewelStRecoveryCountLimit: 6, Price: 75, EffectValue: staminaJewelEffect},
	{JewelStRecoveryCountLimit: 10, Price: 100, EffectValue: staminaJewelEffect},
	{JewelStRecoveryCountLimit: 15, Price: 150, EffectValue: staminaJewelEffect},
	{JewelStRecoveryCountLimit: 20, Price: 200, EffectValue: staminaJewelEffect},
	{JewelStRecoveryCountLimit: 25, Price: 250, EffectValue: staminaJewelEffect},
	{JewelStRecoveryCountLimit: 30, Price: 300, EffectValue: staminaJewelEffect},
	{JewelStRecoveryCountLimit: 35, Price: 350, EffectValue: staminaJewelEffect},
	{JewelStRecoveryCountLimit: staminaJewelMaxTimes, Price: 400, EffectValue: staminaJewelEffect},
}

// staminaJewelPrice is the price of the nth (from 1) recovery of a day.
func staminaJewelPrice(n int) int64 {
	for _, p := range staminaJewelPrices {
		if int64(n) <= p.JewelStRecoveryCountLimit {
			return p.Price
		}
	}
	return staminaJewelPrices[len(staminaJewelPrices)-1].Price
}

// staminaState is a player's stamina at some time with their max.
type staminaState struct {
	userdata.Stamina
	Max int64
}

// currentStamina is u's stamina at now: the stored value (the max, counting
// from when u was created, if it was never changed) plus what recovered
// since, and the SIsCa recoveries of today.
func currentStamina(users userdata.Store, u *userdata.User, now time.Time) (staminaState, error) {
	up, err := itemCount(users, u, staminaMaxUpItemID)
	if err != nil {
		return staminaState{}, err
	}
	out := staminaState{Max: staminaBase + up}
	st, err := users.Stamina(u.ID)
	if err != nil {
		return staminaState{}, err
	}
	if st == nil {
		// The official server sends the account's creation time as
		// stamina_recovery_time until the stamina is first used.
		out.Now, out.UpdatedAt = out.Max, u.CreatedAt
	} else {
		out.Stamina = *st
	}
	if out.Now < out.Max && !out.UpdatedAt.IsZero() {
		if k := int64(now.Sub(out.UpdatedAt) / staminaRecoverEvery); k > 0 {
			out.Now = min(out.Now+k, out.Max)
			out.UpdatedAt = out.UpdatedAt.Add(time.Duration(k) * staminaRecoverEvery)
		}
	}
	if today := gameDayOf(now); out.JewelRecoveryDay != today {
		out.JewelRecoveryDay, out.JewelRecoveryCount = today, 0
	}
	return out, nil
}

// spent is st after spending n at now. Recovery counts from now if st was
// full; otherwise the time already toward the next point is kept.
func (st staminaState) spent(n int64, now time.Time) userdata.Stamina {
	out := st.Stamina
	if out.Now >= st.Max || out.UpdatedAt.IsZero() {
		out.UpdatedAt = now
	}
	out.Now = max(out.Now-n, 0)
	return out
}

func gameDayOf(t time.Time) string {
	day, _ := gameDay(t)
	return day
}

// staminaDTO is st as the client gets it. stamina_recovery_time is when it
// is full, as the official server sends it (a live finished at 15:39:37
// spending 10 of 100 sent 16:39:37, 10 × 6 minutes later): below the max,
// when the recovery counting from UpdatedAt reaches it; at the max, a past
// time (when it became full, or the account's creation); above the max,
// null, as official responses over the max are.
func staminaDTO(st staminaState) dto.UserStamina {
	out := dto.UserStamina{StaminaNow: st.Now, StaminaMax: st.Max}
	switch {
	case st.Now > st.Max || st.UpdatedAt.IsZero():
	case st.Now < st.Max:
		t := st.UpdatedAt.Add(time.Duration(st.Max-st.Now) * staminaRecoverEvery)
		out.StaminaRecoveryTime = &t
	default:
		t := st.UpdatedAt
		out.StaminaRecoveryTime = &t
	}
	return out
}

type OutQuestLiveService struct {
	store *gamedata.Store
	users userdata.Store
}

func NewOutQuestLiveService(store *gamedata.Store, users userdata.Store) *OutQuestLiveService {
	return &OutQuestLiveService{store: store, users: users}
}

// GetStaminaRecoveryInfo describes the stamina recovery screen: u's
// stamina, u's charge tickets and daily tickets and the SIsCa prices with
// today's count.
func (s *OutQuestLiveService) GetStaminaRecoveryInfo(u *userdata.User) (dto.GetStaminaRecoveryInfoResponse, error) {
	now := time.Now()
	st, err := currentStamina(s.users, u, now)
	if err != nil {
		return dto.GetStaminaRecoveryInfoResponse{}, err
	}
	items, err := s.users.Items(u.ID)
	if err != nil {
		return dto.GetStaminaRecoveryInfoResponse{}, err
	}
	list := []dto.OutQuestLiveStaminaRecoveryItem{}
	for _, it := range items {
		rec, ok := s.store.Items.Get(it.ItemID)
		if !ok || rec.ItemCategory != staminaItemCategory || it.Num <= 0 || (it.LimitDateTime != nil && !it.LimitDateTime.After(now)) {
			continue
		}
		list = append(list, dto.OutQuestLiveStaminaRecoveryItem{DItemDatasID: it.ID, ItemID: it.ItemID, ItemNum: int64(it.Num), LimitDateTime: it.LimitDateTime})
	}
	// The daily tickets, which the client tells by their empty
	// d_item_datas_id (StaminaHealType.Daily).
	daily, err := currentDailyTicket(s.users, u, now)
	if err != nil {
		return dto.GetStaminaRecoveryInfoResponse{}, err
	}
	list = append(list, dto.OutQuestLiveStaminaRecoveryItem{ItemID: dailyTicketItemID, ItemNum: daily.Num})
	return dto.GetStaminaRecoveryInfoResponse{
		UserStamina:          staminaDTO(st),
		ItemList:             list,
		UseJewelSettings:     staminaJewelPrices,
		JewelStRecoveryCount: int64(st.JewelRecoveryCount),
		StaminaLimit:         staminaLimit,
		MaxStRecoveryCount:   staminaJewelMaxTimes,
	}, nil
}
