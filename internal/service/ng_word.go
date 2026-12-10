package service

import (
	"fmt"
	"net/http"
	"strings"

	"link-like-lovelive/internal/gamedata"
)

// errNGWord is what the game server answers to a text with a word players
// may not use.
func errNGWord(reason error) *APIError {
	return &APIError{
		Status:  http.StatusBadRequest,
		Code:    "00020_121802",
		Message: "使用できない文字が含まれています。",
		Title:   "警告",
		Err:     reason,
	}
}

// foldText lowers text and turns full-width ASCII into half-width, so that
// "ＮＧ" and "Ng" match "ng".
func foldText(text string) string {
	return strings.Map(func(r rune) rune {
		if r >= 0xFF01 && r <= 0xFF5E {
			r -= 0xFEE0
		} else if r == 0x3000 {
			r = ' '
		}
		return r
	}, strings.ToLower(text))
}

// checkNGWords fails with the official error if any text contains one of
// the store's NG words (anywhere, ignoring case and width).
func checkNGWords(store *gamedata.Store, api string, texts ...string) error {
	for _, text := range texts {
		folded := foldText(text)
		for _, w := range store.NGWords {
			if fw := foldText(w); fw != "" && strings.Contains(folded, fw) {
				return errNGWord(fmt.Errorf("%s: %q contains NG word %q", api, text, w))
			}
		}
	}
	return nil
}
