package gamedata

import (
	"database/sql"
	"encoding/json"
	"log"
	"sort"
	"time"
)

// ArchiveDetail is what the official server sent for a With×MEETS ("with")
// or Fes×LIVE ("fes") archive, copied from captures by cmd/archivedetail:
// the archive data response and the timelines seen, by submit time.
type ArchiveDetail struct {
	Kind      string
	Data      json.RawMessage
	Timelines []ArchiveTimeline
}

// ArchiveTimeline is a timeline entry as sent, with its submit time in
// Unix nanoseconds (the official server orders them by it).
type ArchiveTimeline struct {
	SubmitNS int64
	Raw      json.RawMessage
}

// Window is the timelines submitted in [from, from+length), at most limit
// of them, in submit order.
func (d *ArchiveDetail) Window(from time.Time, length time.Duration, limit int) []json.RawMessage {
	out := []json.RawMessage{}
	lo, hi := from.UnixNano(), from.Add(length).UnixNano()
	i := sort.Search(len(d.Timelines), func(i int) bool { return d.Timelines[i].SubmitNS >= lo })
	for ; i < len(d.Timelines) && d.Timelines[i].SubmitNS < hi && len(out) < limit; i++ {
		out = append(out, d.Timelines[i].Raw)
	}
	return out
}

func loadArchiveDetails(dbPath string) (map[string]*ArchiveDetail, error) {
	out := map[string]*ArchiveDetail{}
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, err
	}
	defer db.Close()
	var n int
	if err := db.QueryRow(`SELECT count(*) FROM sqlite_master WHERE type = 'table' AND name IN ('archive_details', 'archive_detail_timelines')`).Scan(&n); err != nil {
		return nil, err
	}
	if n < 2 {
		log.Printf("serverdata.db has no archive details (see cmd/archivedetail)")
		return out, nil
	}
	err = queryRows(db, `SELECT archives_id, kind, data_json FROM archive_details`, func(rs *sql.Rows) error {
		var id, kind, data string
		if err := rs.Scan(&id, &kind, &data); err != nil {
			return err
		}
		out[id] = &ArchiveDetail{Kind: kind, Data: json.RawMessage(data)}
		return nil
	})
	if err != nil {
		return nil, err
	}
	timelines := 0
	err = queryRows(db, `SELECT archives_id, submit_ns, json FROM archive_detail_timelines ORDER BY archives_id, submit_ns, timeline_id`, func(rs *sql.Rows) error {
		var id, raw string
		var ns int64
		if err := rs.Scan(&id, &ns, &raw); err != nil {
			return err
		}
		if d := out[id]; d != nil {
			d.Timelines = append(d.Timelines, ArchiveTimeline{SubmitNS: ns, Raw: json.RawMessage(raw)})
			timelines++
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	log.Printf("archive details Loading Completed (%d archives, %d timelines).", len(out), timelines)
	return out, nil
}
