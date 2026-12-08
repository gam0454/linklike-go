package service

import (
	"path/filepath"
	"testing"
	"time"

	"link-like-lovelive/internal/gamedata"
	"link-like-lovelive/internal/userdata"
)

func TestChapterHome(t *testing.T) {
	users, err := userdata.OpenSQLite(filepath.Join(t.TempDir(), "user.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer users.Close()
	u, err := users.CreateUser(&userdata.NewUser{User: userdata.User{PlayerID: "P", DeviceSpecificID: "d", Name: "A"}})
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	chapters := gamedata.NewOrderedMap[int, *gamedata.ChaptersRecord]()
	chapters.Put(1, &gamedata.ChaptersRecord{ID: 1, StartTime: now.AddDate(0, -2, 0), EndTime: now.AddDate(0, -1, 0)})
	chapters.Put(2, &gamedata.ChaptersRecord{ID: 2, StartTime: now.AddDate(0, -1, 0), EndTime: now.AddDate(0, 0, -1)})
	chapters.Put(3, &gamedata.ChaptersRecord{ID: 3, StartTime: now.AddDate(0, 1, 0), EndTime: now.AddDate(0, 2, 0)})
	store := &gamedata.Store{
		Chapters: chapters,
		ChapterCategories: []gamedata.ChapterMissionCategorysRecord{
			{ID: 1, CategoryID: 1, LimitPoint: 3000},
			{ID: 2, CategoryID: 2, LimitPoint: 0},
		},
		ChapterRanks: []gamedata.ChapterRanksRecord{{ID: 1}, {ID: 2, RequirePoint: 2000}, {ID: 3, RequirePoint: 4000}},
	}
	s := NewChapterService(store, users)

	// No chapter running: the latest started one (2), rank 1 with no points.
	got, err := s.Home(u)
	if err != nil {
		t.Fatal(err)
	}
	if got.ChapterID != 2 || got.RankInfo.CurrentRank != 1 || got.RankInfo.IsMaxRank || len(got.CategoryList) != 2 {
		t.Fatalf("fresh home = %+v", got)
	}

	if err := users.AddChapterPoint(u.ID, 2, 1, 3000); err != nil {
		t.Fatal(err)
	}
	if err := users.AddChapterPoint(u.ID, 2, 2, 600); err != nil {
		t.Fatal(err)
	}
	if err := users.AddChapterPoint(u.ID, 2, 2, 600); err != nil {
		t.Fatal(err)
	}
	if err := users.AddChapterPoint(u.ID, 1, 1, 99); err != nil { // other chapter
		t.Fatal(err)
	}
	got, err = s.Home(u)
	if err != nil {
		t.Fatal(err)
	}
	c := got.CategoryList
	if got.RankInfo.CurrentPoint != 4200 || got.RankInfo.CurrentRank != 3 || !got.RankInfo.IsMaxRank ||
		c[0].CurrentPoint != 3000 || !c[0].IsCapped || c[0].MaxPoint != 3000 ||
		c[1].CurrentPoint != 1200 || c[1].IsCapped {
		t.Fatalf("home = %+v", got)
	}
}
