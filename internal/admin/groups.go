package admin

// resetGroup is a set of saved-data tables the admin page clears together.
// The page names it by id in each language (g_<id> in i18n.js).
type resetGroup struct {
	id     string
	tables []string
}

// resetGroups are the resets the admin page offers, in display order.
var resetGroups = []resetGroup{
	{"rhythm",
		[]string{"user_rhythm_musics", "user_rhythm_music_scores", "user_rhythm_game", "user_rhythm_class_missions", "user_rhythm_live", "user_music_plays"}},
	{"quest",
		[]string{"user_quest_stages", "user_quest_lives", "user_dream_cards", "user_grade", "user_grade_records", "user_gp_quest_days", "user_gp_quest_stages"}},
	{"missions",
		[]string{"user_missions", "user_mission_achieve_rewards", "user_mission_banners", "user_common_missions"}},
	{"chapters",
		[]string{"user_chapter_missions", "user_chapter_days", "user_chapter_points", "user_chapter_rewards"}},
	{"gacha",
		[]string{"user_gacha_history", "user_gacha_series", "user_gacha_campaigns", "user_gacha_prizes"}},
	{"exchange",
		[]string{"user_exchange_points", "user_exchange_point_rates", "user_shop_exchanges"}},
	{"login",
		[]string{"user_login_days", "user_login_bonuses"}},
	{"presents",
		[]string{"user_presents"}},
	{"adv",
		[]string{"user_adv_unlocks", "user_adv_watches"}},
	{"tutorials",
		[]string{"user_tutorials", "user_simple_tutorials", "user_contents_release_effects"}},
	{"events",
		[]string{"user_grand_prix_series", "user_grand_prix_deck_cards", "user_gp_rewards",
			"user_raid_events", "user_raid_points", "user_raid_rewards", "user_raid_dreams",
			"user_box_events", "user_box_event_items", "user_box_event_specials"}},
	{"stamina",
		[]string{"user_stamina", "user_daily_tickets"}},
	{"fan",
		[]string{"user_fan_points"}},
	{"stickers",
		[]string{"user_stickers"}},
}

// tutorialNames are the names tutorials.tsv gives, in the same order as
// its ids (the table keeps the names in a column this server does not read).
var tutorialNames = map[int]string{
	20: "規約承認", 30: "ホームメニュー", 40: "ランチャー", 50: "スクステトップ",
	5010: "グレードライブ1", 5020: "グレードライブ2", 5030: "グレードライブ3", 5040: "グレードライブ4",
	5050: "グレードライブ5", 5060: "グレードライブ6", 5070: "グレードライブ7",
}
