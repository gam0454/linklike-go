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
	got, err := fetch(url)
	switch {
	case err == nil:
		b, _ := json.Marshal(got)
		if err := settings.SetSetting(Setting, string(b)); err != nil {
			log.Printf("[res_versions] saving the fetched versions: %v", err)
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

func fetch(url string) (map[string]string, error) {
	if url == "" {
		return nil, fmt.Errorf("no url")
	}
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Cache-Control", "no-cache")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	return parse(io.LimitReader(resp.Body, 64<<10))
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
