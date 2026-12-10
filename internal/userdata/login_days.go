package userdata

import (
	"database/sql"
	"errors"
)

func (s *SQLiteStore) LoginDays(userID int64) (int, error) {
	var n int
	err := s.db.QueryRow(`SELECT days FROM user_login_days WHERE user_id = ?`, userID).Scan(&n)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, nil
	}
	return n, err
}

func (s *SQLiteStore) AddLoginDay(userID int64, day string) (bool, error) {
	res, err := s.db.Exec(`INSERT INTO user_login_days (user_id, days, last_day) VALUES (?, 1, ?)
		ON CONFLICT (user_id) DO UPDATE SET days = days + 1, last_day = excluded.last_day
		WHERE last_day <> excluded.last_day`, userID, day)
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	return n > 0, err
}
