[CmdletBinding()]
param(
    [ValidatePattern('^(?:[01]\d|2[0-3]):[0-5]\d$')]
    [string]$At = '06:00'
)

$ErrorActionPreference = 'Stop'
$workspace = (Resolve-Path -LiteralPath (Join-Path $PSScriptRoot '..')).Path
$taskName = 'ResearchOS-DailyDiscovery'
if (Get-ScheduledTask -TaskName $taskName -TaskPath '\' -ErrorAction SilentlyContinue) {
    throw "Scheduled task '$taskName' already exists. Edit its trigger in Task Scheduler."
}

$bin = Join-Path $workspace '.local\bin'
New-Item -Path $bin -ItemType Directory -Force | Out-Null
$exe = Join-Path $bin 'research-ingest.exe'
Push-Location -LiteralPath $workspace
try {
    go build -o $exe ./cmd/ingest
    if ($LASTEXITCODE -ne 0) { throw 'Could not build the discovery command.' }
} finally {
    Pop-Location
}

$timeOfDay = [TimeSpan]::ParseExact($At, 'hh\:mm', [Globalization.CultureInfo]::InvariantCulture)
$trigger = New-ScheduledTaskTrigger -Daily -At ([datetime]::Today.Add($timeOfDay))
$action = New-ScheduledTaskAction -Execute $exe -Argument '-daily' -WorkingDirectory $workspace
$principal = New-ScheduledTaskPrincipal -UserId ([Security.Principal.WindowsIdentity]::GetCurrent().Name) -LogonType Interactive -RunLevel Limited
$settings = New-ScheduledTaskSettingsSet -StartWhenAvailable -MultipleInstances IgnoreNew `
    -AllowStartIfOnBatteries -DontStopIfGoingOnBatteries -ExecutionTimeLimit (New-TimeSpan -Minutes 15) `
    -RestartCount 2 -RestartInterval (New-TimeSpan -Minutes 15)

Register-ScheduledTask -TaskName $taskName -TaskPath '\' -Action $action -Trigger $trigger `
    -Principal $principal -Settings $settings -Description 'Fetch approved research feeds and queue version-linked review work.'
