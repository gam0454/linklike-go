package userdata

import (
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"link-like-lovelive/internal/util"
)

// This file holds what the admin page (internal/admin) does to the saved
// data directly, outside the game's own APIs.

// AdminUser is one account as the admin page lists it.
type AdminUser struct {
	ID              int64
	PlayerID        string
	Name            string
	JewelFree       int64
	JewelPaidApple  int64
	JewelPaidGoogle int64
	CreatedAt       time.Time
	LastLoginAt     time.Time
	HasPassword     bool
}

// AdminUsers lists every account, the latest login first.
func (s *SQLiteStore) AdminUsers() ([]AdminUser, error) {
	rows, err := s.db.Query(`SELECT u.id, u.player_id, u.name, u.jewel_free, u.jewel_paid_apple, u.jewel_paid_google,
		u.created_at, u.last_login_at, EXISTS (SELECT 1 FROM user_credentials c WHERE c.user_id = u.id)
		FROM users u ORDER BY u.last_login_at DESC, u.id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []AdminUser
	for rows.Next() {
		var a AdminUser
		var created, login int64
		if err := rows.Scan(&a.ID, &a.PlayerID, &a.Name, &a.JewelFree, &a.JewelPaidApple, &a.JewelPaidGoogle,
			&created, &login, &a.HasPassword); err != nil {
			return nil, err
		}
		a.CreatedAt, a.LastLoginAt = fromMS(created), fromMS(login)
		out = append(out, a)
	}
	return out, rows.Err()
}

// AdminCount is how many rows of table belong to user userID.
func (s *SQLiteStore) AdminCount(userID int64, table string) (int, error) {
	if !adminTables[table] {
		return 0, fmt.Errorf("unknown table %q", table)
	}
	var n int
	err := s.db.QueryRow(`SELECT count(*) FROM `+table+` WHERE user_id = ?`, userID).Scan(&n)
	return n, err
}

// DeleteUser deletes the account and, through the foreign keys, everything
// saved for it (and its follows, friends and requests with others).
func (s *SQLiteStore) DeleteUser(userID int64) error {
	res, err := s.db.Exec(`DELETE FROM users WHERE id = ?`, userID)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}

// SetJewels sets the account's SIsCa.
func (s *SQLiteStore) SetJewels(userID, free, paidApple, paidGoogle int64) error {
	res, err := s.db.Exec(`UPDATE users SET jewel_free = ?, jewel_paid_apple = ?, jewel_paid_google = ? WHERE id = ?`,
		free, paidApple, paidGoogle, userID)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}

// SetItemNum sets how many of itemID the account holds without a time
// limit (the items with a limit are left as they are): the first such stack
// gets num and any other is dropped; 0 drops them all.
func (s *SQLiteStore) SetItemNum(userID int64, itemID int, num int64) error {
	return s.tx(func(tx *sql.Tx) error {
		var id string
		err := tx.QueryRow(`SELECT id FROM user_items WHERE user_id = ? AND item_id = ? AND limit_date_time IS NULL
			ORDER BY created_at, id LIMIT 1`, userID, itemID).Scan(&id)
		switch {
		case errors.Is(err, sql.ErrNoRows):
			if num <= 0 {
				return nil
			}
			_, err = tx.Exec(`INSERT INTO user_items (id, user_id, item_id, item_num, limit_date_time, created_at)
				VALUES (?, ?, ?, ?, NULL, ?)`, util.NewUUID(), userID, itemID, num, ms(time.Now()))
			return err
		case err != nil:
			return err
		}
		if _, err := tx.Exec(`DELETE FROM user_items WHERE user_id = ? AND item_id = ? AND limit_date_time IS NULL AND id <> ?`,
			userID, itemID, id); err != nil {
			return err
		}
		if num <= 0 {
			_, err = tx.Exec(`DELETE FROM user_items WHERE id = ?`, id)
		} else {
			_, err = tx.Exec(`UPDATE user_items SET item_num = ? WHERE id = ?`, num, id)
		}
		return err
	})
}

// ResetTables deletes every row of user userID from each of tables in one
// transaction, and returns how many each lost.
func (s *SQLiteStore) ResetTables(userID int64, tables []string) (map[string]int64, error) {
	for _, t := range tables {
		if !adminTables[t] {
			return nil, fmt.Errorf("unknown table %q", t)
		}
	}
	out := make(map[string]int64, len(tables))
	err := s.tx(func(tx *sql.Tx) error {
		for _, t := range tables {
			res, err := tx.Exec(`DELETE FROM `+t+` WHERE user_id = ?`, userID)
			if err != nil {
				return fmt.Errorf("%s: %w", t, err)
			}
			out[t], _ = res.RowsAffected()
		}
		return nil
	})
	return out, err
}

// Backup writes a consistent copy of the whole database to dir/userdata.db
// (dir is created; it must not hold one yet).
func (s *SQLiteStore) Backup(dir string) (string, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	path := filepath.Join(dir, "userdata.db")
	if _, err := os.Stat(path); err == nil {
		return "", fmt.Errorf("%s already exists", path)
	}
	if _, err := s.db.Exec(`VACUUM INTO ?`, path); err != nil {
		return "", err
	}
	return path, nil
}

func (s *SQLiteStore) tx(f func(*sql.Tx) error) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	if err := f(tx); err != nil {
		tx.Rollback()
		return err
	}
	return tx.Commit()
}

// adminTables are the per-player tables (keyed by user_id) the admin page
// may count and clear; table names cannot be bound as SQL parameters.
var adminTables = map[string]bool{}

func init() {
	for _, t := range []string{
		"user_adv_unlocks", "user_adv_watches",
		"user_box_event_items", "user_box_event_specials", "user_box_events",
		"user_card_displays", "user_cards",
		"user_chapter_days", "user_chapter_missions", "user_chapter_points", "user_chapter_rewards",
		"user_common_missions", "user_contents_release_effects", "user_credentials", "user_daily_tickets",
		"user_dream_cards", "user_exchange_point_rates", "user_exchange_points", "user_fan_points",
		"user_follows", "user_friend_cards",
		"user_gacha_campaigns", "user_gacha_history", "user_gacha_prizes", "user_gacha_series",
		"user_gp_quest_days", "user_gp_quest_stages", "user_gp_rewards",
		"user_grade", "user_grade_records", "user_grand_prix_deck_cards", "user_grand_prix_series",
		"user_items", "user_login_bonuses", "user_login_days",
		"user_mission_achieve_rewards", "user_mission_banners", "user_missions",
		"user_music_plays", "user_my_designs", "user_presents",
		"user_quest_lives", "user_quest_stages",
		"user_raid_dreams", "user_raid_events", "user_raid_points", "user_raid_rewards",
		"user_rhythm_class_missions", "user_rhythm_game", "user_rhythm_live", "user_rhythm_music_scores", "user_rhythm_musics",
		"user_shop_exchanges", "user_simple_tutorials", "user_stamina", "user_stickers", "user_tutorials",
	} {
		adminTables[t] = true
	}
}

// Setting is the server-wide setting key, and whether it is set.
func (s *SQLiteStore) Setting(key string) (string, bool, error) {
	var v string
	err := s.db.QueryRow(`SELECT value FROM server_settings WHERE key = ?`, key).Scan(&v)
	if errors.Is(err, sql.ErrNoRows) {
		return "", false, nil
	}
	return v, err == nil, err
}

// SetSetting saves the server-wide setting key.
func (s *SQLiteStore) SetSetting(key, value string) error {
	_, err := s.db.Exec(`INSERT INTO server_settings (key, value) VALUES (?, ?)
		ON CONFLICT (key) DO UPDATE SET value = excluded.value`, key, value)
	return err
}
