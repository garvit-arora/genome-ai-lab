[CmdletBinding()]
param()

$ErrorActionPreference = 'Stop'
$workspace = (Resolve-Path -LiteralPath (Join-Path $PSScriptRoot '..')).Path
$taskName = 'ResearchOS-PaperArchive'
if (Get-ScheduledTask -TaskName $taskName -TaskPath '\' -ErrorAction SilentlyContinue) {
    throw "Scheduled task '$taskName' already exists; inspect it before changing it."
}
$python = (Get-Command python.exe -ErrorAction Stop).Source
& $python -c 'import pymongo,pypdf' 
if ($LASTEXITCODE -ne 0) { throw 'Paper archive Python dependencies are unavailable' }
$bin = Join-Path $workspace '.local\bin'
New-Item -Path $bin -ItemType Directory -Force | Out-Null
$env:GOCACHE = Join-Path $workspace '.local\gocache'
New-Item -Path $env:GOCACHE -ItemType Directory -Force | Out-Null
$exe = Join-Path $bin 'drive-put.exe'
Push-Location -LiteralPath $workspace
try {
    go build -o $exe ./cmd/drive-put
    if ($LASTEXITCODE -ne 0) { throw 'Could not build Drive archive command' }
} finally {
    Pop-Location
}
$runner = Join-Path $workspace 'scripts\run-paper-archive.ps1'
$trigger = New-ScheduledTaskTrigger -Once -At (Get-Date).AddMinutes(2) `
    -RepetitionInterval (New-TimeSpan -Hours 1) -RepetitionDuration (New-TimeSpan -Days 3650)
$arguments = '-NoProfile -ExecutionPolicy Bypass -File "' + $runner + '" -PythonExe "' + $python + '"'
$action = New-ScheduledTaskAction -Execute 'powershell.exe' -Argument $arguments -WorkingDirectory $workspace
$principal = New-ScheduledTaskPrincipal -UserId ([Security.Principal.WindowsIdentity]::GetCurrent().Name) `
    -LogonType Interactive -RunLevel Limited
$settings = New-ScheduledTaskSettingsSet -StartWhenAvailable -MultipleInstances IgnoreNew `
    -AllowStartIfOnBatteries -DontStopIfGoingOnBatteries -ExecutionTimeLimit (New-TimeSpan -Minutes 25)
Register-ScheduledTask -TaskName $taskName -TaskPath '\' -Action $action -Trigger $trigger `
    -Principal $principal -Settings $settings `
    -Description 'Archive at most two cataloged arXiv PDFs per hour to app-owned Drive with Mongo leases and storage limits.'
