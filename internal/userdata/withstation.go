package userdata

import "time"

func (s *SQLiteStore) OpenedWithstations(userID int64) (map[string]bool, error) {
	rows, err := s.db.Query(`SELECT live_id FROM user_withstations WHERE user_id = ?`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]bool{}
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		out[id] = true
	}
	return out, rows.Err()
}

func (s *SQLiteStore) OpenWithstation(userID int64, liveID string, prize *Present) (bool, error) {
	tx, err := s.db.Begin()
	if err != nil {
		return false, err
	}
	defer tx.Rollback()
	now := time.Now()
	res, err := tx.Exec(`INSERT INTO user_withstations (user_id, live_id, opened_at) VALUES (?, ?, ?)
		ON CONFLICT (user_id, live_id) DO NOTHING`, userID, liveID, ms(now))
	if err != nil {
		return false, err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return false, nil
	}
	if prize != nil {
		if err := insertPresent(tx, userID, prize, now); err != nil {
			return false, err
		}
	}
	return true, tx.Commit()
}
