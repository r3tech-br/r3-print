# Build oficial R3PrintAgent.exe (WinForms / legado C#)
$ErrorActionPreference = 'Stop'
$Root = (Resolve-Path (Join-Path $PSScriptRoot '..')).Path
$Out = if ($args[0]) { $args[0] } else { Join-Path $Root 'artifacts' }
New-Item -ItemType Directory -Force -Path $Out | Out-Null
Push-Location (Join-Path $Root 'legacy')
try {
  dotnet publish R3PrintAgent.csproj -c Release -o $Out
} finally {
  Pop-Location
}
$exe = Join-Path $Out 'R3PrintAgent.exe'
if (-not (Test-Path $exe)) { throw "Saída não encontrada: $exe" }
Write-Host "OK: $exe"