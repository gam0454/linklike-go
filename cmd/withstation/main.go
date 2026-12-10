// Command withstation copies the With×STATION archives from official HAR
// captures into serverdata.db, tables withstations and
// withstation_list_fields. They are not in the masterdata: the official
// server sends them in archive/get_with_station_list (and archive/get_home),
// archive/get_with_station_data and withstation/withstation_info.
//
//	go run ./cmd/withstation [-db serverdata.db] capture.har...
//
// For each With×STATION the latest list entry and data response are kept.
// withstation_info answers a window of the timelines (the ones from the
// requested play time on, a second's worth, at most 100), so info_json is
// the latest response with the timelines of every capture merged into it,
// ordered by play time. A kind not in the captures keeps what the table had.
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

// latest is a JSON document and when it was captured.
type latest struct {
	at   string
	json string
}

func (l *latest) offer(at, doc string) {
	if l.json == "" || at >= l.at {
		l.at, l.json = at, doc
	}
}

// station is what the captures hold for one With×STATION.
type station struct {
	list, data, info latest
	timelines        map[string]timeline // by timeline_id
}

type timeline struct {
	playTimeMS int64
	raw        json.RawMessage
}

type captures struct {
	stations map[string]*station
	fields   map[string]*latest // filterable_characters, sortable_fields
}

func (c *captures) station(id string) *station {
	s, ok := c.stations[id]
	if !ok {
		s = &station{}
		c.stations[id] = s
	}
	return s
}

func main() {
	dbPath := flag.String("db", "serverdata.db", "server data SQLite file")
	flag.Parse()
	if flag.NArg() == 0 {
		log.Fatal("usage: withstation [-db serverdata.db] capture.har...")
	}
	c := &captures{stations: map[string]*station{}, fields: map[string]*latest{}}
	for _, path := range flag.Args() {
		if err := readHAR(path, c); err != nil {
			log.Fatalf("%s: %v", path, err)
		}
	}
	ids := make([]string, 0, len(c.stations))
	for id, s := range c.stations {
		if s.list.json == "" {
			log.Printf("%s: not in any With×STATION list, skipped", id)
			continue
		}
		ids = append(ids, id)
	}
	if len(ids) == 0 {
		log.Fatal("no With×STATION in the captures")
	}
	sort.Strings(ids)
	if err := save(*dbPath, c, ids); err != nil {
		log.Fatal(err)
	}
	for _, id := range ids {
		s := c.stations[id]
		fmt.Printf("%s: list %s, data %s, info %s\n", id, s.list.at, orNone(s.data.at), orNone(s.info.at))
	}
}

func orNone(s string) string {
	if s == "" {
		return "(none)"
	}
	return s
}

func readHAR(path string, c *captures) error {
	b, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	var h har
	if err := json.Unmarshal(b, &h); err != nil {
		return err
	}
	for _, e := range h.Log.Entries {
		if e.Response.Status != 200 {
			continue
		}
		u, err := url.Parse(e.Request.URL)
		if err != nil {
			continue
		}
		path := u.Path
		if !strings.HasSuffix(path, "/v1/archive/get_with_station_list") && !strings.HasSuffix(path, "/v1/archive/get_home") &&
			!strings.HasSuffix(path, "/v1/archive/get_with_station_data") && !strings.HasSuffix(path, "/v1/withstation/withstation_info") {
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
		at := e.StartedDateTime
		where := fmt.Sprintf("%s at %s", path, at)
		switch {
		case strings.HasSuffix(path, "/get_with_station_list"), strings.HasSuffix(path, "/get_home"):
			var l struct {
				List                 []json.RawMessage `json:"with_station_list"`
				FilterableCharacters json.RawMessage   `json:"filterable_characters"`
				SortableFields       json.RawMessage   `json:"sortable_fields"`
			}
			if err := json.Unmarshal([]byte(text), &l); err != nil {
				return fmt.Errorf("%s: %w", where, err)
			}
			for _, raw := range l.List {
				var id struct {
					LiveID string `json:"live_id"`
				}
				if err := json.Unmarshal(raw, &id); err != nil || id.LiveID == "" {
					return fmt.Errorf("%s: entry without live_id", where)
				}
				c.station(id.LiveID).list.offer(at, string(raw))
			}
			for name, raw := range map[string]json.RawMessage{"filterable_characters": l.FilterableCharacters, "sortable_fields": l.SortableFields} {
				if len(raw) == 0 || string(raw) == "null" {
					continue
				}
				if c.fields[name] == nil {
					c.fields[name] = &latest{}
				}
				c.fields[name].offer(at, string(raw))
			}
		case strings.HasSuffix(path, "/get_with_station_data"):
			var req struct {
				WithstationID string `json:"withstation_id"`
			}
			if e.Request.PostData == nil || json.Unmarshal([]byte(e.Request.PostData.Text), &req) != nil || req.WithstationID == "" {
				return fmt.Errorf("%s: no withstation_id in the request", where)
			}
			if !json.Valid([]byte(text)) {
				return fmt.Errorf("%s: response is not JSON", where)
			}
			c.station(req.WithstationID).data.offer(at, text)
		default:
			id := u.Query().Get("live_id")
			if id == "" {
				return fmt.Errorf("%s: no live_id in the query", where)
			}
			if !json.Valid([]byte(text)) {
				return fmt.Errorf("%s: response is not JSON", where)
			}
			var info struct {
				Timelines []json.RawMessage `json:"timelines"`
			}
			if err := json.Unmarshal([]byte(text), &info); err != nil {
				return fmt.Errorf("%s: %w", where, err)
			}
			s := c.station(id)
			s.info.offer(at, text)
			if s.timelines == nil {
				s.timelines = map[string]timeline{}
			}
			for _, raw := range info.Timelines {
				var t struct {
					TimelineID string `json:"timeline_id"`
					PlayTimeMS int64  `json:"play_time_ms"`
				}
				if err := json.Unmarshal(raw, &t); err != nil || t.TimelineID == "" {
					return fmt.Errorf("%s: timeline without timeline_id", where)
				}
				s.timelines[t.TimelineID] = timeline{playTimeMS: t.PlayTimeMS, raw: raw}
			}
		}
	}
	return nil
}

func save(dbPath string, c *captures, ids []string) error {
	if _, err := os.Stat(dbPath); err != nil {
		return err
	}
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
	if _, err := tx.Exec(`CREATE TABLE IF NOT EXISTS withstations (
		live_id   TEXT PRIMARY KEY,
		list_json TEXT NOT NULL,
		data_json TEXT,
		info_json TEXT
	);
	CREATE TABLE IF NOT EXISTS withstation_list_fields (
		name TEXT PRIMARY KEY,
		json TEXT NOT NULL
	)`); err != nil {
		return err
	}
	null := func(l latest) any {
		if l.json == "" {
			return nil
		}
		return l.json
	}
	for _, id := range ids {
		s := c.stations[id]
		if s.info.json != "" {
			merged, err := mergeTimelines(s)
			if err != nil {
				return fmt.Errorf("%s: %w", id, err)
			}
			s.info.json = merged
		}
		if _, err := tx.Exec(`INSERT INTO withstations (live_id, list_json, data_json, info_json) VALUES (?, ?, ?, ?)
			ON CONFLICT (live_id) DO UPDATE SET list_json = excluded.list_json,
				data_json = COALESCE(excluded.data_json, data_json), info_json = COALESCE(excluded.info_json, info_json)`,
			id, s.list.json, null(s.data), null(s.info)); err != nil {
			return err
		}
	}
	for name, l := range c.fields {
		if _, err := tx.Exec(`INSERT INTO withstation_list_fields (name, json) VALUES (?, ?)
			ON CONFLICT (name) DO UPDATE SET json = excluded.json`, name, l.json); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// mergeTimelines returns s's latest withstation_info response with the
// timelines of all its captures, by play time then timeline_id.
func mergeTimelines(s *station) (string, error) {
	var info map[string]json.RawMessage
	if err := json.Unmarshal([]byte(s.info.json), &info); err != nil {
		return "", err
	}
	ids := make([]string, 0, len(s.timelines))
	for id := range s.timelines {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool {
		a, b := s.timelines[ids[i]], s.timelines[ids[j]]
		if a.playTimeMS != b.playTimeMS {
			return a.playTimeMS < b.playTimeMS
		}
		return ids[i] < ids[j]
	})
	list := make([]json.RawMessage, len(ids))
	for i, id := range ids {
		list[i] = s.timelines[id].raw
	}
	raw, err := json.Marshal(list)
	if err != nil {
		return "", err
	}
	info["timelines"] = raw
	out, err := json.Marshal(info)
	return string(out), err
}
