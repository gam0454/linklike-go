package userdata

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
	"time"

	"link-like-lovelive/internal/util"
)

// migrations are applied in order, once each; the number of applied ones is
// kept in schema_migrations. Only ever append: an installed app's database is
// upgraded by running the entries it has not seen yet.
var migrations = []string{
	`CREATE TABLE users (
		id                 INTEGER PRIMARY KEY AUTOINCREMENT,
		player_id          TEXT    NOT NULL UNIQUE,
		device_specific_id TEXT    NOT NULL UNIQUE,
		name               TEXT    NOT NULL,
		comment            TEXT    NOT NULL,
		fan_level          INTEGER NOT NULL,
		jewel_free         INTEGER NOT NULL,
		jewel_paid_apple   INTEGER NOT NULL,
		jewel_paid_google  INTEGER NOT NULL,
		terms_approved     INTEGER NOT NULL,
		created_at         INTEGER NOT NULL,
		last_login_at      INTEGER NOT NULL
	);
	CREATE TABLE user_tutorials (
		user_id      INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
		tutorial_id  INTEGER NOT NULL,
		completed_at INTEGER NOT NULL,
		PRIMARY KEY (user_id, tutorial_id)
	);
	CREATE TABLE user_cards (
		user_id           INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
		card_datas_id     INTEGER NOT NULL,
		style_level       INTEGER NOT NULL,
		limit_break_times INTEGER NOT NULL,
		created_at        INTEGER NOT NULL,
		PRIMARY KEY (user_id, card_datas_id)
	);
	CREATE TABLE user_decks (
		user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
		deck_no INTEGER NOT NULL,
		deck_id TEXT    NOT NULL,
		name    TEXT    NOT NULL,
		PRIMARY KEY (user_id, deck_no)
	);
	CREATE TABLE user_deck_cards (
		user_id       INTEGER NOT NULL,
		deck_no       INTEGER NOT NULL,
		slot_no       INTEGER NOT NULL,
		deck_card_id  TEXT    NOT NULL,
		card_datas_id INTEGER NOT NULL,
		PRIMARY KEY (user_id, deck_no, slot_no),
		FOREIGN KEY (user_id, deck_no) REFERENCES user_decks(user_id, deck_no) ON DELETE CASCADE
	);`,
	`CREATE TABLE user_credentials (
		user_id    INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
		provider   INTEGER NOT NULL,
		salt       BLOB    NOT NULL,
		hash       BLOB    NOT NULL,
		iterations INTEGER NOT NULL,
		updated_at INTEGER NOT NULL,
		PRIMARY KEY (user_id, provider)
	);`,
	`CREATE TABLE user_my_designs (
		id          TEXT    PRIMARY KEY,
		user_id     INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
		design_type INTEGER NOT NULL,
		parts_info  TEXT    NOT NULL,
		name        TEXT    NOT NULL,
		created_at  INTEGER NOT NULL,
		updated_at  INTEGER NOT NULL
	);
	CREATE INDEX user_my_designs_user ON user_my_designs (user_id, design_type, created_at);`,
	`CREATE TABLE user_fan_points (
		id           INTEGER PRIMARY KEY AUTOINCREMENT,
		user_id      INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
		character_id INTEGER NOT NULL,
		season_id    INTEGER NOT NULL,
		earn_type    INTEGER NOT NULL,
		point        INTEGER NOT NULL,
		message      TEXT    NOT NULL,
		created_at   INTEGER NOT NULL
	);
	CREATE INDEX user_fan_points_user ON user_fan_points (user_id, character_id, created_at);
	CREATE INDEX user_fan_points_character ON user_fan_points (character_id, user_id);`,
	`CREATE TABLE user_music_plays (
		user_id        INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
		musics_id      INTEGER NOT NULL,
		play_count     INTEGER NOT NULL,
		latest_play_at INTEGER NOT NULL,
		PRIMARY KEY (user_id, musics_id)
	);`,
	`CREATE TABLE user_stickers (
		user_id    INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
		sticker_id INTEGER NOT NULL,
		created_at INTEGER NOT NULL,
		PRIMARY KEY (user_id, sticker_id)
	);`,
	`CREATE TABLE user_rhythm_game (
		user_id                      INTEGER PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
		star_total_count             INTEGER NOT NULL DEFAULT 0,
		received_total_mission_order INTEGER NOT NULL DEFAULT 0,
		auto_play_used               INTEGER NOT NULL DEFAULT 0,
		auto_play_day                TEXT    NOT NULL DEFAULT ''
	);
	CREATE TABLE user_rhythm_musics (
		user_id           INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
		music_id          INTEGER NOT NULL,
		mastery_level     INTEGER NOT NULL DEFAULT 1,
		mastery_exp       INTEGER NOT NULL DEFAULT 0,
		high_score        INTEGER NOT NULL DEFAULT 0,
		high_score_status INTEGER NOT NULL DEFAULT 0,
		learned_at        INTEGER NOT NULL,
		PRIMARY KEY (user_id, music_id)
	);
	CREATE TABLE user_rhythm_music_scores (
		user_id         INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
		music_id        INTEGER NOT NULL,
		difficulty      INTEGER NOT NULL,
		technical_score INTEGER NOT NULL DEFAULT 0,
		best_combo      INTEGER NOT NULL DEFAULT 0,
		combo_status    INTEGER NOT NULL DEFAULT 0,
		clear_lamp      INTEGER NOT NULL DEFAULT 0,
		PRIMARY KEY (user_id, music_id, difficulty)
	);
	CREATE TABLE user_rhythm_class_missions (
		user_id        INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
		condition_type INTEGER NOT NULL,
		progress       INTEGER NOT NULL DEFAULT 0,
		received_order INTEGER NOT NULL DEFAULT 0,
		PRIMARY KEY (user_id, condition_type)
	);`,
	`CREATE TABLE user_items (
		id              TEXT    PRIMARY KEY,
		user_id         INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
		item_id         INTEGER NOT NULL,
		item_num        INTEGER NOT NULL,
		limit_date_time INTEGER,
		created_at      INTEGER NOT NULL
	);
	CREATE INDEX user_items_user ON user_items (user_id, item_id);`,
	`CREATE TABLE user_missions (
		user_id      INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
		mission_id   INTEGER NOT NULL,
		achieved_num INTEGER NOT NULL DEFAULT 0,
		received     INTEGER NOT NULL DEFAULT 0,
		PRIMARY KEY (user_id, mission_id)
	);`,
	`CREATE TABLE user_rhythm_live (
		user_id                INTEGER PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
		music_id               INTEGER NOT NULL,
		difficulty             INTEGER NOT NULL,
		deck_no                INTEGER NOT NULL,
		stamina_magnification  INTEGER NOT NULL,
		friend_card_player_id  TEXT    NOT NULL,
		friend_card_id         TEXT    NOT NULL,
		started_at             INTEGER NOT NULL
	);`,
	`CREATE TABLE user_chapter_points (
		user_id     INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
		chapter_id  INTEGER NOT NULL,
		category_id INTEGER NOT NULL,
		point       INTEGER NOT NULL,
		PRIMARY KEY (user_id, chapter_id, category_id)
	);`,
	`CREATE TABLE user_mission_banners (
		user_id      INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
		mission_type INTEGER NOT NULL,
		PRIMARY KEY (user_id, mission_type)
	);`,
	`CREATE TABLE user_icon_frames (
		user_id    INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
		frame_id   INTEGER NOT NULL,
		pickup_at  INTEGER NOT NULL,
		PRIMARY KEY (user_id, frame_id)
	);`,
	`CREATE TABLE user_friend_cards (
		user_id       INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
		card_type     INTEGER NOT NULL,
		card_datas_id INTEGER NOT NULL,
		PRIMARY KEY (user_id, card_type)
	);`,
	// Owned cards get their own id (d_card_datas_id), a UUID as on the
	// official server; existing cards get a random v4 UUID.
	`ALTER TABLE user_cards ADD COLUMN card_uid TEXT NOT NULL DEFAULT '';
	UPDATE user_cards SET card_uid = lower(hex(randomblob(4))) || '-' || lower(hex(randomblob(2))) || '-4' ||
		substr(lower(hex(randomblob(2))), 2) || '-' || substr('89ab', 1 + (abs(random()) % 4), 1) ||
		substr(lower(hex(randomblob(2))), 2) || '-' || lower(hex(randomblob(6)));
	CREATE UNIQUE INDEX user_cards_uid ON user_cards (card_uid);`,
	// Rhythm game skill levels of owned cards (center skill, skill).
	`ALTER TABLE user_cards ADD COLUMN center_skill_level INTEGER NOT NULL DEFAULT 1;
	ALTER TABLE user_cards ADD COLUMN rhythm_game_skill_level INTEGER NOT NULL DEFAULT 1;`,
	`CREATE TABLE user_presents (
		id                 TEXT    PRIMARY KEY,
		user_id            INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
		item_type          INTEGER NOT NULL,
		item_id            INTEGER NOT NULL,
		num                INTEGER NOT NULL,
		comment            TEXT    NOT NULL,
		created_at         INTEGER NOT NULL,
		receipt_limit_time INTEGER,
		received_at        INTEGER,
		life_time_type     INTEGER NOT NULL DEFAULT 0,
		life_time_days     INTEGER,
		life_time_date     INTEGER
	);
	CREATE INDEX user_presents_user ON user_presents (user_id, received_at, created_at);`,
	// Daily and weekly mission progress belongs to a period; achievement mark
	// rewards remember the period they were granted in.
	`ALTER TABLE user_missions ADD COLUMN period TEXT NOT NULL DEFAULT '';
	CREATE TABLE user_mission_achieve_rewards (
		user_id   INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
		reward_id INTEGER NOT NULL,
		period    TEXT    NOT NULL,
		PRIMARY KEY (user_id, reward_id)
	);`,
	// Grand prix: the stage a live is played on, whether a song played is
	// learned (a grand prix theme song can be played without), each stage's
	// deck, and each stage's best score and points.
	`ALTER TABLE user_rhythm_live ADD COLUMN grand_prix_series_id INTEGER NOT NULL DEFAULT 0;
	ALTER TABLE user_rhythm_musics ADD COLUMN learned INTEGER NOT NULL DEFAULT 1;
	CREATE TABLE user_grand_prix_deck_cards (
		user_id       INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
		series_id     INTEGER NOT NULL,
		slot_no       INTEGER NOT NULL,
		id            TEXT    NOT NULL,
		card_datas_id INTEGER NOT NULL,
		is_center     INTEGER NOT NULL DEFAULT 0,
		PRIMARY KEY (user_id, series_id, slot_no)
	);
	CREATE TABLE user_grand_prix_series (
		user_id     INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
		series_id   INTEGER NOT NULL,
		best_score  INTEGER NOT NULL DEFAULT 0,
		total_point INTEGER NOT NULL DEFAULT 0,
		PRIMARY KEY (user_id, series_id)
	);`,
	// Gacha: per series play counts (exec_count in all; paid_count on
	// paid_day, the game day of the last discounted paid-SIsCa play;
	// limited_count against the series' play limit), exchange points
	// (引き換えPt.) and their exchanges, gacha prizes taken, and results.
	`CREATE TABLE user_gacha_series (
		user_id         INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
		gacha_series_id INTEGER NOT NULL,
		exec_count      INTEGER NOT NULL DEFAULT 0,
		paid_day        TEXT    NOT NULL DEFAULT '',
		paid_count      INTEGER NOT NULL DEFAULT 0,
		limited_count   INTEGER NOT NULL DEFAULT 0,
		PRIMARY KEY (user_id, gacha_series_id)
	);
	CREATE TABLE user_exchange_points (
		user_id           INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
		exchange_point_id INTEGER NOT NULL,
		num               INTEGER NOT NULL DEFAULT 0,
		PRIMARY KEY (user_id, exchange_point_id)
	);
	CREATE TABLE user_exchange_point_rates (
		user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
		rate_id INTEGER NOT NULL,
		count   INTEGER NOT NULL DEFAULT 0,
		PRIMARY KEY (user_id, rate_id)
	);
	CREATE TABLE user_gacha_prizes (
		user_id  INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
		prize_id INTEGER NOT NULL,
		PRIMARY KEY (user_id, prize_id)
	);
	CREATE TABLE user_gacha_history (
		id              INTEGER PRIMARY KEY AUTOINCREMENT,
		user_id         INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
		gacha_series_id INTEGER NOT NULL,
		played_at       INTEGER NOT NULL,
		price_type      INTEGER NOT NULL,
		price_num       INTEGER NOT NULL,
		results         TEXT    NOT NULL
	);
	CREATE INDEX user_gacha_history_user ON user_gacha_history (user_id, played_at);`,
	// 21: free gacha campaign plays.
	`CREATE TABLE user_gacha_campaigns (
		user_id     INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
		campaign_id INTEGER NOT NULL,
		day         TEXT    NOT NULL DEFAULT '',
		count       INTEGER NOT NULL DEFAULT 0,
		PRIMARY KEY (user_id, campaign_id)
	);`,
	// 22: school idol stage decks.
	`CREATE TABLE user_stage_decks (
		id             TEXT    PRIMARY KEY,
		user_id        INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
		generations_id INTEGER NOT NULL,
		deck_no        INTEGER NOT NULL,
		name           TEXT    NOT NULL,
		ace_card       TEXT    NOT NULL DEFAULT '',
		UNIQUE (user_id, generations_id, deck_no)
	);
	CREATE TABLE user_stage_deck_cards (
		id       TEXT    PRIMARY KEY,
		deck_id  TEXT    NOT NULL REFERENCES user_stage_decks(id) ON DELETE CASCADE,
		slot_no  INTEGER NOT NULL,
		card_uid TEXT    NOT NULL DEFAULT '',
		side1    TEXT    NOT NULL DEFAULT '',
		side2    TEXT    NOT NULL DEFAULT '',
		UNIQUE (deck_id, slot_no)
	);`,
	// 23: school idol stage records and the live in progress.
	`CREATE TABLE user_quest_stages (
		user_id            INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
		quest_type         INTEGER NOT NULL,
		stage_id           INTEGER NOT NULL,
		clear_status       INTEGER NOT NULL DEFAULT 0,
		best_love          INTEGER NOT NULL DEFAULT 0,
		best_love_music_id INTEGER NOT NULL DEFAULT 0,
		best_play_report   TEXT    NOT NULL DEFAULT '',
		play_count         INTEGER NOT NULL DEFAULT 0,
		PRIMARY KEY (user_id, quest_type, stage_id)
	);
	CREATE TABLE user_quest_lives (
		user_id               INTEGER PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
		quest_live_id         TEXT    NOT NULL,
		quest_type            INTEGER NOT NULL,
		stage_id              INTEGER NOT NULL,
		music_id              INTEGER NOT NULL,
		is_challenge          INTEGER NOT NULL DEFAULT 0,
		deck_id               TEXT    NOT NULL DEFAULT '',
		rental_deck_id        INTEGER NOT NULL DEFAULT 0,
		friend_card_player_id TEXT    NOT NULL DEFAULT '',
		friend_card_id        TEXT    NOT NULL DEFAULT '',
		started_at            INTEGER,
		finished              INTEGER NOT NULL DEFAULT 0,
		result                TEXT    NOT NULL DEFAULT '',
		play_report           TEXT    NOT NULL DEFAULT ''
	);`,
	// 24: school idol stage stamina.
	`CREATE TABLE user_stamina (
		user_id              INTEGER PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
		stamina              INTEGER NOT NULL,
		updated_at           INTEGER NOT NULL,
		jewel_recovery_day   TEXT    NOT NULL DEFAULT '',
		jewel_recovery_count INTEGER NOT NULL DEFAULT 0
	);`,
	// 25: daily live tickets and dream live cards.
	`CREATE TABLE user_daily_tickets (
		user_id        INTEGER PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
		day            TEXT    NOT NULL,
		num            INTEGER NOT NULL,
		recovery_count INTEGER NOT NULL DEFAULT 0
	);
	CREATE TABLE user_dream_cards (
		user_id     INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
		stage_id    INTEGER NOT NULL,
		received_at INTEGER NOT NULL,
		PRIMARY KEY (user_id, stage_id)
	);`,
	// 26: Grade and Grade Quest.
	`CREATE TABLE user_grade (
		user_id     INTEGER PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
		total_point INTEGER NOT NULL DEFAULT 0,
		run         TEXT    NOT NULL DEFAULT ''
	);
	CREATE TABLE user_grade_records (
		user_id   INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
		kind      INTEGER NOT NULL,
		record_id INTEGER NOT NULL,
		value     INTEGER NOT NULL DEFAULT 0,
		PRIMARY KEY (user_id, kind, record_id)
	);`,
	// 27: The school idol stage grand prix.
	`ALTER TABLE user_quest_lives ADD COLUMN rehearsal INTEGER NOT NULL DEFAULT 0;
	CREATE TABLE user_gp_quest_days (
		user_id          INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
		series_id        INTEGER NOT NULL,
		day              TEXT    NOT NULL,
		play_count       INTEGER NOT NULL DEFAULT 0,
		best_point       INTEGER NOT NULL DEFAULT 0,
		best_score       INTEGER NOT NULL DEFAULT 0,
		best_stage_id    INTEGER NOT NULL DEFAULT 0,
		best_music_id    INTEGER NOT NULL DEFAULT 0,
		best_play_report TEXT    NOT NULL DEFAULT '',
		best_at          INTEGER NOT NULL DEFAULT 0,
		PRIMARY KEY (user_id, series_id, day)
	);
	CREATE TABLE user_gp_quest_stages (
		user_id      INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
		stage_id     INTEGER NOT NULL,
		clear_status INTEGER NOT NULL DEFAULT 0,
		clear_day    TEXT    NOT NULL DEFAULT '',
		PRIMARY KEY (user_id, stage_id)
	);
	CREATE TABLE user_gp_rewards (
		user_id       INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
		grand_prix_id INTEGER NOT NULL,
		received_at   INTEGER NOT NULL,
		PRIMARY KEY (user_id, grand_prix_id)
	);`,
	// 28: Raid events.
	`CREATE TABLE user_raid_events (
		user_id        INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
		raid_event_id  INTEGER NOT NULL,
		used           INTEGER NOT NULL DEFAULT 0,
		recovered      INTEGER NOT NULL DEFAULT 0,
		recovery_day   TEXT    NOT NULL DEFAULT '',
		recovery_count INTEGER NOT NULL DEFAULT 0,
		joined         INTEGER NOT NULL DEFAULT 0,
		join_message   TEXT    NOT NULL DEFAULT '',
		PRIMARY KEY (user_id, raid_event_id)
	);
	CREATE TABLE user_raid_points (
		user_id       INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
		raid_event_id INTEGER NOT NULL,
		series_id     INTEGER NOT NULL,
		point         INTEGER NOT NULL DEFAULT 0,
		PRIMARY KEY (user_id, series_id)
	);
	CREATE INDEX user_raid_points_event ON user_raid_points (raid_event_id);
	CREATE TABLE user_raid_rewards (
		user_id     INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
		reward_id   INTEGER NOT NULL,
		received_at INTEGER NOT NULL,
		PRIMARY KEY (user_id, reward_id)
	);
	CREATE TABLE user_raid_dreams (
		user_id       INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
		raid_event_id INTEGER NOT NULL,
		player_name   TEXT    NOT NULL,
		message       TEXT    NOT NULL,
		created_at    INTEGER NOT NULL,
		PRIMARY KEY (user_id, raid_event_id)
	);`,
	// 29: School idol stage skill levels of owned cards (special appeal,
	// skill).
	`ALTER TABLE user_cards ADD COLUMN special_appeal_level INTEGER NOT NULL DEFAULT 1;
	ALTER TABLE user_cards ADD COLUMN skill_level INTEGER NOT NULL DEFAULT 1;`,
	// 30: Exchange shop purchases: how many times the user bought exchange
	// exchange_id of shop in period (a reset period key; '' for all time).
	`CREATE TABLE user_shop_exchanges (
		user_id INTEGER NOT NULL REFERENCES users(id),
		shop INTEGER NOT NULL,
		exchange_id INTEGER NOT NULL,
		period TEXT NOT NULL,
		count INTEGER NOT NULL,
		PRIMARY KEY (user_id, shop, exchange_id, period)
	);`,
	// 31: The birthday the user gave the SIsCa shop (Unix ms of its UTC
	// date; NULL until set).
	`ALTER TABLE users ADD COLUMN birthday INTEGER;`,
	// 32: Login bonuses (days received and the game day of the last one)
	// and home settings (saved wallpapers, the current one, the clock).
	`CREATE TABLE user_login_bonuses (
		user_id INTEGER NOT NULL REFERENCES users(id),
		login_bonus_id INTEGER NOT NULL,
		days INTEGER NOT NULL,
		last_day TEXT NOT NULL,
		PRIMARY KEY (user_id, login_bonus_id)
	);
	CREATE TABLE user_wallpapers (
		user_id INTEGER NOT NULL REFERENCES users(id),
		id TEXT NOT NULL,
		info TEXT NOT NULL,
		created_at INTEGER NOT NULL,
		PRIMARY KEY (user_id, id)
	);
	CREATE TABLE user_home_settings (
		user_id INTEGER PRIMARY KEY REFERENCES users(id),
		current_wallpaper_id TEXT NOT NULL DEFAULT '',
		clock TEXT NOT NULL DEFAULT ''
	);`,
	// 33: The profile card and icon designs the user chose, and the
	// players they muted and reported.
	`CREATE TABLE user_profile_settings (
		user_id INTEGER PRIMARY KEY REFERENCES users(id),
		card_design_id TEXT NOT NULL DEFAULT '',
		icon_design_id TEXT NOT NULL DEFAULT ''
	);
	CREATE TABLE user_mutes (
		user_id INTEGER NOT NULL REFERENCES users(id),
		target_id INTEGER NOT NULL REFERENCES users(id),
		created_at INTEGER NOT NULL,
		PRIMARY KEY (user_id, target_id)
	);
	CREATE TABLE user_reports (
		user_id INTEGER NOT NULL REFERENCES users(id),
		target_id INTEGER NOT NULL REFERENCES users(id),
		report_type INTEGER NOT NULL,
		created_at INTEGER NOT NULL,
		PRIMARY KEY (user_id, target_id)
	);`,
	// 34: Follows, friend requests and friends (one row per side, both
	// with the friendship's id).
	`CREATE TABLE user_follows (
		user_id INTEGER NOT NULL REFERENCES users(id),
		target_id INTEGER NOT NULL REFERENCES users(id),
		created_at INTEGER NOT NULL,
		PRIMARY KEY (user_id, target_id)
	);
	CREATE INDEX user_follows_target ON user_follows (target_id);
	CREATE TABLE user_friend_requests (
		id TEXT PRIMARY KEY,
		from_id INTEGER NOT NULL REFERENCES users(id),
		to_id INTEGER NOT NULL REFERENCES users(id),
		created_at INTEGER NOT NULL,
		UNIQUE (from_id, to_id)
	);
	CREATE INDEX user_friend_requests_to ON user_friend_requests (to_id);
	CREATE TABLE user_friends (
		user_id INTEGER NOT NULL REFERENCES users(id),
		friend_id INTEGER NOT NULL REFERENCES users(id),
		id TEXT NOT NULL,
		created_at INTEGER NOT NULL,
		PRIMARY KEY (user_id, friend_id)
	);`,
	// 35: Chapter missions (progress counted by the server; received ones
	// gave their points), the days counted for day-count missions, and the
	// chapter point rewards received.
	`CREATE TABLE user_chapter_missions (
		user_id INTEGER NOT NULL REFERENCES users(id),
		chapter_id INTEGER NOT NULL,
		mission_id INTEGER NOT NULL,
		progress INTEGER NOT NULL DEFAULT 0,
		received INTEGER NOT NULL DEFAULT 0,
		PRIMARY KEY (user_id, chapter_id, mission_id)
	);
	CREATE TABLE user_chapter_days (
		user_id INTEGER NOT NULL REFERENCES users(id),
		chapter_id INTEGER NOT NULL,
		kind INTEGER NOT NULL,
		day TEXT NOT NULL,
		PRIMARY KEY (user_id, chapter_id, kind, day)
	);
	CREATE TABLE user_chapter_rewards (
		user_id INTEGER NOT NULL REFERENCES users(id),
		reward_id INTEGER NOT NULL,
		received_at INTEGER NOT NULL,
		PRIMARY KEY (user_id, reward_id)
	);`,
	// 36: Simple tutorials finished, contents whose release effect was
	// shown, the card shown for each card series, and the common mission
	// rewards received (in order).
	`CREATE TABLE user_simple_tutorials (
		user_id INTEGER NOT NULL REFERENCES users(id),
		contents_id INTEGER NOT NULL,
		PRIMARY KEY (user_id, contents_id)
	);
	CREATE TABLE user_contents_release_effects (
		user_id INTEGER NOT NULL REFERENCES users(id),
		contents_id INTEGER NOT NULL,
		PRIMARY KEY (user_id, contents_id)
	);
	CREATE TABLE user_card_displays (
		user_id INTEGER NOT NULL REFERENCES users(id),
		card_series_id INTEGER NOT NULL,
		card_datas_id INTEGER NOT NULL,
		PRIMARY KEY (user_id, card_series_id)
	);
	CREATE TABLE user_common_missions (
		user_id INTEGER PRIMARY KEY REFERENCES users(id),
		received_order INTEGER NOT NULL
	);`,
	// 37: Circles, their members (one circle per player; the item
	// donations received but not yet shown and the last chat read),
	// invitations and join requests, and chats (order_id is the chat's
	// order; item requests count the items donated).
	`CREATE TABLE circles (
		id TEXT PRIMARY KEY,
		search_key TEXT NOT NULL UNIQUE,
		name TEXT NOT NULL,
		comment TEXT NOT NULL,
		policy_action INTEGER NOT NULL,
		policy_recruiting INTEGER NOT NULL,
		icon_parts TEXT NOT NULL,
		chat_room_id TEXT NOT NULL,
		rank INTEGER NOT NULL DEFAULT 1,
		created_at INTEGER NOT NULL
	);
	CREATE TABLE circle_members (
		user_id INTEGER PRIMARY KEY REFERENCES users(id),
		circle_id TEXT NOT NULL REFERENCES circles(id),
		position INTEGER NOT NULL,
		joined_at INTEGER NOT NULL,
		read_order_id INTEGER NOT NULL DEFAULT 0,
		result_item_id INTEGER NOT NULL DEFAULT 0,
		result_item_num INTEGER NOT NULL DEFAULT 0
	);
	CREATE INDEX circle_members_circle ON circle_members (circle_id);
	CREATE TABLE circle_invitations (
		id TEXT PRIMARY KEY,
		circle_id TEXT NOT NULL REFERENCES circles(id),
		user_id INTEGER NOT NULL REFERENCES users(id),
		kind INTEGER NOT NULL,
		created_at INTEGER NOT NULL,
		UNIQUE (circle_id, user_id)
	);
	CREATE INDEX circle_invitations_user ON circle_invitations (user_id);
	CREATE TABLE circle_chats (
		order_id INTEGER PRIMARY KEY AUTOINCREMENT,
		id TEXT NOT NULL UNIQUE,
		circle_id TEXT NOT NULL REFERENCES circles(id),
		chat_type INTEGER NOT NULL,
		user_id INTEGER NOT NULL,
		comment TEXT NOT NULL,
		item_id INTEGER NOT NULL DEFAULT 0,
		item_num INTEGER NOT NULL DEFAULT 0,
		donated_num INTEGER NOT NULL DEFAULT 0,
		created_at INTEGER NOT NULL
	);
	CREATE INDEX circle_chats_circle ON circle_chats (circle_id, order_id);`,
	// 38: Box events: per event the lives whose box is not drawn yet, the
	// bonus box and special reward progress and the boxes drawn on day
	// (for drop limits); per box item how often it was drawn; the special
	// rewards received in order.
	`CREATE TABLE user_box_events (
		user_id INTEGER NOT NULL REFERENCES users(id),
		event_id INTEGER NOT NULL,
		chances INTEGER NOT NULL DEFAULT 0,
		additional_point INTEGER NOT NULL DEFAULT 0,
		special_point INTEGER NOT NULL DEFAULT 0,
		day TEXT NOT NULL DEFAULT '',
		day_count INTEGER NOT NULL DEFAULT 0,
		PRIMARY KEY (user_id, event_id)
	);
	CREATE TABLE user_box_event_items (
		user_id INTEGER NOT NULL REFERENCES users(id),
		box_item_id INTEGER NOT NULL,
		count INTEGER NOT NULL,
		PRIMARY KEY (user_id, box_item_id)
	);
	CREATE TABLE user_box_event_specials (
		user_id INTEGER NOT NULL REFERENCES users(id),
		event_id INTEGER NOT NULL,
		seq INTEGER NOT NULL,
		reward_id INTEGER NOT NULL,
		PRIMARY KEY (user_id, event_id, seq)
	);`,
	// With×STATION prizes: a present tied to a live, with its own name;
	// the With×STATIONs a user has opened.
	`ALTER TABLE user_presents ADD COLUMN live_id TEXT NOT NULL DEFAULT '';
	ALTER TABLE user_presents ADD COLUMN name TEXT NOT NULL DEFAULT '';
	CREATE TABLE user_withstations (
		user_id   INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
		live_id   TEXT    NOT NULL,
		opened_at INTEGER NOT NULL,
		PRIMARY KEY (user_id, live_id)
	);`,
	// 40: the activity record stories a user has watched.
	`CREATE TABLE user_adv_watches (
		user_id     INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
		adv_data_id INTEGER NOT NULL,
		watched_at  INTEGER NOT NULL,
		PRIMARY KEY (user_id, adv_data_id)
	);`,
	// 41: the activity record stories a user has unlocked with a key item.
	`CREATE TABLE user_adv_unlocks (
		user_id     INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
		adv_data_id INTEGER NOT NULL,
		unlocked_at INTEGER NOT NULL,
		PRIMARY KEY (user_id, adv_data_id)
	);`,
	// 42: how many game days a user has logged in on, and the last one.
	`CREATE TABLE user_login_days (
		user_id  INTEGER PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
		days     INTEGER NOT NULL,
		last_day TEXT    NOT NULL
	);`,
	// 43: when a user last left or dissolved a circle (the rejoin wait).
	`CREATE TABLE user_circle_leaves (
		user_id INTEGER PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
		left_at INTEGER NOT NULL
	);`,
	// 44: the fan level is the sum of the member fan levels, computed from
	// the fan points; the stored copy is never read.
	`ALTER TABLE users DROP COLUMN fan_level;`,
	// 45: server-wide settings the admin page changes (key -> value).
	`CREATE TABLE server_settings (
		key   TEXT PRIMARY KEY,
		value TEXT NOT NULL
	);`,
}

// SQLiteStore implements Store on a SQLite file. Times are stored as Unix
// milliseconds.
type SQLiteStore struct{ db *sql.DB }

var _ Store = (*SQLiteStore)(nil)

// OpenSQLite opens (creating if needed) the database at path and brings its
// schema up to date. The "sqlite" driver (modernc.org/sqlite) must be
// registered by the caller.
func OpenSQLite(path string) (*SQLiteStore, error) {
	dsn := path + "?_pragma=foreign_keys(1)&_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)"
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}
	// One connection serialises writers, which avoids SQLITE_BUSY entirely;
	// plenty for a personal server.
	db.SetMaxOpenConns(1)
	if err := migrate(db); err != nil {
		db.Close()
		return nil, fmt.Errorf("userdata: migrate %s: %w", path, err)
	}
	return &SQLiteStore{db: db}, nil
}

func migrate(db *sql.DB) error {
	if _, err := db.Exec(`CREATE TABLE IF NOT EXISTS schema_migrations (version INTEGER NOT NULL)`); err != nil {
		return err
	}
	var applied int
	if err := db.QueryRow(`SELECT COALESCE(MAX(version), 0) FROM schema_migrations`).Scan(&applied); err != nil {
		return err
	}
	if applied > len(migrations) {
		return fmt.Errorf("database schema version %d is newer than this server (%d)", applied, len(migrations))
	}
	for v := applied + 1; v <= len(migrations); v++ {
		tx, err := db.Begin()
		if err != nil {
			return err
		}
		if _, err := tx.Exec(migrations[v-1]); err != nil {
			tx.Rollback()
			return fmt.Errorf("migration %d: %w", v, err)
		}
		if _, err := tx.Exec(`INSERT INTO schema_migrations (version) VALUES (?)`, v); err != nil {
			tx.Rollback()
			return err
		}
		if err := tx.Commit(); err != nil {
			return err
		}
	}
	return repairColumns(db)
}

// columnRepairs are columns a migration gained after some databases had
// already applied it: those databases lack them although their schema
// version is current.
var columnRepairs = []struct{ table, column, definition string }{
	// The grand prix migration (the one creating user_grand_prix_deck_cards)
	// gained it later.
	{"user_rhythm_musics", "learned", "INTEGER NOT NULL DEFAULT 1"},
}

// repairColumns adds the columnRepairs a database lacks.
func repairColumns(db *sql.DB) error {
	for _, r := range columnRepairs {
		var n int
		if err := db.QueryRow(`SELECT count(*) FROM pragma_table_info(?) WHERE name = ?`, r.table, r.column).Scan(&n); err != nil {
			return err
		}
		if n > 0 {
			continue
		}
		if _, err := db.Exec(`ALTER TABLE ` + r.table + ` ADD COLUMN ` + r.column + ` ` + r.definition); err != nil {
			return fmt.Errorf("repair %s.%s: %w", r.table, r.column, err)
		}
	}
	return nil
}

func (s *SQLiteStore) Close() error { return s.db.Close() }

func ms(t time.Time) int64     { return t.UnixMilli() }
func fromMS(v int64) time.Time { return time.UnixMilli(v).UTC() }
func boolInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

const userColumns = `id, player_id, device_specific_id, name, comment,
	jewel_free, jewel_paid_apple, jewel_paid_google, terms_approved, created_at, last_login_at`

// userColumnsQualified is userColumns for a query that aliases users as u.
const userColumnsQualified = `u.id, u.player_id, u.device_specific_id, u.name, u.comment,
	u.jewel_free, u.jewel_paid_apple, u.jewel_paid_google, u.terms_approved, u.created_at, u.last_login_at`

func (s *SQLiteStore) UserByDeviceID(deviceID string) (*User, error) {
	return s.userWhere(`device_specific_id = ?`, deviceID)
}

func (s *SQLiteStore) UserByPlayerID(playerID string) (*User, error) {
	return s.userWhere(`player_id = ?`, playerID)
}

func (s *SQLiteStore) userWhere(cond string, arg any) (*User, error) {
	u, err := scanUser(s.db.QueryRow(`SELECT `+userColumns+` FROM users WHERE `+cond, arg))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	return u, err
}

// scanUser reads one row of userColumns.
func scanUser(row interface{ Scan(...any) error }) (*User, error) {
	var u User
	var terms int
	var created, lastLogin int64
	if err := row.Scan(&u.ID, &u.PlayerID, &u.DeviceSpecificID, &u.Name, &u.Comment,
		&u.JewelFree, &u.JewelPaidApple, &u.JewelPaidGoogle, &terms, &created, &lastLogin); err != nil {
		return nil, err
	}
	u.TermsApproved = terms != 0
	u.CreatedAt = fromMS(created)
	u.LastLoginAt = fromMS(lastLogin)
	return &u, nil
}

func (s *SQLiteStore) CreateUser(nu *NewUser) (*User, error) {
	u := nu.User
	now := time.Now().UTC()
	u.CreatedAt, u.LastLoginAt = now, now

	tx, err := s.db.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	res, err := tx.Exec(`INSERT INTO users (player_id, device_specific_id, name, comment,
		jewel_free, jewel_paid_apple, jewel_paid_google, terms_approved, created_at, last_login_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		u.PlayerID, u.DeviceSpecificID, u.Name, u.Comment,
		u.JewelFree, u.JewelPaidApple, u.JewelPaidGoogle, boolInt(u.TermsApproved), ms(now), ms(now))
	if err != nil {
		return nil, err
	}
	if u.ID, err = res.LastInsertId(); err != nil {
		return nil, err
	}

	cardStmt, err := tx.Prepare(`INSERT INTO user_cards (user_id, card_datas_id, style_level, limit_break_times, created_at, card_uid,
		center_skill_level, rhythm_game_skill_level) VALUES (?, ?, ?, ?, ?, ?, ?, ?)`)
	if err != nil {
		return nil, err
	}
	defer cardStmt.Close()
	for _, c := range nu.Cards {
		uid := c.ID
		if uid == "" {
			uid = util.NewUUID()
		}
		if _, err := cardStmt.Exec(u.ID, c.CardDatasID, c.StyleLevel, c.LimitBreakTimes, ms(now), uid,
			max(c.CenterSkillLevel, 1), max(c.RhythmGameSkillLevel, 1)); err != nil {
			return nil, fmt.Errorf("card %d: %w", c.CardDatasID, err)
		}
	}

	for i := range nu.FanPoints {
		if err := addFanPoint(tx, u.ID, &nu.FanPoints[i]); err != nil {
			return nil, err
		}
	}

	for _, d := range nu.Decks {
		if _, err := tx.Exec(`INSERT INTO user_decks (user_id, deck_no, deck_id, name) VALUES (?, ?, ?, ?)`,
			u.ID, d.DeckNo, d.DeckID, d.Name); err != nil {
			return nil, fmt.Errorf("deck %d: %w", d.DeckNo, err)
		}
		for _, c := range d.Cards {
			if _, err := tx.Exec(`INSERT INTO user_deck_cards (user_id, deck_no, slot_no, deck_card_id, card_datas_id) VALUES (?, ?, ?, ?, ?)`,
				u.ID, d.DeckNo, c.SlotNo, c.DeckCardID, c.CardDatasID); err != nil {
				return nil, fmt.Errorf("deck %d slot %d: %w", d.DeckNo, c.SlotNo, err)
			}
		}
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return &u, nil
}

func (s *SQLiteStore) UpdateUser(u *User) error {
	res, err := s.db.Exec(`UPDATE users SET name = ?, comment = ?,
		jewel_free = ?, jewel_paid_apple = ?, jewel_paid_google = ?, terms_approved = ?, last_login_at = ?
		WHERE id = ?`,
		u.Name, u.Comment, u.JewelFree, u.JewelPaidApple, u.JewelPaidGoogle,
		boolInt(u.TermsApproved), ms(u.LastLoginAt), u.ID)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *SQLiteStore) CompleteTutorial(userID int64, tutorialID int) error {
	_, err := s.db.Exec(`INSERT INTO user_tutorials (user_id, tutorial_id, completed_at) VALUES (?, ?, ?)
		ON CONFLICT (user_id, tutorial_id) DO NOTHING`, userID, tutorialID, ms(time.Now()))
	return err
}

func (s *SQLiteStore) CompletedTutorials(userID int64) ([]int, error) {
	rows, err := s.db.Query(`SELECT tutorial_id FROM user_tutorials WHERE user_id = ? ORDER BY tutorial_id`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []int{}
	for rows.Next() {
		var id int
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		out = append(out, id)
	}
	return out, rows.Err()
}

func (s *SQLiteStore) Cards(userID int64) ([]Card, error) {
	rows, err := s.db.Query(`SELECT card_uid, card_datas_id, style_level, limit_break_times, created_at,
		center_skill_level, rhythm_game_skill_level, special_appeal_level, skill_level
		FROM user_cards WHERE user_id = ? ORDER BY created_at, card_datas_id`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Card{}
	for rows.Next() {
		var c Card
		var created int64
		if err := rows.Scan(&c.ID, &c.CardDatasID, &c.StyleLevel, &c.LimitBreakTimes, &created,
			&c.CenterSkillLevel, &c.RhythmGameSkillLevel, &c.SpecialAppealLevel, &c.SkillLevel); err != nil {
			return nil, err
		}
		c.CreatedAt = fromMS(created)
		out = append(out, c)
	}
	return out, rows.Err()
}

func (s *SQLiteStore) Decks(userID int64) ([]Deck, error) {
	rows, err := s.db.Query(`SELECT d.deck_no, d.deck_id, d.name, c.slot_no, c.deck_card_id, c.card_datas_id
		FROM user_decks d LEFT JOIN user_deck_cards c ON c.user_id = d.user_id AND c.deck_no = d.deck_no
		WHERE d.user_id = ? ORDER BY d.deck_no, c.slot_no`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Deck{}
	for rows.Next() {
		var d Deck
		var slot, cardID sql.NullInt64
		var deckCardID sql.NullString
		if err := rows.Scan(&d.DeckNo, &d.DeckID, &d.Name, &slot, &deckCardID, &cardID); err != nil {
			return nil, err
		}
		if n := len(out); n == 0 || out[n-1].DeckNo != d.DeckNo {
			d.Cards = []DeckCard{}
			out = append(out, d)
		}
		if slot.Valid {
			last := &out[len(out)-1]
			last.Cards = append(last.Cards, DeckCard{SlotNo: int(slot.Int64), DeckCardID: deckCardID.String, CardDatasID: int(cardID.Int64)})
		}
	}
	return out, rows.Err()
}

func (s *SQLiteStore) ChangeDeviceID(userID int64, newDeviceID string) error {
	res, err := s.db.Exec(`UPDATE users SET device_specific_id = ? WHERE id = ?`, newDeviceID, userID)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *SQLiteStore) SaveCredential(userID int64, c *Credential) error {
	_, err := s.db.Exec(`INSERT INTO user_credentials (user_id, provider, salt, hash, iterations, updated_at)
		VALUES (?, ?, ?, ?, ?, ?)
		ON CONFLICT (user_id, provider) DO UPDATE SET
			salt = excluded.salt, hash = excluded.hash, iterations = excluded.iterations, updated_at = excluded.updated_at`,
		userID, c.Provider, c.Salt, c.Hash, c.Iterations, ms(time.Now()))
	return err
}

func (s *SQLiteStore) Credential(userID int64, provider int) (*Credential, error) {
	c := Credential{Provider: provider}
	var updated int64
	err := s.db.QueryRow(`SELECT salt, hash, iterations, updated_at FROM user_credentials WHERE user_id = ? AND provider = ?`,
		userID, provider).Scan(&c.Salt, &c.Hash, &c.Iterations, &updated)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	c.UpdatedAt = fromMS(updated)
	return &c, nil
}

func (s *SQLiteStore) DeleteCredential(userID int64, provider int) error {
	_, err := s.db.Exec(`DELETE FROM user_credentials WHERE user_id = ? AND provider = ?`, userID, provider)
	return err
}

func (s *SQLiteStore) MyDesigns(userID int64, designType int) ([]MyDesign, error) {
	rows, err := s.db.Query(`SELECT id, design_type, parts_info, name, created_at, updated_at
		FROM user_my_designs WHERE user_id = ? AND design_type = ? ORDER BY created_at, rowid`, userID, designType)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []MyDesign{}
	for rows.Next() {
		var d MyDesign
		var created, updated int64
		if err := rows.Scan(&d.ID, &d.Type, &d.PartsInfo, &d.Name, &created, &updated); err != nil {
			return nil, err
		}
		d.CreatedAt, d.UpdatedAt = fromMS(created), fromMS(updated)
		out = append(out, d)
	}
	return out, rows.Err()
}

func (s *SQLiteStore) CreateMyDesign(userID int64, d *MyDesign) error {
	now := ms(time.Now())
	_, err := s.db.Exec(`INSERT INTO user_my_designs (id, user_id, design_type, parts_info, name, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)`, d.ID, userID, d.Type, d.PartsInfo, d.Name, now, now)
	return err
}

func (s *SQLiteStore) UpdateMyDesign(userID int64, d *MyDesign) error {
	res, err := s.db.Exec(`UPDATE user_my_designs SET parts_info = ?, name = ?, updated_at = ?
		WHERE id = ? AND user_id = ? AND design_type = ?`,
		d.PartsInfo, d.Name, ms(time.Now()), d.ID, userID, d.Type)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *SQLiteStore) AddFanPoint(userID int64, p *FanPoint) error {
	return addFanPoint(s.db, userID, p)
}

func addFanPoint(ex execer, userID int64, p *FanPoint) error {
	at := p.CreatedAt
	if at.IsZero() {
		at = time.Now()
	}
	_, err := ex.Exec(`INSERT INTO user_fan_points (user_id, character_id, season_id, earn_type, point, message, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)`, userID, p.CharacterID, p.SeasonID, p.EarnType, p.Point, p.Message, ms(at))
	return err
}

func (s *SQLiteStore) FanExperience(userID int64, seasonID int) (map[int]FanExp, error) {
	rows, err := s.db.Query(`SELECT character_id, SUM(point),
		SUM(CASE WHEN season_id = ? THEN point ELSE 0 END)
		FROM user_fan_points WHERE user_id = ? GROUP BY character_id`, seasonID, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[int]FanExp{}
	for rows.Next() {
		var id int
		var e FanExp
		if err := rows.Scan(&id, &e.Member, &e.Season); err != nil {
			return nil, err
		}
		out[id] = e
	}
	return out, rows.Err()
}

func (s *SQLiteStore) FanPoints(userID int64, characterID int) ([]FanPoint, error) {
	rows, err := s.db.Query(`SELECT character_id, season_id, earn_type, point, message, created_at
		FROM user_fan_points WHERE user_id = ? AND character_id = ? ORDER BY created_at, id`, userID, characterID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []FanPoint{}
	for rows.Next() {
		var p FanPoint
		var at int64
		if err := rows.Scan(&p.CharacterID, &p.SeasonID, &p.EarnType, &p.Point, &p.Message, &at); err != nil {
			return nil, err
		}
		p.CreatedAt = fromMS(at)
		out = append(out, p)
	}
	return out, rows.Err()
}

func (s *SQLiteStore) MemberFanRanking(characterID, limit int) ([]RankedUser, error) {
	rows, err := s.db.Query(`SELECT `+userColumnsQualified+`, COALESCE(SUM(f.point), 0) AS exp
		FROM users u LEFT JOIN user_fan_points f ON f.user_id = u.id AND f.character_id = ?
		GROUP BY u.id ORDER BY exp DESC, u.created_at, u.id LIMIT ?`, characterID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []RankedUser{}
	for rows.Next() {
		var r RankedUser
		var terms int
		var created, lastLogin int64
		if err := rows.Scan(&r.ID, &r.PlayerID, &r.DeviceSpecificID, &r.Name, &r.Comment,
			&r.JewelFree, &r.JewelPaidApple, &r.JewelPaidGoogle, &terms, &created, &lastLogin, &r.MemberExp); err != nil {
			return nil, err
		}
		r.TermsApproved = terms != 0
		r.CreatedAt, r.LastLoginAt = fromMS(created), fromMS(lastLogin)
		out = append(out, r)
	}
	return out, rows.Err()
}

func (s *SQLiteStore) AddMusicPlay(userID int64, musicsID int) error {
	_, err := s.db.Exec(`INSERT INTO user_music_plays (user_id, musics_id, play_count, latest_play_at)
		VALUES (?, ?, 1, ?)
		ON CONFLICT (user_id, musics_id) DO UPDATE SET
			play_count = play_count + 1, latest_play_at = excluded.latest_play_at`,
		userID, musicsID, ms(time.Now()))
	return err
}

func (s *SQLiteStore) MusicPlays(userID int64) (map[int]MusicPlay, error) {
	rows, err := s.db.Query(`SELECT musics_id, play_count, latest_play_at
		FROM user_music_plays WHERE user_id = ?`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make(map[int]MusicPlay)
	for rows.Next() {
		var p MusicPlay
		var at int64
		if err := rows.Scan(&p.MusicsID, &p.PlayCount, &at); err != nil {
			return nil, err
		}
		p.LatestPlayAt = fromMS(at)
		out[p.MusicsID] = p
	}
	return out, rows.Err()
}

func (s *SQLiteStore) AddSticker(userID int64, stickerID int) error {
	_, err := s.db.Exec(`INSERT INTO user_stickers (user_id, sticker_id, created_at)
		VALUES (?, ?, ?) ON CONFLICT (user_id, sticker_id) DO NOTHING`,
		userID, stickerID, ms(time.Now()))
	return err
}

func (s *SQLiteStore) Stickers(userID int64) (map[int]Sticker, error) {
	rows, err := s.db.Query(`SELECT sticker_id, created_at FROM user_stickers WHERE user_id = ?`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make(map[int]Sticker)
	for rows.Next() {
		var st Sticker
		var at int64
		if err := rows.Scan(&st.StickerID, &at); err != nil {
			return nil, err
		}
		st.CreatedAt = fromMS(at)
		out[st.StickerID] = st
	}
	return out, rows.Err()
}

func (s *SQLiteStore) RhythmGameState(userID int64) (*RhythmGameState, error) {
	st := &RhythmGameState{}
	err := s.db.QueryRow(`SELECT star_total_count, received_total_mission_order, auto_play_used, auto_play_day
		FROM user_rhythm_game WHERE user_id = ?`, userID).
		Scan(&st.StarTotalCount, &st.ReceivedTotalMissionOrder, &st.AutoPlayUsed, &st.AutoPlayDay)
	if errors.Is(err, sql.ErrNoRows) {
		return st, nil
	}
	if err != nil {
		return nil, err
	}
	return st, nil
}

func (s *SQLiteStore) RhythmGameMusics(userID int64) (map[int]*RhythmGameMusic, error) {
	out := make(map[int]*RhythmGameMusic)
	rows, err := s.db.Query(`SELECT music_id, mastery_level, mastery_exp, high_score, high_score_status, learned_at, learned
		FROM user_rhythm_musics WHERE user_id = ?`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		m := &RhythmGameMusic{}
		var at int64
		if err := rows.Scan(&m.MusicID, &m.MasteryLevel, &m.MasteryExp, &m.HighScore, &m.HighScoreStatus, &at, &m.Learned); err != nil {
			return nil, err
		}
		m.LearnedAt = fromMS(at)
		out[m.MusicID] = m
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	scores, err := s.db.Query(`SELECT music_id, difficulty, technical_score, best_combo, combo_status, clear_lamp
		FROM user_rhythm_music_scores WHERE user_id = ? ORDER BY music_id, difficulty`, userID)
	if err != nil {
		return nil, err
	}
	defer scores.Close()
	for scores.Next() {
		var musicID int
		var sc MusicScore
		if err := scores.Scan(&musicID, &sc.Difficulty, &sc.TechnicalScore, &sc.BestCombo, &sc.ComboStatus, &sc.ClearLamp); err != nil {
			return nil, err
		}
		if m := out[musicID]; m != nil {
			m.Scores = append(m.Scores, sc)
		}
	}
	return out, scores.Err()
}

func (s *SQLiteStore) LearnMusic(userID int64, musicID, itemID int, cost int64) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	now := time.Now()
	res, err := tx.Exec(`INSERT INTO user_rhythm_musics (user_id, music_id, learned_at)
		VALUES (?, ?, ?) ON CONFLICT (user_id, music_id) DO UPDATE SET learned = 1, learned_at = excluded.learned_at
		WHERE learned = 0`, userID, musicID, ms(now))
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return fmt.Errorf("music %d is already learned: %w", musicID, ErrNotEnough)
	}
	if err := spendItem(tx, userID, itemID, cost, now); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *SQLiteStore) ReceiveClassMission(userID int64, conditionType, from, to int, g *Grant) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var order int
	err = tx.QueryRow(`SELECT received_order FROM user_rhythm_class_missions WHERE user_id = ? AND condition_type = ?`,
		userID, conditionType).Scan(&order)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	if order != from {
		return fmt.Errorf("class mission %d: received order is %d, not %d: %w", conditionType, order, from, ErrNotEnough)
	}
	if _, err := tx.Exec(`INSERT INTO user_rhythm_class_missions (user_id, condition_type, received_order)
		VALUES (?, ?, ?) ON CONFLICT (user_id, condition_type) DO UPDATE SET received_order = excluded.received_order`,
		userID, conditionType, to); err != nil {
		return err
	}
	if err := grant(tx, userID, g); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *SQLiteStore) ReceiveTotalMission(userID int64, from, to int, g *Grant) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var order int
	err = tx.QueryRow(`SELECT received_total_mission_order FROM user_rhythm_game WHERE user_id = ?`, userID).Scan(&order)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	if order != from {
		return fmt.Errorf("received total mission order is %d, not %d: %w", order, from, ErrNotEnough)
	}
	if _, err := tx.Exec(`INSERT INTO user_rhythm_game (user_id, received_total_mission_order)
		VALUES (?, ?) ON CONFLICT (user_id) DO UPDATE SET received_total_mission_order = excluded.received_total_mission_order`,
		userID, to); err != nil {
		return err
	}
	if err := grant(tx, userID, g); err != nil {
		return err
	}
	return tx.Commit()
}

// grant gives the user g's cards, items, free SIsCa, music mastery and
// stickers.
func grant(tx *sql.Tx, userID int64, g *Grant) error {
	if g == nil {
		return nil
	}
	for _, c := range g.Cards {
		uid := c.ID
		if uid == "" {
			uid = util.NewUUID()
		}
		if _, err := tx.Exec(`INSERT INTO user_cards (user_id, card_datas_id, style_level, limit_break_times, created_at, card_uid,
			center_skill_level, rhythm_game_skill_level) VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
			userID, c.CardDatasID, max(c.StyleLevel, 1), c.LimitBreakTimes, ms(time.Now()), uid,
			max(c.CenterSkillLevel, 1), max(c.RhythmGameSkillLevel, 1)); err != nil {
			return fmt.Errorf("card %d: %w", c.CardDatasID, err)
		}
	}
	for i := range g.Items {
		if err := addItem(tx, userID, &g.Items[i]); err != nil {
			return err
		}
	}
	if g.JewelFree != 0 {
		if _, err := tx.Exec(`UPDATE users SET jewel_free = jewel_free + ? WHERE id = ?`, g.JewelFree, userID); err != nil {
			return err
		}
	}
	for _, id := range g.Stickers {
		if _, err := tx.Exec(`INSERT INTO user_stickers (user_id, sticker_id, created_at)
			VALUES (?, ?, ?) ON CONFLICT (user_id, sticker_id) DO NOTHING`, userID, id, ms(time.Now())); err != nil {
			return err
		}
	}
	for i := range g.FanPoints {
		if err := addFanPoint(tx, userID, &g.FanPoints[i]); err != nil {
			return err
		}
	}
	for _, m := range g.MusicMastery {
		if _, err := tx.Exec(`INSERT INTO user_rhythm_musics (user_id, music_id, mastery_level, mastery_exp, learned_at)
			VALUES (?, ?, ?, ?, ?) ON CONFLICT (user_id, music_id) DO UPDATE SET mastery_level = excluded.mastery_level,
			mastery_exp = excluded.mastery_exp`, userID, m.MusicID, m.Level, m.Exp, ms(time.Now())); err != nil {
			return err
		}
	}
	return nil
}

func (s *SQLiteStore) ClassMissions(userID int64) (map[int]ClassMission, error) {
	rows, err := s.db.Query(`SELECT condition_type, progress, received_order
		FROM user_rhythm_class_missions WHERE user_id = ?`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make(map[int]ClassMission)
	for rows.Next() {
		var m ClassMission
		if err := rows.Scan(&m.ConditionType, &m.Progress, &m.ReceivedOrder); err != nil {
			return nil, err
		}
		out[m.ConditionType] = m
	}
	return out, rows.Err()
}

func (s *SQLiteStore) Items(userID int64) ([]Item, error) {
	rows, err := s.db.Query(`SELECT id, item_id, item_num, limit_date_time
		FROM user_items WHERE user_id = ? AND item_num > 0 ORDER BY item_id, created_at, id`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Item
	for rows.Next() {
		var it Item
		var limit sql.NullInt64
		if err := rows.Scan(&it.ID, &it.ItemID, &it.Num, &limit); err != nil {
			return nil, err
		}
		if limit.Valid {
			t := fromMS(limit.Int64)
			it.LimitDateTime = &t
		}
		out = append(out, it)
	}
	return out, rows.Err()
}

func (s *SQLiteStore) AddItem(userID int64, it *Item) error {
	return addItem(s.db, userID, it)
}

func (s *SQLiteStore) SetStyleLevel(userID int64, cardDatasID, from, to, itemID int, cost int64) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var level int
	err = tx.QueryRow(`SELECT style_level FROM user_cards WHERE user_id = ? AND card_datas_id = ?`, userID, cardDatasID).Scan(&level)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrNotFound
	}
	if err != nil {
		return err
	}
	if level != from {
		return fmt.Errorf("style level is %d, not %d: %w", level, from, ErrNotEnough)
	}
	if err := spendItem(tx, userID, itemID, cost, time.Now()); err != nil {
		return err
	}
	if _, err := tx.Exec(`UPDATE user_cards SET style_level = ? WHERE user_id = ? AND card_datas_id = ?`, to, userID, cardDatasID); err != nil {
		return err
	}
	return tx.Commit()
}

// skillLevelColumns are the user_cards columns of the rhythm game skill
// levels, by RhythmGameSkillType code.
var skillLevelColumns = map[int]string{1: "center_skill_level", 2: "rhythm_game_skill_level"}

func (s *SQLiteStore) SetSkillLevel(userID int64, cardDatasID, skillType, from, to int, costs map[int]int64) error {
	col, ok := skillLevelColumns[skillType]
	if !ok {
		return fmt.Errorf("unknown skill type %d", skillType)
	}
	return s.raiseCardColumn(userID, cardDatasID, col, from, to, costs)
}

// cardSkillLevelColumns are the user_cards columns of the school idol
// stage skill levels, by LevelUpTargetSkillType code.
var cardSkillLevelColumns = map[int]string{1: "special_appeal_level", 2: "skill_level"}

func (s *SQLiteStore) SetCardSkillLevel(userID int64, cardDatasID, skillType, from, to int, costs map[int]int64) error {
	col, ok := cardSkillLevelColumns[skillType]
	if !ok {
		return fmt.Errorf("unknown skill type %d", skillType)
	}
	return s.raiseCardColumn(userID, cardDatasID, col, from, to, costs)
}

func (s *SQLiteStore) LimitBreakCard(userID int64, cardDatasID, from, to int, costs map[int]int64) error {
	return s.raiseCardColumn(userID, cardDatasID, "limit_break_times", from, to, costs)
}

// raiseCardColumn sets column col of the user's card cardDatasID from from
// to to, spending costs.
func (s *SQLiteStore) raiseCardColumn(userID int64, cardDatasID int, col string, from, to int, costs map[int]int64) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var level int
	err = tx.QueryRow(`SELECT `+col+` FROM user_cards WHERE user_id = ? AND card_datas_id = ?`, userID, cardDatasID).Scan(&level)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrNotFound
	}
	if err != nil {
		return err
	}
	if level != from {
		return fmt.Errorf("%s is %d, not %d: %w", col, level, from, ErrNotEnough)
	}
	now := time.Now()
	for _, itemID := range slices.Sorted(maps.Keys(costs)) {
		if err := spendItem(tx, userID, itemID, costs[itemID], now); err != nil {
			return err
		}
	}
	if _, err := tx.Exec(`UPDATE user_cards SET `+col+` = ? WHERE user_id = ? AND card_datas_id = ?`, to, userID, cardDatasID); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *SQLiteStore) EvolveCard(userID int64, from, to int, costs map[int]int64) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var n int
	if err := tx.QueryRow(`SELECT count(*) FROM user_cards WHERE user_id = ? AND card_datas_id = ?`, userID, from).Scan(&n); err != nil {
		return err
	}
	if n == 0 {
		return ErrNotFound
	}
	if err := tx.QueryRow(`SELECT count(*) FROM user_cards WHERE user_id = ? AND card_datas_id = ?`, userID, to).Scan(&n); err != nil {
		return err
	}
	if n > 0 {
		return fmt.Errorf("card %d is already owned: %w", to, ErrNotEnough)
	}
	now := time.Now()
	for _, itemID := range slices.Sorted(maps.Keys(costs)) {
		if err := spendItem(tx, userID, itemID, costs[itemID], now); err != nil {
			return err
		}
	}
	for _, table := range []string{"user_cards", "user_deck_cards", "user_friend_cards"} {
		if _, err := tx.Exec(`UPDATE `+table+` SET card_datas_id = ? WHERE user_id = ? AND card_datas_id = ?`, to, userID, from); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// spendItem takes n of itemID from the user's unexpired stacks, nearest
// deadline first (stacks without one last); ErrNotEnough if they hold less.
func spendItem(tx *sql.Tx, userID int64, itemID int, n int64, now time.Time) error {
	if n <= 0 {
		return nil
	}
	rows, err := tx.Query(`SELECT id, item_num FROM user_items
		WHERE user_id = ? AND item_id = ? AND item_num > 0 AND (limit_date_time IS NULL OR limit_date_time > ?)
		ORDER BY limit_date_time IS NULL, limit_date_time, created_at, id`, userID, itemID, ms(now))
	if err != nil {
		return err
	}
	type stack struct {
		id  string
		num int64
	}
	var stacks []stack
	for rows.Next() {
		var st stack
		if err := rows.Scan(&st.id, &st.num); err != nil {
			rows.Close()
			return err
		}
		stacks = append(stacks, st)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}
	left := n
	for _, st := range stacks {
		if left == 0 {
			break
		}
		take := min(st.num, left)
		if _, err := tx.Exec(`UPDATE user_items SET item_num = item_num - ? WHERE id = ?`, take, st.id); err != nil {
			return err
		}
		left -= take
	}
	if left > 0 {
		return fmt.Errorf("item %d: need %d, have %d: %w", itemID, n, n-left, ErrNotEnough)
	}
	return nil
}

// execer is *sql.DB or *sql.Tx.
type execer interface {
	Exec(query string, args ...any) (sql.Result, error)
}

func addItem(db execer, userID int64, it *Item) error {
	var limit any
	if it.LimitDateTime != nil {
		limit = ms(*it.LimitDateTime)
	}
	if it.LimitDateTime == nil {
		// Items without a deadline stack in one row.
		res, err := db.Exec(`UPDATE user_items SET item_num = item_num + ?
			WHERE user_id = ? AND item_id = ? AND limit_date_time IS NULL`, it.Num, userID, it.ItemID)
		if err != nil {
			return err
		}
		if n, _ := res.RowsAffected(); n > 0 {
			return nil
		}
	}
	_, err := db.Exec(`INSERT INTO user_items (id, user_id, item_id, item_num, limit_date_time, created_at)
		VALUES (?, ?, ?, ?, ?, ?)`, it.ID, userID, it.ItemID, it.Num, limit, ms(time.Now()))
	return err
}

func (s *SQLiteStore) Missions(userID int64) (map[int]Mission, error) {
	rows, err := s.db.Query(`SELECT mission_id, achieved_num, received, period FROM user_missions WHERE user_id = ?`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make(map[int]Mission)
	for rows.Next() {
		var m Mission
		if err := rows.Scan(&m.MissionID, &m.AchievedNum, &m.Received, &m.Period); err != nil {
			return nil, err
		}
		out[m.MissionID] = m
	}
	return out, rows.Err()
}

func (s *SQLiteStore) FriendCards(userID int64) (map[int]int, error) {
	rows, err := s.db.Query(`SELECT card_type, card_datas_id FROM user_friend_cards WHERE user_id = ?`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make(map[int]int)
	for rows.Next() {
		var t, id int
		if err := rows.Scan(&t, &id); err != nil {
			return nil, err
		}
		out[t] = id
	}
	return out, rows.Err()
}

func (s *SQLiteStore) SetFriendCards(userID int64, cards map[int]int) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for t, id := range cards {
		if id == 0 {
			_, err = tx.Exec(`DELETE FROM user_friend_cards WHERE user_id = ? AND card_type = ?`, userID, t)
		} else {
			_, err = tx.Exec(`INSERT INTO user_friend_cards (user_id, card_type, card_datas_id) VALUES (?, ?, ?)
				ON CONFLICT (user_id, card_type) DO UPDATE SET card_datas_id = excluded.card_datas_id`, userID, t, id)
		}
		if err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (s *SQLiteStore) IconFrames(userID int64) ([]IconFrame, error) {
	rows, err := s.db.Query(`SELECT frame_id, pickup_at FROM user_icon_frames
		WHERE user_id = ? ORDER BY pickup_at, frame_id`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []IconFrame
	for rows.Next() {
		var f IconFrame
		var at int64
		if err := rows.Scan(&f.FrameID, &at); err != nil {
			return nil, err
		}
		f.PickupAt = fromMS(at)
		out = append(out, f)
	}
	return out, rows.Err()
}

func (s *SQLiteStore) AddIconFrame(userID int64, frameID int) error {
	_, err := s.db.Exec(`INSERT OR IGNORE INTO user_icon_frames (user_id, frame_id, pickup_at) VALUES (?, ?, ?)`,
		userID, frameID, ms(time.Now()))
	return err
}

func (s *SQLiteStore) MissionBanners(userID int64) (map[int]bool, error) {
	rows, err := s.db.Query(`SELECT mission_type FROM user_mission_banners WHERE user_id = ?`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make(map[int]bool)
	for rows.Next() {
		var t int
		if err := rows.Scan(&t); err != nil {
			return nil, err
		}
		out[t] = true
	}
	return out, rows.Err()
}

func (s *SQLiteStore) ReceiveMissions(userID int64, missionIDs []int, g *Grant) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for _, id := range missionIDs {
		res, err := tx.Exec(`UPDATE user_missions SET received = 1 WHERE user_id = ? AND mission_id = ? AND received = 0`, userID, id)
		if err != nil {
			return err
		}
		if n, _ := res.RowsAffected(); n == 0 {
			return fmt.Errorf("mission %d: no reward to take: %w", id, ErrNotEnough)
		}
	}
	if err := grant(tx, userID, g); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *SQLiteStore) ReceiveMissionBanner(userID int64, missionType int, g *Grant) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	res, err := tx.Exec(`INSERT OR IGNORE INTO user_mission_banners (user_id, mission_type) VALUES (?, ?)`, userID, missionType)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return fmt.Errorf("mission banner %d: received already: %w", missionType, ErrNotEnough)
	}
	if err := grant(tx, userID, g); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *SQLiteStore) ChapterPoints(userID int64, chapterID int) (map[int]int64, error) {
	rows, err := s.db.Query(`SELECT category_id, point FROM user_chapter_points
		WHERE user_id = ? AND chapter_id = ?`, userID, chapterID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make(map[int]int64)
	for rows.Next() {
		var cat int
		var pt int64
		if err := rows.Scan(&cat, &pt); err != nil {
			return nil, err
		}
		out[cat] = pt
	}
	return out, rows.Err()
}

func (s *SQLiteStore) AddChapterPoint(userID int64, chapterID, categoryID int, point int64) error {
	_, err := s.db.Exec(`INSERT INTO user_chapter_points (user_id, chapter_id, category_id, point)
		VALUES (?, ?, ?, ?)
		ON CONFLICT (user_id, chapter_id, category_id) DO UPDATE SET point = point + excluded.point`,
		userID, chapterID, categoryID, point)
	return err
}

func (s *SQLiteStore) AddMissionProgress(userID int64, missionID int, delta int64, period string) error {
	_, err := s.db.Exec(`INSERT INTO user_missions (user_id, mission_id, achieved_num, received, period)
		VALUES (?, ?, ?, 0, ?)
		ON CONFLICT (user_id, mission_id) DO UPDATE SET
			achieved_num = CASE WHEN period = excluded.period THEN achieved_num + excluded.achieved_num ELSE excluded.achieved_num END,
			received = CASE WHEN period = excluded.period THEN received ELSE 0 END,
			period = excluded.period`,
		userID, missionID, delta, period)
	return err
}

func (s *SQLiteStore) MissionAchieveRewards(userID int64) (map[int]string, error) {
	rows, err := s.db.Query(`SELECT reward_id, period FROM user_mission_achieve_rewards WHERE user_id = ?`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[int]string{}
	for rows.Next() {
		var id int
		var period string
		if err := rows.Scan(&id, &period); err != nil {
			return nil, err
		}
		out[id] = period
	}
	return out, rows.Err()
}

func (s *SQLiteStore) GrantMissionRewards(userID int64, g *MissionGrant) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for _, id := range slices.Sorted(maps.Keys(g.Missions)) {
		// Progress of another period does not count: it starts over at 0.
		res, err := tx.Exec(`INSERT INTO user_missions (user_id, mission_id, achieved_num, received, period)
			VALUES (?, ?, 0, 1, ?)
			ON CONFLICT (user_id, mission_id) DO UPDATE SET
				achieved_num = CASE WHEN period = excluded.period THEN achieved_num ELSE 0 END,
				received = 1, period = excluded.period
			WHERE NOT (period = excluded.period AND received = 1)`, userID, id, g.Missions[id])
		if err != nil {
			return err
		}
		if n, _ := res.RowsAffected(); n == 0 {
			return fmt.Errorf("mission %d: reward already taken: %w", id, ErrNotEnough)
		}
	}
	for _, id := range slices.Sorted(maps.Keys(g.AchieveRewards)) {
		res, err := tx.Exec(`INSERT INTO user_mission_achieve_rewards (user_id, reward_id, period) VALUES (?, ?, ?)
			ON CONFLICT (user_id, reward_id) DO UPDATE SET period = excluded.period
			WHERE period != excluded.period`, userID, id, g.AchieveRewards[id])
		if err != nil {
			return err
		}
		if n, _ := res.RowsAffected(); n == 0 {
			return fmt.Errorf("achievement reward %d: already granted: %w", id, ErrNotEnough)
		}
	}
	now := time.Now()
	for i := range g.Presents {
		p := &g.Presents[i]
		if err := insertPresent(tx, userID, p, now); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (s *SQLiteStore) StartLive(userID int64, l *Live) error {
	_, err := s.db.Exec(`INSERT INTO user_rhythm_live (user_id, music_id, difficulty, deck_no,
			stamina_magnification, friend_card_player_id, friend_card_id, started_at, grand_prix_series_id)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT (user_id) DO UPDATE SET music_id = excluded.music_id, difficulty = excluded.difficulty,
			deck_no = excluded.deck_no, stamina_magnification = excluded.stamina_magnification,
			friend_card_player_id = excluded.friend_card_player_id, friend_card_id = excluded.friend_card_id,
			started_at = excluded.started_at, grand_prix_series_id = excluded.grand_prix_series_id`,
		userID, l.MusicID, l.Difficulty, l.DeckNo, l.StaminaMagnification, l.FriendCardPlayerID, l.FriendCardID, ms(time.Now()),
		l.GrandPrixSeriesID)
	return err
}

func (s *SQLiteStore) CurrentLive(userID int64) (*Live, error) {
	l := &Live{}
	var at int64
	err := s.db.QueryRow(`SELECT music_id, difficulty, deck_no, stamina_magnification,
			friend_card_player_id, friend_card_id, started_at, grand_prix_series_id
		FROM user_rhythm_live WHERE user_id = ?`, userID).
		Scan(&l.MusicID, &l.Difficulty, &l.DeckNo, &l.StaminaMagnification, &l.FriendCardPlayerID, &l.FriendCardID, &at,
			&l.GrandPrixSeriesID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	l.StartedAt = fromMS(at)
	return l, nil
}

func (s *SQLiteStore) EndLive(userID int64) error {
	_, err := s.db.Exec(`DELETE FROM user_rhythm_live WHERE user_id = ?`, userID)
	return err
}

func (s *SQLiteStore) SaveLiveResult(userID int64, r *LiveResult) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if r.Stamina != nil {
		if err := setStamina(tx, userID, r.Stamina); err != nil {
			return err
		}
	}

	m := r.Music
	if _, err := tx.Exec(`INSERT INTO user_rhythm_musics (user_id, music_id, mastery_level, mastery_exp,
			high_score, high_score_status, learned_at, learned)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT (user_id, music_id) DO UPDATE SET mastery_level = excluded.mastery_level,
			mastery_exp = excluded.mastery_exp, high_score = excluded.high_score,
			high_score_status = excluded.high_score_status`,
		userID, m.MusicID, m.MasteryLevel, m.MasteryExp, m.HighScore, m.HighScoreStatus, ms(time.Now()), m.Learned); err != nil {
		return err
	}
	sc := r.Score
	if _, err := tx.Exec(`INSERT INTO user_rhythm_music_scores (user_id, music_id, difficulty,
			technical_score, best_combo, combo_status, clear_lamp)
		VALUES (?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT (user_id, music_id, difficulty) DO UPDATE SET technical_score = excluded.technical_score,
			best_combo = excluded.best_combo, combo_status = excluded.combo_status, clear_lamp = excluded.clear_lamp`,
		userID, m.MusicID, sc.Difficulty, sc.TechnicalScore, sc.BestCombo, sc.ComboStatus, sc.ClearLamp); err != nil {
		return err
	}
	for _, c := range r.ClassMissions {
		if _, err := tx.Exec(`INSERT INTO user_rhythm_class_missions (user_id, condition_type, progress, received_order)
			VALUES (?, ?, ?, ?)
			ON CONFLICT (user_id, condition_type) DO UPDATE SET progress = excluded.progress`,
			userID, c.ConditionType, c.Progress, c.ReceivedOrder); err != nil {
			return err
		}
	}
	st := r.State
	if _, err := tx.Exec(`INSERT INTO user_rhythm_game (user_id, star_total_count, received_total_mission_order,
			auto_play_used, auto_play_day)
		VALUES (?, ?, ?, ?, ?)
		ON CONFLICT (user_id) DO UPDATE SET star_total_count = excluded.star_total_count,
			auto_play_used = excluded.auto_play_used, auto_play_day = excluded.auto_play_day`,
		userID, st.StarTotalCount, st.ReceivedTotalMissionOrder, st.AutoPlayUsed, st.AutoPlayDay); err != nil {
		return err
	}
	for _, mi := range r.Missions {
		if _, err := tx.Exec(`INSERT INTO user_missions (user_id, mission_id, achieved_num, received)
			VALUES (?, ?, ?, 0)
			ON CONFLICT (user_id, mission_id) DO UPDATE SET achieved_num = excluded.achieved_num`,
			userID, mi.MissionID, mi.AchievedNum); err != nil {
			return err
		}
	}
	for i := range r.Items {
		if err := addItem(tx, userID, &r.Items[i]); err != nil {
			return err
		}
	}
	if _, err := tx.Exec(`DELETE FROM user_rhythm_live WHERE user_id = ?`, userID); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *SQLiteStore) SetDeckCards(userID int64, decks []Deck) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for _, d := range decks {
		if _, err := tx.Exec(`INSERT INTO user_decks (user_id, deck_no, deck_id, name) VALUES (?, ?, ?, ?)
			ON CONFLICT (user_id, deck_no) DO NOTHING`, userID, d.DeckNo, d.DeckID, d.Name); err != nil {
			return err
		}
		// Keep each slot's deck card id when the slot stays filled.
		ids := map[int]string{}
		rows, err := tx.Query(`SELECT slot_no, deck_card_id FROM user_deck_cards WHERE user_id = ? AND deck_no = ?`, userID, d.DeckNo)
		if err != nil {
			return err
		}
		for rows.Next() {
			var slot int
			var id string
			if err := rows.Scan(&slot, &id); err != nil {
				rows.Close()
				return err
			}
			ids[slot] = id
		}
		rows.Close()
		if _, err := tx.Exec(`DELETE FROM user_deck_cards WHERE user_id = ? AND deck_no = ?`, userID, d.DeckNo); err != nil {
			return err
		}
		for _, c := range d.Cards {
			id := ids[c.SlotNo]
			if id == "" {
				id = c.DeckCardID
			}
			if _, err := tx.Exec(`INSERT INTO user_deck_cards (user_id, deck_no, slot_no, deck_card_id, card_datas_id)
				VALUES (?, ?, ?, ?, ?)`, userID, d.DeckNo, c.SlotNo, id, c.CardDatasID); err != nil {
				return err
			}
		}
	}
	return tx.Commit()
}

// presentOpen is the condition of a present still in the box at now (ms).
const presentOpen = `received_at IS NULL AND (receipt_limit_time IS NULL OR receipt_limit_time > ?)`

// insertPresent puts p in the user's present box, given at created.
func insertPresent(ex execer, userID int64, p *Present, created time.Time) error {
	_, err := ex.Exec(`INSERT INTO user_presents (id, user_id, item_type, item_id, num, comment, created_at,
		receipt_limit_time, life_time_type, life_time_days, life_time_date, live_id, name)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		p.ID, userID, p.ItemType, p.ItemID, p.Num, p.Comment, ms(created),
		nullMS(p.ReceiptLimitTime), p.LifeTimeType, p.LifeTimeDays, nullMS(p.LifeTimeDate), p.LiveID, p.Name)
	return err
}

func (s *SQLiteStore) AddPresent(userID int64, p *Present) error {
	created := p.CreatedAt
	if created.IsZero() {
		created = time.Now()
	}
	return insertPresent(s.db, userID, p, created)
}

func (s *SQLiteStore) PresentCount(userID int64) (int, error) {
	var n int
	err := s.db.QueryRow(`SELECT count(*) FROM user_presents WHERE user_id = ? AND `+presentOpen, userID, ms(time.Now())).Scan(&n)
	return n, err
}

const presentColumns = `id, item_type, item_id, num, comment, created_at, receipt_limit_time,
	life_time_type, life_time_days, life_time_date, received_at, live_id, name`

func scanPresent(row interface{ Scan(...any) error }) (Present, error) {
	var p Present
	var created int64
	var limitAt, lifeDate, lifeDays, received sql.NullInt64
	if err := row.Scan(&p.ID, &p.ItemType, &p.ItemID, &p.Num, &p.Comment, &created, &limitAt,
		&p.LifeTimeType, &lifeDays, &lifeDate, &received, &p.LiveID, &p.Name); err != nil {
		return p, err
	}
	p.ReceivedAt = fromNullMS(received)
	p.CreatedAt = fromMS(created)
	p.ReceiptLimitTime = fromNullMS(limitAt)
	p.LifeTimeDate = fromNullMS(lifeDate)
	if lifeDays.Valid {
		d := int(lifeDays.Int64)
		p.LifeTimeDays = &d
	}
	return p, nil
}

func (s *SQLiteStore) Presents(userID int64, offset, limit int) ([]Present, error) {
	rows, err := s.db.Query(`SELECT `+presentColumns+`
		FROM user_presents WHERE user_id = ? AND `+presentOpen+`
		ORDER BY created_at DESC, id LIMIT ? OFFSET ?`, userID, ms(time.Now()), limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Present{}
	for rows.Next() {
		p, err := scanPresent(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

func (s *SQLiteStore) PresentHistoryCount(userID int64) (int, error) {
	var n int
	err := s.db.QueryRow(`SELECT count(*) FROM user_presents WHERE user_id = ? AND received_at IS NOT NULL`, userID).Scan(&n)
	return n, err
}

func (s *SQLiteStore) PresentHistory(userID int64, offset, limit int) ([]Present, error) {
	rows, err := s.db.Query(`SELECT `+presentColumns+`
		FROM user_presents WHERE user_id = ? AND received_at IS NOT NULL
		ORDER BY received_at DESC, created_at DESC, id LIMIT ? OFFSET ?`, userID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Present{}
	for rows.Next() {
		p, err := scanPresent(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

func (s *SQLiteStore) FindPresent(userID int64, id string) (*Present, error) {
	p, err := scanPresent(s.db.QueryRow(`SELECT `+presentColumns+` FROM user_presents WHERE user_id = ? AND id = ?`, userID, id))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func (s *SQLiteStore) Present(userID int64, id string) (*Present, error) {
	p, err := scanPresent(s.db.QueryRow(`SELECT `+presentColumns+`
		FROM user_presents WHERE user_id = ? AND id = ? AND `+presentOpen, userID, id, ms(time.Now())))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func (s *SQLiteStore) ReceivePresent(userID int64, id string, at time.Time, g *Grant) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	res, err := tx.Exec(`UPDATE user_presents SET received_at = ? WHERE user_id = ? AND id = ? AND `+presentOpen,
		ms(at), userID, id, ms(at))
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	if err := grant(tx, userID, g); err != nil {
		return err
	}
	return tx.Commit()
}

func nullMS(t *time.Time) any {
	if t == nil {
		return nil
	}
	return ms(*t)
}

func fromNullMS(v sql.NullInt64) *time.Time {
	if !v.Valid {
		return nil
	}
	t := fromMS(v.Int64)
	return &t
}

func (s *SQLiteStore) SetDeckName(userID int64, deckNo int, name string) error {
	res, err := s.db.Exec(`UPDATE user_decks SET name = ? WHERE user_id = ? AND deck_no = ?`, name, userID, deckNo)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *SQLiteStore) GrandPrixDecks(userID int64) (map[int][]GrandPrixDeckCard, error) {
	rows, err := s.db.Query(`SELECT series_id, slot_no, id, card_datas_id, is_center
		FROM user_grand_prix_deck_cards WHERE user_id = ? ORDER BY series_id, slot_no`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[int][]GrandPrixDeckCard{}
	for rows.Next() {
		var series int
		var c GrandPrixDeckCard
		if err := rows.Scan(&series, &c.SlotNo, &c.ID, &c.CardDatasID, &c.IsCenter); err != nil {
			return nil, err
		}
		out[series] = append(out[series], c)
	}
	return out, rows.Err()
}

func (s *SQLiteStore) SetGrandPrixDecks(userID int64, decks map[int][]GrandPrixDeckCard) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for series, cards := range decks {
		if _, err := tx.Exec(`DELETE FROM user_grand_prix_deck_cards WHERE user_id = ? AND series_id = ?`, userID, series); err != nil {
			return err
		}
		for _, c := range cards {
			if _, err := tx.Exec(`INSERT INTO user_grand_prix_deck_cards (user_id, series_id, slot_no, id, card_datas_id, is_center)
				VALUES (?, ?, ?, ?, ?, ?)`, userID, series, c.SlotNo, c.ID, c.CardDatasID, boolInt(c.IsCenter)); err != nil {
				return err
			}
		}
	}
	return tx.Commit()
}

func (s *SQLiteStore) GrandPrixResults(userID int64) (map[int]GrandPrixResult, error) {
	rows, err := s.db.Query(`SELECT series_id, best_score, total_point FROM user_grand_prix_series WHERE user_id = ?`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[int]GrandPrixResult{}
	for rows.Next() {
		var series int
		var r GrandPrixResult
		if err := rows.Scan(&series, &r.BestScore, &r.TotalPoint); err != nil {
			return nil, err
		}
		out[series] = r
	}
	return out, rows.Err()
}

func (s *SQLiteStore) AddGrandPrixResult(userID int64, seriesID int, score, point int64) error {
	_, err := s.db.Exec(`INSERT INTO user_grand_prix_series (user_id, series_id, best_score, total_point)
		VALUES (?, ?, ?, ?)
		ON CONFLICT (user_id, series_id) DO UPDATE SET best_score = max(best_score, excluded.best_score),
			total_point = total_point + excluded.total_point`, userID, seriesID, score, point)
	return err
}

func (s *SQLiteStore) GrandPrixTotals(seriesIDs []int) (map[int64]int64, error) {
	out := map[int64]int64{}
	if len(seriesIDs) == 0 {
		return out, nil
	}
	args := make([]any, len(seriesIDs))
	for i, id := range seriesIDs {
		args[i] = id
	}
	rows, err := s.db.Query(`SELECT user_id, SUM(total_point) FROM user_grand_prix_series
		WHERE series_id IN (?`+strings.Repeat(", ?", len(seriesIDs)-1)+`)
		GROUP BY user_id HAVING SUM(total_point) > 0`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var user, total int64
		if err := rows.Scan(&user, &total); err != nil {
			return nil, err
		}
		out[user] = total
	}
	return out, rows.Err()
}

func (s *SQLiteStore) GachaUser(userID int64) (*GachaUser, error) {
	g := &GachaUser{
		Series:         map[int]GachaSeriesState{},
		ExchangePoints: map[int]int64{},
		ExchangedRates: map[int]int{},
		ReceivedPrizes: map[int64]bool{},
		Campaigns:      map[int]GachaCampaignState{},
	}
	rows, err := s.db.Query(`SELECT gacha_series_id, exec_count, paid_day, paid_count, limited_count
		FROM user_gacha_series WHERE user_id = ?`, userID)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var id int
		var st GachaSeriesState
		if err := rows.Scan(&id, &st.ExecCount, &st.PaidDay, &st.PaidCount, &st.LimitedCount); err != nil {
			rows.Close()
			return nil, err
		}
		g.Series[id] = st
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}
	for _, q := range []struct {
		sql  string
		scan func(*sql.Rows) error
	}{
		{`SELECT exchange_point_id, num FROM user_exchange_points WHERE user_id = ?`, func(r *sql.Rows) error {
			var id int
			var n int64
			err := r.Scan(&id, &n)
			g.ExchangePoints[id] = n
			return err
		}},
		{`SELECT rate_id, count FROM user_exchange_point_rates WHERE user_id = ?`, func(r *sql.Rows) error {
			var id, n int
			err := r.Scan(&id, &n)
			g.ExchangedRates[id] = n
			return err
		}},
		{`SELECT campaign_id, day, count FROM user_gacha_campaigns WHERE user_id = ?`, func(r *sql.Rows) error {
			var id int
			var st GachaCampaignState
			err := r.Scan(&id, &st.Day, &st.Count)
			g.Campaigns[id] = st
			return err
		}},
		{`SELECT prize_id, 0 FROM user_gacha_prizes WHERE user_id = ?`, func(r *sql.Rows) error {
			var id int64
			var zero int
			err := r.Scan(&id, &zero)
			g.ReceivedPrizes[id] = true
			return err
		}},
	} {
		rows, err := s.db.Query(q.sql, userID)
		if err != nil {
			return nil, err
		}
		for rows.Next() {
			if err := q.scan(rows); err != nil {
				rows.Close()
				return nil, err
			}
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			return nil, err
		}
	}
	return g, nil
}

func (s *SQLiteStore) ExchangeGachaPoint(userID int64, pointID int, price int64, rateID, limit int, g *Grant) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	res, err := tx.Exec(`UPDATE user_exchange_points SET num = num - ? WHERE user_id = ? AND exchange_point_id = ? AND num >= ?`,
		price, userID, pointID, price)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 && price > 0 {
		return fmt.Errorf("exchange point %d: fewer than %d: %w", pointID, price, ErrNotEnough)
	}
	res, err = tx.Exec(`INSERT INTO user_exchange_point_rates (user_id, rate_id, count) VALUES (?, ?, 1)
		ON CONFLICT (user_id, rate_id) DO UPDATE SET count = count + 1 WHERE ? = 0 OR count < ?`, userID, rateID, limit, limit)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return fmt.Errorf("exchange %d: limit %d reached: %w", rateID, limit, ErrNotEnough)
	}
	if err := grant(tx, userID, g); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *SQLiteStore) ReceiveGachaPrize(userID int64, prizeID int64, g *Grant) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	res, err := tx.Exec(`INSERT INTO user_gacha_prizes (user_id, prize_id) VALUES (?, ?) ON CONFLICT DO NOTHING`, userID, prizeID)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return fmt.Errorf("gacha prize %d already taken: %w", prizeID, ErrNotEnough)
	}
	if err := grant(tx, userID, g); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *SQLiteStore) GachaHistory(userID int64, since time.Time) ([]GachaHistory, error) {
	rows, err := s.db.Query(`SELECT gacha_series_id, played_at, price_type, price_num, results FROM user_gacha_history
		WHERE user_id = ? AND played_at >= ? ORDER BY played_at DESC, id DESC`, userID, ms(since))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []GachaHistory
	for rows.Next() {
		var h GachaHistory
		var at int64
		var results string
		if err := rows.Scan(&h.GachaSeriesID, &at, &h.PriceType, &h.PriceNum, &results); err != nil {
			return nil, err
		}
		h.PlayedAt = fromMS(at)
		if err := json.Unmarshal([]byte(results), &h.Results); err != nil {
			return nil, err
		}
		out = append(out, h)
	}
	return out, rows.Err()
}

func (s *SQLiteStore) SpendAndGrant(userID int64, itemID int, n int64, g *Grant) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := spendItem(tx, userID, itemID, n, time.Now()); err != nil {
		return err
	}
	if err := grant(tx, userID, g); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *SQLiteStore) PurchaseGacha(userID int64, p *GachaPurchase) (int64, error) {
	tx, err := s.db.Begin()
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()
	if err := spendJewel(tx, userID, p.Jewel, p.PaidJewel); err != nil {
		return 0, err
	}
	if p.TicketNum > 0 {
		if err := spendItem(tx, userID, p.TicketItemID, p.TicketNum, time.Now()); err != nil {
			return 0, err
		}
	}
	var st GachaSeriesState
	err = tx.QueryRow(`SELECT exec_count, paid_day, paid_count, limited_count FROM user_gacha_series
		WHERE user_id = ? AND gacha_series_id = ?`, userID, p.GachaSeriesID).Scan(&st.ExecCount, &st.PaidDay, &st.PaidCount, &st.LimitedCount)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return 0, err
	}
	st.ExecCount += p.Draws
	if p.PaidDay != "" {
		if st.PaidDay != p.PaidDay {
			st.PaidDay, st.PaidCount = p.PaidDay, 0
		}
		if p.PaidLimit > 0 && st.PaidCount >= p.PaidLimit {
			return 0, fmt.Errorf("gacha %d: %d paid plays today: %w", p.GachaSeriesID, st.PaidCount, ErrNotEnough)
		}
		st.PaidCount++
	}
	if p.LimitedMax > 0 {
		if st.LimitedCount >= p.LimitedMax {
			return 0, fmt.Errorf("gacha %d: played %d times: %w", p.GachaSeriesID, st.LimitedCount, ErrNotEnough)
		}
		st.LimitedCount++
	}
	if _, err := tx.Exec(`INSERT INTO user_gacha_series (user_id, gacha_series_id, exec_count, paid_day, paid_count, limited_count)
		VALUES (?, ?, ?, ?, ?, ?) ON CONFLICT (user_id, gacha_series_id) DO UPDATE SET
		exec_count = excluded.exec_count, paid_day = excluded.paid_day, paid_count = excluded.paid_count, limited_count = excluded.limited_count`,
		userID, p.GachaSeriesID, st.ExecCount, st.PaidDay, st.PaidCount, st.LimitedCount); err != nil {
		return 0, err
	}
	if p.CampaignID != 0 {
		var st GachaCampaignState
		err := tx.QueryRow(`SELECT day, count FROM user_gacha_campaigns WHERE user_id = ? AND campaign_id = ?`, userID, p.CampaignID).
			Scan(&st.Day, &st.Count)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return 0, err
		}
		if st.Day != p.CampaignDay {
			st.Day, st.Count = p.CampaignDay, 0
		}
		if p.CampaignLimit > 0 && st.Count >= p.CampaignLimit {
			return 0, fmt.Errorf("campaign %d: used %d times: %w", p.CampaignID, st.Count, ErrNotEnough)
		}
		if _, err := tx.Exec(`INSERT INTO user_gacha_campaigns (user_id, campaign_id, day, count) VALUES (?, ?, ?, ?)
			ON CONFLICT (user_id, campaign_id) DO UPDATE SET day = excluded.day, count = excluded.count`,
			userID, p.CampaignID, st.Day, st.Count+1); err != nil {
			return 0, err
		}
	}
	var before int64
	if p.ExchangePointID != 0 {
		err := tx.QueryRow(`SELECT num FROM user_exchange_points WHERE user_id = ? AND exchange_point_id = ?`, userID, p.ExchangePointID).Scan(&before)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return 0, err
		}
		if p.Points != 0 {
			if _, err := tx.Exec(`INSERT INTO user_exchange_points (user_id, exchange_point_id, num) VALUES (?, ?, ?)
				ON CONFLICT (user_id, exchange_point_id) DO UPDATE SET num = num + excluded.num`, userID, p.ExchangePointID, p.Points); err != nil {
				return 0, err
			}
		}
	}
	if err := grant(tx, userID, p.Grant); err != nil {
		return 0, err
	}
	results, err := json.Marshal(p.History.Results)
	if err != nil {
		return 0, err
	}
	if _, err := tx.Exec(`INSERT INTO user_gacha_history (user_id, gacha_series_id, played_at, price_type, price_num, results)
		VALUES (?, ?, ?, ?, ?, ?)`, userID, p.GachaSeriesID, ms(p.History.PlayedAt), p.History.PriceType, p.History.PriceNum, string(results)); err != nil {
		return 0, err
	}
	return before, tx.Commit()
}

func (s *SQLiteStore) ConvertExchangePoints(userID int64, pointID int, convert func(points int64) *Grant) (int64, error) {
	tx, err := s.db.Begin()
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()
	var n int64
	err = tx.QueryRow(`SELECT num FROM user_exchange_points WHERE user_id = ? AND exchange_point_id = ?`, userID, pointID).Scan(&n)
	if errors.Is(err, sql.ErrNoRows) || err == nil && n <= 0 {
		return 0, nil
	}
	if err != nil {
		return 0, err
	}
	if _, err := tx.Exec(`UPDATE user_exchange_points SET num = 0 WHERE user_id = ? AND exchange_point_id = ?`, userID, pointID); err != nil {
		return 0, err
	}
	if err := grant(tx, userID, convert(n)); err != nil {
		return 0, err
	}
	return n, tx.Commit()
}

func (s *SQLiteStore) StageDecks(userID int64) ([]StageDeck, error) {
	rows, err := s.db.Query(`SELECT d.id, d.generations_id, d.deck_no, d.name, d.ace_card,
		COALESCE(c.id, ''), COALESCE(c.slot_no, 0), COALESCE(c.card_uid, ''), COALESCE(c.side1, ''), COALESCE(c.side2, '')
		FROM user_stage_decks d LEFT JOIN user_stage_deck_cards c ON c.deck_id = d.id
		WHERE d.user_id = ? ORDER BY d.rowid, c.slot_no`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []StageDeck
	for rows.Next() {
		var d StageDeck
		var c StageDeckCard
		if err := rows.Scan(&d.ID, &d.GenerationsID, &d.DeckNo, &d.Name, &d.AceCard, &c.ID, &c.SlotNo, &c.CardID, &c.Side1ID, &c.Side2ID); err != nil {
			return nil, err
		}
		if n := len(out); n == 0 || out[n-1].ID != d.ID {
			out = append(out, d)
		}
		if c.ID != "" {
			out[len(out)-1].Cards = append(out[len(out)-1].Cards, c)
		}
	}
	return out, rows.Err()
}

func (s *SQLiteStore) SaveStageDecks(userID int64, decks []StageDeck) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for i := range decks {
		d := &decks[i]
		if d.ID == "" {
			d.ID = util.NewUUID()
		}
		if _, err := tx.Exec(`INSERT INTO user_stage_decks (id, user_id, generations_id, deck_no, name, ace_card) VALUES (?, ?, ?, ?, ?, ?)
			ON CONFLICT (id) DO UPDATE SET generations_id = excluded.generations_id, deck_no = excluded.deck_no,
			name = excluded.name, ace_card = excluded.ace_card WHERE user_id = excluded.user_id`,
			d.ID, userID, d.GenerationsID, d.DeckNo, d.Name, d.AceCard); err != nil {
			return fmt.Errorf("deck %s: %w", d.ID, err)
		}
		if _, err := tx.Exec(`DELETE FROM user_stage_deck_cards WHERE deck_id = ?`, d.ID); err != nil {
			return err
		}
		for j := range d.Cards {
			c := &d.Cards[j]
			if c.ID == "" {
				c.ID = util.NewUUID()
			}
			if _, err := tx.Exec(`INSERT INTO user_stage_deck_cards (id, deck_id, slot_no, card_uid, side1, side2) VALUES (?, ?, ?, ?, ?, ?)`,
				c.ID, d.ID, c.SlotNo, c.CardID, c.Side1ID, c.Side2ID); err != nil {
				return fmt.Errorf("deck %s slot %d: %w", d.ID, c.SlotNo, err)
			}
		}
	}
	return tx.Commit()
}

func (s *SQLiteStore) DeleteStageDeck(userID int64, deckID string) error {
	res, err := s.db.Exec(`DELETE FROM user_stage_decks WHERE user_id = ? AND id = ?`, userID, deckID)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *SQLiteStore) QuestStages(userID int64, questType int) (map[int]QuestStage, error) {
	rows, err := s.db.Query(`SELECT stage_id, clear_status, best_love, best_love_music_id, best_play_report, play_count
		FROM user_quest_stages WHERE user_id = ? AND quest_type = ?`, userID, questType)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[int]QuestStage{}
	for rows.Next() {
		q := QuestStage{QuestType: questType}
		if err := rows.Scan(&q.StageID, &q.ClearStatus, &q.BestLove, &q.BestLoveMusicID, &q.BestPlayReport, &q.PlayCount); err != nil {
			return nil, err
		}
		out[q.StageID] = q
	}
	return out, rows.Err()
}

func (s *SQLiteStore) QuestLive(userID int64) (*QuestLive, error) {
	var l QuestLive
	var started sql.NullInt64
	err := s.db.QueryRow(`SELECT quest_live_id, quest_type, stage_id, music_id, is_challenge, deck_id, rental_deck_id,
		friend_card_player_id, friend_card_id, started_at, finished, result, play_report, rehearsal
		FROM user_quest_lives WHERE user_id = ?`, userID).
		Scan(&l.ID, &l.QuestType, &l.StageID, &l.MusicID, &l.IsChallenge, &l.DeckID, &l.RentalDeckID,
			&l.FriendCardPlayerID, &l.FriendCardID, &started, &l.Finished, &l.Result, &l.PlayReport, &l.IsRehearsal)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	l.StartedAt = fromNullMS(started)
	return &l, nil
}

func (s *SQLiteStore) SetQuestLive(userID int64, l *QuestLive) error {
	_, err := s.db.Exec(`INSERT OR REPLACE INTO user_quest_lives (user_id, quest_live_id, quest_type, stage_id, music_id,
		is_challenge, deck_id, rental_deck_id, friend_card_player_id, friend_card_id, started_at, finished, result, play_report,
		rehearsal) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		userID, l.ID, l.QuestType, l.StageID, l.MusicID, l.IsChallenge, l.DeckID, l.RentalDeckID,
		l.FriendCardPlayerID, l.FriendCardID, nullMS(l.StartedAt), l.Finished, l.Result, l.PlayReport, l.IsRehearsal)
	return err
}

func (s *SQLiteStore) StartQuestLive(userID int64, id string, at time.Time) error {
	res, err := s.db.Exec(`UPDATE user_quest_lives SET started_at = ? WHERE user_id = ? AND quest_live_id = ? AND finished = 0`,
		ms(at), userID, id)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *SQLiteStore) DeleteQuestLive(userID int64) error {
	_, err := s.db.Exec(`DELETE FROM user_quest_lives WHERE user_id = ?`, userID)
	return err
}

func (s *SQLiteStore) FinishQuest(userID int64, live *QuestLive, stage QuestStage, cost QuestCost, g *Grant) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if live != nil {
		res, err := tx.Exec(`UPDATE user_quest_lives SET finished = 1, result = ?, play_report = ?
			WHERE user_id = ? AND quest_live_id = ? AND finished = 0`, live.Result, live.PlayReport, userID, live.ID)
		if err != nil {
			return err
		}
		if n, _ := res.RowsAffected(); n == 0 {
			return ErrNotFound
		}
	}
	if _, err := tx.Exec(`INSERT OR REPLACE INTO user_quest_stages (user_id, quest_type, stage_id, clear_status, best_love,
		best_love_music_id, best_play_report, play_count) VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		userID, stage.QuestType, stage.StageID, stage.ClearStatus, stage.BestLove, stage.BestLoveMusicID,
		stage.BestPlayReport, stage.PlayCount); err != nil {
		return err
	}
	if cost.Stamina != nil {
		if err := setStamina(tx, userID, cost.Stamina); err != nil {
			return err
		}
	}
	if cost.Daily != nil {
		if err := setDailyTicket(tx, userID, cost.Daily); err != nil {
			return err
		}
	}
	now := time.Now()
	for id, n := range cost.Items {
		if err := spendItem(tx, userID, id, n, now); err != nil {
			return err
		}
	}
	if err := grant(tx, userID, g); err != nil {
		return err
	}
	return tx.Commit()
}

func setStamina(tx *sql.Tx, userID int64, st *Stamina) error {
	_, err := tx.Exec(`INSERT OR REPLACE INTO user_stamina (user_id, stamina, updated_at, jewel_recovery_day, jewel_recovery_count)
		VALUES (?, ?, ?, ?, ?)`, userID, st.Now, ms(st.UpdatedAt), st.JewelRecoveryDay, st.JewelRecoveryCount)
	return err
}

func (s *SQLiteStore) RecoverStamina(userID int64, st Stamina, jewel int64, items map[int]int64, daily *DailyTicket) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := spendJewel(tx, userID, jewel, 0); err != nil {
		return err
	}
	now := time.Now()
	for id, n := range items {
		if err := spendItem(tx, userID, id, n, now); err != nil {
			return err
		}
	}
	if err := setStamina(tx, userID, &st); err != nil {
		return err
	}
	if daily != nil {
		if err := setDailyTicket(tx, userID, daily); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func setDailyTicket(tx *sql.Tx, userID int64, t *DailyTicket) error {
	_, err := tx.Exec(`INSERT OR REPLACE INTO user_daily_tickets (user_id, day, num, recovery_count) VALUES (?, ?, ?, ?)`,
		userID, t.Day, t.Num, t.RecoveryCount)
	return err
}

func (s *SQLiteStore) DailyTicket(userID int64) (*DailyTicket, error) {
	var t DailyTicket
	err := s.db.QueryRow(`SELECT day, num, recovery_count FROM user_daily_tickets WHERE user_id = ?`, userID).
		Scan(&t.Day, &t.Num, &t.RecoveryCount)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &t, nil
}

func (s *SQLiteStore) SetDailyTicket(userID int64, t DailyTicket, jewel int64) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := spendJewel(tx, userID, jewel, 0); err != nil {
		return err
	}
	if err := setDailyTicket(tx, userID, &t); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *SQLiteStore) DreamCards(userID int64) (map[int]bool, error) {
	rows, err := s.db.Query(`SELECT stage_id FROM user_dream_cards WHERE user_id = ?`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[int]bool{}
	for rows.Next() {
		var id int
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		out[id] = true
	}
	return out, rows.Err()
}

func (s *SQLiteStore) ReceiveDreamCard(userID int64, stageID int, g *Grant, limitBreakCard, limitBreak int) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	res, err := tx.Exec(`INSERT OR IGNORE INTO user_dream_cards (user_id, stage_id, received_at) VALUES (?, ?, ?)`,
		userID, stageID, ms(time.Now()))
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	if err := grant(tx, userID, g); err != nil {
		return err
	}
	if limitBreakCard != 0 {
		if _, err := tx.Exec(`UPDATE user_cards SET limit_break_times = MAX(limit_break_times, ?) WHERE user_id = ? AND card_datas_id = ?`,
			limitBreak, userID, limitBreakCard); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (s *SQLiteStore) Stamina(userID int64) (*Stamina, error) {
	var st Stamina
	var at int64
	err := s.db.QueryRow(`SELECT stamina, updated_at, jewel_recovery_day, jewel_recovery_count FROM user_stamina WHERE user_id = ?`, userID).
		Scan(&st.Now, &at, &st.JewelRecoveryDay, &st.JewelRecoveryCount)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	st.UpdatedAt = fromMS(at)
	return &st, nil
}

// spendJewel takes jewel SIsCa (free first, then paid) and paidJewel paid
// SIsCa from the user; ErrNotEnough if the user has too few.
func spendJewel(tx *sql.Tx, userID int64, jewel, paidJewel int64) error {
	if jewel <= 0 && paidJewel <= 0 {
		return nil
	}
	var free, apple, google int64
	if err := tx.QueryRow(`SELECT jewel_free, jewel_paid_apple, jewel_paid_google FROM users WHERE id = ?`, userID).
		Scan(&free, &apple, &google); err != nil {
		return err
	}
	if jewel > free+apple+google || paidJewel > apple+google || jewel+paidJewel > free+apple+google {
		return fmt.Errorf("SIsCa %d (paid %d): %w", jewel, paidJewel, ErrNotEnough)
	}
	paid := paidJewel + max(jewel-free, 0)
	free -= min(jewel, free)
	fromApple := min(paid, apple)
	apple -= fromApple
	google -= paid - fromApple
	_, err := tx.Exec(`UPDATE users SET jewel_free = ?, jewel_paid_apple = ?, jewel_paid_google = ? WHERE id = ?`,
		free, apple, google, userID)
	return err
}

func (s *SQLiteStore) Grade(userID int64) (*Grade, error) {
	g := Grade{Records: map[int]map[int]int{}}
	err := s.db.QueryRow(`SELECT total_point, run FROM user_grade WHERE user_id = ?`, userID).Scan(&g.TotalPoint, &g.Run)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, err
	}
	rows, err := s.db.Query(`SELECT kind, record_id, value FROM user_grade_records WHERE user_id = ?`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var kind, id, v int
		if err := rows.Scan(&kind, &id, &v); err != nil {
			return nil, err
		}
		if g.Records[kind] == nil {
			g.Records[kind] = map[int]int{}
		}
		g.Records[kind][id] = v
	}
	return &g, rows.Err()
}

func (s *SQLiteStore) SaveGrade(userID int64, live *QuestLive, addPoint int64, run *string, records []GradeRecord, g *Grant) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if live != nil {
		res, err := tx.Exec(`UPDATE user_quest_lives SET finished = 1, result = ?, play_report = ?
			WHERE user_id = ? AND quest_live_id = ? AND finished = 0`, live.Result, live.PlayReport, userID, live.ID)
		if err != nil {
			return err
		}
		if n, _ := res.RowsAffected(); n == 0 {
			return ErrNotFound
		}
	}
	if _, err := tx.Exec(`INSERT OR IGNORE INTO user_grade (user_id) VALUES (?)`, userID); err != nil {
		return err
	}
	if _, err := tx.Exec(`UPDATE user_grade SET total_point = total_point + ? WHERE user_id = ?`, addPoint, userID); err != nil {
		return err
	}
	if run != nil {
		if _, err := tx.Exec(`UPDATE user_grade SET run = ? WHERE user_id = ?`, *run, userID); err != nil {
			return err
		}
	}
	for _, r := range records {
		if _, err := tx.Exec(`INSERT OR REPLACE INTO user_grade_records (user_id, kind, record_id, value) VALUES (?, ?, ?, ?)`,
			userID, r.Kind, r.ID, r.Value); err != nil {
			return err
		}
	}
	if err := grant(tx, userID, g); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *SQLiteStore) GrandPrixQuestDays(seriesIDs []int) ([]GrandPrixQuestDay, error) {
	out := []GrandPrixQuestDay{}
	if len(seriesIDs) == 0 {
		return out, nil
	}
	args := make([]any, len(seriesIDs))
	for i, id := range seriesIDs {
		args[i] = id
	}
	rows, err := s.db.Query(`SELECT d.user_id, u.player_id, u.name, d.series_id, d.day, d.play_count, d.best_point,
		d.best_score, d.best_stage_id, d.best_music_id, d.best_play_report, d.best_at
		FROM user_gp_quest_days d JOIN users u ON u.id = d.user_id
		WHERE d.series_id IN (?`+strings.Repeat(", ?", len(seriesIDs)-1)+`) ORDER BY d.day, d.user_id, d.series_id`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var d GrandPrixQuestDay
		var at int64
		if err := rows.Scan(&d.UserID, &d.PlayerID, &d.Name, &d.SeriesID, &d.Day, &d.PlayCount, &d.BestPoint,
			&d.BestScore, &d.BestStageID, &d.BestMusicID, &d.BestPlayReport, &at); err != nil {
			return nil, err
		}
		d.BestAt = fromMS(at)
		out = append(out, d)
	}
	return out, rows.Err()
}

func (s *SQLiteStore) GrandPrixQuestStages(userID int64) (map[int]GrandPrixQuestStage, error) {
	rows, err := s.db.Query(`SELECT stage_id, clear_status, clear_day FROM user_gp_quest_stages WHERE user_id = ?`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[int]GrandPrixQuestStage{}
	for rows.Next() {
		var st GrandPrixQuestStage
		if err := rows.Scan(&st.StageID, &st.ClearStatus, &st.ClearDay); err != nil {
			return nil, err
		}
		out[st.StageID] = st
	}
	return out, rows.Err()
}

func (s *SQLiteStore) FinishGrandPrixQuest(userID int64, live *QuestLive, play *GrandPrixQuestPlay, g *Grant) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	res, err := tx.Exec(`UPDATE user_quest_lives SET finished = 1, result = ?, play_report = ?
		WHERE user_id = ? AND quest_live_id = ? AND finished = 0`, live.Result, live.PlayReport, userID, live.ID)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	if play != nil {
		if _, err := tx.Exec(`INSERT INTO user_gp_quest_days (user_id, series_id, day, play_count) VALUES (?, ?, ?, 1)
			ON CONFLICT (user_id, series_id, day) DO UPDATE SET play_count = play_count + 1`,
			userID, play.SeriesID, play.Day); err != nil {
			return err
		}
		if _, err := tx.Exec(`UPDATE user_gp_quest_days SET best_point = ?, best_score = ?, best_stage_id = ?,
			best_music_id = ?, best_play_report = ?, best_at = ?
			WHERE user_id = ? AND series_id = ? AND day = ? AND best_point < ?`,
			play.Point, play.Score, play.StageID, play.MusicID, play.PlayReport, ms(play.At),
			userID, play.SeriesID, play.Day, play.Point); err != nil {
			return err
		}
		if play.Stars > 0 {
			if _, err := tx.Exec(`INSERT INTO user_gp_quest_stages (user_id, stage_id, clear_status, clear_day) VALUES (?, ?, ?, ?)
				ON CONFLICT (user_id, stage_id) DO UPDATE SET clear_status = max(clear_status, excluded.clear_status),
					clear_day = min(clear_day, excluded.clear_day)`,
				userID, play.StageID, play.Stars, play.Day); err != nil {
				return err
			}
		}
	}
	if err := grant(tx, userID, g); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *SQLiteStore) GrandPrixRewarded(userID int64, gpID int) (bool, error) {
	var n int
	err := s.db.QueryRow(`SELECT count(*) FROM user_gp_rewards WHERE user_id = ? AND grand_prix_id = ?`, userID, gpID).Scan(&n)
	return n > 0, err
}

func (s *SQLiteStore) GrantGrandPrixRewards(userID int64, gpID int, presents []Present) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	now := time.Now()
	res, err := tx.Exec(`INSERT OR IGNORE INTO user_gp_rewards (user_id, grand_prix_id, received_at) VALUES (?, ?, ?)`,
		userID, gpID, ms(now))
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return fmt.Errorf("grand prix %d rewards: %w", gpID, ErrNotEnough)
	}
	for i := range presents {
		p := &presents[i]
		if err := insertPresent(tx, userID, p, now); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (s *SQLiteStore) RaidEventUser(userID int64, eventID int) (RaidEventUser, error) {
	var r RaidEventUser
	err := s.db.QueryRow(`SELECT used, recovered, recovery_day, recovery_count, joined, join_message
		FROM user_raid_events WHERE user_id = ? AND raid_event_id = ?`, userID, eventID).
		Scan(&r.Used, &r.Recovered, &r.RecoveryDay, &r.RecoveryCount, &r.Joined, &r.JoinMessage)
	if errors.Is(err, sql.ErrNoRows) {
		return r, nil
	}
	return r, err
}

func (s *SQLiteStore) RaidPoints(eventID int) ([]RaidPoint, error) {
	rows, err := s.db.Query(`SELECT user_id, series_id, point FROM user_raid_points WHERE raid_event_id = ?
		ORDER BY user_id, series_id`, eventID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []RaidPoint{}
	for rows.Next() {
		var p RaidPoint
		if err := rows.Scan(&p.UserID, &p.SeriesID, &p.Point); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

func (s *SQLiteStore) RaidRewardsReceived(userID int64) (map[int]bool, error) {
	rows, err := s.db.Query(`SELECT reward_id FROM user_raid_rewards WHERE user_id = ?`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[int]bool{}
	for rows.Next() {
		var id int
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		out[id] = true
	}
	return out, rows.Err()
}

func (s *SQLiteStore) FinishRaidQuest(userID int64, live *QuestLive, stage QuestStage, play RaidPlay, g *Grant) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if live != nil {
		res, err := tx.Exec(`UPDATE user_quest_lives SET finished = 1, result = ?, play_report = ?
			WHERE user_id = ? AND quest_live_id = ? AND finished = 0`, live.Result, live.PlayReport, userID, live.ID)
		if err != nil {
			return err
		}
		if n, _ := res.RowsAffected(); n == 0 {
			return ErrNotFound
		}
	}
	if _, err := tx.Exec(`INSERT OR REPLACE INTO user_quest_stages (user_id, quest_type, stage_id, clear_status, best_love,
		best_love_music_id, best_play_report, play_count) VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		userID, stage.QuestType, stage.StageID, stage.ClearStatus, stage.BestLove, stage.BestLoveMusicID,
		stage.BestPlayReport, stage.PlayCount); err != nil {
		return err
	}
	if play.Used > 0 {
		if _, err := tx.Exec(`INSERT INTO user_raid_events (user_id, raid_event_id, used) VALUES (?, ?, ?)
			ON CONFLICT (user_id, raid_event_id) DO UPDATE SET used = used + excluded.used`,
			userID, play.EventID, play.Used); err != nil {
			return err
		}
	}
	if play.Point > 0 {
		if _, err := tx.Exec(`INSERT INTO user_raid_points (user_id, raid_event_id, series_id, point) VALUES (?, ?, ?, ?)
			ON CONFLICT (user_id, series_id) DO UPDATE SET point = point + excluded.point`,
			userID, play.EventID, play.SeriesID, play.Point); err != nil {
			return err
		}
	}
	if err := insertRaidRewards(tx, userID, play.Rewards); err != nil {
		return err
	}
	if err := grant(tx, userID, g); err != nil {
		return err
	}
	return tx.Commit()
}

// insertRaidRewards marks raid rewards ids received: ErrNotEnough if one
// was already.
func insertRaidRewards(tx *sql.Tx, userID int64, ids []int) error {
	now := ms(time.Now())
	for _, id := range ids {
		res, err := tx.Exec(`INSERT OR IGNORE INTO user_raid_rewards (user_id, reward_id, received_at) VALUES (?, ?, ?)`,
			userID, id, now)
		if err != nil {
			return err
		}
		if n, _ := res.RowsAffected(); n == 0 {
			return fmt.Errorf("raid reward %d: %w", id, ErrNotEnough)
		}
	}
	return nil
}

func (s *SQLiteStore) RecoverRaidStamina(userID int64, eventID int, day string, n int, jewel int64) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := spendJewel(tx, userID, jewel, 0); err != nil {
		return err
	}
	if _, err := tx.Exec(`INSERT INTO user_raid_events (user_id, raid_event_id, recovered, recovery_day, recovery_count)
		VALUES (?, ?, ?, ?, ?)
		ON CONFLICT (user_id, raid_event_id) DO UPDATE SET recovered = recovered + excluded.recovered,
			recovery_count = CASE WHEN recovery_day = excluded.recovery_day THEN recovery_count + excluded.recovery_count
				ELSE excluded.recovery_count END,
			recovery_day = excluded.recovery_day`,
		userID, eventID, n, day, n); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *SQLiteStore) GrantRaidRewards(userID int64, ids []int, g *Grant) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := insertRaidRewards(tx, userID, ids); err != nil {
		return err
	}
	if err := grant(tx, userID, g); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *SQLiteStore) SetRaidJoinMessage(userID int64, eventID int, message string) error {
	_, err := s.db.Exec(`INSERT INTO user_raid_events (user_id, raid_event_id, joined, join_message) VALUES (?, ?, 1, ?)
		ON CONFLICT (user_id, raid_event_id) DO UPDATE SET joined = 1, join_message = excluded.join_message`,
		userID, eventID, message)
	return err
}

func (s *SQLiteStore) SetRaidDream(userID int64, eventID int, name, message string) error {
	_, err := s.db.Exec(`INSERT OR REPLACE INTO user_raid_dreams (user_id, raid_event_id, player_name, message, created_at)
		VALUES (?, ?, ?, ?, ?)`, userID, eventID, name, message, ms(time.Now()))
	return err
}

func (s *SQLiteStore) RaidDreams(eventID int) ([]RaidDream, error) {
	rows, err := s.db.Query(`SELECT d.user_id, u.player_id, d.player_name, d.message, d.created_at
		FROM user_raid_dreams d JOIN users u ON u.id = d.user_id
		WHERE d.raid_event_id = ? ORDER BY d.created_at DESC, d.user_id`, eventID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []RaidDream{}
	for rows.Next() {
		var d RaidDream
		var at int64
		if err := rows.Scan(&d.UserID, &d.PlayerID, &d.PlayerName, &d.Message, &at); err != nil {
			return nil, err
		}
		d.At = fromMS(at)
		out = append(out, d)
	}
	return out, rows.Err()
}

func (s *SQLiteStore) ShopExchangeCounts(userID int64, shop int) (map[ShopExchangeKey]int64, error) {
	rows, err := s.db.Query(`SELECT exchange_id, period, count FROM user_shop_exchanges WHERE user_id = ? AND shop = ?`, userID, shop)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[ShopExchangeKey]int64{}
	for rows.Next() {
		var k ShopExchangeKey
		var n int64
		if err := rows.Scan(&k.ExchangeID, &k.Period, &n); err != nil {
			return nil, err
		}
		out[k] = n
	}
	return out, rows.Err()
}

func (s *SQLiteStore) ShopPurchase(userID int64, p *ShopPurchase) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := spendJewel(tx, userID, p.Jewel, p.PaidJewel); err != nil {
		return err
	}
	now := time.Now()
	for _, id := range slices.Sorted(maps.Keys(p.Spend)) {
		if err := spendItem(tx, userID, id, p.Spend[id], now); err != nil {
			return err
		}
	}
	if p.Shop != 0 && p.Num > 0 {
		res, err := tx.Exec(`INSERT INTO user_shop_exchanges (user_id, shop, exchange_id, period, count) VALUES (?, ?, ?, ?, ?)
			ON CONFLICT (user_id, shop, exchange_id, period) DO UPDATE SET count = count + excluded.count
			WHERE ? = 0 OR count + excluded.count <= ?`, userID, p.Shop, p.ExchangeID, p.Period, p.Num, p.Limit, p.Limit)
		if err != nil {
			return err
		}
		if n, _ := res.RowsAffected(); n == 0 || (p.Limit > 0 && p.Num > p.Limit) {
			return fmt.Errorf("shop %d exchange %d: limit %d reached: %w", p.Shop, p.ExchangeID, p.Limit, ErrNotEnough)
		}
	}
	if err := grant(tx, userID, p.Grant); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *SQLiteStore) Birthday(userID int64) (*time.Time, error) {
	var at sql.NullInt64
	if err := s.db.QueryRow(`SELECT birthday FROM users WHERE id = ?`, userID).Scan(&at); err != nil {
		return nil, err
	}
	if !at.Valid {
		return nil, nil
	}
	t := fromMS(at.Int64).UTC()
	return &t, nil
}

func (s *SQLiteStore) SetBirthday(userID int64, birthday time.Time) error {
	_, err := s.db.Exec(`UPDATE users SET birthday = ? WHERE id = ?`, ms(birthday), userID)
	return err
}

func (s *SQLiteStore) LoginBonuses(userID int64) (map[int]LoginBonus, error) {
	rows, err := s.db.Query(`SELECT login_bonus_id, days, last_day FROM user_login_bonuses WHERE user_id = ?`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[int]LoginBonus{}
	for rows.Next() {
		var id int
		var b LoginBonus
		if err := rows.Scan(&id, &b.Days, &b.LastDay); err != nil {
			return nil, err
		}
		out[id] = b
	}
	return out, rows.Err()
}

func (s *SQLiteStore) ReceiveLoginBonuses(userID int64, day string, ids []int, presents []Present) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for _, id := range ids {
		res, err := tx.Exec(`INSERT INTO user_login_bonuses (user_id, login_bonus_id, days, last_day) VALUES (?, ?, 1, ?)
			ON CONFLICT (user_id, login_bonus_id) DO UPDATE SET days = days + 1, last_day = excluded.last_day
			WHERE last_day != excluded.last_day`, userID, id, day)
		if err != nil {
			return err
		}
		if n, _ := res.RowsAffected(); n == 0 {
			return fmt.Errorf("login bonus %d: received on %s already: %w", id, day, ErrNotEnough)
		}
	}
	now := time.Now()
	for i := range presents {
		p := &presents[i]
		if err := insertPresent(tx, userID, p, now); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (s *SQLiteStore) HomeSettings(userID int64) (*HomeSettings, error) {
	h := &HomeSettings{}
	err := s.db.QueryRow(`SELECT current_wallpaper_id, clock FROM user_home_settings WHERE user_id = ?`, userID).
		Scan(&h.CurrentWallpaperID, &h.Clock)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, err
	}
	rows, err := s.db.Query(`SELECT id, info FROM user_wallpapers WHERE user_id = ? ORDER BY created_at, id`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var w Wallpaper
		if err := rows.Scan(&w.ID, &w.Info); err != nil {
			return nil, err
		}
		h.Wallpapers = append(h.Wallpapers, w)
	}
	return h, rows.Err()
}

func (s *SQLiteStore) SaveWallpaper(userID int64, w Wallpaper) error {
	_, err := s.db.Exec(`INSERT INTO user_wallpapers (user_id, id, info, created_at) VALUES (?, ?, ?, ?)
		ON CONFLICT (user_id, id) DO UPDATE SET info = excluded.info`, userID, w.ID, w.Info, ms(time.Now()))
	return err
}

func (s *SQLiteStore) SetCurrentWallpaper(userID int64, id string) error {
	_, err := s.db.Exec(`INSERT INTO user_home_settings (user_id, current_wallpaper_id) VALUES (?, ?)
		ON CONFLICT (user_id) DO UPDATE SET current_wallpaper_id = excluded.current_wallpaper_id`, userID, id)
	return err
}

func (s *SQLiteStore) SetClock(userID int64, clock string) error {
	_, err := s.db.Exec(`INSERT INTO user_home_settings (user_id, clock) VALUES (?, ?)
		ON CONFLICT (user_id) DO UPDATE SET clock = excluded.clock`, userID, clock)
	return err
}

func (s *SQLiteStore) ProfileDesigns(userID int64) (card, icon string, err error) {
	err = s.db.QueryRow(`SELECT card_design_id, icon_design_id FROM user_profile_settings WHERE user_id = ?`, userID).Scan(&card, &icon)
	if errors.Is(err, sql.ErrNoRows) {
		err = nil
	}
	return card, icon, err
}

// profileDesignColumn is the user_profile_settings column of the chosen
// design of designType (1 card, 2 icon).
func profileDesignColumn(designType int) (string, error) {
	switch designType {
	case 1:
		return "card_design_id", nil
	case 2:
		return "icon_design_id", nil
	}
	return "", fmt.Errorf("design type %d: %w", designType, ErrNotFound)
}

func (s *SQLiteStore) SetProfileDesign(userID int64, designType int, id string) error {
	col, err := profileDesignColumn(designType)
	if err != nil {
		return err
	}
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var n int
	if err := tx.QueryRow(`SELECT COUNT(*) FROM user_my_designs WHERE user_id = ? AND id = ? AND design_type = ?`,
		userID, id, designType).Scan(&n); err != nil {
		return err
	}
	if n == 0 {
		return ErrNotFound
	}
	if _, err := tx.Exec(`INSERT INTO user_profile_settings (user_id, `+col+`) VALUES (?, ?)
		ON CONFLICT (user_id) DO UPDATE SET `+col+` = excluded.`+col, userID, id); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *SQLiteStore) RenameMyDesign(userID int64, id, name string) error {
	res, err := s.db.Exec(`UPDATE user_my_designs SET name = ?, updated_at = ? WHERE id = ? AND user_id = ?`,
		name, ms(time.Now()), id, userID)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *SQLiteStore) DeleteMyDesign(userID int64, id string) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	res, err := tx.Exec(`DELETE FROM user_my_designs WHERE id = ? AND user_id = ?`, id, userID)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	if _, err := tx.Exec(`UPDATE user_profile_settings SET
		card_design_id = CASE WHEN card_design_id = ? THEN '' ELSE card_design_id END,
		icon_design_id = CASE WHEN icon_design_id = ? THEN '' ELSE icon_design_id END
		WHERE user_id = ?`, id, id, userID); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *SQLiteStore) Mutes(userID int64) ([]User, error) {
	rows, err := s.db.Query(`SELECT `+userColumnsQualified+` FROM user_mutes m JOIN users u ON u.id = m.target_id
		WHERE m.user_id = ? ORDER BY m.created_at, u.id`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []User
	for rows.Next() {
		u, err := scanUser(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *u)
	}
	return out, rows.Err()
}

func (s *SQLiteStore) SetMute(userID, targetID int64, mute bool) error {
	if !mute {
		_, err := s.db.Exec(`DELETE FROM user_mutes WHERE user_id = ? AND target_id = ?`, userID, targetID)
		return err
	}
	_, err := s.db.Exec(`INSERT INTO user_mutes (user_id, target_id, created_at) VALUES (?, ?, ?)
		ON CONFLICT (user_id, target_id) DO NOTHING`, userID, targetID, ms(time.Now()))
	return err
}

func (s *SQLiteStore) Report(userID, targetID int64, reportType int) error {
	_, err := s.db.Exec(`INSERT INTO user_reports (user_id, target_id, report_type, created_at) VALUES (?, ?, ?, ?)
		ON CONFLICT (user_id, target_id) DO UPDATE SET report_type = excluded.report_type, created_at = excluded.created_at`,
		userID, targetID, reportType, ms(time.Now()))
	return err
}

func (s *SQLiteStore) MuteAndReport(userID, targetID int64) (muted, reported bool, err error) {
	err = s.db.QueryRow(`SELECT
		EXISTS (SELECT 1 FROM user_mutes WHERE user_id = ? AND target_id = ?),
		EXISTS (SELECT 1 FROM user_reports WHERE user_id = ? AND target_id = ?)`,
		userID, targetID, userID, targetID).Scan(&muted, &reported)
	return muted, reported, err
}

// linkedUsers runs query, which selects userColumnsQualified then an id
// (TEXT) and a created_at, into Links.
func (s *SQLiteStore) linkedUsers(query string, args ...any) ([]Link, error) {
	rows, err := s.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Link{}
	for rows.Next() {
		var l Link
		var terms int
		var created, lastLogin, at int64
		if err := rows.Scan(&l.User.ID, &l.User.PlayerID, &l.User.DeviceSpecificID, &l.User.Name, &l.User.Comment,
			&l.User.JewelFree, &l.User.JewelPaidApple, &l.User.JewelPaidGoogle, &terms, &created, &lastLogin, &l.ID, &at); err != nil {
			return nil, err
		}
		l.User.TermsApproved = terms != 0
		l.User.CreatedAt, l.User.LastLoginAt = fromMS(created), fromMS(lastLogin)
		l.At = fromMS(at)
		out = append(out, l)
	}
	return out, rows.Err()
}

func (s *SQLiteStore) Follows(userID int64) ([]Link, error) {
	return s.linkedUsers(`SELECT `+userColumnsQualified+`, '', f.created_at FROM user_follows f JOIN users u ON u.id = f.target_id
		WHERE f.user_id = ? ORDER BY f.created_at, u.id`, userID)
}

func (s *SQLiteStore) Followers(userID int64) ([]Link, error) {
	return s.linkedUsers(`SELECT `+userColumnsQualified+`, '', f.created_at FROM user_follows f JOIN users u ON u.id = f.user_id
		WHERE f.target_id = ? ORDER BY f.created_at, u.id`, userID)
}

func (s *SQLiteStore) FollowCounts(userID int64) (follows, followers int, err error) {
	err = s.db.QueryRow(`SELECT
		(SELECT COUNT(*) FROM user_follows WHERE user_id = ?),
		(SELECT COUNT(*) FROM user_follows WHERE target_id = ?)`, userID, userID).Scan(&follows, &followers)
	return follows, followers, err
}

func (s *SQLiteStore) FollowState(userID, targetID int64) (following, follower bool, err error) {
	err = s.db.QueryRow(`SELECT
		EXISTS (SELECT 1 FROM user_follows WHERE user_id = ? AND target_id = ?),
		EXISTS (SELECT 1 FROM user_follows WHERE user_id = ? AND target_id = ?)`,
		userID, targetID, targetID, userID).Scan(&following, &follower)
	return following, follower, err
}

func (s *SQLiteStore) SetFollow(userID, targetID int64, follow bool) error {
	if !follow {
		_, err := s.db.Exec(`DELETE FROM user_follows WHERE user_id = ? AND target_id = ?`, userID, targetID)
		return err
	}
	_, err := s.db.Exec(`INSERT INTO user_follows (user_id, target_id, created_at) VALUES (?, ?, ?)
		ON CONFLICT (user_id, target_id) DO NOTHING`, userID, targetID, ms(time.Now()))
	return err
}

func (s *SQLiteStore) RecentUsers(excludeID int64, limit int) ([]User, error) {
	return s.users(`SELECT `+userColumns+` FROM users WHERE id != ? ORDER BY last_login_at DESC, id LIMIT ?`, excludeID, limit)
}

func (s *SQLiteStore) UsersByName(name string, excludeID int64, limit int) ([]User, error) {
	esc := strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(name)
	return s.users(`SELECT `+userColumns+` FROM users WHERE id != ? AND name LIKE ? ESCAPE '\'
		ORDER BY last_login_at DESC, id LIMIT ?`, excludeID, "%"+esc+"%", limit)
}

// users runs query, which selects userColumns.
func (s *SQLiteStore) users(query string, args ...any) ([]User, error) {
	rows, err := s.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []User{}
	for rows.Next() {
		u, err := scanUser(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *u)
	}
	return out, rows.Err()
}

func (s *SQLiteStore) Friends(userID int64) ([]Link, error) {
	return s.linkedUsers(`SELECT `+userColumnsQualified+`, f.id, f.created_at FROM user_friends f JOIN users u ON u.id = f.friend_id
		WHERE f.user_id = ? ORDER BY f.created_at, u.id`, userID)
}

func (s *SQLiteStore) FriendCount(userID int64) (int, error) {
	var n int
	err := s.db.QueryRow(`SELECT COUNT(*) FROM user_friends WHERE user_id = ?`, userID).Scan(&n)
	return n, err
}

func (s *SQLiteStore) FriendRequests(userID int64) (waiting, requesting []Link, err error) {
	if waiting, err = s.linkedUsers(`SELECT `+userColumnsQualified+`, r.id, r.created_at FROM user_friend_requests r
		JOIN users u ON u.id = r.from_id WHERE r.to_id = ? ORDER BY r.created_at, r.id`, userID); err != nil {
		return nil, nil, err
	}
	requesting, err = s.linkedUsers(`SELECT `+userColumnsQualified+`, r.id, r.created_at FROM user_friend_requests r
		JOIN users u ON u.id = r.to_id WHERE r.from_id = ? ORDER BY r.created_at, r.id`, userID)
	return waiting, requesting, err
}

func (s *SQLiteStore) FriendState(userID, targetID int64) (FriendState, error) {
	var friend, requested, waiting bool
	err := s.db.QueryRow(`SELECT
		EXISTS (SELECT 1 FROM user_friends WHERE user_id = ? AND friend_id = ?),
		EXISTS (SELECT 1 FROM user_friend_requests WHERE from_id = ? AND to_id = ?),
		EXISTS (SELECT 1 FROM user_friend_requests WHERE from_id = ? AND to_id = ?)`,
		userID, targetID, userID, targetID, targetID, userID).Scan(&friend, &requested, &waiting)
	switch {
	case friend:
		return FriendStateFriend, err
	case requested:
		return FriendStateRequested, err
	case waiting:
		return FriendStateWaiting, err
	}
	return FriendStateNone, err
}

func (s *SQLiteStore) AddFriendRequest(id string, fromID, toID int64) error {
	_, err := s.db.Exec(`INSERT INTO user_friend_requests (id, from_id, to_id, created_at) VALUES (?, ?, ?, ?)`,
		id, fromID, toID, ms(time.Now()))
	return err
}

func (s *SQLiteStore) FriendRequest(id string) (fromID, toID int64, err error) {
	err = s.db.QueryRow(`SELECT from_id, to_id FROM user_friend_requests WHERE id = ?`, id).Scan(&fromID, &toID)
	if errors.Is(err, sql.ErrNoRows) {
		err = ErrNotFound
	}
	return fromID, toID, err
}

func (s *SQLiteStore) ApproveFriendRequest(id, friendID string) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var from, to int64
	if err := tx.QueryRow(`SELECT from_id, to_id FROM user_friend_requests WHERE id = ?`, id).Scan(&from, &to); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ErrNotFound
		}
		return err
	}
	// Any request the other way is settled too.
	if _, err := tx.Exec(`DELETE FROM user_friend_requests WHERE (from_id = ? AND to_id = ?) OR (from_id = ? AND to_id = ?)`,
		from, to, to, from); err != nil {
		return err
	}
	now := ms(time.Now())
	for _, p := range [][2]int64{{from, to}, {to, from}} {
		if _, err := tx.Exec(`INSERT INTO user_friends (user_id, friend_id, id, created_at) VALUES (?, ?, ?, ?)
			ON CONFLICT (user_id, friend_id) DO NOTHING`, p[0], p[1], friendID, now); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (s *SQLiteStore) DeleteFriendRequest(id string) error {
	_, err := s.db.Exec(`DELETE FROM user_friend_requests WHERE id = ?`, id)
	return err
}

func (s *SQLiteStore) BreakOffFriend(userID, friendID int64) error {
	res, err := s.db.Exec(`DELETE FROM user_friends WHERE (user_id = ? AND friend_id = ?) OR (user_id = ? AND friend_id = ?)`,
		userID, friendID, friendID, userID)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *SQLiteStore) ChapterMissions(userID int64, chapterID int) (map[int]ChapterMission, error) {
	rows, err := s.db.Query(`SELECT mission_id, progress, received FROM user_chapter_missions
		WHERE user_id = ? AND chapter_id = ?`, userID, chapterID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[int]ChapterMission{}
	for rows.Next() {
		var id int
		var m ChapterMission
		if err := rows.Scan(&id, &m.Progress, &m.Received); err != nil {
			return nil, err
		}
		out[id] = m
	}
	return out, rows.Err()
}

func (s *SQLiteStore) AddChapterMissionProgress(userID int64, chapterID, missionID int, delta int64) error {
	_, err := s.db.Exec(`INSERT INTO user_chapter_missions (user_id, chapter_id, mission_id, progress) VALUES (?, ?, ?, ?)
		ON CONFLICT (user_id, chapter_id, mission_id) DO UPDATE SET progress = progress + excluded.progress`,
		userID, chapterID, missionID, delta)
	return err
}

func (s *SQLiteStore) AddChapterDay(userID int64, chapterID, kind int, day string) (bool, error) {
	res, err := s.db.Exec(`INSERT INTO user_chapter_days (user_id, chapter_id, kind, day) VALUES (?, ?, ?, ?)
		ON CONFLICT DO NOTHING`, userID, chapterID, kind, day)
	if err != nil {
		return false, err
	}
	n, _ := res.RowsAffected()
	return n > 0, nil
}

func (s *SQLiteStore) ReceiveChapterMission(userID int64, chapterID, missionID, categoryID int, point int64) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	res, err := tx.Exec(`INSERT INTO user_chapter_missions (user_id, chapter_id, mission_id, received) VALUES (?, ?, ?, 1)
		ON CONFLICT (user_id, chapter_id, mission_id) DO UPDATE SET received = 1 WHERE received = 0`,
		userID, chapterID, missionID)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return fmt.Errorf("chapter %d mission %d: received already: %w", chapterID, missionID, ErrNotEnough)
	}
	if point > 0 {
		if _, err := tx.Exec(`INSERT INTO user_chapter_points (user_id, chapter_id, category_id, point) VALUES (?, ?, ?, ?)
			ON CONFLICT (user_id, chapter_id, category_id) DO UPDATE SET point = point + excluded.point`,
			userID, chapterID, categoryID, point); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (s *SQLiteStore) ChapterRewards(userID int64) (map[int]bool, error) {
	rows, err := s.db.Query(`SELECT reward_id FROM user_chapter_rewards WHERE user_id = ?`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[int]bool{}
	for rows.Next() {
		var id int
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		out[id] = true
	}
	return out, rows.Err()
}

func (s *SQLiteStore) ReceiveChapterRewards(userID int64, ids []int, presents []Present) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	now := time.Now()
	for _, id := range ids {
		res, err := tx.Exec(`INSERT INTO user_chapter_rewards (user_id, reward_id, received_at) VALUES (?, ?, ?)
			ON CONFLICT DO NOTHING`, userID, id, ms(now))
		if err != nil {
			return err
		}
		if n, _ := res.RowsAffected(); n == 0 {
			return fmt.Errorf("chapter point reward %d: received already: %w", id, ErrNotEnough)
		}
	}
	for i := range presents {
		p := &presents[i]
		if err := insertPresent(tx, userID, p, now); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// ints runs query, which selects one integer column.
func (s *SQLiteStore) ints(query string, args ...any) ([]int, error) {
	rows, err := s.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []int{}
	for rows.Next() {
		var v int
		if err := rows.Scan(&v); err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, rows.Err()
}

func (s *SQLiteStore) SimpleTutorials(userID int64) ([]int, error) {
	return s.ints(`SELECT contents_id FROM user_simple_tutorials WHERE user_id = ? ORDER BY contents_id`, userID)
}

func (s *SQLiteStore) FinishSimpleTutorial(userID int64, contentsID int) error {
	_, err := s.db.Exec(`INSERT INTO user_simple_tutorials (user_id, contents_id) VALUES (?, ?) ON CONFLICT DO NOTHING`, userID, contentsID)
	return err
}

func (s *SQLiteStore) ContentsReleaseEffects(userID int64) ([]int, error) {
	return s.ints(`SELECT contents_id FROM user_contents_release_effects WHERE user_id = ? ORDER BY contents_id`, userID)
}

func (s *SQLiteStore) SetContentsReleaseEffect(userID int64, contentsID int) error {
	_, err := s.db.Exec(`INSERT INTO user_contents_release_effects (user_id, contents_id) VALUES (?, ?) ON CONFLICT DO NOTHING`, userID, contentsID)
	return err
}

func (s *SQLiteStore) CardDisplay(userID int64, seriesID int) (int, error) {
	var id int
	err := s.db.QueryRow(`SELECT card_datas_id FROM user_card_displays WHERE user_id = ? AND card_series_id = ?`, userID, seriesID).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, nil
	}
	return id, err
}

func (s *SQLiteStore) SetCardDisplay(userID int64, seriesID, cardDatasID int) error {
	_, err := s.db.Exec(`INSERT INTO user_card_displays (user_id, card_series_id, card_datas_id) VALUES (?, ?, ?)
		ON CONFLICT (user_id, card_series_id) DO UPDATE SET card_datas_id = excluded.card_datas_id`, userID, seriesID, cardDatasID)
	return err
}

func (s *SQLiteStore) CommonMissionOrder(userID int64) (int, error) {
	var order int
	err := s.db.QueryRow(`SELECT received_order FROM user_common_missions WHERE user_id = ?`, userID).Scan(&order)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, nil
	}
	return order, err
}

func (s *SQLiteStore) ReceiveCommonMissions(userID int64, from, to int, g *Grant) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var order int
	err = tx.QueryRow(`SELECT received_order FROM user_common_missions WHERE user_id = ?`, userID).Scan(&order)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	if order != from {
		return fmt.Errorf("received common mission order is %d, not %d: %w", order, from, ErrNotEnough)
	}
	if _, err := tx.Exec(`INSERT INTO user_common_missions (user_id, received_order) VALUES (?, ?)
		ON CONFLICT (user_id) DO UPDATE SET received_order = excluded.received_order`, userID, to); err != nil {
		return err
	}
	if err := grant(tx, userID, g); err != nil {
		return err
	}
	return tx.Commit()
}
