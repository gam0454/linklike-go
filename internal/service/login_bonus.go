package service

import (
	"errors"
	"strconv"
	"time"

	"link-like-lovelive/internal/dto"
	"link-like-lovelive/internal/enums"
	"link-like-lovelive/internal/gamedata"
	"link-like-lovelive/internal/userdata"
	"link-like-lovelive/internal/util"
)

// LoginBonusService ports home/get_login_bonus: each game day (from 04:00
// JST) the first call gives the next day of every open login bonus as
// presents.
type LoginBonusService struct {
	store *gamedata.Store
	users userdata.Store
}

func NewLoginBonusService(store *gamedata.Store, users userdata.Store) *LoginBonusService {
	return &LoginBonusService{store: store, users: users}
}

// loginBonus is an open login bonus (regular or event).
type loginBonus struct {
	id, series int
	name       string
	loop       bool
	start, end time.Time
	event      bool
}

// keptRegularLoginBonusEnd is the end time sent for a regular login bonus
// kept open past its own end: the one the official server sent for the
// first regular login bonus (101001), which was meant to last.
var keptRegularLoginBonusEnd = time.Date(2030, 12, 31, 14, 59, 59, 0, time.UTC)

// open lists the login bonuses open at now: regular ones, then events.
// With no regular one open, the last one to start stays open (the
// service ended, and the client needs a login bonus to show when there
// is one to get).
func (s *LoginBonusService) open(now time.Time) []loginBonus {
	var out []loginBonus
	var last *gamedata.LoginBonusesRecord
	for i, r := range s.store.LoginBonuses {
		if !now.Before(r.StartTime) && now.Before(r.EndTime) {
			out = append(out, loginBonus{id: r.ID, series: r.LoginBonusRewardSeriesID, name: r.Name, loop: r.IsLoop == 1, start: r.StartTime, end: r.EndTime})
		}
		if !now.Before(r.StartTime) && (last == nil || !r.StartTime.Before(last.StartTime)) {
			last = &s.store.LoginBonuses[i]
		}
	}
	if len(out) == 0 && last != nil {
		end := last.EndTime
		if end.Before(keptRegularLoginBonusEnd) {
			end = keptRegularLoginBonusEnd
		}
		out = append(out, loginBonus{id: last.ID, series: last.LoginBonusRewardSeriesID, name: last.Name, loop: last.IsLoop == 1, start: last.StartTime, end: end})
	}
	for _, r := range s.store.EventLoginBonuses {
		if !now.Before(r.StartTime) && now.Before(r.EndTime) {
			out = append(out, loginBonus{id: r.ID, series: r.LoginBonusRewardSeriesID, name: r.Name, start: r.StartTime, end: r.EndTime, event: true})
		}
	}
	return out
}

// days is how many days b gives (its last reward day).
func (s *LoginBonusService) days(b loginBonus) int {
	rewards := s.store.LoginBonusRewards[b.series]
	if len(rewards) == 0 {
		return 0
	}
	return rewards[len(rewards)-1].DayCount
}

// nextDay is the day of b u gets on game day today (0 if none): the day
// after the last one received, starting over after the last day if b
// loops; none if it was received today or every day was.
func (s *LoginBonusService) nextDay(b loginBonus, st userdata.LoginBonus, today string) int {
	n := s.days(b)
	switch {
	case n == 0 || st.LastDay == today:
		return 0
	case b.loop:
		return st.Days%n + 1
	case st.Days < n:
		return st.Days + 1
	}
	return 0
}

// HasLoginBonus tells whether u has a login bonus to get today (home's
// is_login_bonus).
func (s *LoginBonusService) HasLoginBonus(u *userdata.User) (bool, error) {
	now := time.Now()
	today, _ := gameDay(now)
	states, err := s.users.LoginBonuses(u.ID)
	if err != nil {
		return false, err
	}
	for _, b := range s.open(now) {
		if s.nextDay(b, states[b.id], today) > 0 {
			return true, nil
		}
	}
	return false, nil
}

// GetLoginBonus gives u today's day of every open login bonus (as
// presents to receive within each reward's life time) and lists them: the
// regular ones, and the events not finished before today. Each lists its
// days with those received (is_get) and today's (is_now_get); a looping
// bonus shows the current round.
func (s *LoginBonusService) GetLoginBonus(u *userdata.User) (dto.HomeGetLoginBonusResponse, error) {
	now := time.Now()
	today, _ := gameDay(now)
	states, err := s.users.LoginBonuses(u.ID)
	if err != nil {
		return dto.HomeGetLoginBonusResponse{}, err
	}
	open := s.open(now)
	var ids []int
	var presents []userdata.Present
	for _, b := range open {
		day := s.nextDay(b, states[b.id], today)
		if day == 0 {
			continue
		}
		ids = append(ids, b.id)
		for _, r := range s.store.LoginBonusRewards[b.series] {
			if r.DayCount != day {
				continue
			}
			limit := now.AddDate(0, 0, r.LifeTimeDay)
			p := userdata.Present{
				ID: util.NewUUID(), ItemType: r.RewardType, ItemID: r.RewardID, Num: r.RewardNum,
				Comment: s.store.PresentTexts[r.RewardTextID],
			}
			if r.LifeTimeDay > 0 {
				p.ReceiptLimitTime = &limit
			}
			presents = append(presents, p)
		}
	}
	if len(ids) > 0 {
		err := s.users.ReceiveLoginBonuses(u.ID, today, ids, presents)
		if err != nil && !errors.Is(err, userdata.ErrNotEnough) { // ErrNotEnough: another request got them meanwhile
			return dto.HomeGetLoginBonusResponse{}, err
		}
		if states, err = s.users.LoginBonuses(u.ID); err != nil {
			return dto.HomeGetLoginBonusResponse{}, err
		}
	}
	out := dto.HomeGetLoginBonusResponse{LoginBonusList: []dto.LoginBonusPeriod{}, EventLoginBonusList: []dto.LoginBonusPeriod{}}
	for _, b := range open {
		st := states[b.id]
		n := s.days(b)
		gotToday := st.LastDay == today
		// The day reached in the current round.
		reached := st.Days
		if b.loop && n > 0 && reached > 0 {
			reached = (reached-1)%n + 1
		}
		if b.event && reached >= n && !gotToday {
			continue // finished before today
		}
		if b.event {
			out.EventLoginBonusList = append(out.EventLoginBonusList, s.period(b, reached, gotToday))
		} else {
			out.LoginBonusList = append(out.LoginBonusList, s.period(b, reached, gotToday))
		}
	}
	return out, nil
}

// period is login bonus b as the client lists it, days up to reached
// received, reached today if gotToday.
func (s *LoginBonusService) period(b loginBonus, reached int, gotToday bool) dto.LoginBonusPeriod {
	p := dto.LoginBonusPeriod{LoginBonusID: b.id, Name: b.name, StartTime: b.start, EndTime: b.end, Datas: []dto.LoginBonus{}}
	for _, r := range s.store.LoginBonusRewards[b.series] {
		if len(p.Datas) == 0 || p.Datas[len(p.Datas)-1].Count != r.DayCount {
			p.Datas = append(p.Datas, dto.LoginBonus{
				Count: r.DayCount, FileName: strconv.Itoa(r.RewardID),
				IsGet: r.DayCount <= reached, IsNowGet: gotToday && r.DayCount == reached,
				Rewards: []dto.LoginBonusReward{},
			})
		}
		d := &p.Datas[len(p.Datas)-1]
		t := enums.ItemType(r.RewardType)
		d.Rewards = append(d.Rewards, dto.LoginBonusReward{
			Name: s.store.PresentTexts[r.RewardTextID], Amount: r.RewardNum, RewardType: &t, RewardID: r.RewardID,
		})
	}
	return p
}
