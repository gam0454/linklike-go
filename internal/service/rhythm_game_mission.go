package service

import (
	"errors"
	"fmt"
	"log"
	"time"

	"link-like-lovelive/internal/dto"
	"link-like-lovelive/internal/enums"
	"link-like-lovelive/internal/gamedata"
	"link-like-lovelive/internal/userdata"
	"link-like-lovelive/internal/util"
)

const (
	// musics.tsv release_condition_type 2: learned with Music Pt.
	// (items.tsv 3009000); release_condition_detail is how many.
	musicReleaseMusicPt = 2
	musicPtItemID       = 3009000
)

// SetMusic learns a song with Music Pt.: the song must be one learned that
// way and not learned yet. The response has the new song's entry and how
// much Music Pt. u holds now (the client sets its count to item_num).
func (s *RhythmGameService) SetMusic(u *userdata.User, req *dto.RhythmGameSetMusicRequest) (dto.RhythmGameSetMusicResponse, error) {
	m, ok := s.store.Musics.Get(req.MusicID)
	if !ok || m.ReleaseConditionType != musicReleaseMusicPt {
		return dto.RhythmGameSetMusicResponse{}, fmt.Errorf("music %d is not learned with Music Pt.: %w", req.MusicID, ErrBadRequest)
	}
	if _, ok := s.store.MusicScores.Get(req.MusicID); !ok {
		return dto.RhythmGameSetMusicResponse{}, fmt.Errorf("music %d has no charts: %w", req.MusicID, ErrBadRequest)
	}
	err := s.users.LearnMusic(u.ID, req.MusicID, musicPtItemID, int64(m.ReleaseConditionDetail))
	if errors.Is(err, userdata.ErrNotEnough) {
		return dto.RhythmGameSetMusicResponse{}, fmt.Errorf("%v: %w", err, ErrBadRequest)
	}
	if err != nil {
		return dto.RhythmGameSetMusicResponse{}, err
	}
	if err := countMission(s.store, s.users, u, enums.MissionConditionMusicReleaseCount); err != nil {
		return dto.RhythmGameSetMusicResponse{}, err
	}
	held, err := s.heldItem(u, musicPtItemID)
	if err != nil {
		return dto.RhythmGameSetMusicResponse{}, err
	}
	return dto.RhythmGameSetMusicResponse{
		MusicInfo:    rhythmGameMusic(req.MusicID, nil),
		ConsumedItem: held,
	}, nil
}

// heldItem is how many of itemID u holds, with the id of the stack without a
// deadline (else the first one; "" when none is left).
func (s *RhythmGameService) heldItem(u *userdata.User, itemID int) (dto.RhythmGameItemInfo, error) {
	items, err := s.users.Items(u.ID)
	if err != nil {
		return dto.RhythmGameItemInfo{}, err
	}
	info := dto.RhythmGameItemInfo{ItemID: itemID, ItemType: enums.ItemTypeItem}
	if it, ok := s.store.Items.Get(itemID); ok && it.ItemType == int(enums.ItemTypeAppResource) {
		info.ItemType = enums.ItemTypeAppResource
	}
	now := time.Now()
	for _, it := range items {
		if it.ItemID != itemID || (it.LimitDateTime != nil && !it.LimitDateTime.After(now)) {
			continue
		}
		info.ItemNum += it.Num
		if info.DItemDatasID == "" || it.LimitDateTime == nil {
			info.DItemDatasID = it.ID
		}
	}
	return info, nil
}

// ReceiveClassMission takes the rewards of every class of the class mission
// target_condition_type that u's progress reaches and u has not taken yet,
// in order; the rewards go straight to u's items. Nothing to take gives an
// empty list.
func (s *RhythmGameService) ReceiveClassMission(u *userdata.User, req *dto.RhythmGameReceiveClassMissionRequest) (dto.RhythmGameReceiveClassMissionResponse, error) {
	t := req.TargetConditionType
	if !t.Valid() {
		return dto.RhythmGameReceiveClassMissionResponse{}, fmt.Errorf("bad condition type %d: %w", t, ErrBadRequest)
	}
	saved, err := s.users.ClassMissions(u.ID)
	if err != nil {
		return dto.RhythmGameReceiveClassMissionResponse{}, err
	}
	m := saved[int(t)]
	now := time.Now()
	ids := []int{}
	to := m.ReceivedOrder
	g := &userdata.Grant{}
	for _, c := range s.store.ClassDatas[int(t)] {
		if c.OrderID <= m.ReceivedOrder {
			continue
		}
		if c.GoalCount > m.Progress || !released(c.ReleaseStartTime, c.ReleaseEndTime, now) {
			break
		}
		ids = append(ids, c.ID)
		to = c.OrderID
		for _, r := range s.store.ClassMissionRewards[c.ID] {
			addReward(s.store, g, r.RewardType, r.RewardItemID, r.RewardNum, fmt.Sprintf("class %d", c.ID))
		}
	}
	info := dto.RhythmGameClassMissionInfo{ConditionType: t, ProgressNum: m.Progress, ReceivedOrder: to}
	if len(ids) == 0 {
		return dto.RhythmGameReceiveClassMissionResponse{ReceivedClassDataIDs: ids, ClassMissionInfo: info}, nil
	}
	err = s.users.ReceiveClassMission(u.ID, int(t), m.ReceivedOrder, to, g)
	if errors.Is(err, userdata.ErrNotEnough) {
		return dto.RhythmGameReceiveClassMissionResponse{}, fmt.Errorf("%v: %w", err, ErrBadRequest)
	}
	if err != nil {
		return dto.RhythmGameReceiveClassMissionResponse{}, err
	}
	return dto.RhythmGameReceiveClassMissionResponse{ReceivedClassDataIDs: ids, ClassMissionInfo: info}, nil
}

// ReceiveTotalMission takes the rewards of every total mission reached and
// not taken yet, in order: a total mission is reached once every class
// mission's received class is at its order. The rewards go straight to u's
// items. Nothing to take gives an empty list.
func (s *RhythmGameService) ReceiveTotalMission(u *userdata.User) (dto.RhythmGameReceiveTotalMissionResponse, error) {
	saved, err := s.users.ClassMissions(u.ID)
	if err != nil {
		return dto.RhythmGameReceiveTotalMissionResponse{}, err
	}
	state, err := s.users.RhythmGameState(u.ID)
	if err != nil {
		return dto.RhythmGameReceiveTotalMissionResponse{}, err
	}
	lowest := -1 // the lowest received class order over every class mission
	for _, t := range enums.AllRhythmGameConditionTypes {
		if o := saved[int(t)].ReceivedOrder; lowest < 0 || o < lowest {
			lowest = o
		}
	}
	now := time.Now()
	from := state.ReceivedTotalMissionOrder
	to := from
	ids := []int{}
	g := &userdata.Grant{}
	for _, m := range s.store.TotalMissions {
		if m.OrderID <= from {
			continue
		}
		if m.ConditionRhythmGameClassDatasOrderID > lowest || !released(m.ReleaseStartTime, m.ReleaseEndTime, now) {
			break
		}
		ids = append(ids, m.ID)
		to = m.OrderID
		for _, r := range s.store.TotalMissionRewards[m.ID] {
			addReward(s.store, g, r.RewardType, r.RewardItemID, r.RewardNum, fmt.Sprintf("total mission %d", m.ID))
		}
	}
	if len(ids) > 0 {
		err = s.users.ReceiveTotalMission(u.ID, from, to, g)
		if errors.Is(err, userdata.ErrNotEnough) {
			return dto.RhythmGameReceiveTotalMissionResponse{}, fmt.Errorf("%v: %w", err, ErrBadRequest)
		}
		if err != nil {
			return dto.RhythmGameReceiveTotalMissionResponse{}, err
		}
	}
	return dto.RhythmGameReceiveTotalMissionResponse{ReceivedTotalMissionIDs: ids, ReceivedTotalMissionOrder: to}, nil
}

// released reports whether now is within a masterdata release period (a zero
// end means none).
func released(start, end, now time.Time) bool {
	return !now.Before(start) && (end.IsZero() || now.Before(end))
}

// addReward adds num of itemID (an enums.ItemType rewardType) to g: SIsCa
// as free jewels, items and app resources as item stacks. Other kinds are
// not granted yet.
func addReward(store *gamedata.Store, g *userdata.Grant, rewardType, itemID, num int, what string) {
	switch t := enums.ItemType(rewardType); {
	case itemID == freeSiscaItemID:
		g.JewelFree += int64(num)
	case t == enums.ItemTypeItem || t == enums.ItemTypeAppResource:
		if _, ok := store.Items.Get(itemID); !ok {
			log.Printf("%s: reward item %d is not in items.tsv; not granted", what, itemID)
			return
		}
		g.Items = append(g.Items, userdata.Item{ID: util.NewUUID(), ItemID: itemID, Num: num})
	default:
		log.Printf("%s: reward type %d (item %d) cannot be granted yet", what, rewardType, itemID)
	}
}
