#!/usr/bin/env bash
# Copia fonte C# + script de build para artifacts/ci-parity (volume /shared da VM).
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/../.." && pwd)"
STAGE="$ROOT/artifacts/ci-parity/agent-src"
OUT="$ROOT/artifacts/ci-parity"
mkdir -p "$STAGE"
cp "$ROOT/legacy/R3PrintAgent.cs" "$ROOT/legacy/R3PrintAgent.csproj" "$STAGE/"
cp "$ROOT/assets/favicon.ico" "$STAGE/"
cp "$ROOT/tools/smoke/dotnet-install-vm.ps1" "$ROOT/tools/smoke/build-in-vm.ps1" "$OUT/"
echo "OK: $STAGE + $OUT/build-in-vm.ps1 + dotnet-install-vm.ps1"
echo "Na VM: Explorer → \\\\host\\Data → PowerShell:"
echo "  powershell -ExecutionPolicy Bypass -File .\\build-in-vm.ps1"