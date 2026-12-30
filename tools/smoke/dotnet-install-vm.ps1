# Instala .NET SDK 8 sem winget (VM dockurr / Windows limpo).
$ErrorActionPreference = 'Stop'
$installDir = Join-Path $env:LOCALAPPDATA 'dotnet'
$installScript = Join-Path $env:TEMP 'dotnet-install.ps1'

if (Get-Command dotnet -ErrorAction SilentlyContinue) {
  dotnet --version
  exit 0
}

Write-Host 'Baixando dotnet-install.ps1 (Microsoft)...' -ForegroundColor Cyan
[Net.ServicePointManager]::SecurityProtocol = [Net.SecurityProtocolType]::Tls12
Invoke-WebRequest -Uri 'https://dot.net/v1/dotnet-install.ps1' -UseBasicParsing -OutFile $installScript
& $installScript -Channel 8.0 -InstallDir $installDir -Architecture x64

$env:PATH = "$installDir;$installDir\tools;$env:PATH"
$machinePath = [Environment]::GetEnvironmentVariable('Path', 'User')
if ($machinePath -notlike "*$installDir*") {
  [Environment]::SetEnvironmentVariable('Path', "$installDir;$installDir\tools;$machinePath", 'User')
}

if (-not (Get-Command dotnet -ErrorAction SilentlyContinue)) {
  Write-Error 'dotnet ainda não está no PATH. Feche e abra o PowerShell ou rode:'
  Write-Host "  `$env:PATH = '$installDir;' + `$env:PATH"
  exit 1
}

dotnet --version
Write-Host 'SDK pronto.' -ForegroundColor Green