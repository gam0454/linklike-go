@echo off
rem Build to a fixed path (bin\server.exe) and run it, instead of `go run .`,
rem which builds a new exe in a random %TEMP% folder every time (and so
rem triggers a new firewall prompt each run). Extra arguments are passed on,
rem e.g.  run.cmd -addr :8080 -dump=false
setlocal
cd /d "%~dp0"
go build -o bin\server.exe . || exit /b 1
bin\server.exe %*
