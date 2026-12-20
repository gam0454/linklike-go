package resupdate

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

type memSettings map[string]string

func (m memSettings) Setting(k string) (string, bool, error) { v, ok := m[k]; return v, ok, nil }
func (m memSettings) SetSetting(k, v string) error           { m[k] = v; return nil }

func TestApply(t *testing.T) {
	body := `{"5.1.0":"R2606002@new+/Ab=="}`
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if body == "" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Last-Modified", "Sun, 20 Dec 2026 09:44:51 GMT")
		w.Write([]byte(body))
	}))
	defer srv.Close()
	settings := memSettings{}

	// Fetched: over serverdata.db's and saved.
	into := map[string]string{"5.1.0": "R2606002@builtin==", "4.0.0": "R1@old"}
	Apply(srv.URL, settings, into)
	if into["5.1.0"] != "R2606002@new+/Ab==" || into["4.0.0"] != "R1@old" {
		t.Fatalf("fetched: %v", into)
	}
	if settings[Setting] == "" {
		t.Fatal("not saved")
	}
	if settings[ModifiedSetting] != "2026-12-20T09:44:51Z" {
		t.Fatalf("modified: %q", settings[ModifiedSetting])
	}

	// Host down: the saved ones.
	body = ""
	into = map[string]string{"5.1.0": "R2606002@builtin=="}
	Apply(srv.URL, settings, into)
	if into["5.1.0"] != "R2606002@new+/Ab==" {
		t.Fatalf("offline: %v", into)
	}
	if settings[ModifiedSetting] != "2026-12-20T09:44:51Z" {
		t.Fatalf("offline modified: %q", settings[ModifiedSetting])
	}

	// Not a signature: refused, the saved ones kept.
	body = `{"5.1.0":"<html>"}`
	into = map[string]string{"5.1.0": "R2606002@builtin=="}
	Apply(srv.URL, settings, into)
	if into["5.1.0"] != "R2606002@new+/Ab==" {
		t.Fatalf("bad file: %v", into)
	}

	// Nothing fetched or saved: serverdata.db's stay.
	into = map[string]string{"5.1.0": "R2606002@builtin=="}
	Apply("", memSettings{}, into)
	if into["5.1.0"] != "R2606002@builtin==" {
		t.Fatalf("none: %v", into)
	}
}
