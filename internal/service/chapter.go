package service

import (
	"time"

	"link-like-lovelive/internal/dto"
	"link-like-lovelive/internal/gamedata"
	"link-like-lovelive/internal/userdata"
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
	var total int64
	for _, c := range s.store.ChapterCategories {
		pt := points[c.CategoryID]
		total += pt
		resp.CategoryList = append(resp.CategoryList, dto.ChapterCategoryInfo{
			CategoryID:   c.CategoryID,
			CurrentPoint: pt,
			MaxPoint:     c.LimitPoint,
			IsCapped:     c.LimitPoint > 0 && pt >= c.LimitPoint,
		})
	}
	resp.RankInfo.CurrentPoint = total
	if rank, max := s.store.ChapterRank(total); rank != nil {
		resp.RankInfo.CurrentRank = int64(rank.ID)
		resp.RankInfo.IsMaxRank = max
	}
	return resp, nil
}
