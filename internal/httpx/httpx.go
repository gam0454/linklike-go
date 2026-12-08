// Package httpx contains the tiny response helpers shared by the handlers and
// the middleware (Spring's message converters + the game's error body).
package httpx

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"link-like-lovelive/internal/dto"
)

// MarshalJSON encodes v like Jackson: no HTML escaping and no trailing newline.
func MarshalJSON(v any) ([]byte, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(v); err != nil {
		return nil, err
	}
	return bytes.TrimRight(buf.Bytes(), "\n"), nil
}

// WriteJSON writes v as a 200 application/json response, or a 500 error body
// if v cannot be encoded.
func WriteJSON(w http.ResponseWriter, r *http.Request, v any) {
	body, err := MarshalJSON(v)
	if err != nil {
		WriteError(w, r, http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(body)
}

// WriteString mirrors Spring's StringHttpMessageConverter for a String return
// value: the body is written verbatim, and the content type is text/plain
// unless the client explicitly accepts application/json.
func WriteString(w http.ResponseWriter, r *http.Request, s string) {
	ct := "text/plain;charset=UTF-8"
	if strings.Contains(r.Header.Get("Accept"), "application/json") {
		ct = "application/json"
	}
	w.Header().Set("Content-Type", ct)
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(s))
}

// defaultError is the body WriteError sends for a status when the caller has
// no game-specific error. The codes follow the game's "NNNNN_NNNNNN" shape but
// are placeholders: replace one when the real server's code for that case is
// known (or return a service.APIError carrying it).
func defaultError(status int) dto.ErrorResponseError {
	const title = "通信エラー"
	msg := map[int]string{
		http.StatusBadRequest:          "リクエストが正しくありません。",
		http.StatusUnauthorized:        "認証に失敗しました。",
		http.StatusForbidden:           "アクセスが拒否されました。",
		http.StatusNotFound:            "指定されたAPIが見つかりません。",
		http.StatusMethodNotAllowed:    "許可されていないメソッドです。",
		http.StatusInternalServerError: "サーバーでエラーが発生しました。",
	}[status]
	if msg == "" {
		msg = http.StatusText(status)
	}
	return dto.ErrorResponseError{
		ErrorCode: fmt.Sprintf("00000_%06d", status),
		Message:   msg,
		Title:     title,
	}
}

// WriteError answers status with the generic game error body for it.
func WriteError(w http.ResponseWriter, r *http.Request, status int) {
	WriteAPIError(w, status, defaultError(status))
}

// WriteAPIError answers status with body, the game's error shape
// ({"error_code","message","title"}). Every error response goes through here.
func WriteAPIError(w http.ResponseWriter, status int, body dto.ErrorResponseError) {
	b, _ := MarshalJSON(body)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_, _ = w.Write(b)
}
