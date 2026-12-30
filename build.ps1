param([string]$OutputPath = '')

$ErrorActionPreference = 'Stop'

$root = Split-Path -Parent $MyInvocation.MyCommand.Path
$exe = if ($OutputPath) { [IO.Path]::GetFullPath($OutputPath) } else { Join-Path $root 'dist\R3PrintAgent.exe' }
$dist = Split-Path -Parent $exe
$icon = Join-Path $root 'assets\favicon.ico'
$manifest = Join-Path $root 'cmd\r3printagent\r3printagent.manifest'
$syso = Join-Path $root 'cmd\r3printagent\rsrc.syso'

if (-not (Test-Path $icon)) { throw "Ícone R3 não encontrado: $icon" }
if (-not (Test-Path $manifest)) { throw "Manifest não encontrado: $manifest" }
New-Item -ItemType Directory -Force -Path $dist | Out-Null

$go = Get-Command go -ErrorAction SilentlyContinue
if (-not $go) { throw "Go não encontrado no PATH." }

$rsrc = Get-Command rsrc -ErrorAction SilentlyContinue
if (-not $rsrc) {
    Write-Host "Instalando rsrc (manifest + ícone)..."
    go install github.com/akavel/rsrc@latest
}
$rsrcExe = (Get-Command rsrc).Source
& $rsrcExe -manifest $manifest -ico $icon -o $syso
if ($LASTEXITCODE -ne 0) { throw "rsrc falhou (exit $LASTEXITCODE)" }

Push-Location $root
try {
    $env:CGO_ENABLED = '0'
    go build -trimpath -ldflags "-H windowsgui -s -w" -o $exe ./cmd/r3printagent
    if ($LASTEXITCODE -ne 0) { throw "go build falhou (exit $LASTEXITCODE)" }
}
finally {
    Pop-Location
}

$hash = (Get-FileHash -Algorithm SHA256 $exe).Hash
Write-Host "OK: $exe"
Write-Host "SHA256: $hash"