// Command server is the Go port of the Link!Like!LoveLive Spring Boot server.
package main

import (
	"flag"
	"log"
	"net/http"
	"os"
	"strconv"
	"sync/atomic"
	"time"

	_ "modernc.org/sqlite" // registers the pure-Go "sqlite" database/sql driver

	"link-like-lovelive/internal/admin"
	"link-like-lovelive/internal/gamedata"
	"link-like-lovelive/internal/handler"
	"link-like-lovelive/internal/middleware"
	"link-like-lovelive/internal/resupdate"
	"link-like-lovelive/internal/userdata"
)

func envOr(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

// envInt is the integer environment variable key, or def when it is unset or
// not a number.
func envInt(key string, def int) int {
	if n, err := strconv.Atoi(os.Getenv(key)); err == nil {
		return n
	}
	return def
}

func main() {
	addr := flag.String("addr", envOr("ADDR", ":8080"), "listen address (Spring default was :8080)")
	masterDir := flag.String("masterdata", "./masterdata/", "directory containing the masterdata *.tsv binary tables")
	dbPath := flag.String("serverdata", "serverdata.db", "SQLite file with the archive tables")
	userPath := flag.String("userdata", envOr("USERDATA", "userdata.db"), "SQLite file with the players' saved data (created if missing)")
	dump := flag.Bool("dump", envOr("DUMP_RESPONSE", "1") != "0", "write each response to ./request.txt (debug)")
	grandPrix := flag.Int("grand-prix", envInt("GRAND_PRIX", 0), "id of a past Live Grand Prix (grandprix.tsv) to hold again, starting today (0 = none)")
	resURL := flag.String("res-version-url", envOr("RES_VERSION_URL", resupdate.DefaultURL), "URL of the asset host's JSON of translated x-res-versions by client version, fetched at start (empty = off)")
	raidEvent := flag.Int("raid-event", envInt("RAID_EVENT", 0), "id of a past raid event (raidevents.tsv) to hold again, starting today (0 = none)")
	flag.Parse()

	store, err := gamedata.Load(*masterDir, *dbPath)
	if err != nil {
		log.Fatalf("failed to load game data: %v", err)
	}
	if *raidEvent != 0 {
		if err := store.ReplayRaidEvent(*raidEvent, time.Now()); err != nil {
			log.Fatalf("-raid-event: %v", err)
		}
		ev, _ := store.RaidEvents.Get(*raidEvent)
		log.Printf("holding raid event %d (%s) again: %s - %s", ev.ID, ev.Name, ev.StartTime.Format(time.DateTime), ev.EndTime.Format(time.DateTime))
	}

	users, err := userdata.OpenSQLite(*userPath)
	if err != nil {
		log.Fatalf("failed to open user data: %v", err)
	}
	defer users.Close()

	// Without -grand-prix, the grand prix chosen on the admin page; a saved
	// id the masterdata no longer has is skipped rather than fatal.
	if *grandPrix != 0 {
		if err := store.ReplayGrandPrix(*grandPrix, time.Now()); err != nil {
			log.Fatalf("-grand-prix: %v", err)
		}
	} else if v, _, err := users.Setting(admin.GrandPrixSetting); err != nil {
		log.Fatalf("failed to read the saved grand prix: %v", err)
	} else if id, _ := strconv.Atoi(v); id != 0 {
		if err := store.ReplayGrandPrix(id, time.Now()); err != nil {
			log.Printf("saved grand prix skipped: %v", err)
		} else {
			*grandPrix = id
		}
	}
	if *grandPrix != 0 {
		gp, _ := store.GrandPrix.Get(*grandPrix)
		log.Printf("holding grand prix %d (%s) again: %s - %s", gp.ID, gp.Name, gp.StartTime.Format(time.DateTime), gp.EndTime.Format(time.DateTime))
	}

	// The admin page turns serverdata.db's x-res-versions on or off (the
	// official one is sent while off); the choice is kept in userdata.db
	// and they stay off until it has been turned on there.
	resupdate.Apply(*resURL, users, store.ResVersions)
	resOff := new(atomic.Bool)
	if v, _, err := users.Setting(admin.ResVersionsOffSetting); err != nil {
		log.Fatalf("read settings: %v", err)
	} else if v != "0" {
		resOff.Store(true)
		log.Printf("serverdata.db x-res-versions are off (turn them on on the admin page): sending the official ones")
	}

	var h http.Handler = handler.New(store, users, resOff)
	h = middleware.CORS(h)
	h = middleware.Recover(h)
	h = middleware.Global(middleware.Config{DumpResponse: *dump, ResVersions: store.ResVersions, ResVersionsOff: resOff}, h)

	// The admin page sits outside the game's middleware (no game headers,
	// no CORS) and answers only this machine.
	adminPage := admin.New(store, users, *userPath, resOff)
	root := http.NewServeMux()
	root.Handle("/admin", adminPage)
	root.Handle("/admin/", adminPage)
	root.Handle("/", h)

	log.Printf("listening on %s (admin page: /admin/, this machine only)", *addr)
	log.Fatal(http.ListenAndServe(*addr, root))
}
