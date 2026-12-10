package service

import (
	"errors"
	"fmt"
	"math/rand/v2"
	"slices"
	"time"

	"link-like-lovelive/internal/dto"
	"link-like-lovelive/internal/gamedata"
	"link-like-lovelive/internal/userdata"
)

// boxDropOddsBase is what BoxDropOdds and the box and item odds are out of
// (BoxDropOdds is out of 10000; box and item odds are weights).
const boxDropOddsBase = 10000

// boxDropLimitResetDaily is the BoxDropLimitResetType of a daily drop
// limit.
const boxDropLimitResetDaily = 1

type BoxEventService struct {
	store *gamedata.Store
	users userdata.Store
	rng   func(n int) int // rand.IntN; tests replace it
}

func NewBoxEventService(store *gamedata.Store, users userdata.Store) *BoxEventService {
	return &BoxEventService{store: store, users: users, rng: rand.IntN}
}

func (s *BoxEventService) event(api string, id int) (*gamedata.BoxEventSeriesRecord, error) {
	e, ok := s.store.BoxEventSeries[id]
	if !ok {
		return nil, fmt.Errorf("%s: no box event %d: %w", api, id, ErrBadRequest)
	}
	return e, nil
}

// openEvent is event for one running at now.
func (s *BoxEventService) openEvent(api string, id int, now time.Time) (*gamedata.BoxEventSeriesRecord, error) {
	e, err := s.event(api, id)
	if err == nil && !released(e.StartTime, e.EndTime, now) {
		err = fmt.Errorf("%s: box event %d is not running: %w", api, id, ErrBadRequest)
	}
	return e, err
}

// dropDay is the drop limit period of e at now: the game day for a daily
// limit, else "" (the whole event).
func dropDay(e *gamedata.BoxEventSeriesRecord, now time.Time) string {
	if e.BoxDropLimitResetType == boxDropLimitResetDaily {
		return gameDayOf(now)
	}
	return ""
}

func (s *BoxEventService) state(u *userdata.User, e *gamedata.BoxEventSeriesRecord, now time.Time) (*userdata.BoxEventState, error) {
	st, err := s.users.BoxEvent(u.ID, e.ID)
	if err != nil {
		return nil, err
	}
	if day := dropDay(e, now); st.Day != day {
		st.Day, st.DayCount = day, 0
	}
	return st, nil
}

// GetTopInfo is box_event/get_top_info: u's progress in box event id and
// how often u drew each box item that has a limit.
func (s *BoxEventService) GetTopInfo(u *userdata.User, id int) (dto.BoxEventGetTopInfoResponse, error) {
	e, err := s.event("box_event/get_top_info", id)
	if err != nil {
		return dto.BoxEventGetTopInfoResponse{}, err
	}
	st, err := s.state(u, e, time.Now())
	if err != nil {
		return dto.BoxEventGetTopInfoResponse{}, err
	}
	out := dto.BoxEventGetTopInfoResponse{
		AdditionalBoxProgressPoint: st.AdditionalPoint,
		SpecialRewardProgressPoint: st.SpecialPoint,
		NowDropBoxCount:            st.DayCount,
		ReceivedSpecialRewardIDs:   st.ReceivedSpecials,
		LimitRewardReceivedCount:   []dto.LimitRewardReceivedCount{},
	}
	for _, b := range s.store.BoxDatas[e.ID] {
		for _, it := range s.store.BoxItemDatas[b.ID] {
			if n := st.ItemCounts[it.ID]; it.RewardLimitNum > 0 && n > 0 {
				out.LimitRewardReceivedCount = append(out.LimitRewardReceivedCount, dto.LimitRewardReceivedCount{ID: int64(it.ID), Count: n})
			}
		}
	}
	return out, nil
}

// pick returns the index of the entry drawn by weights (-1 if all are 0).
func (s *BoxEventService) pick(weights []int) int {
	total := 0
	for _, w := range weights {
		total += max(w, 0)
	}
	if total == 0 {
		return -1
	}
	r := s.rng(total)
	for i, w := range weights {
		if r < max(w, 0) {
			return i
		}
		r -= max(w, 0)
	}
	return -1
}

// draw opens box b for u: an item by odds among those u has not drawn
// their limit of. It updates st (progress and item counts) and g.
func (s *BoxEventService) draw(e *gamedata.BoxEventSeriesRecord, b *gamedata.BoxDatasRecord, st *userdata.BoxEventState, targets map[int]bool,
	g *userdata.Grant, out *[]dto.BoxEventDropItemData, drawn *[]int) {
	st.AdditionalPoint += b.AddBoxProgressValue
	if targets[b.ID] {
		st.SpecialPoint++
	}
	items := s.store.BoxItemDatas[b.ID]
	weights := make([]int, len(items))
	for i, it := range items {
		if it.RewardLimitNum == 0 || st.ItemCounts[it.ID] < it.RewardLimitNum {
			weights[i] = it.Odds
		}
	}
	i := s.pick(weights)
	if i < 0 {
		return
	}
	it := items[i]
	st.ItemCounts[it.ID]++
	*drawn = append(*drawn, it.ID)
	addReward(s.store, g, it.ItemType, it.ItemID, it.ItemNum, fmt.Sprintf("box event %d box item %d", e.ID, it.ID))
	*out = append(*out, dto.BoxEventDropItemData{BoxDatasID: b.ID, BoxItemDatasID: int64(it.ID)})
}

// SetDropBox is box_event/set_drop_box: for each live u finished since the
// last call, a box drops with BoxDropOdds (up to the drop limit) and is
// opened; every AddBoxProgressCount box progress also opens the bonus box.
// The items go straight to u.
func (s *BoxEventService) SetDropBox(u *userdata.User, req *dto.BoxEventSeriesRequest) (dto.BoxEventSetDropBoxResponse, error) {
	now := time.Now()
	e, err := s.openEvent("box_event/set_drop_box", req.BoxEventSeriesID, now)
	if err != nil {
		return dto.BoxEventSetDropBoxResponse{}, err
	}
	st, err := s.state(u, e, now)
	if err != nil {
		return dto.BoxEventSetDropBoxResponse{}, err
	}
	boxes := s.store.BoxDatas[e.ID]
	weights := make([]int, len(boxes))
	var bonus *gamedata.BoxDatasRecord
	for i := range boxes {
		weights[i] = boxes[i].Odds
		if boxes[i].ID == e.AddBoxDatasID {
			bonus = &boxes[i]
		}
	}
	targets := e.SpecialTargets()
	got := []dto.BoxEventDropItemData{}
	var drawn []int
	g := &userdata.Grant{}
	for range st.Chances {
		if e.BoxDropLimit > 0 && st.DayCount >= e.BoxDropLimit {
			break
		}
		if s.rng(boxDropOddsBase) >= e.BoxDropOdds {
			continue
		}
		i := s.pick(weights)
		if i < 0 {
			break
		}
		st.DayCount++
		s.draw(e, &boxes[i], st, targets, g, &got, &drawn)
		for bonus != nil && e.AddBoxProgressCount > 0 && st.AdditionalPoint >= e.AddBoxProgressCount {
			before := st.AdditionalPoint
			s.draw(e, bonus, st, targets, g, &got, &drawn)
			if st.AdditionalPoint >= before { // a bonus box must use up progress
				st.AdditionalPoint = before - e.AddBoxProgressCount
			}
		}
	}
	err = s.users.SaveBoxDraw(u.ID, e.ID, st.Chances, st, drawn, g)
	if errors.Is(err, userdata.ErrNotEnough) {
		return dto.BoxEventSetDropBoxResponse{}, fmt.Errorf("box_event/set_drop_box: drawn twice at once: %w", ErrBadRequest)
	}
	if err != nil {
		return dto.BoxEventSetDropBoxResponse{}, err
	}
	return dto.BoxEventSetDropBoxResponse{
		AdditionalBoxProgressPoint: st.AdditionalPoint,
		SpecialRewardProgressPoint: st.SpecialPoint,
		NowDropBoxCount:            st.DayCount,
		ReceivedBoxItemDatas:       got,
	}, nil
}

// reachedSpecialRewards lists the special rewards of e reached with point
// counted boxes, in order: each needs its SpecialRewardProgressCount after
// the one before, and once the others are reached the loop ones repeat.
func (s *BoxEventService) reachedSpecialRewards(e *gamedata.BoxEventSeriesRecord, point int) []int {
	var out []int
	var loop []gamedata.SpecialRewardProgressDatasRecord
	need := 0
	for _, r := range s.store.SpecialRewardProgress[e.ID] {
		if r.IsLoop != 0 {
			loop = append(loop, r)
			continue
		}
		need += r.SpecialRewardProgressCount
		if need > point {
			return out
		}
		out = append(out, r.ID)
	}
	if !slices.ContainsFunc(loop, func(r gamedata.SpecialRewardProgressDatasRecord) bool { return r.SpecialRewardProgressCount > 0 }) {
		return out
	}
	for {
		for _, r := range loop {
			need += r.SpecialRewardProgressCount
			if need > point {
				return out
			}
			out = append(out, r.ID)
		}
	}
}

// SetSpecialReward is box_event/set_special_reward: u receives every
// special reward reached but not yet received; the response lists all
// received so far. The rewards go straight to u.
func (s *BoxEventService) SetSpecialReward(u *userdata.User, req *dto.BoxEventSeriesRequest) (dto.BoxEventSetSpecialRewardResponse, error) {
	now := time.Now()
	e, err := s.event("box_event/set_special_reward", req.BoxEventSeriesID)
	if err != nil {
		return dto.BoxEventSetSpecialRewardResponse{}, err
	}
	st, err := s.state(u, e, now)
	if err != nil {
		return dto.BoxEventSetSpecialRewardResponse{}, err
	}
	reached := s.reachedSpecialRewards(e, st.SpecialPoint)
	if len(reached) <= len(st.ReceivedSpecials) {
		return dto.BoxEventSetSpecialRewardResponse{ReceivedSpecialRewardIDs: st.ReceivedSpecials}, nil
	}
	fresh := reached[len(st.ReceivedSpecials):]
	byID := map[int]gamedata.SpecialRewardProgressDatasRecord{}
	for _, r := range s.store.SpecialRewardProgress[e.ID] {
		byID[r.ID] = r
	}
	g := &userdata.Grant{}
	for _, id := range fresh {
		r := byID[id]
		addReward(s.store, g, r.SpecialRewardItemType, r.SpecialRewardItemID, r.SpecialRewardItemIDNum, fmt.Sprintf("box event %d special reward %d", e.ID, id))
	}
	err = s.users.ReceiveBoxSpecialRewards(u.ID, e.ID, len(st.ReceivedSpecials), fresh, g)
	if errors.Is(err, userdata.ErrConflict) {
		return dto.BoxEventSetSpecialRewardResponse{}, fmt.Errorf("box_event/set_special_reward: received twice at once: %w", ErrBadRequest)
	}
	if err != nil {
		return dto.BoxEventSetSpecialRewardResponse{}, err
	}
	return dto.BoxEventSetSpecialRewardResponse{ReceivedSpecialRewardIDs: append(st.ReceivedSpecials, fresh...)}, nil
}

// addBoxDropChances gives u a box draw in every box event running at now,
// for a finished live.
func addBoxDropChances(store *gamedata.Store, users userdata.Store, u *userdata.User, now time.Time) error {
	for _, e := range store.BoxEventSeries {
		if released(e.StartTime, e.EndTime, now) {
			if err := users.AddBoxDropChance(u.ID, e.ID); err != nil {
				return err
			}
		}
	}
	return nil
}
