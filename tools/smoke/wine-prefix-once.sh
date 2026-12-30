#!/usr/bin/env bash
# Cria o prefix Wine UMA VEZ (manual). Pode demorar vários minutos — não use no smoke automático.
set -euo pipefail
LOCK="${TMPDIR:-/tmp}/r3-print-wine-prefix.lock"
export WINEPREFIX="${R3_PRINT_WINEPREFIX:-$HOME/.cache/r3-print/wine64}"
export WINEARCH=win64
export DISPLAY="${DISPLAY:-:0}"

exec 9>"$LOCK"
if ! flock -n 9; then
  echo "Outro bootstrap Wine já está rodando (lock: $LOCK). Aguarde ou rode tools/smoke/wine-kill.sh" >&2
  exit 1
fi

if [[ -f "$WINEPREFIX/drive_c/windows/system32/kernel32.dll" ]]; then
  echo "Prefix já pronto: $WINEPREFIX"
  exit 0
fi

mkdir -p "$(dirname "$WINEPREFIX")"
echo "Bootstrap Wine em $WINEPREFIX (sem wineboot — só primeira execução do wine64)..."
echo "Se travar >5 min, Ctrl+C e rode tools/smoke/wine-kill.sh"

set +e
timeout 600 wine64 cmd /c exit 0
rc=$?
set -e
if [[ $rc -ne 0 ]]; then
  echo "Bootstrap falhou (exit $rc). Rode wine-kill.sh e tente de novo." >&2
  exit "$rc"
fi
if [[ ! -f "$WINEPREFIX/drive_c/windows/system32/kernel32.dll" ]]; then
  echo "Prefix incompleto após bootstrap." >&2
  exit 2
fi
date -Iseconds >"$WINEPREFIX/.r3print-ready"
echo "OK: prefix pronto. Smoke: ./tools/smoke/wine-agent-smoke.sh"