package service

import (
	"errors"
	"testing"
	"time"

	"link-like-lovelive/internal/dto"
	"link-like-lovelive/internal/gamedata"
)

func TestCheerRankingList(t *testing.T) {
	now := time.Now().UTC().Truncate(time.Second)
	store := &gamedata.Store{
		CheerMembers: []gamedata.CheerMembersRecord{{ID: 1021, CharacterID: 1021}, {ID: 1022, CharacterID: 1022}},
		CheerRankings: map[int][]gamedata.CheerRankingsRecord{1021: {
			{ID: 1, CharacterID: 1021, StartTime: now.AddDate(0, -3, 0), EndTime: now.AddDate(0, -1, 0)},
			{ID: 2, CharacterID: 1021, StartTime: now.AddDate(0, -1, 1), EndTime: now.AddDate(0, 1, 0)},
		}},
		CheerRewards: map[int][]gamedata.CheerRewardsRecord{2: {
			{ID: 21, CheerRankingsID: 2, MinTargetNum: 1, MaxTargetNum: 1},
			{ID: 22, CheerRankingsID: 2, MinTargetNum: 2, MaxTargetNum: 10},
		}},
		CheerRewardDatas: map[int64][]gamedata.CheerRewardDatasRecord{21: {{ID: 211, CheerRewardsID: 21, ItemType: 10, ItemID: 5021041, Num: 1}}},
	}
	s := NewArchiveService(store, nil)
	cur, err := s.GetRankingList(&dto.ArchiveGetRankingListRequest{TargetPeriod: "current", MemberID: 1021})
	if err != nil {
		t.Fatal(err)
	}
	if cur.RankingStartTime == nil || *cur.RankingStartTime != now.AddDate(0, -1, 1).Format("2006-01-02T15:04:05Z") ||
		len(cur.CheerRewards) != 2 || cur.CheerRewards[0].CheerRewardsID != 21 || len(cur.CheerRewards[0].RewardDatas) != 1 ||
		cur.CheerRewards[1].RewardDatas == nil || cur.MyRankStatus != "not_participated" || cur.CheerRankings == nil {
		t.Errorf("current = %+v", cur)
	}
	prev, err := s.GetRankingList(&dto.ArchiveGetRankingListRequest{TargetPeriod: "previous", MemberID: 1021})
	if err != nil || prev.RankingEndTime == nil || len(prev.CheerRewards) != 0 {
		t.Errorf("previous = %+v, %v", prev, err)
	}
	none, err := s.GetRankingList(&dto.ArchiveGetRankingListRequest{TargetPeriod: "current", MemberID: 1022})
	if err != nil || none.RankingStartTime != nil || none.CheerRewards == nil {
		t.Errorf("no ranking = %+v, %v", none, err)
	}
	for _, bad := range []dto.ArchiveGetRankingListRequest{{TargetPeriod: "current", MemberID: 9999}, {TargetPeriod: "later", MemberID: 1021}} {
		if _, err := s.GetRankingList(&bad); !errors.Is(err, ErrBadRequest) {
			t.Errorf("%+v: err = %v, want ErrBadRequest", bad, err)
		}
	}
}
