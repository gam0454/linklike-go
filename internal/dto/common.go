package dto

import (
	"strconv"
	"strings"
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

type ErrorResponseError struct {
	ErrorCode string `json:"error_code"`
	Message   string `json:"message"`
	Title     string `json:"title"`
}

// Empty is the body of an API the client declares without a response
// (void): an empty JSON object.
type Empty struct{}
