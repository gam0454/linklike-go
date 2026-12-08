# Builds and runs the server, then rebuilds and restarts it whenever a .go
# file, go.mod or go.sum changes. A failed build keeps the running server.
# Extra arguments are passed to the server. Started by run.cmd.
$ErrorActionPreference = 'Stop'
Set-Location $PSScriptRoot
$serverArgs = $args
New-Item -ItemType Directory -Force bin | Out-Null

# A Go source change (not under bin\ or masterdata\).
function Test-SourceEvent($e) {
    $path = $e.SourceEventArgs.FullPath
    ($path -match '\.go$|\\go\.(mod|sum)$') -and ($path -notmatch '\\(bin|masterdata)\\')
}

function Build-Server {
    Write-Host "[run] building..." -ForegroundColor Cyan
    & go build -o bin\server-new.exe .
    return $LASTEXITCODE -eq 0
}

function Start-Server {
    Move-Item -Force bin\server-new.exe bin\server.exe
    Write-Host "[run] server started" -ForegroundColor Green
    if ($serverArgs.Count -gt 0) {
        Start-Process -FilePath bin\server.exe -ArgumentList $serverArgs -NoNewWindow -PassThru
    } else {
        Start-Process -FilePath bin\server.exe -NoNewWindow -PassThru
    }
}

function Stop-Server($p) {
    if ($p -and -not $p.HasExited) {
        Stop-Process -Id $p.Id -Force
        $p.WaitForExit()
    }
}

# The OS reports file changes; nothing is scanned. Events that arrive while
# a build runs stay queued and are handled afterwards.
$watcher = New-Object System.IO.FileSystemWatcher $PSScriptRoot
$watcher.IncludeSubdirectories = $true
$watcher.NotifyFilter = [System.IO.NotifyFilters]'FileName, LastWrite'
foreach ($kind in 'Changed', 'Created', 'Deleted', 'Renamed') {
    Register-ObjectEvent $watcher $kind -SourceIdentifier "run.$kind" | Out-Null
}
$watcher.EnableRaisingEvents = $true

if (-not (Build-Server)) { exit 1 }
$proc = Start-Server
try {
    while ($true) {
        # Short timeout only so Ctrl+C is noticed; waiting costs nothing.
        $e = Wait-Event -Timeout 1
        if (-not $e) { continue }
        Remove-Event -EventIdentifier $e.EventIdentifier
        if (-not (Test-SourceEvent $e)) { continue }
        Start-Sleep -Milliseconds 300   # let editors finish writing
        Get-Event | Remove-Event        # one rebuild for a burst of saves
        Write-Host "[run] source changed" -ForegroundColor Cyan
        if (Build-Server) {
            Stop-Server $proc
            $proc = Start-Server
        } else {
            Write-Host "[run] build failed; the previous server keeps running" -ForegroundColor Red
        }
    }
} finally {
    Stop-Server $proc
    $watcher.Dispose()
    Get-EventSubscriber | Unregister-Event
}
