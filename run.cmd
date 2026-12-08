@echo off
rem Build to a fixed path (bin\server.exe) and run it, instead of `go run .`,
rem which builds a new exe in a random %TEMP% folder every time (and so
rem triggers a new firewall prompt each run). The server is rebuilt and
rem restarted whenever the Go sources change (see run.ps1). Extra arguments
rem are passed on, e.g.  run.cmd -addr :8080 -dump=false
setlocal
cd /d "%~dp0"
powershell -NoProfile -ExecutionPolicy Bypass -File "%~dp0run.ps1" %*
