param(
    [string] $Path = (Join-Path (Split-Path -Parent $PSScriptRoot) '.env')
)

# Dot-source this file to set variables in the current PowerShell session.
# It never prints values and refuses malformed or duplicate names.
if (-not (Test-Path -LiteralPath $Path -PathType Leaf)) {
    throw "Local .env file is missing"
}
$seen = [System.Collections.Generic.HashSet[string]]::new([StringComparer]::Ordinal)
foreach ($line in [System.IO.File]::ReadAllLines($Path)) {
    if ($line.Trim() -eq '' -or $line.TrimStart().StartsWith('#')) { continue }
    $separator = $line.IndexOf('=')
    if ($separator -le 0) { throw "Malformed .env line" }
    $name = $line.Substring(0, $separator).Trim()
    if ($name -cnotmatch '^[A-Z][A-Z0-9_]*$' -or -not $seen.Add($name)) {
        throw "Invalid or duplicate .env variable name"
    }
    [Environment]::SetEnvironmentVariable($name, $line.Substring($separator + 1), 'Process')
}
