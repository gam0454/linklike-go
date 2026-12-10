package gamedata

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"sort"
	"time"

	"link-like-lovelive/internal/dto"
)

// Withstation is a With×STATION archive as the official server sent it
// (serverdata.db withstations, filled by cmd/withstation).
type Withstation struct {
	Info      dto.LiveInfoWithstation // its entry in the With×STATION list
	StartTime time.Time               // Info.StartTime parsed
	// Data is the archive/get_with_station_data response (its player
	// fields are recomputed per player); nil if not captured.
	Data *dto.GetWithStationDataResponse
	// The withstation/withstation_info response: Timelines by play time.
	HasInfo            bool
	Timelines          []WithstationTimeline
	HasExtraAdmission  bool
	IsArchivePublished bool
}

// WithstationTimeline is one LiveTimelineWithstation, kept as sent.
type WithstationTimeline struct {
	PlayTimeMS int64
	Raw        json.RawMessage
}

// CharacterIDs are the ids in Info.CharacterList.
func (w *Withstation) CharacterIDs() []int {
	ids := make([]int, len(w.Info.CharacterList))
	for i, c := range w.Info.CharacterList {
		ids[i] = c.CharacterID
	}
	return ids
}

// WithstationStore holds the With×STATIONs, latest start first.
type WithstationStore struct {
	List    []*Withstation
	byID    map[string]*Withstation
	Filters []dto.FilterableCharacter
	Fields  []dto.SortableField
}

// NewWithstationStore holds stations, sorted latest start first.
func NewWithstationStore(stations ...*Withstation) *WithstationStore {
	st := &WithstationStore{
		List:    append([]*Withstation{}, stations...),
		byID:    map[string]*Withstation{},
		Filters: []dto.FilterableCharacter{},
		Fields:  []dto.SortableField{},
	}
	sort.SliceStable(st.List, func(i, j int) bool { return st.List[i].StartTime.After(st.List[j].StartTime) })
	for _, w := range st.List {
		st.byID[w.Info.LiveID] = w
	}
	return st
}

// Get returns the With×STATION or nil.
func (w *WithstationStore) Get(liveID string) *Withstation { return w.byID[liveID] }

// loadWithstations reads the With×STATIONs from the server data db (none if
// it has no withstations table).
func loadWithstations(dbPath string) (*WithstationStore, error) {
	st := NewWithstationStore()
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, err
	}
	defer db.Close()
	var n int
	if err := db.QueryRow(`SELECT count(*) FROM sqlite_master WHERE type = 'table' AND name IN ('withstations', 'withstation_list_fields')`).Scan(&n); err != nil {
		return nil, err
	}
	if n < 2 {
		log.Printf("serverdata.db has no With×STATIONs (see cmd/withstation)")
		return st, nil
	}
	var stations []*Withstation
	err = queryRows(db, `SELECT live_id, list_json, data_json, info_json FROM withstations`, func(rs *sql.Rows) error {
		var id, list string
		var data, info sql.NullString
		if err := rs.Scan(&id, &list, &data, &info); err != nil {
			return err
		}
		w, err := parseWithstation(list, data, info)
		if err != nil {
			return fmt.Errorf("withstation %s: %w", id, err)
		}
		if w.Info.LiveID != id {
			return fmt.Errorf("withstation %s: list_json is of %q", id, w.Info.LiveID)
		}
		stations = append(stations, w)
		return nil
	})
	if err != nil {
		return nil, err
	}
	st = NewWithstationStore(stations...)
	err = queryRows(db, `SELECT name, json FROM withstation_list_fields`, func(rs *sql.Rows) error {
		var name, doc string
		if err := rs.Scan(&name, &doc); err != nil {
			return err
		}
		switch name {
		case "filterable_characters":
			return json.Unmarshal([]byte(doc), &st.Filters)
		case "sortable_fields":
			return json.Unmarshal([]byte(doc), &st.Fields)
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("withstation_list_fields: %w", err)
	}
	log.Printf("withstations Loading Completed (%d).", len(st.List))
	return st, nil
}

func parseWithstation(list string, data, info sql.NullString) (*Withstation, error) {
	w := &Withstation{}
	if err := json.Unmarshal([]byte(list), &w.Info); err != nil {
		return nil, fmt.Errorf("list_json: %w", err)
	}
	if w.Info.TicketList == nil {
		w.Info.TicketList = []dto.TicketInfo{}
	}
	if w.Info.CharacterList == nil {
		w.Info.CharacterList = []dto.LiveInfoCharacterListInner{}
	}
	var err error
	if w.StartTime, err = time.Parse(time.RFC3339, w.Info.StartTime); err != nil {
		return nil, fmt.Errorf("start_time: %w", err)
	}
	if data.Valid {
		w.Data = &dto.GetWithStationDataResponse{}
		if err := json.Unmarshal([]byte(data.String), w.Data); err != nil {
			return nil, fmt.Errorf("data_json: %w", err)
		}
	}
	if info.Valid {
		var r dto.WithstationInfoResponse
		if err := json.Unmarshal([]byte(info.String), &r); err != nil {
			return nil, fmt.Errorf("info_json: %w", err)
		}
		w.HasInfo = true
		w.HasExtraAdmission = r.HasExtraAdmission
		w.IsArchivePublished = r.IsArchivePublished
		for _, raw := range r.Timelines {
			var t struct {
				PlayTimeMS int64 `json:"play_time_ms"`
			}
			if err := json.Unmarshal(raw, &t); err != nil {
				return nil, fmt.Errorf("info_json timeline: %w", err)
			}
			w.Timelines = append(w.Timelines, WithstationTimeline{PlayTimeMS: t.PlayTimeMS, Raw: raw})
		}
		sort.SliceStable(w.Timelines, func(i, j int) bool { return w.Timelines[i].PlayTimeMS < w.Timelines[j].PlayTimeMS })
	}
	return w, nil
}
