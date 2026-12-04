[CmdletBinding()]
param()

$ErrorActionPreference = 'Stop'
$workspace = (Resolve-Path -LiteralPath (Join-Path $PSScriptRoot '..')).Path
$serviceTask = 'ResearchOS-GraphService'
$projectTask = 'ResearchOS-GraphProjection'
foreach ($name in @($serviceTask, $projectTask)) {
    if (Get-ScheduledTask -TaskName $name -TaskPath '\' -ErrorAction SilentlyContinue) {
        throw "Scheduled task '$name' already exists; inspect it before changing it."
    }
}
$python = (Get-Command python.exe -ErrorAction Stop).Source
$graphPython = Join-Path $workspace '.local\graph-venv\Scripts\python.exe'
& $graphPython -c 'import relate,fastapi,uvicorn'
if ($LASTEXITCODE -ne 0) { throw 'Graph Python dependencies unavailable' }
& $python -c 'import pymongo'
if ($LASTEXITCODE -ne 0) { throw 'Mongo Python dependency unavailable' }
$env:GOCACHE = Join-Path $workspace '.local\gocache'
New-Item -Path $env:GOCACHE -ItemType Directory -Force | Out-Null
$bin = Join-Path $workspace '.local\bin'
New-Item -Path $bin -ItemType Directory -Force | Out-Null
$exe = Join-Path $bin 'project-graph.exe'
Push-Location -LiteralPath $workspace
try {
    go build -o $exe ./cmd/project-graph
    if ($LASTEXITCODE -ne 0) { throw 'Could not build graph projector' }
} finally {
    Pop-Location
}
$principal = New-ScheduledTaskPrincipal -UserId ([Security.Principal.WindowsIdentity]::GetCurrent().Name) `
    -LogonType Interactive -RunLevel Limited
$serviceRunner = Join-Path $workspace 'scripts\run-graph-service.ps1'
$serviceArgs = '-NoProfile -WindowStyle Hidden -ExecutionPolicy Bypass -File "' + $serviceRunner + '"'
$serviceAction = New-ScheduledTaskAction -Execute 'powershell.exe' -Argument $serviceArgs -WorkingDirectory $workspace
$serviceTrigger = New-ScheduledTaskTrigger -AtLogOn -User ([Security.Principal.WindowsIdentity]::GetCurrent().Name)
$serviceSettings = New-ScheduledTaskSettingsSet -StartWhenAvailable -MultipleInstances IgnoreNew `
    -AllowStartIfOnBatteries -DontStopIfGoingOnBatteries -ExecutionTimeLimit (New-TimeSpan -Days 3650)
Register-ScheduledTask -TaskName $serviceTask -TaskPath '\' -Action $serviceAction `
    -Trigger $serviceTrigger -Principal $principal -Settings $serviceSettings `
    -Description 'Private loopback Relate graph API while the current user is logged in.' | Out-Null
$projectRunner = Join-Path $workspace 'scripts\run-graph-projector.ps1'
$projectArgs = '-NoProfile -WindowStyle Hidden -ExecutionPolicy Bypass -File "' + $projectRunner + '" -PythonExe "' + $python + '"'
$projectAction = New-ScheduledTaskAction -Execute 'powershell.exe' -Argument $projectArgs -WorkingDirectory $workspace
$projectTrigger = New-ScheduledTaskTrigger -Once -At (Get-Date).AddMinutes(2) `
    -RepetitionInterval (New-TimeSpan -Minutes 5) -RepetitionDuration (New-TimeSpan -Days 3650)
$projectSettings = New-ScheduledTaskSettingsSet -StartWhenAvailable -MultipleInstances IgnoreNew `
    -AllowStartIfOnBatteries -DontStopIfGoingOnBatteries -ExecutionTimeLimit (New-TimeSpan -Minutes 4)
Register-ScheduledTask -TaskName $projectTask -TaskPath '\' -Action $projectAction `
    -Trigger $projectTrigger -Principal $principal -Settings $projectSettings `
    -Description 'Deliver at most 25 Mongo publication observations and one document span event every five minutes.' | Out-Null
Write-Output 'Registered private graph service and five-minute projection tasks'
