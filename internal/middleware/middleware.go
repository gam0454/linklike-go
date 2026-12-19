// Package middleware ports GlobalFilter.java and CorsConfig.java.
package middleware

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"runtime/debug"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"link-like-lovelive/internal/httpx"
)

// Config controls optional behaviour of Global.
type Config struct {
	// DumpResponse writes the pretty-printed response body of every request to
	// ./request.txt, like the Java filter did (handy while reverse-engineering
	// the client; disable in production).
	DumpResponse bool
	// ResVersions replaces the x-res-version sent to the given client versions
	// (e.g. "5.1.0" -> a signature of a rebuilt asset catalog). The catalog's
	// key includes the client version, so a signature fits one version only.
	ResVersions map[string]string
	// ResVersionsOff, when set and on, turns ResVersions off: every client
	// gets the official x-res-version again (the admin page's switch).
	ResVersionsOff *atomic.Bool
}

const (
	launcherInfo = `{"quest_live_status":1,"archive_status":1,"activity_status":1,"gacha_status":1,"mission_status":1,"present_box_status":1,"shop_status":1,"sisca_store_status":1,"collection_status":1,"sticker_status":1,"comic_status":1,"circle_status":1,"information_status":1,"friend_status":1,"train_status":1,"deck_status":1,"school_idol_show_status":1}`
	userStamina  = `{"stamina_now":100,"stamina_max":100,"stamina_recovery_time":"2026-04-07T17:43:52.923171026Z"}`
)

// ResVersion is the x-res-version sent to clientVersion with overrides
// (Config.ResVersions; nil for the official one).
func ResVersion(clientVersion string, overrides map[string]string) string {
	return resVersion(clientVersion, overrides)
}

func resVersion(clientVersion string, overrides map[string]string) string {
	if v, ok := overrides[clientVersion]; ok {
		return v
	}
	switch clientVersion {
	case "1.11.0":
		return "R2403040@C8B3mT7Er6t6BOg7fPu69LDkIg=="
	case "2.0.0":
		return "R2404010@N9hKcuYDzZDF29RN0dCvG/CXKg=="
	case "2.1.10":
		return "R2404040@iDg1ALpOGomrYtDtoOOB8MDGKw=="
	case "2.4.50":
		return "R2503400@ECHJFDbTeckkEeJ87vNcYZCeQA=="
	default:
		return "R2606002@RQMqABAxdj0b5c8TKh4+PNDUYQ=="
	}
}

// setRaw assigns a header with the exact (lower-case) name, bypassing Go's
// canonicalisation, because the game client reads e.g. "x-res-version".
func setRaw(h http.Header, k, v string) { h[k] = []string{v} }

// preLoginPaths are answered before the client has a session. On them the
// real server sends only the base headers (content-type, date, server,
// x-res-version, x-server-date) and a chunked body; the session headers
// (launcher_info, user_stamina, name, jewels, ...) come only after login.
var preLoginPaths = map[string]bool{
	"/v1/user/login": true,
}

// IsPreLogin reports whether r is a pre-login request (see preLoginPaths).
func IsPreLogin(r *http.Request) bool { return preLoginPaths[r.URL.Path] }

// addBaseHeaders sets the headers every response carries.
func addBaseHeaders(h http.Header, clientVersion string, resVersions map[string]string) {
	setRaw(h, "server", "Google Frontend")
	setRaw(h, "x-res-version", resVersion(clientVersion, resVersions))
	// Java's RFC_1123_DATE_TIME does not zero-pad the day of month.
	setRaw(h, "x-server-date", time.Now().UTC().Format("Mon, 2 Jan 2006 15:04:05")+" GMT")
}

// addSessionHeaders sets the headers sent only once the client is logged in.
func addSessionHeaders(h http.Header) {
	setRaw(h, "launcher_info", launcherInfo)
	setRaw(h, "user_stamina", userStamina)

	setRaw(h, "name", "44Gd44KI")
	setRaw(h, "fan_level", "1111")
	setRaw(h, "jewel_free", "111111111")
	setRaw(h, "jewel_paid_apple", "111111111")
	setRaw(h, "jewel_paid_google", "111111111")
	setRaw(h, "presentbox_count", "999")
	setRaw(h, "latest_chat_order_id", "0")
	setRaw(h, "new_gacha_unreadable_type", "0")

	for _, k := range []string{
		"exists_circle_approval_pending_from_user",
		"is_already_read_friend_request",
		"is_already_read_item_store_new_arrival",
		"is_already_read_membership_new_arrival",
		"is_already_read_petal_exchange_new_arrival",
		"is_already_read_shop_new_arrival",
		"is_already_read_sisca_shop_new_arrival",
		"is_circle_approve_user",
		"is_circle_dissolution_user",
		"is_circle_invite_user",
		"is_grand_prix_open",
		"is_party_gacha_underway",
		"is_term_update",
		"is_tutorial",
	} {
		setRaw(h, k, "false")
	}
}

// bufferedResponse holds the whole response so it can be logged and sent with a
// Content-Length (ContentCachingResponseWrapper behaviour).
type bufferedResponse struct {
	w       http.ResponseWriter
	status  int
	body    bytes.Buffer
	chunked bool // send with Transfer-Encoding: chunked instead of Content-Length
}

func (b *bufferedResponse) Header() http.Header { return b.w.Header() }
func (b *bufferedResponse) WriteHeader(code int) {
	if b.status == 0 {
		b.status = code
	}
}
func (b *bufferedResponse) Write(p []byte) (int, error) {
	if b.status == 0 {
		b.status = http.StatusOK
	}
	return b.body.Write(p)
}

// statusCode returns the status that will be sent (200 if the handler wrote nothing).
func (b *bufferedResponse) statusCode() int {
	if b.status == 0 {
		return http.StatusOK
	}
	return b.status
}

func (b *bufferedResponse) flush() {
	if b.chunked {
		// An explicit chunked Transfer-Encoding also stops net/http from
		// adding a Content-Length on its own.
		b.w.Header().Del("Content-Length")
		b.w.Header().Set("Transfer-Encoding", "chunked")
	} else {
		b.w.Header().Set("Content-Length", strconv.Itoa(b.body.Len()))
	}
	b.w.WriteHeader(b.statusCode())
	_, _ = b.w.Write(b.body.Bytes())
}

// Global adds the fixed game headers and logs every request/response.
func Global(cfg Config, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var reqBody []byte
		if r.Body != nil {
			reqBody, _ = io.ReadAll(r.Body)
			r.Body = io.NopCloser(bytes.NewReader(reqBody))
		}

		preLogin := IsPreLogin(r)
		rec := &bufferedResponse{w: w, chunked: preLogin}
		// Java threw an NPE (-> 500) when x-client-version was missing; here a
		// missing header simply selects the default resource version.
		resVersions := cfg.ResVersions
		if cfg.ResVersionsOff != nil && cfg.ResVersionsOff.Load() {
			resVersions = nil
		}
		addBaseHeaders(rec.Header(), r.Header.Get("x-client-version"), resVersions)
		if !preLogin {
			addSessionHeaders(rec.Header())
		}

		defer func() {
			logRequestAndResponse(cfg, r, reqBody, rec.body.Bytes(), rec.statusCode())
			rec.flush()
		}()
		if cfg.DumpResponse && serveOverride(rec, r) {
			return
		}
		next.ServeHTTP(rec, r)
	})
}

func logRequestAndResponse(cfg Config, r *http.Request, reqBody, resBody []byte, status int) {
	const cacheLimit = 1024 * 1024
	if len(reqBody) > cacheLimit {
		reqBody = reqBody[:cacheLimit]
	}
	body := string(reqBody)
	if body == "" {
		body = "(Empty)"
	}
	fmt.Println("==================== [API LOG] ====================")
	fmt.Println(">>> [REQ] " + r.Method + " " + r.URL.RequestURI())
	fmt.Println(">>> [BODY] " + body)
	fmt.Println("<<< [RES] " + strconv.Itoa(status) + " " + http.StatusText(status))

	switch {
	case status == http.StatusNotFound:
		fmt.Println("!!! [WARN] 404 Not Found: unknown URL " + r.Method + " " + r.URL.Path)
	case status == http.StatusMethodNotAllowed:
		fmt.Println("!!! [WARN] 405 Method Not Allowed: " + r.Method + " " + r.URL.Path)
	case status >= 400:
		fmt.Println("!!! [WARN] " + strconv.Itoa(status) + " " + http.StatusText(status) + ": " + r.Method + " " + r.URL.Path)
	}

	if cfg.DumpResponse {
		appendRequestLog(r, reqBody, resBody, status)
		var pretty bytes.Buffer
		if err := json.Indent(&pretty, resBody, "", "  "); err != nil {
			log.Printf("response dump skipped (not JSON): %v", err)
		} else if err := os.WriteFile("request.txt", pretty.Bytes(), 0o644); err != nil {
			log.Printf("response dump failed: %v", err)
		}
	}
	fmt.Println("====================================================")
}

// serveOverride is a debugging aid: when ./debug_override/<path>.json
// exists (the URL path after /v1/ with "/" as "_", e.g.
// rhythm_game_home.json), its content is sent as the response instead of
// the server's own, for every player. It is read on each request, so files
// can be swapped while the server runs.
func serveOverride(w http.ResponseWriter, r *http.Request) bool {
	name := strings.ReplaceAll(strings.TrimPrefix(r.URL.Path, "/v1/"), "/", "_") + ".json"
	body, err := os.ReadFile(filepath.Join("debug_override", name))
	if err != nil {
		return false
	}
	log.Printf("debug_override: %s answered from %s", r.URL.Path, name)
	w.Header().Set("Content-Type", "application/json; charset=UTF-8")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(body)
	return true
}

// appendRequestLog adds one line per request to ./requests.log (time,
// status, method, path, response size, request body up to 2 KB), so the
// order of calls can be read back after a client problem.
func appendRequestLog(r *http.Request, reqBody, resBody []byte, status int) {
	if len(reqBody) > 2048 {
		reqBody = append(reqBody[:2048:2048], "..."...)
	}
	line := fmt.Sprintf("%s %d %s %s res=%dB req=%s\n",
		time.Now().Format("2006-01-02 15:04:05.000"), status, r.Method, r.URL.RequestURI(), len(resBody), reqBody)
	f, err := os.OpenFile("requests.log", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		log.Printf("request log failed: %v", err)
		return
	}
	defer f.Close()
	if _, err := f.WriteString(line); err != nil {
		log.Printf("request log failed: %v", err)
	}
}

// Recover turns panics into 500 responses with the game's error body.
func Recover(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if rec := recover(); rec != nil {
				log.Printf("panic in %s %s: %v\n%s", r.Method, r.URL.Path, rec, debug.Stack())
				httpx.WriteError(w, r, http.StatusInternalServerError)
			}
		}()
		next.ServeHTTP(w, r)
	})
}

// CORS mirrors registry.addMapping("/**").allowedOrigins("*") with Spring's
// defaults: GET/HEAD/POST allowed, any request header, max-age 1800s.
// (Simplification: Spring skips the checks for same-origin requests; native
// game clients send no Origin header at all, so this never triggers for them.)
func CORS(next http.Handler) http.Handler {
	allowed := map[string]bool{http.MethodGet: true, http.MethodHead: true, http.MethodPost: true}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Origin") == "" {
			next.ServeHTTP(w, r)
			return
		}
		h := w.Header()
		h.Add("Vary", "Origin")
		h.Add("Vary", "Access-Control-Request-Method")
		h.Add("Vary", "Access-Control-Request-Headers")

		reqMethod := r.Header.Get("Access-Control-Request-Method")
		if r.Method == http.MethodOptions && reqMethod != "" { // preflight
			if !allowed[reqMethod] {
				httpx.WriteError(w, r, http.StatusForbidden)
				return
			}
			h.Set("Access-Control-Allow-Origin", "*")
			h.Set("Access-Control-Allow-Methods", "GET,HEAD,POST")
			if hdrs := r.Header.Get("Access-Control-Request-Headers"); hdrs != "" {
				h.Set("Access-Control-Allow-Headers", strings.TrimSpace(hdrs))
			}
			h.Set("Access-Control-Max-Age", "1800")
			w.WriteHeader(http.StatusOK)
			return
		}
		if !allowed[r.Method] {
			httpx.WriteError(w, r, http.StatusForbidden)
			return
		}
		h.Set("Access-Control-Allow-Origin", "*")
		next.ServeHTTP(w, r)
	})
}
