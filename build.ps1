param([string]$OutputPath = '')

$ErrorActionPreference = 'Stop'

$root = Split-Path -Parent $MyInvocation.MyCommand.Path
$src = Join-Path $root 'R3PrintAgent.cs'
$exe = if ($OutputPath) { [IO.Path]::GetFullPath($OutputPath) } else { Join-Path $root 'dist\R3PrintAgent.exe' }
$dist = Split-Path -Parent $exe
$csc = Join-Path $env:WINDIR 'Microsoft.NET\Framework64\v4.0.30319\csc.exe'
$assets = Join-Path $root 'assets'
$logo = Join-Path $assets 'r3tech_logo_white.png'
$icon = Join-Path $assets 'favicon.ico'

if (-not (Test-Path $csc)) { throw "Compilador C# não encontrado: $csc" }
if (-not (Test-Path $src)) { throw "Fonte não encontrado: $src" }
if (-not (Test-Path $logo)) { throw "Logo R3 não encontrada: $logo" }
if (-not (Test-Path $icon)) { throw "Ícone R3 não encontrado: $icon" }
New-Item -ItemType Directory -Force -Path $dist | Out-Null

$windowsMetadata = $env:R3_PRINT_WINDOWS_WINMD
if (-not $windowsMetadata -or -not (Test-Path $windowsMetadata)) {
    $kits = Join-Path ${env:ProgramFiles(x86)} 'Windows Kits'
    $windowsMetadata = $null
    if (Test-Path $kits) {
        $windowsMetadata = Get-ChildItem $kits -Recurse -Filter Windows.winmd -ErrorAction SilentlyContinue |
            Where-Object { $_.FullName -match 'UnionMetadata|Annotated' } |
            Sort-Object FullName -Descending |
            Select-Object -First 1 -ExpandProperty FullName
    }
    if (-not $windowsMetadata) {
        $windowsMetadata = Join-Path $kits '8.1\References\CommonConfiguration\Neutral\Annotated\Windows.winmd'
    }
}
$runtimeFacade = Get-ChildItem (Join-Path $env:WINDIR 'Microsoft.NET\assembly\GAC_MSIL\System.Runtime') -Recurse -Filter System.Runtime.dll |
    Select-Object -First 1 -ExpandProperty FullName
if (-not (Test-Path $windowsMetadata)) { throw "Windows SDK 8.1 (Windows.winmd) necessário para compilar o suporte nativo a PDF." }
if (-not $runtimeFacade) { throw "System.Runtime.dll não encontrado." }

$compilerArgs = @(
    '/nologo',
    '/target:winexe',
    '/optimize+',
    '/platform:anycpu',
    '/reference:System.dll',
    '/reference:System.Core.dll',
    '/reference:System.Drawing.dll',
    '/reference:System.Windows.Forms.dll',
    '/reference:System.Web.Extensions.dll',
    '/reference:System.Runtime.WindowsRuntime.dll',
    ("/reference:" + $runtimeFacade),
    ("/reference:" + $windowsMetadata),
    ("/win32icon:" + $icon),
    ("/resource:" + $logo + ',R3Tech.PrintAgent.R3Logo'),
    ("/out:" + $exe),
    $src
)

& $csc @compilerArgs
if ($LASTEXITCODE -ne 0) { throw "Falha ao compilar R3PrintAgent.exe (exit $LASTEXITCODE)" }
$hash = (Get-FileHash -Algorithm SHA256 $exe).Hash
Write-Host "OK: $exe"
Write-Host "SHA256: $hash"