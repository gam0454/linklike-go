package service

import (
	"slices"
	"testing"
	"time"

	"link-like-lovelive/internal/dto"
	"link-like-lovelive/internal/enums"
	"link-like-lovelive/internal/gamedata"
	"link-like-lovelive/internal/userdata"
)

// The official set_finish of 2026-06-30 (rate 2, campaigns 80-82 ×3):
// drops ×30 (1 → 30, Style Pt. 200 → 6000), mastery ×60 (6 → 360) and
// applied_campaign_types [3 5 6].
func TestRhythmGameDropsMatchCapture(t *testing.T) {
	now := time.Date(2026, 6, 29, 16, 25, 0, 0, time.UTC)
	start, end := now.Add(-time.Hour), now.Add(time.Hour)
	store := &gamedata.Store{Items: gamedata.NewOrderedMap[int, *gamedata.ItemsRecord]()}
	store.Items.Put(3006111, &gamedata.ItemsRecord{ID: 3006111})
	store.Items.Put(3006001, &gamedata.ItemsRecord{ID: 3006001})
	store.Items.Put(stylePointItemID, &gamedata.ItemsRecord{ID: stylePointItemID})
	slot := func(id, odds int, d ...gamedata.MusicDropRewardDetailsRecord) *gamedata.MusicDropSlot {
		return &gamedata.MusicDropSlot{MusicDropRewardsRecord: gamedata.MusicDropRewardsRecord{ID: id, DropRewardSeriesID: 1, MusicDropRewardOdds: odds, StartTime: start, EndTime: end}, Details: d}
	}
	store.MusicDropSlots = map[int][]*gamedata.MusicDropSlot{1: {
		slot(101, 10000, gamedata.MusicDropRewardDetailsRecord{RewardType: 1, RewardItemID: 3006111, RewardNum: 2, Odds: 1}),
		slot(106, 200, gamedata.MusicDropRewardDetailsRecord{RewardType: 1, RewardItemID: 3006111, RewardNum: 1, Odds: 1}),
		slot(107, 6000, gamedata.MusicDropRewardDetailsRecord{RewardType: 1, RewardItemID: 3006001, RewardNum: 1, Odds: 1, IsRestrictAFKDrop: 1}),
		slot(108, 10000, gamedata.MusicDropRewardDetailsRecord{RewardType: 3, RewardItemID: stylePointItemID, RewardNum: 200, Odds: 1, IsRestrictAFKDrop: 1}),
	}}
	for i, c := range []int{int(enums.CampaignTypeItemDropNumMultiply), int(enums.CampaignTypeStylePointAdd), int(enums.CampaignTypeLearningLiveExpUp)} {
		store.Campaigns = append(store.Campaigns, gamedata.CampaignRecord{ID: 80 + i, CampaignType: c, TargetContents: campaignTargetRhythmGame, EffectValue: 300, StartTime: start, EndTime: end})
	}
	store.Campaigns = append(store.Campaigns, gamedata.CampaignRecord{ID: 79, CampaignType: int(enums.CampaignTypeLearningLiveExpUp), TargetContents: campaignTargetLearning, EffectValue: 500, StartTime: start, EndTime: end})

	drop, mastery := rhythmGameCoefficients(&userdata.Live{StaminaMagnification: 2})
	if drop != 10 || mastery != 20 {
		t.Fatalf("coefficients = %d/%d, want 10/20", drop, mastery)
	}
	rates, applied := rhythmGameCampaigns(store, now)
	if !slices.Equal(applied, []enums.CampaignType{3, 5, 6}) {
		t.Fatalf("applied = %v", applied)
	}
	if got := 6 * mastery * campaignRate(rates, enums.CampaignTypeLearningLiveExpUp) / 100; got != 360 {
		t.Errorf("mastery exp = %d, want 360", got)
	}

	// rng: the slot roll is the first call, then the reward pick.
	s := &RhythmGameService{store: store, rng: func(n int) int {
		if n == rhythmGameDropOddsDenom {
			return 5000 // slot 106 (2%) misses, the others hit
		}
		return 0
	}}
	chart := &gamedata.MusicScoresRecord{NormalDropRewardSeriesID: 1}
	rewards, items := s.rollDrops(chart, 1, false, true, drop, rates, now)
	want := []dto.RhythmGameReward{{RewardType: 1, RewardItemID: 3006111, RewardNum: 60}, {RewardType: 1, RewardItemID: 3006001, RewardNum: 30}, {RewardType: 3, RewardItemID: stylePointItemID, RewardNum: 6000}}
	if !slices.Equal(rewards, want) || len(items) != 3 || items[2].Num != 6000 {
		t.Errorf("drops = %+v (items %+v), want %+v", rewards, items, want)
	}
	// An auto play cannot get the AFK restricted drops.
	if rewards, _ := s.rollDrops(chart, 1, true, true, drop, rates, now); len(rewards) != 1 {
		t.Errorf("auto drops = %+v, want only the unrestricted one", rewards)
	}
	// No play points spent and not cleared: no スタイルPt.
	if rewards, _ := s.rollDrops(chart, 1, false, false, drop, rates, now); len(rewards) != 2 || slices.ContainsFunc(rewards, func(r dto.RhythmGameReward) bool { return r.RewardItemID == stylePointItemID }) {
		t.Errorf("drops without style points = %+v", rewards)
	}
	// No points consumed: drops ×1 but no mastery; a grand prix live has no drops.
	if d, m := rhythmGameCoefficients(&userdata.Live{}); d != 1 || m != 0 {
		t.Errorf("rate 0 coefficients = %d/%d", d, m)
	}
	if d, _ := rhythmGameCoefficients(&userdata.Live{StaminaMagnification: 1, GrandPrixSeriesID: 5}); d != 0 {
		t.Errorf("grand prix drop coefficient = %d", d)
	}
}
