package gamedata

import (
	"database/sql"
	"log"
)

// loadNGWords reads the words players may not use from serverdata.db's
// ng_words (word TEXT PRIMARY KEY); none if the table does not exist.
func loadNGWords(dbPath string) ([]string, error) {
	var words []string
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, err
	}
	defer db.Close()
	var n int
	if err := db.QueryRow(`SELECT count(*) FROM sqlite_master WHERE type = 'table' AND name = 'ng_words'`).Scan(&n); err != nil {
		return nil, err
	}
	if n == 0 {
		log.Printf("serverdata.db has no ng_words table; no NG words")
		return nil, nil
	}
	err = queryRows(db, `SELECT word FROM ng_words ORDER BY word`, func(rs *sql.Rows) error {
		var w string
		if err := rs.Scan(&w); err != nil {
			return err
		}
		words = append(words, w)
		return nil
	})
	if err != nil {
		return nil, err
	}
	log.Printf("[ng_words] %d words", len(words))
	return words, nil
}
