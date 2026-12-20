// Package admin serves the admin page (/admin/): accounts, SIsCa, items,
// presents and resets of the saved data. It answers only requests made on
// this machine (a loopback peer addressing localhost), so on the phone it is
// reached at http://127.0.0.1:8080/admin/ from the phone's own browser.
package admin

import (
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net"
	"net/http"
	"slices"
	"sort"
	"strings"
	"sync/atomic"
	"time"

	"link-like-lovelive/internal/enums"
	"link-like-lovelive/internal/gamedata"
	"link-like-lovelive/internal/middleware"
	"link-like-lovelive/internal/resupdate"
	"link-like-lovelive/internal/service"
	"link-like-lovelive/internal/userdata"
	"link-like-lovelive/internal/util"
)

//go:embed index.html
var indexHTML []byte

//go:embed i18n.js
var i18nJS []byte

// Admin is the admin page over one saved-data database.
type Admin struct {
	store    *gamedata.Store
	users    *userdata.SQLiteStore
	userPath string // the database file; backups go next to it
	account  *service.AccountService
	fan      *service.FanLevelService
	resOff   *atomic.Bool // see middleware.Config.ResVersionsOff
}

// ResVersionsOffSetting is the server_settings key saving whether
// serverdata.db's x-res-versions are off ("1") or on ("0"); without it they
// are off.
const ResVersionsOffSetting = "res_versions_off"

// adminClientVersion is the client the switch shows the x-res-version of.
const adminClientVersion = "5.1.0"

// New returns the handler of /admin/. userPath is the database's file, next
// to which the backups taken before destructive changes are written; resOff
// is the switch of serverdata.db's x-res-versions the game headers read.
func New(store *gamedata.Store, users *userdata.SQLiteStore, userPath string, resOff *atomic.Bool) http.Handler {
	a := &Admin{
		resOff:   resOff,
		store:    store,
		users:    users,
		userPath: userPath,
		account:  service.NewAccountService(store, users),
		fan:      service.NewFanLevelService(store, users),
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /admin/{$}", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		w.Write(indexHTML)
	})
	mux.HandleFunc("GET /admin/i18n.js", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		w.Write(i18nJS)
	})
	mux.HandleFunc("GET /admin", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/admin/", http.StatusFound)
	})
	mux.HandleFunc("GET /admin/api/res_version", a.api(a.resVersion))
	mux.HandleFunc("POST /admin/api/res_version", a.api(a.setResVersion))
	mux.HandleFunc("GET /admin/api/grand_prix", a.api(a.grandPrix))
	mux.HandleFunc("POST /admin/api/grand_prix", a.api(a.setGrandPrix))
	mux.HandleFunc("GET /admin/api/users", a.api(a.listUsers))
	mux.HandleFunc("GET /admin/api/users/{player}", a.api(a.userDetail))
	mux.HandleFunc("GET /admin/api/search", a.api(a.search))
	mux.HandleFunc("POST /admin/api/users/{player}/delete", a.api(a.deleteUser))
	mux.HandleFunc("POST /admin/api/users/{player}/password", a.api(a.setPassword))
	mux.HandleFunc("POST /admin/api/users/{player}/jewels", a.api(a.setJewels))
	mux.HandleFunc("POST /admin/api/users/{player}/items", a.api(a.setItem))
	mux.HandleFunc("POST /admin/api/users/{player}/items/fill", a.api(a.fillItems))
	mux.HandleFunc("POST /admin/api/users/{player}/presents", a.api(a.sendPresent))
	mux.HandleFunc("POST /admin/api/users/{player}/reset", a.api(a.reset))
	mux.HandleFunc("POST /admin/api/users/{player}/tutorials", a.api(a.completeTutorials))
	mux.HandleFunc("POST /admin/api/users/{player}/fan_level", a.api(a.raiseFanLevel))
	return localOnly(mux)
}

// localOnly lets through only requests from this machine to a localhost
// name (which also turns away DNS rebinding), and only POSTs carrying the
// X-Admin header, which a page of another origin cannot send here: the
// admin routes answer no CORS preflight.
func localOnly(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !loopbackPeer(r.RemoteAddr) || !localHost(r.Host) {
			http.Error(w, "the admin page is only served to this machine (open it at http://127.0.0.1/admin/)", http.StatusForbidden)
			return
		}
		if r.Method != http.MethodGet && r.Header.Get("X-Admin") != "1" {
			http.Error(w, "missing X-Admin header", http.StatusForbidden)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func loopbackPeer(addr string) bool {
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		host = addr
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

func localHost(hostport string) bool {
	host := hostport
	if h, _, err := net.SplitHostPort(hostport); err == nil {
		host = h
	}
	host = strings.Trim(host, "[]")
	if strings.EqualFold(host, "localhost") {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

// errBad is a request the admin page should not have made (400).
var errBad = errors.New("bad request")

func bad(format string, args ...any) error {
	return fmt.Errorf("%w: %s", errBad, fmt.Sprintf(format, args...))
}

// api runs f and writes its result as JSON, or {"error": ...}.
func (a *Admin) api(f func(r *http.Request) (any, error)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		out, err := f(r)
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		if err != nil {
			status := http.StatusInternalServerError
			switch {
			case errors.Is(err, errBad), errors.Is(err, service.ErrBadRequest):
				status = http.StatusBadRequest
			case errors.Is(err, userdata.ErrNotFound):
				status = http.StatusNotFound
			}
			if status == http.StatusInternalServerError {
				log.Printf("admin %s %s: %v", r.Method, r.URL.Path, err)
			}
			w.WriteHeader(status)
			json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
			return
		}
		if r.Method != http.MethodGet {
			log.Printf("admin %s %s", r.Method, r.URL.Path)
		}
		json.NewEncoder(w).Encode(out)
	}
}

func decode(r *http.Request, v any) error {
	dec := json.NewDecoder(http.MaxBytesReader(nil, r.Body, 1<<20))
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		return bad("body: %v", err)
	}
	return nil
}

// user is the account named by the {player} path value (its player id).
func (a *Admin) user(r *http.Request) (*userdata.User, error) {
	u, err := a.users.UserByPlayerID(r.PathValue("player"))
	if errors.Is(err, userdata.ErrNotFound) || (err == nil && u == nil) {
		return nil, fmt.Errorf("no account %q: %w", r.PathValue("player"), userdata.ErrNotFound)
	}
	return u, err
}

// backup copies the database next to it before a destructive change and
// returns the copy's path.
func (a *Admin) backup(op string, u *userdata.User) (string, error) {
	dir := fmt.Sprintf("%s-backup-%s-%s-%s", a.userPath, time.Now().Format("20060102-150405"), op, u.PlayerID)
	path, err := a.users.Backup(dir)
	if err != nil {
		return "", fmt.Errorf("backup before %s: %w", op, err)
	}
	log.Printf("admin: backed up %s to %s", a.userPath, path)
	return path, nil
}

type userRow struct {
	PlayerID        string    `json:"player_id"`
	Name            string    `json:"name"`
	JewelFree       int64     `json:"jewel_free"`
	JewelPaidApple  int64     `json:"jewel_paid_apple"`
	JewelPaidGoogle int64     `json:"jewel_paid_google"`
	CreatedAt       time.Time `json:"created_at"`
	LastLoginAt     time.Time `json:"last_login_at"`
	HasPassword     bool      `json:"has_password"`
	// FanLevel is the profile's fan level: the sum of the member fan levels.
	FanLevel int `json:"fan_level"`
}

func (a *Admin) listUsers(*http.Request) (any, error) {
	list, err := a.users.AdminUsers()
	if err != nil {
		return nil, err
	}
	out := make([]userRow, 0, len(list))
	for _, u := range list {
		fan, err := a.fan.TotalLevel(&userdata.User{ID: u.ID})
		if err != nil {
			return nil, err
		}
		out = append(out, userRow{u.PlayerID, u.Name, u.JewelFree, u.JewelPaidApple, u.JewelPaidGoogle, u.CreatedAt, u.LastLoginAt, u.HasPassword, fan})
	}
	return out, nil
}

type itemRow struct {
	ItemID    int        `json:"item_id"`
	Name      string     `json:"name"`
	Num       int64      `json:"num"`
	LimitNum  int        `json:"limit_num"`
	LimitDate *time.Time `json:"limit_date,omitempty"`
}

type tutorialRow struct {
	ID       int    `json:"id"`
	Name     string `json:"name"`
	Complete bool   `json:"complete"`
}

type fanRow struct {
	CharacterID int    `json:"character_id"`
	Name        string `json:"name"`
	Level       int    `json:"level"`
	Exp         int64  `json:"exp"`
}

type groupRow struct {
	ID   string `json:"id"`
	Rows int    `json:"rows"`
}

func (a *Admin) userDetail(r *http.Request) (any, error) {
	u, err := a.user(r)
	if err != nil {
		return nil, err
	}
	items, err := a.users.Items(u.ID)
	if err != nil {
		return nil, err
	}
	itemRows := make([]itemRow, 0, len(items))
	for _, it := range items {
		row := itemRow{ItemID: it.ItemID, Num: int64(it.Num), LimitDate: it.LimitDateTime}
		if m, ok := a.store.Items.Get(it.ItemID); ok {
			row.Name, row.LimitNum = m.Name, m.LimitNum
		}
		itemRows = append(itemRows, row)
	}
	sort.SliceStable(itemRows, func(i, j int) bool { return itemRows[i].ItemID < itemRows[j].ItemID })

	done, err := a.users.CompletedTutorials(u.ID)
	if err != nil {
		return nil, err
	}
	tutorials := make([]tutorialRow, 0, len(a.store.Tutorials))
	for _, t := range a.store.Tutorials {
		tutorials = append(tutorials, tutorialRow{t.ID, tutorialNames[t.ID], slices.Contains(done, t.ID)})
	}

	levels, _, err := a.fan.Levels(u)
	if err != nil {
		return nil, err
	}
	fans := make([]fanRow, 0, len(levels))
	for _, id := range a.fan.Characters() {
		row := fanRow{CharacterID: id, Level: levels[id].MemberLevel, Exp: levels[id].MemberExp}
		if c, ok := a.store.Characters.Get(id); ok {
			row.Name = c.NameLast + c.NameFirst
		}
		fans = append(fans, row)
	}

	groups := make([]groupRow, 0, len(resetGroups))
	for _, g := range resetGroups {
		n := 0
		for _, t := range g.tables {
			c, err := a.users.AdminCount(u.ID, t)
			if err != nil {
				return nil, err
			}
			n += c
		}
		groups = append(groups, groupRow{g.id, n})
	}
	counts := map[string]int{}
	for _, t := range []string{"user_cards", "user_stickers", "user_presents"} {
		if counts[t], err = a.users.AdminCount(u.ID, t); err != nil {
			return nil, err
		}
	}
	hasPassword, err := a.users.AdminCount(u.ID, "user_credentials")
	if err != nil {
		return nil, err
	}
	fanLevel := 0
	for _, f := range fans {
		fanLevel += f.Level
	}

	return map[string]any{
		"user":          userRow{u.PlayerID, u.Name, u.JewelFree, u.JewelPaidApple, u.JewelPaidGoogle, u.CreatedAt, u.LastLoginAt, hasPassword > 0, fanLevel},
		"comment":       u.Comment,
		"cards":         counts["user_cards"],
		"stickers":      counts["user_stickers"],
		"presents":      counts["user_presents"],
		"items":         itemRows,
		"tutorials":     tutorials,
		"fans":          fans,
		"max_fan_level": a.maxFanLevel(),
		"reset_groups":  groups,
	}, nil
}

// search finds master items, cards or stickers by id or name for the forms.
func (a *Admin) search(r *http.Request) (any, error) {
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	type hit struct {
		ID       int    `json:"id"`
		Name     string `json:"name"`
		LimitNum int    `json:"limit_num,omitempty"`
	}
	out := []hit{}
	match := func(id int, name string) bool {
		return q == "" || strings.Contains(fmt.Sprint(id), q) || strings.Contains(strings.ToLower(name), strings.ToLower(q))
	}
	const max = 50
	switch r.URL.Query().Get("type") {
	case "item", "":
		for _, it := range a.store.Items.Values() {
			if len(out) < max && match(it.ID, it.Name) {
				out = append(out, hit{it.ID, it.Name, it.LimitNum})
			}
		}
	case "card":
		for _, c := range a.store.CardDatas.Values() {
			if len(out) >= max || !match(c.ID, c.Name) {
				continue
			}
			name := c.Name
			if ch, ok := a.store.Characters.Get(c.CharactersID); ok {
				name = "[" + ch.NameLast + ch.NameFirst + "] " + c.Name
			}
			out = append(out, hit{ID: c.ID, Name: name})
		}
	case "sticker":
		for _, s := range a.store.Stickers.Values() {
			if len(out) < max && match(s.ID, s.Name) {
				out = append(out, hit{ID: s.ID, Name: s.Name})
			}
		}
	default:
		return nil, bad("type must be item, card or sticker")
	}
	return out, nil
}

func (a *Admin) deleteUser(r *http.Request) (any, error) {
	u, err := a.user(r)
	if err != nil {
		return nil, err
	}
	var req struct {
		Confirm string `json:"confirm"`
	}
	if err := decode(r, &req); err != nil {
		return nil, err
	}
	if req.Confirm != u.PlayerID {
		return nil, bad("type the player id %s to confirm", u.PlayerID)
	}
	path, err := a.backup("delete", u)
	if err != nil {
		return nil, err
	}
	if err := a.users.DeleteUser(u.ID); err != nil {
		return nil, err
	}
	log.Printf("admin: deleted account %s (%s)", u.PlayerID, u.Name)
	return map[string]string{"backup": path}, nil
}

func (a *Admin) setPassword(r *http.Request) (any, error) {
	u, err := a.user(r)
	if err != nil {
		return nil, err
	}
	var req struct {
		Password string `json:"password"`
	}
	if err := decode(r, &req); err != nil {
		return nil, err
	}
	if req.Password == "" {
		return nil, bad("empty password")
	}
	if err := a.account.SetTransferPassword(u, req.Password); err != nil {
		return nil, err
	}
	return map[string]bool{"ok": true}, nil
}

func (a *Admin) setJewels(r *http.Request) (any, error) {
	u, err := a.user(r)
	if err != nil {
		return nil, err
	}
	var req struct {
		Free       int64 `json:"jewel_free"`
		PaidApple  int64 `json:"jewel_paid_apple"`
		PaidGoogle int64 `json:"jewel_paid_google"`
	}
	if err := decode(r, &req); err != nil {
		return nil, err
	}
	if req.Free < 0 || req.PaidApple < 0 || req.PaidGoogle < 0 {
		return nil, bad("negative SIsCa")
	}
	if err := a.users.SetJewels(u.ID, req.Free, req.PaidApple, req.PaidGoogle); err != nil {
		return nil, err
	}
	return map[string]bool{"ok": true}, nil
}

func (a *Admin) setItem(r *http.Request) (any, error) {
	u, err := a.user(r)
	if err != nil {
		return nil, err
	}
	var req struct {
		ItemID int   `json:"item_id"`
		Num    int64 `json:"num"`
	}
	if err := decode(r, &req); err != nil {
		return nil, err
	}
	if _, ok := a.store.Items.Get(req.ItemID); !ok {
		return nil, bad("item %d is not in items.tsv", req.ItemID)
	}
	if req.Num < 0 || req.Num > 1<<31-1 {
		return nil, bad("num out of range")
	}
	if err := a.users.SetItemNum(u.ID, req.ItemID, req.Num); err != nil {
		return nil, err
	}
	return map[string]bool{"ok": true}, nil
}

// fillLimitCap keeps "fill" from touching the currency-like items whose
// limit is in the hundreds of millions.
const fillLimitCap = 999999

// fillItems sets every item the account holds (without a time limit) whose
// limit_num is at most fillLimitCap to that limit.
func (a *Admin) fillItems(r *http.Request) (any, error) {
	u, err := a.user(r)
	if err != nil {
		return nil, err
	}
	items, err := a.users.Items(u.ID)
	if err != nil {
		return nil, err
	}
	changed, skipped := 0, 0
	seen := map[int]bool{}
	for _, it := range items {
		if it.LimitDateTime != nil || seen[it.ItemID] {
			continue
		}
		seen[it.ItemID] = true
		m, ok := a.store.Items.Get(it.ItemID)
		if !ok || m.LimitNum <= 0 || m.LimitNum > fillLimitCap {
			skipped++
			continue
		}
		if it.Num == m.LimitNum {
			continue
		}
		if err := a.users.SetItemNum(u.ID, it.ItemID, int64(m.LimitNum)); err != nil {
			return nil, err
		}
		changed++
	}
	return map[string]int{"changed": changed, "skipped": skipped}, nil
}

func (a *Admin) sendPresent(r *http.Request) (any, error) {
	u, err := a.user(r)
	if err != nil {
		return nil, err
	}
	var req struct {
		ItemType int    `json:"item_type"`
		ItemID   int    `json:"item_id"`
		Num      int    `json:"num"`
		Comment  string `json:"comment"`
	}
	if err := decode(r, &req); err != nil {
		return nil, err
	}
	switch enums.ItemType(req.ItemType) {
	case enums.ItemTypeItem:
		if _, ok := a.store.Items.Get(req.ItemID); !ok {
			return nil, bad("item %d is not in items.tsv", req.ItemID)
		}
	case enums.ItemTypeCard:
		if a.store.CardData(req.ItemID) == nil {
			return nil, bad("card %d is not in carddatas.tsv", req.ItemID)
		}
	case enums.ItemTypeSticker:
		if _, ok := a.store.Stickers.Get(req.ItemID); !ok {
			return nil, bad("sticker %d is not in stickers.tsv", req.ItemID)
		}
	default:
		return nil, bad("item_type must be 1 (item), 2 (card) or 6 (sticker)")
	}
	if req.Num < 1 {
		return nil, bad("num must be at least 1")
	}
	comment := strings.TrimSpace(req.Comment)
	if comment == "" {
		comment = "プレゼント"
	}
	p := &userdata.Present{ID: util.NewUUID(), ItemType: req.ItemType, ItemID: req.ItemID, Num: req.Num, Comment: comment,
		LifeTimeType: int(enums.LifeTimeTypeIndefinite)}
	if err := a.users.AddPresent(u.ID, p); err != nil {
		return nil, err
	}
	return map[string]bool{"ok": true}, nil
}

func (a *Admin) reset(r *http.Request) (any, error) {
	u, err := a.user(r)
	if err != nil {
		return nil, err
	}
	var req struct {
		Groups []string `json:"groups"`
	}
	if err := decode(r, &req); err != nil {
		return nil, err
	}
	var tables []string
	for _, id := range req.Groups {
		i := slices.IndexFunc(resetGroups, func(g resetGroup) bool { return g.id == id })
		if i < 0 {
			return nil, bad("unknown group %q", id)
		}
		tables = append(tables, resetGroups[i].tables...)
	}
	if len(tables) == 0 {
		return nil, bad("no group chosen")
	}
	path, err := a.backup("reset", u)
	if err != nil {
		return nil, err
	}
	deleted, err := a.users.ResetTables(u.ID, tables)
	if err != nil {
		return nil, err
	}
	log.Printf("admin: reset %v of %s: %v", req.Groups, u.PlayerID, deleted)
	return map[string]any{"backup": path, "deleted": deleted}, nil
}

func (a *Admin) completeTutorials(r *http.Request) (any, error) {
	u, err := a.user(r)
	if err != nil {
		return nil, err
	}
	for _, t := range a.store.Tutorials {
		if err := a.users.CompleteTutorial(u.ID, t.ID); err != nil {
			return nil, err
		}
	}
	return map[string]int{"completed": len(a.store.Tutorials)}, nil
}

func (a *Admin) maxFanLevel() int {
	max := 1
	for _, l := range a.store.MemberFanLevels {
		max = l.Level
	}
	return max
}

// raiseFanLevel brings every member's fan level up to req.Level by adding
// fan points (earn type: training); members already there are left alone.
func (a *Admin) raiseFanLevel(r *http.Request) (any, error) {
	u, err := a.user(r)
	if err != nil {
		return nil, err
	}
	var req struct {
		Level int `json:"level"`
	}
	if err := decode(r, &req); err != nil {
		return nil, err
	}
	var need int64 = -1
	for _, l := range a.store.MemberFanLevels {
		if l.Level == req.Level {
			need = int64(l.TotalExp)
		}
	}
	if need < 0 {
		return nil, bad("level must be 1 to %d", a.maxFanLevel())
	}
	levels, _, err := a.fan.Levels(u)
	if err != nil {
		return nil, err
	}
	raised := 0
	for _, id := range a.fan.Characters() {
		if diff := need - levels[id].MemberExp; diff > 0 {
			if err := a.fan.AddPoint(u, id, enums.FanlevelPointEarnTypeEvolution, diff, ""); err != nil {
				return nil, err
			}
			raised++
		}
	}
	return map[string]int{"raised": raised}, nil
}

// resVersion tells whether serverdata.db's x-res-version (the rebuilt asset
// catalog with the translated activity records) is sent, both values, and
// when the asset host last changed the translated one ("" if unknown).
func (a *Admin) resVersion(*http.Request) (any, error) {
	custom, ok := a.store.ResVersions[adminClientVersion]
	updated, _, err := a.users.Setting(resupdate.ModifiedSetting)
	if err != nil {
		return nil, err
	}
	return map[string]any{
		"updated":        updated,
		"client_version": adminClientVersion,
		"available":      ok,
		"on":             ok && !a.resOff.Load(),
		"custom":         custom,
		"official":       middleware.ResVersion(adminClientVersion, nil),
		"sent":           a.sentResVersion(),
	}, nil
}

func (a *Admin) sentResVersion() string {
	if a.resOff.Load() {
		return middleware.ResVersion(adminClientVersion, nil)
	}
	return middleware.ResVersion(adminClientVersion, a.store.ResVersions)
}

// setResVersion turns serverdata.db's x-res-versions on or off and saves
// the choice for the next start.
func (a *Admin) setResVersion(r *http.Request) (any, error) {
	var req struct {
		On bool `json:"on"`
	}
	if err := decode(r, &req); err != nil {
		return nil, err
	}
	v := "0"
	if !req.On {
		v = "1"
	}
	if err := a.users.SetSetting(ResVersionsOffSetting, v); err != nil {
		return nil, err
	}
	a.resOff.Store(!req.On)
	log.Printf("admin: x-res-version for %s is now %s", adminClientVersion, a.sentResVersion())
	return a.resVersion(r)
}
