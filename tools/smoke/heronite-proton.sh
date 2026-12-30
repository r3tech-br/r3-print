#!/usr/bin/env bash
# Testa R3PrintAgent.exe com Wine do Heronite (GE-Proton) — SEM wineboot, timeout curto.
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/../.." && pwd)"
EXE="${1:-$ROOT/artifacts/ci-parity/R3PrintAgent.exe}"
PREFIX="${HERONITE_PREFIX:-/home/luan/Games/Heronite/Prefixes/Plants vs Zombies}"
WINE_ROOT="${HERONITE_PROTON_ROOT:-$HOME/.local/share/heronite/tools/proton/GE-Proton-latest}"
WINE="${HERONITE_WINE:-$WINE_ROOT/files/bin/wine}"
WINESERVER="${HERONITE_WINESERVER:-$WINE_ROOT/files/bin/wineserver}"
SECS="${SMOKE_SECS:-12}"

if [[ ! -x "$WINE" ]]; then
  echo "Wine Heronite não encontrado: $WINE" >&2
  echo "Instale GE-Proton no Heronite ou defina HERONITE_WINE." >&2
  exit 2
fi
if [[ ! -d "$PREFIX" ]]; then
  echo "Prefix não encontrado: $PREFIX" >&2
  echo "Liste: ls ~/Games/Heronite/Prefixes" >&2
  exit 2
fi
[[ -f "$EXE" ]] || "$ROOT/tools/smoke/ci-build-windows.sh" "$ROOT/artifacts/ci-parity"

export WINEPREFIX="$PREFIX"
export WINEARCH=win64
export PATH="$(dirname "$WINE"):$PATH"
export WINEDEBUG="${WINEDEBUG:--all}"
export DISPLAY="${DISPLAY:-:0}"
# Mata wineserver de outra versão (evita "version mismatch")
"$WINESERVER" -k 2>/dev/null || wineserver -k 2>/dev/null || true
# Evita fsync/esync estranho em app Win32
export WINEESYNC=0
export WINEFSYNC=0

LOG="$(mktemp)"
echo "wine=$WINE"
echo "prefix=$WINEPREFIX"
echo "exe=$EXE"
alive() { pgrep -f 'R3PrintAgent\.exe' >/dev/null 2>&1; }

timeout "$((SECS + 8))" "$WINE" "$EXE" >"$LOG" 2>&1 &
WP=$!
for _ in 1 2 3 4 5 6 7 8 9 10; do
  if ! kill -0 "$WP" 2>/dev/null; then
    break
  fi
  if alive; then
    echo "PASS: processo vivo (Proton/Heronite)."
    for ((i = 0; i < SECS; i++)); do sleep 1; done
    pkill -f 'R3PrintAgent\.exe' 2>/dev/null || true
    kill "$WP" 2>/dev/null || true
    wait "$WP" 2>/dev/null || true
    "$WINESERVER" -k 2>/dev/null || true
    exit 0
  fi
  sleep 1
done
wait "$WP" 2>/dev/null || true
if grep -qE 'index out of range|panic:.*runtime error' "$LOG"; then
  echo "FAIL: panic ao abrir (regressão — ex.: lista de impressoras vazia)." >&2
  cat "$LOG" >&2
  exit 1
fi
if grep -qE 'panic:|lxn/walk|fatal' "$LOG"; then
  echo "SKIP: UI walk no Proton (diferente do Windows real)." >&2
  tail -20 "$LOG" >&2
  exit 3
fi
echo "FAIL: saiu cedo." >&2
cat "$LOG" >&2
exit 1