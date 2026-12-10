package service

import (
	"encoding/json"
	"testing"

	"link-like-lovelive/internal/dto"
	"link-like-lovelive/internal/gamedata"
)

func TestArchiveDetailFromCaptures(t *testing.T) {
	str := func(s string) *string { return &s }
	with := &gamedata.Archive{ArchivesID: "w", Name: str("Ours"), Description: str("our text"), VideoURL: str("https://ours/video")}
	fes := &gamedata.Archive{ArchivesID: "f", Name: str("Fes"), ExternalLink: str("https://ours/fes.md"), VideoURL: str("https://ours/fes")}
	plain := &gamedata.Archive{ArchivesID: "p", Name: str("Plain")}
	tl := func(id string, ms int64) gamedata.ArchiveTimeline {
		return gamedata.ArchiveTimeline{SubmitNS: ms * 1e6, Raw: json.RawMessage(`{"timeline_id":"` + id + `"}`)}
	}
	store := &gamedata.Store{
		Archives: gamedata.NewArchiveStore(with, fes, plain),
		ArchiveDetails: map[string]*gamedata.ArchiveDetail{
			"w": {Kind: "with", Data: json.RawMessage(`{"title":"Theirs","video_url":"https://theirs","total_gift_pt":"1,000","live_location_id":41,
				"chapters":[{"name":"A","is_extra":false}],"timelines":[{"timeline_id":"t0"}]}`),
				Timelines: []gamedata.ArchiveTimeline{tl("a", 999_999), tl("b", 1_000_000), tl("c", 1_000_999), tl("d", 1_001_000)}},
			"f": {Kind: "fes", Data: json.RawMessage(`{"total_play_time_second":3780,"ticket_rank":1}`),
				Timelines: []gamedata.ArchiveTimeline{tl("x", 5_000_500)}},
		},
	}
	s := NewArchiveService(store, nil)

	w, err := s.GetWithArchiveData(&dto.GetWithArchiveDataRequest{ArchivesID: "w"})
	if err != nil {
		t.Fatal(err)
	}
	if *w.Title != "Ours" || *w.Description != "our text" || *w.VideoURL != "https://ours/video" {
		t.Errorf("own fields replaced: title %q description %q video %q", *w.Title, *w.Description, *w.VideoURL)
	}
	if w.TotalGiftPt == nil || *w.TotalGiftPt != "1,000" || w.LiveLocationID != 41 || len(w.Chapters) != 1 || len(w.Timelines) != 1 {
		t.Errorf("captured fields not used: %+v", w)
	}

	ids := func(raws []json.RawMessage) (out []string) {
		for _, r := range raws {
			var v struct {
				TimelineID string `json:"timeline_id"`
			}
			json.Unmarshal(r, &v)
			out = append(out, v.TimelineID)
		}
		return out
	}
	info, err := s.WithliveInfo("w", 1000)
	if err != nil || len(info.Timelines) != 2 || ids(info.Timelines)[0] != "b" || ids(info.Timelines)[1] != "c" {
		t.Fatalf("withlive_info at 1000 = %v, %v; want [b c]", ids(info.Timelines), err)
	}
	if info, _ := s.WithliveInfo("p", 1000); len(info.Timelines) != 0 {
		t.Fatalf("archive without detail gave timelines %v", ids(info.Timelines))
	}

	f, err := s.GetFesArchiveData(&dto.GetFesArchiveDataRequest{ArchivesID: "f"})
	if err != nil || f.TotalPlayTimeSecond != 3780 || *f.ArchiveURL != "https://ours/fes.md" || len(f.CharacterIDs) == 0 {
		t.Fatalf("fes data = %+v, %v", f, err)
	}
	ft, err := s.GetFesTimelineData(&dto.GetFesTimelineDataRequest{ArchivesID: "f", TimelineUnixtime: 5000})
	if err != nil || len(ft.Timelines) != 1 {
		t.Fatalf("fes timelines = %v, %v", ids(ft.Timelines), err)
	}
	// A With×MEETS id asked as Fes×LIVE gets nothing captured.
	if ft, _ := s.GetFesTimelineData(&dto.GetFesTimelineDataRequest{ArchivesID: "w", TimelineUnixtime: 1000}); len(ft.Timelines) != 0 {
		t.Fatalf("with archive as fes gave %v", ids(ft.Timelines))
	}
}

func TestArchiveDetailLeavesArchiveAlone(t *testing.T) {
	name, video := "Ours", "https://ours/video"
	a := &gamedata.Archive{ArchivesID: "w", Name: &name, VideoURL: &video}
	store := &gamedata.Store{
		Archives:       gamedata.NewArchiveStore(a),
		ArchiveDetails: map[string]*gamedata.ArchiveDetail{"w": {Kind: "with", Data: json.RawMessage(`{"title":"Theirs","video_url":"https://theirs"}`)}},
	}
	if _, err := NewArchiveService(store, nil).GetWithArchiveData(&dto.GetWithArchiveDataRequest{ArchivesID: "w"}); err != nil {
		t.Fatal(err)
	}
	if *a.Name != "Ours" || *a.VideoURL != "https://ours/video" {
		t.Fatalf("archive changed: name %q video %q", *a.Name, *a.VideoURL)
	}
}
