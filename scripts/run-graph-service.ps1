[CmdletBinding()]
param()

$ErrorActionPreference = 'Stop'
$workspace = (Resolve-Path -LiteralPath (Join-Path $PSScriptRoot '..')).Path
$python = Join-Path $workspace '.local\graph-venv\Scripts\python.exe'
if (-not (Test-Path -LiteralPath $python -PathType Leaf)) { throw 'Graph Python environment unavailable' }
. (Join-Path $PSScriptRoot 'load-local-env.ps1')
if ([string]::IsNullOrWhiteSpace($env:GRAPH_WRITE_TOKEN)) { throw 'Graph token missing' }
if ($env:GRAPH_URL -ne 'http://127.0.0.1:8090') { throw 'Graph URL must be the local private endpoint' }
$graphPath = Join-Path $workspace $env:RELATE_PATH
if (-not (Test-Path -LiteralPath $graphPath -PathType Leaf)) { throw 'Relate graph file unavailable' }
Push-Location -LiteralPath $workspace
try {
    & $python -m uvicorn scientific.graph_service.app:app --host 127.0.0.1 --port 8090
    exit $LASTEXITCODE
} finally {
    Pop-Location
}
