# linklike-go

A Go 1.22 port of the Spring Boot (Java 21) server.

## Running

```bash
go mod tidy                      # add modernc.org/sqlite to go.mod/go.sum (needs network access)
gofmt -w .                       # tidy the formatting of generated code
go vet ./... && go test ./...
.\run.cmd                        # build bin\server.exe and run it (like go run ., but with a fixed exe path). Listens on :8080 by default, reads ./masterdata/ and ./serverdata.db, and saves to ./userdata.db
```

## Options

- `-addr :8080`: the address to listen on
- `-masterdata ./masterdata/`: the masterdata directory
- `-serverdata serverdata.db`: the server data SQLite file
- `-userdata userdata.db` (or `USERDATA`): the user data SQLite file (created if missing)
- `-dump=false` (or `DUMP_RESPONSE=0`): turns off the debug feature that dumps every response to `request.txt`
- `-grand-prix 806101` (or `GRAND_PRIX`): holds a past Live Grand Prix (an id from `grandprix.tsv`) again. Its dates move by whole days so it started within the last day, and it keeps its original length. Every Live Grand Prix in the masterdata has already ended, so none opens without this option.
- `-raid-event 900040` (or `RAID_EVENT`): holds a past raid event (an id from `raidevents.tsv`) again in the same way. Its stages, release conditions and play schedule move with it. Every raid event in the masterdata has already ended.
