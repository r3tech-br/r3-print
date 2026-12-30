$ErrorActionPreference = 'Stop'
$root = Split-Path -Parent $MyInvocation.MyCommand.Path
$src = Join-Path $root 'agent-src'
$out = Join-Path $root 'out'

if (-not (Get-Command dotnet -ErrorAction SilentlyContinue)) {
  $bundled = Join-Path $root 'dotnet-install-vm.ps1'
  if (Test-Path $bundled) {
    & $bundled
  } else {
    Write-Host 'Baixando instalador do SDK (sem winget)...' -ForegroundColor Cyan
    [Net.ServicePointManager]::SecurityProtocol = [Net.SecurityProtocolType]::Tls12
    $installScript = Join-Path $env:TEMP 'dotnet-install.ps1'
    Invoke-WebRequest -Uri 'https://dot.net/v1/dotnet-install.ps1' -UseBasicParsing -OutFile $installScript
    $installDir = Join-Path $env:LOCALAPPDATA 'dotnet'
    & $installScript -Channel 8.0 -InstallDir $installDir -Architecture x64
    $env:PATH = "$installDir;$installDir\tools;$env:PATH"
  }
  if (-not (Get-Command dotnet -ErrorAction SilentlyContinue)) {
    Write-Error 'Falha ao instalar dotnet. VM precisa de internet. Tente: powershell -ExecutionPolicy Bypass -File .\dotnet-install-vm.ps1'
    exit 2
  }
}

New-Item -ItemType Directory -Force -Path $out | Out-Null
Push-Location $src
dotnet publish R3PrintAgent.csproj -c Release -o $out
Pop-Location
Copy-Item -Force (Join-Path $out 'R3PrintAgent.exe') (Join-Path $root 'R3PrintAgent-csharp-2.0.exe')
Write-Host "OK: $root\R3PrintAgent-csharp-2.0.exe"