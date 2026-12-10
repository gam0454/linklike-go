package service

import (
	"errors"
	"net/http"
)

// ErrBadRequest marks a request the service refuses as invalid; the handler
// answers 400 with httpx's generic error body. Prefer an APIError with the
// game's real code when it is known.
var ErrBadRequest = errors.New("bad request")

// APIError is an error the client understands: the handler answers Status
// with {"error_code","message","title"} (dto.ErrorResponseError) as the body,
// the shape the game server uses. Err is the internal reason; it is only
// logged.
type APIError struct {
	Status  int
	Code    string
	Message string
	Title   string
	Err     error
}

func (e *APIError) Error() string {
	if e.Err != nil {
		return e.Code + ": " + e.Err.Error()
	}
	return e.Code + ": " + e.Message
}

func (e *APIError) Unwrap() error { return e.Err }

// errConnectUserInfo is what the game server answers to an account/connect
// whose LinkLike ID or password is wrong.
func errConnectUserInfo(reason error) *APIError {
	return &APIError{
		Status:  http.StatusBadRequest,
		Code:    "02008_300201",
		Message: "LinkLikeIDが間違っています。",
		Title:   "ユーザー情報取得エラー",
		Err:     reason,
	}
}

// errCircleWait is what the game server answers to joining or founding a
// circle within circleRejoinWait of leaving or dissolving one. The message
// has a literal \\n, as the official body.
func errCircleWait(reason error) *APIError {
	return &APIError{
		Status:  http.StatusUnauthorized,
		Code:    "06036_011307",
		Message: "一定時間が経過するまで\\n実行できません。",
		Title:   "サークル操作実行エラー",
		Err:     reason,
	}
}
