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
