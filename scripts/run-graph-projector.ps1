[CmdletBinding()]
param(
    [Parameter(Mandatory = $true)]
    [string]$PythonExe
)

$ErrorActionPreference = 'Stop'
$workspace = (Resolve-Path -LiteralPath (Join-Path $PSScriptRoot '..')).Path
$projector = Join-Path $workspace '.local\bin\project-graph.exe'
if (-not (Test-Path -LiteralPath $projector -PathType Leaf)) { throw 'Graph projector binary unavailable' }
if (-not (Test-Path -LiteralPath $PythonExe -PathType Leaf)) { throw 'Document projector Python unavailable' }
. (Join-Path $PSScriptRoot 'load-local-env.ps1')
$logFolder = Join-Path $workspace '.local\logs'
New-Item -Path $logFolder -ItemType Directory -Force | Out-Null
$log = Join-Path $logFolder 'graph-projector.log'
Push-Location -LiteralPath $workspace
try {
    & $projector -max 25 2>&1 | Tee-Object -FilePath $log -Append
    if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
    & $PythonExe -m scientific.document_ingest.project_spans 2>&1 | Tee-Object -FilePath $log -Append
    exit $LASTEXITCODE
} finally {
    Pop-Location
}
