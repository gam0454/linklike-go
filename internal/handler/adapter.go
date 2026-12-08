package handler

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"

	"link-like-lovelive/internal/dto"
	"link-like-lovelive/internal/httpx"
	"link-like-lovelive/internal/service"
	"link-like-lovelive/internal/userdata"
)

type normalizer interface{ Normalize() }

// userNeed says whether a route needs an identified player.
type userNeed bool

const (
	userRequired userNeed = true  // 401 without x-device-specific-id
	userOptional userNeed = false // the service handles a nil user
)

// postAs adapts a service method taking the player and a JSON body. Like
// Spring's required @RequestBody, a missing or malformed body yields 400.
func postAs[Req any, Resp any](need userNeed, fn func(*userdata.User, *Req) (Resp, error)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		u := userFrom(r)
		if need == userRequired && u == nil {
			writeNoUser(w, r)
			return
		}
		var req Req
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			log.Printf("bad request body for %s: %v", r.URL.Path, err)
			httpx.WriteError(w, r, http.StatusBadRequest)
			return
		}
		if n, ok := any(&req).(normalizer); ok {
			n.Normalize()
		}
		resp, err := fn(u, &req)
		if err != nil {
			writeServiceError(w, r, err)
			return
		}
		httpx.WriteJSON(w, r, resp)
	}
}

// noBodyAs adapts a service method taking the player and ignoring the body.
func noBodyAs[Resp any](need userNeed, fn func(*userdata.User) (Resp, error)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		u := userFrom(r)
		if need == userRequired && u == nil {
			writeNoUser(w, r)
			return
		}
		resp, err := fn(u)
		if err != nil {
			writeServiceError(w, r, err)
			return
		}
		httpx.WriteJSON(w, r, resp)
	}
}

// post adapts a service method that does not need the player.
func post[Req any, Resp any](fn func(*Req) (Resp, error)) http.HandlerFunc {
	return postAs(userOptional, func(_ *userdata.User, req *Req) (Resp, error) { return fn(req) })
}

// noBody adapts a service method that needs neither the player nor the body.
func noBody[Resp any](fn func() (Resp, error)) http.HandlerFunc {
	return noBodyAs(userOptional, func(*userdata.User) (Resp, error) { return fn() })
}

// writeServiceError logs err and answers it: a *service.APIError with its
// own status and error body, service.ErrBadRequest with 400, anything else
// with 500 (both with httpx's generic error body).
func writeServiceError(w http.ResponseWriter, r *http.Request, err error) {
	var apiErr *service.APIError
	if errors.As(err, &apiErr) {
		log.Printf("error handling %s (%d): %v", r.URL.Path, apiErr.Status, err)
		httpx.WriteAPIError(w, apiErr.Status, dto.ErrorResponseError{
			ErrorCode: apiErr.Code,
			Message:   apiErr.Message,
			Title:     apiErr.Title,
		})
		return
	}
	status := http.StatusInternalServerError
	if errors.Is(err, service.ErrBadRequest) {
		status = http.StatusBadRequest
	}
	log.Printf("error handling %s (%d): %v", r.URL.Path, status, err)
	httpx.WriteError(w, r, status)
}

// statusProbe swallows the response of ServeMux's built-in 404/405 handlers so
// that only the status code (and the Allow header) can be reused.
type statusProbe struct {
	header http.Header
	status int
}

func (p *statusProbe) Header() http.Header {
	if p.header == nil {
		p.header = http.Header{}
	}
	return p.header
}
func (p *statusProbe) Write(b []byte) (int, error) { return len(b), nil }
func (p *statusProbe) WriteHeader(code int)        { p.status = code }

// withJSONErrors replaces the mux's plain-text 404 ("404 page not found") and
// 405 ("Method Not Allowed") bodies with the game's JSON error body.
func withJSONErrors(mux *http.ServeMux) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h, pattern := mux.Handler(r)
		if pattern != "" {
			mux.ServeHTTP(w, r)
			return
		}
		probe := &statusProbe{}
		h.ServeHTTP(probe, r)
		status := probe.status
		if status == 0 {
			status = http.StatusNotFound
		}
		if allow := probe.Header().Get("Allow"); allow != "" {
			w.Header().Set("Allow", allow)
		}
		httpx.WriteError(w, r, status)
	})
}
