package gamedata

import (
	"database/sql"
	"path/filepath"
	"testing"

	_ "modernc.org/sqlite"
)

func TestLoadResVersions(t *testing.T) {
	path := filepath.Join(t.TempDir(), "serverdata.db")
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`CREATE TABLE other (x)`); err != nil {
		t.Fatal(err)
	}
	got, err := loadResVersions(path)
	if err != nil || len(got) != 0 {
		t.Fatalf("without the table: got %v, %v", got, err)
	}

	if _, err := db.Exec(`CREATE TABLE res_versions (client_version TEXT PRIMARY KEY, signature TEXT NOT NULL);
		INSERT INTO res_versions VALUES ('5.1.0', 'R2606002@new')`); err != nil {
		t.Fatal(err)
	}
	db.Close()
	got, err = loadResVersions(path)
	if err != nil || len(got) != 1 || got["5.1.0"] != "R2606002@new" {
		t.Fatalf("with a row: got %v, %v", got, err)
	}
}
