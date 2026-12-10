package userdata

import "strings"

func (s *SQLiteStore) QuestStageBests(questType int, stageIDs []int) ([]StageBest, error) {
	out := []StageBest{}
	if len(stageIDs) == 0 {
		return out, nil
	}
	args := []any{questType}
	marks := make([]string, len(stageIDs))
	for i, id := range stageIDs {
		marks[i] = "?"
		args = append(args, id)
	}
	rows, err := s.db.Query(`SELECT `+userColumnsQualified+`, q.stage_id, q.best_love, q.best_play_report
		FROM user_quest_stages q JOIN users u ON u.id = q.user_id
		WHERE q.quest_type = ? AND q.stage_id IN (`+strings.Join(marks, ",")+`)`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var b StageBest
		us := newUserScan(&b.User)
		if err := rows.Scan(append(us.dests(), &b.StageID, &b.BestLove, &b.PlayReport)...); err != nil {
			return nil, err
		}
		us.finish()
		out = append(out, b)
	}
	return out, rows.Err()
}
