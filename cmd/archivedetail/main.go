// Command archivedetail copies the archive detail data of With×MEETS and
// Fes×LIVE archives from official HAR captures into serverdata.db, tables
// archive_details and archive_detail_timelines. The masterdata archives
// table has the list entries only; the official server sends the rest in
// archive/get_with_archive_data, archive/get_fes_archive_data and the
// timeline windows of archive/withlive_info and
// archive/get_fes_timeline_data.
//
//	go run ./cmd/archivedetail [-db serverdata.db] capture.har...
//
// For each archive the latest data response is kept. The timeline windows
// (a second's worth from the requested time each) are merged by
// timeline_id into archive_detail_timelines, so a capture adds to what the
// table had; an archive's data row is replaced only by a newer capture.
package main

import (
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net/url"
	"os"
	"sort"
	"strings"
	"time"

	_ "modernc.org/sqlite"
)

type har struct {
	Log struct {
		Entries []struct {
			StartedDateTime string `json:"startedDateTime"`
			Request         struct {
				URL      string `json:"url"`
				PostData *struct {
					Text string `json:"text"`
				} `json:"postData"`
			} `json:"request"`
			Response struct {
				Status  int `json:"status"`
				Content struct {
					Text     string `json:"text"`
					Encoding string `json:"encoding"`
				} `json:"content"`
			} `json:"response"`
		} `json:"entries"`
	} `json:"log"`
}

// archive is what the captures hold for one archive.
type archive struct {
	kind      string // "with" or "fes"
	dataAt    string
	data      string
	timelines map[string]timeline // by timeline_id
}

type timeline struct {
	submitNS int64
	raw      json.RawMessage
}

func main() {
	dbPath := flag.String("db", "serverdata.db", "server data SQLite file")
	flag.Parse()
	if flag.NArg() == 0 {
		log.Fatal("usage: archivedetail [-db serverdata.db] capture.har...")
	}
	archives := map[string]*archive{}
	for _, path := range flag.Args() {
		if err := readHAR(path, archives); err != nil {
			log.Fatalf("%s: %v", path, err)
		}
	}
	ids := make([]string, 0, len(archives))
	for id, a := range archives {
		if a.data == "" {
			log.Printf("%s: %d timelines but no data response, skipped", id, len(a.timelines))
			continue
		}
		ids = append(ids, id)
	}
	if len(ids) == 0 {
		log.Fatal("no archive data in the captures")
	}
	sort.Strings(ids)
	if err := save(*dbPath, archives, ids); err != nil {
		log.Fatal(err)
	}
	for _, id := range ids {
		a := archives[id]
		fmt.Printf("%s (%s): data %s, %d timelines\n", id, a.kind, a.dataAt, len(a.timelines))
	}
}

func readHAR(path string, archives map[string]*archive) error {
	b, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	var h har
	if err := json.Unmarshal(b, &h); err != nil {
		return err
	}
	get := func(id string) *archive {
		a, ok := archives[id]
		if !ok {
			a = &archive{timelines: map[string]timeline{}}
			archives[id] = a
		}
		return a
	}
	for _, e := range h.Log.Entries {
		if e.Response.Status != 200 {
			continue
		}
		u, err := url.Parse(e.Request.URL)
		if err != nil {
			continue
		}
		var kind string
		switch {
		case strings.HasSuffix(u.Path, "/v1/archive/get_with_archive_data"):
			kind = "with"
		case strings.HasSuffix(u.Path, "/v1/archive/get_fes_archive_data"):
			kind = "fes"
		case strings.HasSuffix(u.Path, "/v1/archive/withlive_info"), strings.HasSuffix(u.Path, "/v1/archive/get_fes_timeline_data"):
		default:
			continue
		}
		text := e.Response.Content.Text
		if e.Response.Content.Encoding == "base64" {
			raw, err := base64.StdEncoding.DecodeString(text)
			if err != nil {
				return err
			}
			text = string(raw)
		}
		id := u.Query().Get("live_id")
		if e.Request.PostData != nil && e.Request.PostData.Text != "" {
			var body struct {
				ArchivesID string `json:"archives_id"`
			}
			if err := json.Unmarshal([]byte(e.Request.PostData.Text), &body); err == nil && body.ArchivesID != "" {
				id = body.ArchivesID
			}
		}
		if id == "" {
			continue
		}
		var resp struct {
			Timelines []json.RawMessage `json:"timelines"`
		}
		if err := json.Unmarshal([]byte(text), &resp); err != nil {
			return fmt.Errorf("%s: %w", u.Path, err)
		}
		a := get(id)
		if kind != "" {
			a.kind = kind
			if a.data == "" || e.StartedDateTime >= a.dataAt {
				a.dataAt, a.data = e.StartedDateTime, strings.TrimSpace(text)
			}
		}
		for _, raw := range resp.Timelines {
			var t struct {
				TimelineID string `json:"timeline_id"`
				SubmitTime string `json:"submit_time"`
			}
			if err := json.Unmarshal(raw, &t); err != nil || t.TimelineID == "" {
				return fmt.Errorf("%s: bad timeline %s", u.Path, raw)
			}
			at, err := time.Parse(time.RFC3339Nano, t.SubmitTime)
			if err != nil {
				return fmt.Errorf("%s: timeline %s: %w", u.Path, t.TimelineID, err)
			}
			a.timelines[t.TimelineID] = timeline{submitNS: at.UnixNano(), raw: raw}
		}
	}
	return nil
}

func save(dbPath string, archives map[string]*archive, ids []string) error {
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return err
	}
	defer db.Close()
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.Exec(`CREATE TABLE IF NOT EXISTS archive_details (
		archives_id TEXT PRIMARY KEY,
		kind        TEXT NOT NULL,
		captured_at TEXT NOT NULL,
		data_json   TEXT NOT NULL
	);
	CREATE TABLE IF NOT EXISTS archive_detail_timelines (
		archives_id TEXT    NOT NULL,
		timeline_id TEXT    NOT NULL,
		submit_ns   INTEGER NOT NULL, -- Unix nanoseconds: the official order
		json        TEXT    NOT NULL,
		PRIMARY KEY (archives_id, timeline_id)
	);`); err != nil {
		return err
	}
	for _, id := range ids {
		a := archives[id]
		if _, err := tx.Exec(`INSERT INTO archive_details (archives_id, kind, captured_at, data_json) VALUES (?, ?, ?, ?)
			ON CONFLICT (archives_id) DO UPDATE SET kind = excluded.kind, captured_at = excluded.captured_at, data_json = excluded.data_json
			WHERE excluded.captured_at >= archive_details.captured_at`, id, a.kind, a.dataAt, a.data); err != nil {
			return err
		}
		for tid, t := range a.timelines {
			if _, err := tx.Exec(`INSERT INTO archive_detail_timelines (archives_id, timeline_id, submit_ns, json) VALUES (?, ?, ?, ?)
				ON CONFLICT (archives_id, timeline_id) DO UPDATE SET submit_ns = excluded.submit_ns, json = excluded.json`,
				id, tid, t.submitNS, string(t.raw)); err != nil {
				return err
			}
		}
	}
	return tx.Commit()
}
