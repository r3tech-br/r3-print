@echo off
cd /d "%~dp0"
if not exist "R3PrintAgent-csharp-2.0.exe" (
  echo Arquivo R3PrintAgent-csharp-2.0.exe nao encontrado nesta pasta.
  echo No Fedora rode: ./tools/smoke/vm-facil.sh
  pause
  exit /b 1
)
start "" "%~dp0R3PrintAgent-csharp-2.0.exe"