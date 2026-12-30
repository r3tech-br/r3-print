#!/usr/bin/env bash
# Compila o agente C# no Linux (mesmo SDK do CI) e joga na pasta da VM.
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/../.." && pwd)"
OUT_DIR="${1:-$ROOT/artifacts/ci-parity}"
PUBLISH="$OUT_DIR/.build-csharp"
EXE_NAME="${R3_PRINT_CSHARP_EXE:-R3PrintAgent-csharp-2.0.exe}"

if ! command -v dotnet >/dev/null 2>&1; then
  echo "Instale o SDK: sudo dnf install -y dotnet-sdk-8.0  (ou dotnet-sdk-10)" >&2
  exit 1
fi

mkdir -p "$OUT_DIR" "$PUBLISH"
rm -rf "$PUBLISH"/*
dotnet publish "$ROOT/legacy/R3PrintAgent.csproj" -c Release -o "$PUBLISH"
cp -f "$PUBLISH/R3PrintAgent.exe" "$OUT_DIR/$EXE_NAME"
(cp -f "$ROOT/tools/smoke/vm-share/ABRIR-AGENTE.bat" "$OUT_DIR/" 2>/dev/null) || true
(cp -f "$ROOT/tools/smoke/vm-share/LEIA-ISTO.txt" "$OUT_DIR/" 2>/dev/null) || true
sha256sum "$OUT_DIR/$EXE_NAME"
echo "OK: $OUT_DIR/$EXE_NAME"