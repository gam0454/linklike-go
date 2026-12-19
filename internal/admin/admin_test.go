package admin

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"

	"link-like-lovelive/internal/gamedata"
	"link-like-lovelive/internal/userdata"

	_ "modernc.org/sqlite"
)

func openUsers(t *testing.T) (*userdata.SQLiteStore, string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "userdata.db")
	users, err := userdata.OpenSQLite(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { users.Close() })
	return users, path
}

// The admin page answers only a loopback peer addressing a localhost name,
// and changes only with the X-Admin header.
func TestLocalOnly(t *testing.T) {
	users, path := openUsers(t)
	h := New(&gamedata.Store{Items: gamedata.NewOrderedMap[int, *gamedata.ItemsRecord]()}, users, path, new(atomic.Bool))
	cases := []struct {
		name, method, remote, host, header string
		want                               int
	}{
		{"local page", "GET", "127.0.0.1:5000", "127.0.0.1:8080", "", http.StatusOK},
		{"localhost name", "GET", "[::1]:5000", "localhost:8080", "", http.StatusOK},
		{"other machine", "GET", "192.168.0.5:5000", "192.168.0.2:8080", "", http.StatusForbidden},
		{"rebound name", "GET", "127.0.0.1:5000", "evil.example:8080", "", http.StatusForbidden},
		{"post without header", "POST", "127.0.0.1:5000", "127.0.0.1:8080", "", http.StatusForbidden},
		{"post with header", "POST", "127.0.0.1:5000", "127.0.0.1:8080", "1", http.StatusNotFound}, // no such account
	}
	for _, c := range cases {
		path := "/admin/"
		var body *strings.Reader = strings.NewReader("")
		if c.method == "POST" {
			path, body = "/admin/api/users/NOBODY/tutorials", strings.NewReader("{}")
		}
		r := httptest.NewRequest(c.method, path, body)
		r.RemoteAddr, r.Host = c.remote, c.host
		if c.header != "" {
			r.Header.Set("X-Admin", c.header)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != c.want {
			t.Errorf("%s: %d, want %d (%s)", c.name, w.Code, c.want, strings.TrimSpace(w.Body.String()))
		}
	}
}

// Every table a reset group clears is one the store lets the admin page
// clear, and no table is in two groups.
func TestResetGroupTables(t *testing.T) {
	users, _ := openUsers(t)
	seen := map[string]string{}
	for _, g := range resetGroups {
		for _, table := range g.tables {
			if _, err := users.AdminCount(1, table); err != nil {
				t.Errorf("group %s: %v", g.id, err)
			}
			if other, ok := seen[table]; ok {
				t.Errorf("%s is in groups %s and %s", table, other, g.id)
			}
			seen[table] = g.id
		}
	}
}

// The switch sends the official x-res-version while off, and is saved.
func TestResVersionSwitch(t *testing.T) {
	users, path := openUsers(t)
	off := new(atomic.Bool)
	store := &gamedata.Store{ResVersions: map[string]string{adminClientVersion: "R2606002@custom"}}
	h := New(store, users, path, off)
	post := func(body string) string {
		t.Helper()
		r := httptest.NewRequest("POST", "/admin/api/res_version", strings.NewReader(body))
		r.RemoteAddr, r.Host = "127.0.0.1:5000", "127.0.0.1:8080"
		r.Header.Set("X-Admin", "1")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != http.StatusOK {
			t.Fatalf("POST %s: %d %s", body, w.Code, w.Body.String())
		}
		return w.Body.String()
	}
	if out := post(`{"on":false}`); !off.Load() || !strings.Contains(out, `"sent":"R2606002@RQMqABAxdj0b5c8TKh4+PNDUYQ=="`) {
		t.Fatalf("off: switch %v, %s", off.Load(), out)
	}
	if v, _, _ := users.Setting(ResVersionsOffSetting); v != "1" {
		t.Fatalf("saved %q, want 1", v)
	}
	if out := post(`{"on":true}`); off.Load() || !strings.Contains(out, `"sent":"R2606002@custom"`) {
		t.Fatalf("on: switch %v, %s", off.Load(), out)
	}
	if v, _, _ := users.Setting(ResVersionsOffSetting); v != "0" {
		t.Fatalf("saved %q, want 0", v)
	}
}

// Every reset group needs a name in each language the page speaks.
func TestResetGroupNames(t *testing.T) {
	js := string(i18nJS)
	ja, en := strings.Index(js, "\n  ja: {"), strings.Index(js, "\n  en: {")
	if ja < 0 || en < 0 {
		t.Fatal("i18n.js lost its ja or en block")
	}
	langs := map[string]string{"ko": js[:ja], "ja": js[ja:en], "en": js[en:]}
	for lang, block := range langs {
		for _, g := range resetGroups {
			if !strings.Contains(block, "g_"+g.id+":") {
				t.Errorf("%s has no name for reset group %s", lang, g.id)
			}
		}
	}
}

// The grand prix choice is saved for the next start; an unknown id is refused.
func TestGrandPrixSetting(t *testing.T) {
	users, path := openUsers(t)
	store := &gamedata.Store{GrandPrix: gamedata.NewOrderedMap[int, *gamedata.GrandPrixRecord]()}
	store.GrandPrix.Put(706101, &gamedata.GrandPrixRecord{ID: 706101, Name: "gp", GrandPrixType: 2})
	h := New(store, users, path, new(atomic.Bool))
	post := func(body string) (int, string) {
		r := httptest.NewRequest("POST", "/admin/api/grand_prix", strings.NewReader(body))
		r.RemoteAddr, r.Host = "127.0.0.1:5000", "127.0.0.1:8080"
		r.Header.Set("X-Admin", "1")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w.Code, w.Body.String()
	}
	if code, out := post(`{"id":706101}`); code != http.StatusOK || !strings.Contains(out, `"saved":706101`) || !strings.Contains(out, `"held":0`) {
		t.Fatalf("save: %d %s", code, out)
	}
	if v, _, _ := users.Setting(GrandPrixSetting); v != "706101" {
		t.Fatalf("saved %q", v)
	}
	if code, _ := post(`{"id":1}`); code != http.StatusBadRequest {
		t.Fatalf("unknown id: %d, want 400", code)
	}
	if code, _ := post(`{"id":0}`); code != http.StatusOK {
		t.Fatalf("none: %d", code)
	}
	if v, _, _ := users.Setting(GrandPrixSetting); v != "0" {
		t.Fatalf("saved %q, want 0", v)
	}
}
