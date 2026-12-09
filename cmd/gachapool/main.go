// Command gachapool copies the gacha pools (the card_list of each gacha
// series) from official HAR captures into serverdata.db, table
// gacha_series_cards. The pools are not in the masterdata: the official
// server sends them in gacha/get_series_list and gacha/set_purchase.
//
//	go run ./cmd/gachapool [-db serverdata.db] capture.har...
//
// A series found in several responses takes the pool of the latest one; the
// pools of series not in the captures are kept.
package main

import (
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"
	"sort"
	"strings"

	_ "modernc.org/sqlite"
)

type har struct {
	Log struct {
		Entries []struct {
			StartedDateTime string `json:"startedDateTime"`
			Request         struct {
				URL string `json:"url"`
			} `json:"request"`
			Response struct {
				Status  int `json:"status"`
				Content struct {
					Text     string `json:"text"`
					Encoding string `json:"encoding"`
				} `json:"content"`
			} `json:"response"`
		} `json:"entries"`
	} `json:"log"`
}

type seriesList struct {
	GachaSeriesList []struct {
		GachaSeriesID int   `json:"gacha_series_id"`
		CardList      []int `json:"card_list"`
	} `json:"gacha_series_list"`
}

type pool struct {
	at    string
	cards []int
}

func main() {
	dbPath := flag.String("db", "serverdata.db", "server data SQLite file")
	flag.Parse()
	if flag.NArg() == 0 {
		log.Fatal("usage: gachapool [-db serverdata.db] capture.har...")
	}
	pools := map[int]pool{}
	for _, path := range flag.Args() {
		if err := readHAR(path, pools); err != nil {
			log.Fatalf("%s: %v", path, err)
		}
	}
	if len(pools) == 0 {
		log.Fatal("no gacha pools in the captures")
	}
	if err := save(*dbPath, pools); err != nil {
		log.Fatal(err)
	}
	ids := make([]int, 0, len(pools))
	for id := range pools {
		ids = append(ids, id)
	}
	sort.Ints(ids)
	for _, id := range ids {
		fmt.Printf("gacha series %d: %d cards (%s)\n", id, len(pools[id].cards), pools[id].at)
	}
}

func readHAR(path string, pools map[int]pool) error {
	b, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	var h har
	if err := json.Unmarshal(b, &h); err != nil {
		return err
	}
	for _, e := range h.Log.Entries {
		url := e.Request.URL
		if e.Response.Status != 200 || !(strings.Contains(url, "/v1/gacha/get_series_list") || strings.Contains(url, "/v1/gacha/set_purchase")) {
			continue
		}
		text := e.Response.Content.Text
		if e.Response.Content.Encoding == "base64" {
			raw, err := base64.StdEncoding.DecodeString(text)
			if err != nil {
				return err
			}
			text = string(raw)
		}
		var l seriesList
		if err := json.Unmarshal([]byte(text), &l); err != nil {
			return fmt.Errorf("%s at %s: %w", url, e.StartedDateTime, err)
		}
		for _, s := range l.GachaSeriesList {
			if old, ok := pools[s.GachaSeriesID]; ok && old.at > e.StartedDateTime {
				continue
			}
			pools[s.GachaSeriesID] = pool{at: e.StartedDateTime, cards: s.CardList}
		}
	}
	return nil
}

func save(dbPath string, pools map[int]pool) error {
	if _, err := os.Stat(dbPath); err != nil {
		return err
	}
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return err
	}
	defer db.Close()
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.Exec(`CREATE TABLE IF NOT EXISTS gacha_series_cards (
		gacha_series_id INTEGER NOT NULL,
		card_datas_id   INTEGER NOT NULL,
		order_no        INTEGER NOT NULL,
		PRIMARY KEY (gacha_series_id, card_datas_id)
	)`); err != nil {
		return err
	}
	for id, p := range pools {
		if _, err := tx.Exec(`DELETE FROM gacha_series_cards WHERE gacha_series_id = ?`, id); err != nil {
			return err
		}
		for i, card := range p.cards {
			if _, err := tx.Exec(`INSERT OR IGNORE INTO gacha_series_cards (gacha_series_id, card_datas_id, order_no) VALUES (?, ?, ?)`,
				id, card, i+1); err != nil {
				return err
			}
		}
	}
	return tx.Commit()
}
