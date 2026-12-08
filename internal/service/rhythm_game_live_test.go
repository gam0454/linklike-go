package service

import (
	"testing"

	"link-like-lovelive/internal/dto"
	"link-like-lovelive/internal/enums"
)

func notes(js ...enums.NotesJudgementType) []dto.NotesResultInfo {
	out := make([]dto.NotesResultInfo, len(js))
	for i, j := range js {
		out[i] = dto.NotesResultInfo{Order: i + 1, JudgementResult: j}
	}
	return out
}

func TestJudge(t *testing.T) {
	const miss, bad, good, perfect = enums.NotesJudgementTypeMiss, enums.NotesJudgementTypeBad, enums.NotesJudgementTypeGood, enums.NotesJudgementTypePerfect
	for _, c := range []struct {
		name    string
		notes   []dto.NotesResultInfo
		cleared bool
		status  enums.RhythmGameLiveClearStatus
		combo   int
	}{
		{"failed", notes(perfect, perfect, miss), false, enums.RhythmGameLiveClearStatusNotClear, 2},
		{"all miss", notes(miss, miss), false, enums.RhythmGameLiveClearStatusNotClear, 0},
		{"clear", notes(perfect, bad, good, good, perfect), true, enums.RhythmGameLiveClearStatusClear, 3},
		{"full combo", notes(perfect, good, perfect), true, enums.RhythmGameLiveClearStatusFullCombo, 3},
		{"all perfect", notes(perfect, enums.NotesJudgementTypePerfectPlus), true, enums.RhythmGameLiveClearStatusAllPerfect, 2},
	} {
		status, combo := judge(c.notes, c.cleared)
		if status != c.status || combo != c.combo {
			t.Errorf("%s: got %d/%d, want %d/%d", c.name, status, combo, c.status, c.combo)
		}
	}
}
