[CmdletBinding()]
param()

$ErrorActionPreference = 'Stop'
$workspace = (Resolve-Path -LiteralPath (Join-Path $PSScriptRoot '..')).Path
$taskName = 'ResearchOS-LiveDiscovery'
if (Get-ScheduledTask -TaskName $taskName -TaskPath '\' -ErrorAction SilentlyContinue) {
    throw "Scheduled task '$taskName' already exists. Inspect it in Task Scheduler before changing it."
}

$bin = Join-Path $workspace '.local\bin'
New-Item -Path $bin -ItemType Directory -Force | Out-Null
$exe = Join-Path $bin 'research-ingest.exe'
Push-Location -LiteralPath $workspace
try {
    go build -o $exe ./cmd/ingest
    if ($LASTEXITCODE -ne 0) { throw 'Could not build the discovery command.' }
} finally { Pop-Location }

$trigger = New-ScheduledTaskTrigger -Once -At (Get-Date).AddMinutes(1) `
    -RepetitionInterval (New-TimeSpan -Minutes 5) -RepetitionDuration (New-TimeSpan -Days 3650)
$action = New-ScheduledTaskAction -Execute $exe -Argument '-daily' -WorkingDirectory $workspace
$principal = New-ScheduledTaskPrincipal -UserId ([Security.Principal.WindowsIdentity]::GetCurrent().Name) `
    -LogonType Interactive -RunLevel Limited
$settings = New-ScheduledTaskSettingsSet -StartWhenAvailable -MultipleInstances IgnoreNew `
    -AllowStartIfOnBatteries -DontStopIfGoingOnBatteries -ExecutionTimeLimit (New-TimeSpan -Minutes 4)
Register-ScheduledTask -TaskName $taskName -TaskPath '\' -Action $action -Trigger $trigger `
    -Principal $principal -Settings $settings `
    -Description 'Check due approved research feeds every five minutes and queue deduplicated review work.'
