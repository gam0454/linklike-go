// Package resupdate fetches the newest x-res-versions of the translated
// asset catalogs from the asset host, so a translation fix reaches every
// server (the ones built into the app included) without a new build.
//
// The file at the URL is a JSON object of x-res-version by client version,
// e.g. {"5.1.0": "R2606002@..."}. Upload the catalog it names before the
// file: a client sent a signature without its catalog fails to download.
package resupdate

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"regexp"
	"strings"
	"time"
)

// DefaultURL is where the asset host keeps the file.
const DefaultURL = "https://assets.llsif.kr/llll/res_version.json"

// Setting is the server_settings key keeping the last fetched file, used
// while the asset host cannot be reached.
const Setting = "res_versions_remote"

// ModifiedSetting is the server_settings key keeping when the asset host
// last changed the file (its Last-Modified, RFC 3339), which the admin page
// shows as the date of the translation; empty when the host sent none.
const ModifiedSetting = "res_versions_remote_modified"

// timeout bounds the fetch: the server waits for it before it listens.
const timeout = 4 * time.Second

var signature = regexp.MustCompile(`^R\d+@[A-Za-z0-9+/]+=*$`)

// Settings is where the last fetched versions are kept (userdata.db).
type Settings interface {
	Setting(key string) (string, bool, error)
	SetSetting(key, value string) error
}

// Apply puts the versions fetched from url (or, failing that, the ones last
// fetched) over into, which holds serverdata.db's. An empty url only uses
// the saved ones.
func Apply(url string, settings Settings, into map[string]string) {
	got, modified, err := fetch(url)
	switch {
	case err == nil:
		b, _ := json.Marshal(got)
		if err := settings.SetSetting(Setting, string(b)); err != nil {
			log.Printf("[res_versions] saving the fetched versions: %v", err)
		}
		if err := settings.SetSetting(ModifiedSetting, modified); err != nil {
			log.Printf("[res_versions] saving when they changed: %v", err)
		}
	case url != "":
		log.Printf("[res_versions] %s: %v; using the last fetched versions", url, err)
		fallthrough
	default:
		got = saved(settings)
	}
	for v, sig := range got {
		if into[v] != sig {
			log.Printf("[res_versions] x-res-version for client %s from the asset host: %s", v, sig)
			into[v] = sig
		}
	}
}

// fetch returns the versions at url and when the host last changed them
// (RFC 3339, or "" without a Last-Modified).
func fetch(url string) (map[string]string, string, error) {
	if url == "" {
		return nil, "", fmt.Errorf("no url")
	}
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, "", err
	}
	req.Header.Set("Cache-Control", "no-cache")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, "", fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	got, err := parse(io.LimitReader(resp.Body, 64<<10))
	if err != nil {
		return nil, "", err
	}
	modified := ""
	if t, err := http.ParseTime(resp.Header.Get("Last-Modified")); err == nil {
		modified = t.UTC().Format(time.RFC3339)
	}
	return got, modified, nil
}

func parse(r io.Reader) (map[string]string, error) {
	var m map[string]string
	if err := json.NewDecoder(r).Decode(&m); err != nil {
		return nil, fmt.Errorf("not a JSON object of strings: %w", err)
	}
	for v, sig := range m {
		if !signature.MatchString(sig) {
			return nil, fmt.Errorf("client %s: %q is not an x-res-version", v, sig)
		}
	}
	return m, nil
}

func saved(settings Settings) map[string]string {
	v, found, err := settings.Setting(Setting)
	if err != nil || !found {
		return nil
	}
	m, err := parse(strings.NewReader(v))
	if err != nil {
		return nil
	}
	return m
}
