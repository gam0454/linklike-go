package gamedata

import (
	"database/sql"
	"log"
)

// loadResVersions reads serverdata.db's res_versions (client_version TEXT
// PRIMARY KEY, signature TEXT): the x-res-version to send a client version
// instead of the official one, e.g. the signature of an asset catalog rebuilt
// with translated stories. A catalog's key includes the client version, so a
// signature fits one version only. None if the table does not exist.
func loadResVersions(dbPath string) (map[string]string, error) {
	out := map[string]string{}
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, err
	}
	defer db.Close()
	var n int
	if err := db.QueryRow(`SELECT count(*) FROM sqlite_master WHERE type = 'table' AND name = 'res_versions'`).Scan(&n); err != nil {
		return nil, err
	}
	if n == 0 {
		return out, nil
	}
	err = queryRows(db, `SELECT client_version, signature FROM res_versions`, func(rs *sql.Rows) error {
		var v, sig string
		if err := rs.Scan(&v, &sig); err != nil {
			return err
		}
		out[v] = sig
		log.Printf("[res_versions] x-res-version for client %s: %s", v, sig)
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}
