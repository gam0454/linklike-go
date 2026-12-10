package dto

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"
)

// FlexInt decodes a JSON number, numeric string or bool into an int, the way
// Jackson coerces scalars. The client sends TutorialSetStepRequest.tutorial_id
// as a number (the Java port declared it boolean and dropped the value).
type FlexInt int

func (n *FlexInt) UnmarshalJSON(data []byte) error {
	s := strings.ToLower(strings.Trim(strings.TrimSpace(string(data)), `"`))
	switch s {
	case "true":
		*n = 1
	case "false", "null", "":
		*n = 0
	default:
		f, err := strconv.ParseFloat(s, 64)
		if err != nil {
			return err
		}
		*n = FlexInt(f)
	}
	return nil
}

// FlexTime decodes a DateTime the client sends: ISO 8601 with or without
// an offset (none is read as UTC) or a bare date.
type FlexTime struct{ time.Time }

func (t *FlexTime) UnmarshalJSON(data []byte) error {
	var s string
	if err := json.Unmarshal(data, &s); err != nil {
		return err
	}
	for _, layout := range []string{time.RFC3339Nano, "2006-01-02T15:04:05.9999999", time.DateTime, time.DateOnly} {
		if v, err := time.Parse(layout, s); err == nil {
			t.Time = v
			return nil
		}
	}
	return fmt.Errorf("bad DateTime %q", s)
}

type ErrorResponseError struct {
	ErrorCode string `json:"error_code"`
	Message   string `json:"message"`
	Title     string `json:"title"`
}

// Empty is the body of an API the client declares without a response
// (void): an empty JSON object.
type Empty struct{}
