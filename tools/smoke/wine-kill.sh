#!/usr/bin/env bash
# Encerra sessões Wine órfãs (wineserver, winedevice, rundll32 wine.inf).
set -euo pipefail
for p in "${R3_PRINT_WINEPREFIX:-$HOME/.cache/r3-print/wine64}" "$HOME/.wine"; do
  if [[ -d "$p" ]]; then
  export WINEPREFIX="$p"
  wineserver -k >/dev/null 2>&1 || true
  fi
done
pkill -9 -f 'winedevice\.exe|rundll32\.exe setupapi.*wine\.inf' 2>/dev/null || true
pkill -9 -f 'tools/smoke/wine-agent-smoke' 2>/dev/null || true
echo "Wine: wineserver encerrado (prefixos conhecidos)."