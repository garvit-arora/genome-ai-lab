[CmdletBinding()]
param(
    [Parameter(Mandatory = $true)]
    [string]$PythonExe
)

$ErrorActionPreference = 'Stop'
$workspace = (Resolve-Path -LiteralPath (Join-Path $PSScriptRoot '..')).Path
$drivePut = Join-Path $workspace '.local\bin\drive-put.exe'
if (-not (Test-Path -LiteralPath $PythonExe -PathType Leaf)) { throw 'Paper archive Python executable is unavailable' }
if (-not (Test-Path -LiteralPath $drivePut -PathType Leaf)) { throw 'Drive archive binary is unavailable' }
. (Join-Path $PSScriptRoot 'load-local-env.ps1')
$env:RESEARCHOS_DRIVE_PUT = $drivePut
$logFolder = Join-Path $workspace '.local\logs'
New-Item -Path $logFolder -ItemType Directory -Force | Out-Null
$log = Join-Path $logFolder 'paper-archive.log'
Push-Location -LiteralPath $workspace
try {
    & $PythonExe -m scientific.document_ingest.archive_scheduler --limit 2 2>&1 | Tee-Object -FilePath $log -Append
    exit $LASTEXITCODE
} finally {
    Pop-Location
}
