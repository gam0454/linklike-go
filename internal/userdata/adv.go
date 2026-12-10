package userdata

import "time"

func (s *SQLiteStore) WatchedAdvs(userID int64) (map[int]bool, error) {
	return s.advSet(`SELECT adv_data_id FROM user_adv_watches WHERE user_id = ?`, userID)
}

func (s *SQLiteStore) UnlockedAdvs(userID int64) (map[int]bool, error) {
	return s.advSet(`SELECT adv_data_id FROM user_adv_unlocks WHERE user_id = ?`, userID)
}

func (s *SQLiteStore) UnlockAdv(userID int64, advDataID, itemID int, num int64) (bool, error) {
	tx, err := s.db.Begin()
	if err != nil {
		return false, err
	}
	defer tx.Rollback()
	now := time.Now()
	res, err := tx.Exec(`INSERT INTO user_adv_unlocks (user_id, adv_data_id, unlocked_at) VALUES (?, ?, ?)
		ON CONFLICT (user_id, adv_data_id) DO NOTHING`, userID, advDataID, ms(now))
	if err != nil {
		return false, err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return false, nil
	}
	if err := spendItem(tx, userID, itemID, num, now); err != nil {
		return false, err
	}
	return true, tx.Commit()
}

// advSet runs query (one adv_data_id column for userID) into a set.
func (s *SQLiteStore) advSet(query string, userID int64) (map[int]bool, error) {
	ids, err := s.ints(query, userID)
	if err != nil {
		return nil, err
	}
	out := make(map[int]bool, len(ids))
	for _, id := range ids {
		out[id] = true
	}
	return out, nil
}

func (s *SQLiteStore) WatchAdv(userID int64, advDataID int, presents []Present) (bool, error) {
	tx, err := s.db.Begin()
	if err != nil {
		return false, err
	}
	defer tx.Rollback()
	now := time.Now()
	res, err := tx.Exec(`INSERT INTO user_adv_watches (user_id, adv_data_id, watched_at) VALUES (?, ?, ?)
		ON CONFLICT (user_id, adv_data_id) DO NOTHING`, userID, advDataID, ms(now))
	if err != nil {
		return false, err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return false, nil
	}
	for i := range presents {
		if err := insertPresent(tx, userID, &presents[i], now); err != nil {
			return false, err
		}
	}
	return true, tx.Commit()
}
