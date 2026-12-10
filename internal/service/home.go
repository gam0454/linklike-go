package service

import (
	"bytes"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"time"

	"link-like-lovelive/internal/userdata"
)

type HomeService struct {
	profiles   *ProfileService
	loginBonus *LoginBonusService
}

func NewHomeService(profiles *ProfileService, loginBonus *LoginBonusService) *HomeService {
	return &HomeService{profiles: profiles, loginBonus: loginBonus}
}

// GetHome returns the home screen body: homeTemplate with profile_info
// replaced by the player's profile (the same one profile/get_info returns),
// finished_simple_tutorial_list by the tutorials the player finished and
// is_login_bonus telling whether a login bonus is waiting today. Keys keep
// the template's (the official) order.
func (s *HomeService) GetHome(u *userdata.User) (string, error) {
	// A session can outlast the game day it logged in on: the home screen
	// counts the new day too.
	// It also gives the stickers earned since (missions, limit breaks,
	// mastery).
	now := time.Now()
	day, _ := gameDay(now)
	if _, err := s.profiles.users.AddLoginDay(u.ID, day); err != nil {
		return "", err
	}
	if err := awardStickers(s.profiles.store, s.profiles.users, u, now); err != nil {
		return "", err
	}
	fields, err := objectFields(homeTemplate)
	if err != nil {
		return "", fmt.Errorf("home template: %w", err)
	}
	for i := range fields {
		var v any
		switch fields[i].key {
		case "profile_info":
			if v, err = s.profiles.profileInfo(u); err != nil {
				return "", err
			}
		case "finished_simple_tutorial_list":
			var template any
			dec := json.NewDecoder(bytes.NewReader(fields[i].value))
			dec.UseNumber()
			if err := dec.Decode(&template); err != nil {
				return "", fmt.Errorf("home template: %w", err)
			}
			if v, err = s.finishedSimpleTutorials(u, template); err != nil {
				return "", err
			}
		case "is_login_bonus":
			if v, err = s.loginBonus.HasLoginBonus(u); err != nil {
				return "", err
			}
		default:
			continue
		}
		if fields[i].value, err = marshalNoEscape(v); err != nil {
			return "", err
		}
	}

	var buf bytes.Buffer
	buf.WriteByte('{')
	for i, f := range fields {
		if i > 0 {
			buf.WriteByte(',')
		}
		key, _ := json.Marshal(f.key)
		buf.Write(key)
		buf.WriteByte(':')
		buf.Write(f.value)
	}
	buf.WriteByte('}')
	var out bytes.Buffer
	if err := json.Compact(&out, buf.Bytes()); err != nil {
		return "", err
	}
	return out.String(), nil
}

// objectField is a key of a JSON object with its value as written.
type objectField struct {
	key   string
	value json.RawMessage
}

// objectFields splits JSON object doc into its fields, in order.
func objectFields(doc string) ([]objectField, error) {
	dec := json.NewDecoder(strings.NewReader(doc))
	if t, err := dec.Token(); err != nil || t != json.Delim('{') {
		return nil, fmt.Errorf("not a JSON object (%v)", err)
	}
	var out []objectField
	for dec.More() {
		t, err := dec.Token()
		if err != nil {
			return nil, err
		}
		key, _ := t.(string)
		var raw json.RawMessage
		if err := dec.Decode(&raw); err != nil {
			return nil, err
		}
		out = append(out, objectField{key, raw})
	}
	return out, nil
}

// marshalNoEscape is v as JSON without escaping <, > and &.
func marshalNoEscape(v any) ([]byte, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(v); err != nil {
		return nil, err
	}
	return bytes.TrimRight(buf.Bytes(), "\n"), nil
}

// finishedSimpleTutorials is the template's finished simple tutorials
// (those every player has finished) plus the ones u finished, ascending.
func (s *HomeService) finishedSimpleTutorials(u *userdata.User, template any) ([]int, error) {
	done, err := s.profiles.users.SimpleTutorials(u.ID)
	if err != nil {
		return nil, err
	}
	list, _ := template.([]any)
	for _, v := range list {
		if n, ok := v.(json.Number); ok {
			if id, err := n.Int64(); err == nil {
				done = append(done, int(id))
			}
		}
	}
	slices.Sort(done)
	return slices.Compact(done), nil
}

// homeTemplate is the body HomeController.java returned (a Java text block).
// GetHome replaces its profile_info.
const homeTemplate = `				{
  "plan_list": [],
  "is_login_bonus": false,
  "profile_info": {
    "player_name": "そよ",
    "user_type": 2,
    "profile_icon_parts_info": "",
    "profile_card_parts_info": "",
    "fan_level": 1111,
    "birthday": "0001-01-01T00:00:00Z",
    "is_birthday_changeable": false,
    "entry_time": "2026-04-07T17:43:52.923111077Z",
    "player_id": "AAAAAAAAA",
    "comment": "よろしくお願いします！",
    "last_login_date": "2026-04-12T01:55:12.847908502Z",
    "search_guild_key": "",
    "guild_name": "",
    "sticker_num": 1,
    "card_num": 11,
    "dream_style_num": 0,
    "friend_num": 0,
    "friend_max_num": 30,
    "music_num": 185,
    "music_max_num": 236,
    "standard_live_clear_num": 0,
    "standard_live_top_clear_num": 0,
    "standard_live_max_num": 900,
    "standard_live_star_total_num": 0,
    "grade_live_clear_num": 0,
    "grade_live_series_top_clear_rank_list": [],
    "grade_live_top_clear_num": 0,
    "grade_live_max_num": 0,
    "fan_level_list": [
      {
        "character_id": 1051,
        "d_season_fan_level": 1,
        "member_fan_level": 1
      },
      {
        "character_id": 1022,
        "d_season_fan_level": 1,
        "member_fan_level": 1
      },
      {
        "character_id": 1033,
        "d_season_fan_level": 1,
        "member_fan_level": 1
      },
      {
        "character_id": 1032,
        "d_season_fan_level": 1,
        "member_fan_level": 1
      },
      {
        "character_id": 1042,
        "d_season_fan_level": 1,
        "member_fan_level": 1
      },
      {
        "character_id": 1023,
        "d_season_fan_level": 1,
        "member_fan_level": 1
      },
      {
        "character_id": 1052,
        "d_season_fan_level": 1,
        "member_fan_level": 1
      },
      {
        "character_id": 1021,
        "d_season_fan_level": 1,
        "member_fan_level": 1
      },
      {
        "character_id": 1043,
        "d_season_fan_level": 1,
        "member_fan_level": 1
      },
      {
        "character_id": 1031,
        "d_season_fan_level": 1,
        "member_fan_level": 1
      },
      {
        "character_id": 1041,
        "d_season_fan_level": 1,
        "member_fan_level": 1
      }
    ],
    "friend_card_info": []
  },
  "is_finish_tutorial": true,
  "is_first_home": false,
  "membership_update_confirm_list": [],
  "membership_pending_list": [],
  "quest_quit_info": null,
  "finished_simple_tutorial_list": [
    203,
    302,
    501
  ],
  "beginner_mission_status": 1,
  "is_not_watched_adv_from_current_season": false,
  "has_daily_ticket": false,
  "has_grand_prix_playable_count": false,
  "latest_news_id": "",
  "highlighted_badge_info": {
    "is_not_watched_adv_from_current_season": false,
    "is_not_displayed_adv_new_part": false,
    "has_daily_ticket": true,
    "has_grand_prix_playable_count": false,
    "latest_news_id": "2026-04-09-10-oy8w4z6s1d",
    "feslive_next_start_time": null,
    "feslive_next_end_time": null,
    "withlive_next_start_time": null,
    "withlive_next_end_time": null,
    "is_not_watched_quest_live_from_current_season": true,
    "is_not_received_grade_reward": false,
    "is_update_grade_live": false,
    "is_not_read_gp_prize_exchange_new_arrival": true,
    "is_not_read_item_exchange_new_arrival": false,
    "item_exchange_new_arrival_list": [
      {
        "category_list_id": 306001,
        "is_not_read_new_arrival": true
      },
      {
        "category_list_id": 306002,
        "is_not_read_new_arrival": true
      },
      {
        "category_list_id": 306003,
        "is_not_read_new_arrival": true
      },
      {
        "category_list_id": 306004,
        "is_not_read_new_arrival": true
      },
      {
        "category_list_id": 106001,
        "is_not_read_new_arrival": true
      },
      {
        "category_list_id": 206001,
        "is_not_read_new_arrival": true
      }
    ],
    "is_available_convert_limit_break_material": false,
    "is_not_read_on_sale_select_ticket_exchange_new_arrival": false,
    "is_not_read_out_sale_select_ticket_exchange_new_arrival": false,
    "is_not_received_common_mission_reward": false,
    "is_not_read_sticker_exchange_new_arrival": true,
    "is_not_read_sisca_store_new_arrival": true
  },
  "expired_limited_gacha_ticket_id_confirm_list": [],
  "standard_quest_areas_id": 0,
  "standard_quest_stages_id": 0
}
`
