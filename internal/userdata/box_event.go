package userdata

import (
	"database/sql"
	"errors"
)

func (s *SQLiteStore) BoxEvent(userID int64, eventID int) (*BoxEventState, error) {
	st := &BoxEventState{ItemCounts: map[int]int{}, ReceivedSpecials: []int{}}
	err := s.db.QueryRow(`SELECT chances, additional_point, special_point, day, day_count FROM user_box_events
		WHERE user_id = ? AND event_id = ?`, userID, eventID).
		Scan(&st.Chances, &st.AdditionalPoint, &st.SpecialPoint, &st.Day, &st.DayCount)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, err
	}
	rows, err := s.db.Query(`SELECT box_item_id, count FROM user_box_event_items WHERE user_id = ?`, userID)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var id, n int
		if err := rows.Scan(&id, &n); err != nil {
			rows.Close()
			return nil, err
		}
		st.ItemCounts[id] = n
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}
	rows, err = s.db.Query(`SELECT reward_id FROM user_box_event_specials WHERE user_id = ? AND event_id = ? ORDER BY seq`, userID, eventID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var id int
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		st.ReceivedSpecials = append(st.ReceivedSpecials, id)
	}
	return st, rows.Err()
}

func (s *SQLiteStore) AddBoxDropChance(userID int64, eventID int) error {
	_, err := s.db.Exec(`INSERT INTO user_box_events (user_id, event_id, chances) VALUES (?, ?, 1)
		ON CONFLICT (user_id, event_id) DO UPDATE SET chances = chances + 1`, userID, eventID)
	return err
}

func (s *SQLiteStore) SaveBoxDraw(userID int64, eventID, chances int, st *BoxEventState, drawn []int, g *Grant) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var left int
	err = tx.QueryRow(`SELECT chances FROM user_box_events WHERE user_id = ? AND event_id = ?`, userID, eventID).Scan(&left)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	if left < chances {
		return ErrNotEnough
	}
	if _, err := tx.Exec(`INSERT INTO user_box_events (user_id, event_id, chances, additional_point, special_point, day, day_count)
		VALUES (?, ?, ?, ?, ?, ?, ?) ON CONFLICT (user_id, event_id) DO UPDATE SET chances = excluded.chances,
		additional_point = excluded.additional_point, special_point = excluded.special_point, day = excluded.day,
		day_count = excluded.day_count`,
		userID, eventID, left-chances, st.AdditionalPoint, st.SpecialPoint, st.Day, st.DayCount); err != nil {
		return err
	}
	for _, id := range drawn {
		if _, err := tx.Exec(`INSERT INTO user_box_event_items (user_id, box_item_id, count) VALUES (?, ?, 1)
			ON CONFLICT (user_id, box_item_id) DO UPDATE SET count = count + 1`, userID, id); err != nil {
			return err
		}
	}
	if err := grant(tx, userID, g); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *SQLiteStore) ReceiveBoxSpecialRewards(userID int64, eventID int, received int, ids []int, g *Grant) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var seq int
	if err := tx.QueryRow(`SELECT COALESCE(MAX(seq), 0) FROM user_box_event_specials WHERE user_id = ? AND event_id = ?`,
		userID, eventID).Scan(&seq); err != nil {
		return err
	}
	if seq != received {
		return ErrConflict
	}
	for _, id := range ids {
		seq++
		if _, err := tx.Exec(`INSERT INTO user_box_event_specials (user_id, event_id, seq, reward_id) VALUES (?, ?, ?, ?)`,
			userID, eventID, seq, id); err != nil {
			return err
		}
	}
	if err := grant(tx, userID, g); err != nil {
		return err
	}
	return tx.Commit()
}
