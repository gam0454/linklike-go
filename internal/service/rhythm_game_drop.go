package service

import (
	"log"
	"math/rand/v2"
	"time"

	"link-like-lovelive/internal/dto"
	"link-like-lovelive/internal/enums"
	"link-like-lovelive/internal/gamedata"
	"link-like-lovelive/internal/userdata"
	"link-like-lovelive/internal/util"
)

const (
	// campaignTargetRhythmGame is campaign.tsv's target_contents of the
	// rhythm game (whose campaigns say スクールアイドルショウ).
	campaignTargetRhythmGame = 800

	// The client's RhythmGameConsumePointPopup: a rate of 0-10 play points
	// steps, and a play that consumes points multiplies its rewards by
	// consumed points / RhythmGameRewardRateDivider (1 when none is
	// consumed). rhythmGamePointsPerRate is not in the client; 10 makes both
	// official results (rate 2: drops ×10, mastery ×20) come out.
	rhythmGameMaxRate       = 10
	rhythmGamePointsPerRate = 10
	rhythmGameRewardDivider = 2
	rhythmGameDropOddsDenom = 10000
	rhythmGameCampaignDenom = 100
	rhythmGameAFKRestricted = 1
)

// playPoints is the play points (quest stamina, プレイPt.) a finished live
// spends and the stamina after them (nil when none): the rate × 10 points
// set_start chose, or if u has fewer, what u has down to a multiple of 10
// (25 points at rate 10 spend 20). A retired live spends nothing, and a
// grand prix live has no rate to pay.
func (s *RhythmGameService) playPoints(u *userdata.User, live *userdata.Live, now time.Time) (int64, *userdata.Stamina, error) {
	want := int64(live.StaminaMagnification * rhythmGamePointsPerRate)
	if live.GrandPrixSeriesID != 0 || want <= 0 {
		return 0, nil, nil
	}
	cur, err := currentStamina(s.users, u, now)
	if err != nil {
		return 0, nil, err
	}
	paid := min(want, cur.Now/rhythmGamePointsPerRate*rhythmGamePointsPerRate)
	if paid <= 0 {
		return 0, nil, nil
	}
	st := cur.spent(paid, now)
	return paid, &st, nil
}

// rhythmGameCoefficients is a live's reward coefficients: drops (the
// client's reward coefficient) and mastery experience (consumed points).
// A live that spent no play points still drops (coefficient 1) but earns
// no mastery (楽曲習熟度 only when play points are spent). A grand prix
// live has no drops and its mastery is not multiplied.
func rhythmGameCoefficients(live *userdata.Live) (drop, mastery int) {
	if live.GrandPrixSeriesID != 0 {
		return 0, 1
	}
	points := live.StaminaMagnification * rhythmGamePointsPerRate
	if points <= 0 {
		return 1, 0
	}
	return points / rhythmGameRewardDivider, points
}

// rhythmGameCampaigns is the rhythm game campaigns running at now: the rate
// in percent of each campaign type (100 when none) and the applied types in
// campaign id order.
func rhythmGameCampaigns(store *gamedata.Store, now time.Time) (map[enums.CampaignType]int, []enums.CampaignType) {
	rates := map[enums.CampaignType]int{}
	applied := []enums.CampaignType{}
	for _, c := range store.Campaigns {
		if c.TargetContents != campaignTargetRhythmGame || now.Before(c.StartTime) || !now.Before(c.EndTime) {
			continue
		}
		t := enums.CampaignType(c.CampaignType)
		switch t {
		case enums.CampaignTypeItemDropNumMultiply, enums.CampaignTypeStylePointAdd, enums.CampaignTypeLearningLiveExpUp:
		default:
			continue
		}
		if _, ok := rates[t]; !ok {
			applied = append(applied, t)
		}
		rates[t] = max(rates[t], c.EffectValue)
	}
	return rates, applied
}

// campaignRate is rates' rate of t in percent (100 when not running).
func campaignRate(rates map[enums.CampaignType]int, t enums.CampaignType) int {
	if r, ok := rates[t]; ok && r > 0 {
		return r
	}
	return rhythmGameCampaignDenom
}

// rollDrops draws the drops of a live of chart on difficulty: each running
// slot of the chart's drop series drops with its odds, giving one of its
// rewards by weight (an auto play cannot get the AFK restricted ones). Each
// reward's number is multiplied by coefficient and the campaign of its kind
// (スタイルPt. for the style point item, item count otherwise). Without
// stylePoints a drawn style point reward is not given (スタイルPt. only
// for spent play points or a clear).
func (s *RhythmGameService) rollDrops(chart *gamedata.MusicScoresRecord, difficulty int, auto, stylePoints bool, coefficient int, rates map[enums.CampaignType]int, now time.Time) ([]dto.RhythmGameReward, []userdata.Item) {
	rewards := []dto.RhythmGameReward{}
	var items []userdata.Item
	if coefficient <= 0 {
		return rewards, nil
	}
	rng := s.rng
	if rng == nil {
		rng = rand.IntN
	}
	for _, slot := range s.store.MusicDropSlots[chart.DropRewardSeriesID(difficulty)] {
		if now.Before(slot.StartTime) || !now.Before(slot.EndTime) {
			continue
		}
		var pool []gamedata.MusicDropRewardDetailsRecord
		total := 0
		for _, d := range slot.Details {
			if d.Odds <= 0 || (auto && d.IsRestrictAFKDrop == rhythmGameAFKRestricted) {
				continue
			}
			pool = append(pool, d)
			total += d.Odds
		}
		if total == 0 || rng(rhythmGameDropOddsDenom) >= slot.MusicDropRewardOdds {
			continue
		}
		x := rng(total)
		d := pool[len(pool)-1]
		for _, p := range pool {
			if x < p.Odds {
				d = p
				break
			}
			x -= p.Odds
		}
		campaign := enums.CampaignTypeItemDropNumMultiply
		if d.RewardItemID == stylePointItemID {
			if !stylePoints {
				continue
			}
			campaign = enums.CampaignTypeStylePointAdd
		}
		num := d.RewardNum * coefficient * campaignRate(rates, campaign) / rhythmGameCampaignDenom
		rewards = append(rewards, dto.RhythmGameReward{RewardType: enums.ItemType(d.RewardType), RewardItemID: d.RewardItemID, RewardNum: num})
		if _, ok := s.store.Items.Get(d.RewardItemID); ok && d.RewardType != int(enums.ItemTypeCard) {
			items = append(items, userdata.Item{ID: util.NewUUID(), ItemID: d.RewardItemID, Num: num})
		} else {
			log.Printf("drop reward %d: item %d (type %d) is not granted", d.ID, d.RewardItemID, d.RewardType)
		}
	}
	return rewards, items
}
