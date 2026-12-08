// Command server is the Go port of the Link!Like!LoveLive Spring Boot server.
package main

import (
	"flag"
	"log"
	"net/http"
	"os"

	_ "modernc.org/sqlite" // registers the pure-Go "sqlite" database/sql driver

	"link-like-lovelive/internal/gamedata"
	"link-like-lovelive/internal/handler"
	"link-like-lovelive/internal/middleware"
	"link-like-lovelive/internal/userdata"
)

func envOr(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func main() {
	addr := flag.String("addr", envOr("ADDR", ":8080"), "listen address (Spring default was :8080)")
	masterDir := flag.String("masterdata", "./masterdata/", "directory containing the masterdata *.tsv binary tables")
	dbPath := flag.String("serverdata", "serverdata.db", "SQLite file with the archive tables")
	userPath := flag.String("userdata", envOr("USERDATA", "userdata.db"), "SQLite file with the players' saved data (created if missing)")
	dump := flag.Bool("dump", envOr("DUMP_RESPONSE", "1") != "0", "write each response to ./request.txt (debug)")
	flag.Parse()

	store, err := gamedata.Load(*masterDir, *dbPath)
	if err != nil {
		log.Fatalf("failed to load game data: %v", err)
	}

	users, err := userdata.OpenSQLite(*userPath)
	if err != nil {
		log.Fatalf("failed to open user data: %v", err)
	}
	defer users.Close()

	var h http.Handler = handler.New(store, users)
	h = middleware.CORS(h)
	h = middleware.Recover(h)
	h = middleware.Global(middleware.Config{DumpResponse: *dump}, h)

	log.Printf("listening on %s", *addr)
	log.Fatal(http.ListenAndServe(*addr, h))
}
