package service

import (
	"fmt"
	"slices"
	"time"

	"link-like-lovelive/internal/dto"
	"link-like-lovelive/internal/enums"
	"link-like-lovelive/internal/gamedata"
	"link-like-lovelive/internal/util"
)

// GetRankingList is archive/get_ranking_list: a member's cheer ranking of
// the current or previous period (cheerrankings.tsv) and its rewards. Cheer
// points come from gifts in With×STATIONs, which are not taken, so nobody
// is ranked and the player has not taken part.
func (s *ArchiveService) GetRankingList(req *dto.ArchiveGetRankingListRequest) (dto.ArchiveGetRankingListResponse, error) {
	if !slices.ContainsFunc(s.store.CheerMembers, func(m gamedata.CheerMembersRecord) bool { return m.CharacterID == req.MemberID }) {
		return dto.ArchiveGetRankingListResponse{}, fmt.Errorf("archive/get_ranking_list: member %d has no cheer ranking: %w", req.MemberID, ErrBadRequest)
	}
	var previous bool
	switch req.TargetPeriod {
	case dto.CheerPeriodCurrent:
	case dto.CheerPeriodPrevious:
		previous = true
	default:
		return dto.ArchiveGetRankingListResponse{}, fmt.Errorf("archive/get_ranking_list: target_period %q: %w", req.TargetPeriod, ErrBadRequest)
	}
	resp := dto.ArchiveGetRankingListResponse{
		MyRankStatus:  dto.CheerRankNotParticipated,
		CheerRewards:  []dto.ArchiveCheerReward{},
		CheerRankings: []dto.ArchiveCheerRanking{},
	}
	r := s.store.CheerRanking(req.MemberID, time.Now(), previous)
	if r == nil {
		return resp, nil
	}
	start, end := util.FormatUTC(r.StartTime), util.FormatUTC(r.EndTime)
	resp.RankingStartTime, resp.RankingEndTime = &start, &end
	for _, rw := range s.store.CheerRewards[r.ID] {
		datas := []dto.ArchiveCheerRewardData{}
		for _, d := range s.store.CheerRewardDatas[rw.ID] {
			datas = append(datas, dto.ArchiveCheerRewardData{CheerRewardDatasID: d.ID, ItemType: enums.ItemType(d.ItemType), ItemID: d.ItemID, Num: d.Num})
		}
		resp.CheerRewards = append(resp.CheerRewards, dto.ArchiveCheerReward{
			CheerRewardsID: rw.ID, MinTargetNum: rw.MinTargetNum, MaxTargetNum: rw.MaxTargetNum, RewardDatas: datas,
		})
	}
	return resp, nil
}
