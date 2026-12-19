package admin

import (
	"log"
	"net/http"
	"sort"
	"strconv"
	"time"
)

// GrandPrixSetting is the server_settings key saving the id of the past
// Live Grand Prix to hold again from the next start ("0" or none: none).
// The -grand-prix flag, when given, wins over it.
const GrandPrixSetting = "grand_prix"

type grandPrixRow struct {
	ID    int       `json:"id"`
	Name  string    `json:"name"`
	Type  int       `json:"type"` // 1 = personal, 2 = circle
	Start time.Time `json:"start"`
	End   time.Time `json:"end"`
}

// grandPrix lists the grand prix with the dates they were first held,
// the one this run of the server holds again (held) and the saved choice
// for the next start (saved).
func (a *Admin) grandPrix(*http.Request) (any, error) {
	held := 0
	for id := range a.store.GrandPrixShifts { // only the one held again
		held = id
	}
	saved, err := a.savedGrandPrix()
	if err != nil {
		return nil, err
	}
	list := []grandPrixRow{}
	if a.store.GrandPrix != nil {
		for _, gp := range a.store.GrandPrix.Values() {
			shift := a.store.GrandPrixShifts[gp.ID]
			list = append(list, grandPrixRow{gp.ID, gp.Name, gp.GrandPrixType, gp.StartTime.Add(-shift), gp.EndTime.Add(-shift)})
		}
	}
	sort.Slice(list, func(i, j int) bool { return list[i].Start.Before(list[j].Start) })
	return map[string]any{"held": held, "saved": saved, "list": list}, nil
}

func (a *Admin) savedGrandPrix() (int, error) {
	v, found, err := a.users.Setting(GrandPrixSetting)
	if err != nil || !found {
		return 0, err
	}
	id, _ := strconv.Atoi(v)
	return id, nil
}

// setGrandPrix saves which grand prix the server holds again from its next
// start (0: none).
func (a *Admin) setGrandPrix(r *http.Request) (any, error) {
	var req struct {
		ID int `json:"id"`
	}
	if err := decode(r, &req); err != nil {
		return nil, err
	}
	if req.ID != 0 {
		if a.store.GrandPrix == nil {
			return nil, bad("no grand prix %d", req.ID)
		}
		if _, ok := a.store.GrandPrix.Get(req.ID); !ok {
			return nil, bad("no grand prix %d", req.ID)
		}
	}
	if err := a.users.SetSetting(GrandPrixSetting, strconv.Itoa(req.ID)); err != nil {
		return nil, err
	}
	log.Printf("admin: grand prix to hold from the next start: %d", req.ID)
	return a.grandPrix(r)
}
