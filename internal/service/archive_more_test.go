package service

import (
	"errors"
	"testing"
	"time"

	"link-like-lovelive/internal/dto"
	"link-like-lovelive/internal/gamedata"
)

func TestArchiveSeasons(t *testing.T) {
	day := func(m, d int) time.Time { return time.Date(2025, time.Month(m), d, 0, 0, 0, 0, time.UTC) }
	seasons := gamedata.NewOrderedMap[int, *gamedata.SeasonsRecord]()
	seasons.Put(1, &gamedata.SeasonsRecord{ID: 1, StartTime: day(1, 1), EndTime: day(1, 31)})
	seasons.Put(2, &gamedata.SeasonsRecord{ID: 2, StartTime: day(2, 1), EndTime: day(2, 28)})
	seasons.Put(3, &gamedata.SeasonsRecord{ID: 3, StartTime: day(3, 1), EndTime: day(3, 31)})
	var list []*gamedata.Archive
	for i, d := range []time.Time{day(1, 5), day(1, 20), day(3, 2)} {
		list = append(list, &gamedata.Archive{ArchivesID: string(rune('a' + i)), LiveStartTime: d})
	}
	s := NewArchiveService(&gamedata.Store{Seasons: seasons, Archives: &gamedata.ArchiveStore{List: list}}, nil)
	r, err := s.GetSeasonList()
	if err != nil {
		t.Fatal(err)
	}
	if len(r.SeasonList) != 2 || r.SeasonList[0].SeasonID != 3 || r.SeasonList[0].ArchiveCount != 1 ||
		r.SeasonList[1].SeasonID != 1 || r.SeasonList[1].ArchiveCount != 2 {
		t.Errorf("seasons = %+v; want 3 (1 archive) then 1 (2)", r.SeasonList)
	}
	// The ported list keeps archives 10 to 25 of the result, so with three
	// archives the window is empty either way; check the filter itself.
	for _, a := range list {
		if got, want := inSeason(a, seasons.Values()[0]), a.ArchivesID != "c"; got != want {
			t.Errorf("inSeason(%s, 1) = %v", a.ArchivesID, got)
		}
	}
	if _, err := s.NoChannel("get_channel_movie_list")(&dto.LiveChannelRequest{LiveChannelsID: 1}); !errors.Is(err, ErrBadRequest) {
		t.Errorf("channel movies: err = %v", err)
	}
	if c, err := s.GetChannelList(); err != nil || c.ChannelList == nil || len(c.ChannelList) != 0 {
		t.Errorf("channels = %+v, %v", c, err)
	}
	if err := s.WithlivePrize("x"); !errors.Is(err, ErrBadRequest) {
		t.Errorf("withlive prize: err = %v", err)
	}
}
