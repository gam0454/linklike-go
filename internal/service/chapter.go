package service

import (
	"errors"
	"fmt"
	"time"

	"link-like-lovelive/internal/dto"
	"link-like-lovelive/internal/gamedata"
	"link-like-lovelive/internal/userdata"
	"link-like-lovelive/internal/util"
)

type ChapterService struct {
	store *gamedata.Store
	users userdata.Store
}

func NewChapterService(store *gamedata.Store, users userdata.Store) *ChapterService {
	return &ChapterService{store: store, users: users}
}

// Home is the chapter point screen of the current chapter: the player's
// points per mission category (max_point is the category's limit, 0 = none)
// and the rank their total reaches.
func (s *ChapterService) Home(u *userdata.User) (dto.ChapterHomeResponse, error) {
	resp := dto.ChapterHomeResponse{CategoryList: []dto.ChapterCategoryInfo{}}
	chapter := s.store.CurrentChapter(time.Now())
	if chapter == nil {
		return resp, nil
	}
	resp.ChapterID = chapter.ID
	points, err := s.users.ChapterPoints(u.ID, chapter.ID)
	if err != nil {
		return dto.ChapterHomeResponse{}, err
	}
	for i := range s.store.ChapterCategories {
		resp.CategoryList = append(resp.CategoryList, categoryInfo(&s.store.ChapterCategories[i], points))
	}
	total := totalChapterPoint(points)
	resp.RankInfo.CurrentPoint = total
	if rank, max := s.store.ChapterRank(total); rank != nil {
		resp.RankInfo.CurrentRank = int64(rank.ID)
		resp.RankInfo.IsMaxRank = max
	}
	return resp, nil
}

func totalChapterPoint(points map[int]int64) int64 {
	var total int64
	for _, p := range points {
		total += p
	}
	return total
}

func categoryInfo(c *gamedata.ChapterMissionCategorysRecord, points map[int]int64) dto.ChapterCategoryInfo {
	pt := points[c.CategoryID]
	return dto.ChapterCategoryInfo{
		CategoryID:   c.CategoryID,
		CurrentPoint: pt,
		MaxPoint:     c.LimitPoint,
		IsCapped:     c.LimitPoint > 0 && pt >= c.LimitPoint,
	}
}

// Chapter mission conditions counted from the cards owned: the cards of the
// chapter (its featured gacha's pick up series) owned, their skill level
// ups and their limit breaks.
const (
	chapterConditionCardGet        = 301
	chapterConditionCardSkillLevel = 302
	chapterConditionCardLimitBreak = 303
)

// chapterMissionProgress is u's progress on each mission of chapter, by
// mission id: the counted progress, or for the card conditions what u's
// cards reach now.
func (s *ChapterService) chapterMissionProgress(u *userdata.User, chapter *gamedata.ChaptersRecord) (map[int]userdata.ChapterMission, error) {
	saved, err := s.users.ChapterMissions(u.ID, chapter.ID)
	if err != nil {
		return nil, err
	}
	cards, err := s.chapterCardCounts(u, chapter.ID)
	if err != nil {
		return nil, err
	}
	for _, m := range s.store.ChapterMissionsOf(chapter) {
		if n, ok := cards[m.MissionConditionType]; ok {
			p := saved[m.ID]
			p.Progress = n
			saved[m.ID] = p
		}
	}
	return saved, nil
}

// chapterCardCounts counts the card conditions over u's cards of the
// chapter. A skill level of 0 counts as 1.
func (s *ChapterService) chapterCardCounts(u *userdata.User, chapterID int) (map[int]int64, error) {
	series := s.store.ChapterCardSeries(chapterID)
	cards, err := s.users.Cards(u.ID)
	if err != nil {
		return nil, err
	}
	out := map[int]int64{chapterConditionCardGet: 0, chapterConditionCardSkillLevel: 0, chapterConditionCardLimitBreak: 0}
	for _, c := range cards {
		card := s.store.CardData(c.CardDatasID)
		if card == nil || !series[card.CardSeriesID] {
			continue
		}
		out[chapterConditionCardGet]++
		out[chapterConditionCardSkillLevel] += int64(max(c.SpecialAppealLevel, 1) - 1 + max(c.SkillLevel, 1) - 1)
		out[chapterConditionCardLimitBreak] += int64(c.LimitBreakTimes)
	}
	return out, nil
}

// CategoryInfo is chapter/category_info: one category of the current
// chapter and its missions, in sort order.
func (s *ChapterService) CategoryInfo(u *userdata.User, req *dto.ChapterCategoryRequest) (dto.ChapterCategoryResponse, error) {
	chapter := s.store.CurrentChapter(time.Now())
	cat := s.store.ChapterCategory(req.CategoryID)
	if chapter == nil || cat == nil {
		return dto.ChapterCategoryResponse{}, fmt.Errorf("chapter/category_info: no category %d now: %w", req.CategoryID, ErrBadRequest)
	}
	points, err := s.users.ChapterPoints(u.ID, chapter.ID)
	if err != nil {
		return dto.ChapterCategoryResponse{}, err
	}
	progress, err := s.chapterMissionProgress(u, chapter)
	if err != nil {
		return dto.ChapterCategoryResponse{}, err
	}
	list := []dto.ChapterMissionInfo{}
	for _, m := range s.store.ChapterMissionsOf(chapter) {
		if m.ChapterMissionCategorysID != cat.CategoryID {
			continue
		}
		p := progress[m.ID]
		list = append(list, dto.ChapterMissionInfo{
			MissionID:   m.ID,
			Name:        m.Description,
			AchieveNum:  m.MissionConditionNum,
			AchievedNum: min(p.Progress, m.MissionConditionNum),
			IsAchieved:  p.Progress >= m.MissionConditionNum,
			IsReceived:  p.Received,
		})
	}
	return dto.ChapterCategoryResponse{CategoryInfo: categoryInfo(cat, points), MissionList: list}, nil
}

// ReceiveMissionPoint is chapter/receive_mission_point: u receives an
// achieved mission of the current chapter, whose points go to its category
// (up to the category's limit).
func (s *ChapterService) ReceiveMissionPoint(u *userdata.User, req *dto.ChapterReceiveRequest) (dto.ChapterReceiveResponse, error) {
	chapter := s.store.CurrentChapter(time.Now())
	if chapter == nil {
		return dto.ChapterReceiveResponse{}, fmt.Errorf("chapter/receive_mission_point: no chapter: %w", ErrBadRequest)
	}
	var m *gamedata.ChapterMissionsRecord
	missions := s.store.ChapterMissionsOf(chapter)
	for i := range missions {
		if int64(missions[i].ID) == req.MissionID {
			m = &missions[i]
		}
	}
	if m == nil {
		return dto.ChapterReceiveResponse{}, fmt.Errorf("chapter %d has no mission %d: %w", chapter.ID, req.MissionID, ErrBadRequest)
	}
	cat := s.store.ChapterCategory(m.ChapterMissionCategorysID)
	if cat == nil {
		return dto.ChapterReceiveResponse{}, fmt.Errorf("chapter mission %d: no category %d", m.ID, m.ChapterMissionCategorysID)
	}
	progress, err := s.chapterMissionProgress(u, chapter)
	if err != nil {
		return dto.ChapterReceiveResponse{}, err
	}
	if p := progress[m.ID]; p.Progress < m.MissionConditionNum || p.Received {
		return dto.ChapterReceiveResponse{}, fmt.Errorf("chapter mission %d: %+v of %d: %w", m.ID, p, m.MissionConditionNum, ErrBadRequest)
	}
	points, err := s.users.ChapterPoints(u.ID, chapter.ID)
	if err != nil {
		return dto.ChapterReceiveResponse{}, err
	}
	point := m.RewardSeasonPoint
	if cat.LimitPoint > 0 {
		point = max(min(point, cat.LimitPoint-points[cat.CategoryID]), 0)
	}
	err = s.users.ReceiveChapterMission(u.ID, chapter.ID, m.ID, cat.CategoryID, point)
	if errors.Is(err, userdata.ErrNotEnough) {
		return dto.ChapterReceiveResponse{}, fmt.Errorf("%v: %w", err, ErrBadRequest)
	}
	if err != nil {
		return dto.ChapterReceiveResponse{}, err
	}
	points[cat.CategoryID] += point
	return dto.ChapterReceiveResponse{UpdatedCategory: categoryInfo(cat, points)}, nil
}

// Chapter point reward statuses (the client's
// TPopupChapterPointPrize.PrizeReceiveStatus).
const (
	chapterRewardLocked   = 1
	chapterRewardAchieved = 2
	chapterRewardReceived = 3
)

// chapterPresentComment is the present comment of a chapter point reward
// whose text id is not in presenttexts.tsv.
const chapterPresentComment = "チャプターポイント報酬です。"

// pointRewards is the point reward list of chapterID for u.
func (s *ChapterService) pointRewards(u *userdata.User, chapterID int) (dto.ChapterGetPointRewardsListResponse, error) {
	if _, ok := s.store.Chapters.Get(chapterID); !ok {
		return dto.ChapterGetPointRewardsListResponse{}, fmt.Errorf("no chapter %d: %w", chapterID, ErrBadRequest)
	}
	points, err := s.users.ChapterPoints(u.ID, chapterID)
	if err != nil {
		return dto.ChapterGetPointRewardsListResponse{}, err
	}
	received, err := s.users.ChapterRewards(u.ID)
	if err != nil {
		return dto.ChapterGetPointRewardsListResponse{}, err
	}
	total := totalChapterPoint(points)
	out := dto.ChapterGetPointRewardsListResponse{PointReward: []dto.ChapterPointRewardInfo{}}
	for _, r := range s.store.ChapterPointRewards[chapterID] {
		info := dto.ChapterPointRewardInfo{
			ChapterPointRewardsID: int64(r.ID),
			RequiredPoint:         r.ChapterPoint,
			Status:                chapterRewardLocked,
			RewardDatas:           []dto.ChapterRewardData{},
		}
		switch {
		case received[r.ID]:
			info.Status = chapterRewardReceived
		case total >= r.ChapterPoint:
			info.Status = chapterRewardAchieved
		}
		for _, d := range s.store.ChapterPointRewardDetails[r.ID] {
			info.RewardDatas = append(info.RewardDatas, dto.ChapterRewardData{
				ChapterPointRewardDatasID: int64(d.ID),
				ItemType:                  int64(d.RewardType),
				ItemID:                    int64(d.RewardItemID),
				Num:                       int64(d.RewardNum),
			})
		}
		out.PointReward = append(out.PointReward, info)
	}
	return out, nil
}

// GetPointRewards is chapter/get_point_rewards: the point rewards of
// req.ChapterID and whether u reached or received them.
func (s *ChapterService) GetPointRewards(u *userdata.User, req *dto.ChapterGetPointRewardsListRequest) (dto.ChapterGetPointRewardsListResponse, error) {
	return s.pointRewards(u, req.ChapterID)
}

// claim sends the rewards ids (reached, not received) of chapterID to u's
// present box and returns the updated list.
func (s *ChapterService) claim(u *userdata.User, chapterID int, ids []int) (dto.ChapterGetPointRewardsListResponse, error) {
	now := time.Now()
	var presents []userdata.Present
	for _, id := range ids {
		for _, d := range s.store.ChapterPointRewardDetails[id] {
			comment, ok := s.store.PresentTexts[d.RewardTextID]
			if !ok {
				comment = chapterPresentComment
			}
			p := userdata.Present{ID: util.NewUUID(), ItemType: d.RewardType, ItemID: d.RewardItemID, Num: d.RewardNum, Comment: comment}
			if d.LifeTimeDay > 0 {
				limit := now.AddDate(0, 0, d.LifeTimeDay)
				p.ReceiptLimitTime = &limit
			}
			presents = append(presents, p)
		}
	}
	if len(ids) > 0 {
		err := s.users.ReceiveChapterRewards(u.ID, ids, presents)
		if errors.Is(err, userdata.ErrNotEnough) {
			return dto.ChapterGetPointRewardsListResponse{}, fmt.Errorf("%v: %w", err, ErrBadRequest)
		}
		if err != nil {
			return dto.ChapterGetPointRewardsListResponse{}, err
		}
	}
	return s.pointRewards(u, chapterID)
}

// ClaimPointReward is chapter/claim_point_reward: u receives one reached
// point reward of req.ChapterID.
func (s *ChapterService) ClaimPointReward(u *userdata.User, req *dto.ChapterClaimPointRewardRequest) (dto.ChapterGetPointRewardsListResponse, error) {
	list, err := s.pointRewards(u, req.ChapterID)
	if err != nil {
		return list, err
	}
	for _, r := range list.PointReward {
		if r.ChapterPointRewardsID == int64(req.ChapterPointRewardID) {
			if r.Status != chapterRewardAchieved {
				return dto.ChapterGetPointRewardsListResponse{}, fmt.Errorf("chapter point reward %d: status %d: %w", r.ChapterPointRewardsID, r.Status, ErrBadRequest)
			}
			return s.claim(u, req.ChapterID, []int{req.ChapterPointRewardID})
		}
	}
	return dto.ChapterGetPointRewardsListResponse{}, fmt.Errorf("chapter %d has no point reward %d: %w", req.ChapterID, req.ChapterPointRewardID, ErrBadRequest)
}

// ClaimPointRewards is chapter/claim_point_rewards: u receives every
// reached point reward of req.ChapterID (by the points saved here, not
// req.CurrentPoint).
func (s *ChapterService) ClaimPointRewards(u *userdata.User, req *dto.ChapterGetPointRewardsRequest) (dto.ChapterGetPointRewardsListResponse, error) {
	list, err := s.pointRewards(u, req.ChapterID)
	if err != nil {
		return list, err
	}
	var ids []int
	for _, r := range list.PointReward {
		if r.Status == chapterRewardAchieved {
			ids = append(ids, int(r.ChapterPointRewardsID))
		}
	}
	return s.claim(u, req.ChapterID, ids)
}

// Chapter mission conditions the server counts as they happen.
const (
	chapterConditionUsePlayPoint = 15
	chapterConditionLoginDays    = 91
)

// addChapterProgress adds delta to u's progress on the current chapter's
// unreached missions with condition cond.
func addChapterProgress(store *gamedata.Store, users userdata.Store, u *userdata.User, cond int, delta int64) error {
	if store.Chapters == nil || delta <= 0 {
		return nil
	}
	chapter := store.CurrentChapter(time.Now())
	if chapter == nil {
		return nil
	}
	var saved map[int]userdata.ChapterMission
	for _, m := range store.ChapterMissionsOf(chapter) {
		if m.MissionConditionType != cond {
			continue
		}
		if saved == nil {
			var err error
			if saved, err = users.ChapterMissions(u.ID, chapter.ID); err != nil {
				return err
			}
		}
		if saved[m.ID].Progress >= m.MissionConditionNum {
			continue
		}
		if err := users.AddChapterMissionProgress(u.ID, chapter.ID, m.ID, delta); err != nil {
			return err
		}
	}
	return nil
}

// countLoginDay counts the game day of now once toward u's total login
// days (the login count stickers) and the current chapter's login day
// missions.
func countLoginDay(store *gamedata.Store, users userdata.Store, u *userdata.User, now time.Time) error {
	day, _ := gameDay(now)
	if _, err := users.AddLoginDay(u.ID, day); err != nil {
		return err
	}
	if err := awardStickers(store, users, u, now); err != nil {
		return err
	}
	return countChapterLogin(store, users, u, now)
}

// countChapterLogin counts today (the game day) once on the current
// chapter's login day missions.
func countChapterLogin(store *gamedata.Store, users userdata.Store, u *userdata.User, now time.Time) error {
	if store.Chapters == nil {
		return nil
	}
	chapter := store.CurrentChapter(now)
	if chapter == nil {
		return nil
	}
	day, _ := gameDay(now)
	added, err := users.AddChapterDay(u.ID, chapter.ID, chapterConditionLoginDays, day)
	if err != nil || !added {
		return err
	}
	return addChapterProgress(store, users, u, chapterConditionLoginDays, 1)
}
