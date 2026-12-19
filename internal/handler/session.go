package handler

import (
	"context"
	"encoding/base64"
	"log"
	"net/http"
	"strconv"
	"time"

	"link-like-lovelive/internal/httpx"
	"link-like-lovelive/internal/middleware"
	"link-like-lovelive/internal/service"
	"link-like-lovelive/internal/userdata"
)

// deviceIDHeader identifies the player on every request after registration.
const deviceIDHeader = "x-device-specific-id"

type userKey struct{}

// userFrom returns the user withUser attached to r, or nil.
func userFrom(r *http.Request) *userdata.User {
	u, _ := r.Context().Value(userKey{}).(*userdata.User)
	return u
}

// writeNoUser answers a request that needs a player but did not identify one.
func writeNoUser(w http.ResponseWriter, r *http.Request) {
	log.Printf("%s: missing %s header", r.URL.Path, deviceIDHeader)
	httpx.WriteError(w, r, http.StatusUnauthorized)
}

// withUser resolves the x-device-specific-id header to a user (creating the
// account for an unknown id) and attaches it to the request context.
//
// After the handler ran it rewrites the per-player response headers (name,
// fan_level, jewels, presentbox_count, user_stamina; not on pre-login
// requests, which carry none) from the saved data, so they reflect what the
// request changed. That works because middleware.Global buffers the whole
// response and only sends the headers afterwards.
func withUser(sessions *service.SessionService, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		deviceID := r.Header.Get(deviceIDHeader)
		if deviceID != "" {
			u, err := sessions.Resolve(deviceID)
			if err != nil {
				log.Printf("resolve user for device %s: %v", deviceID, err)
				httpx.WriteError(w, r, http.StatusInternalServerError)
				return
			}
			r = r.WithContext(context.WithValue(r.Context(), userKey{}, u))
		}

		next.ServeHTTP(w, r)

		if deviceID != "" && !middleware.IsPreLogin(r) {
			if u, err := sessions.Lookup(deviceID); err == nil && u != nil {
				setUserHeaders(w.Header(), u)
				if lv, err := sessions.FanLevel(u); err == nil {
					w.Header()["fan_level"] = []string{strconv.Itoa(lv)}
				} else {
					log.Printf("fan level of user %d: %v", u.ID, err)
				}
				if st, err := sessions.StaminaHeader(u); err == nil {
					w.Header()["user_stamina"] = []string{st}
				} else {
					log.Printf("stamina of user %d: %v", u.ID, err)
				}
				w.Header()["is_grand_prix_open"] = []string{strconv.FormatBool(sessions.GrandPrixOpen(time.Now()))}
				if n, err := sessions.PresentCount(u); err == nil {
					w.Header()["presentbox_count"] = []string{strconv.Itoa(n)}
				} else {
					log.Printf("present count of user %d: %v", u.ID, err)
				}
			}
		}
	})
}

func setUserHeaders(h http.Header, u *userdata.User) {
	// Lower-case names set directly (not canonicalised), like middleware.Global.
	h["name"] = []string{base64.StdEncoding.EncodeToString([]byte(u.Name))}
	h["jewel_free"] = []string{strconv.FormatInt(u.JewelFree, 10)}
	h["jewel_paid_apple"] = []string{strconv.FormatInt(u.JewelPaidApple, 10)}
	h["jewel_paid_google"] = []string{strconv.FormatInt(u.JewelPaidGoogle, 10)}
}
