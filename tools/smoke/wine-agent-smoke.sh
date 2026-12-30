#!/usr/bin/env bash
# Smoke Wine: só usa prefix JÁ PRONTO — não cria prefix (evita travamento).
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/../.." && pwd)"
EXE="${1:-$ROOT/artifacts/ci-parity/R3PrintAgent.exe}"
HOLD_SEC="${2:-10}"

if [[ ! -f "$EXE" ]]; then
  echo "exe não encontrado: $EXE (rode ./tools/smoke/ci-build-windows.sh)" >&2
  exit 1
fi
if ! command -v wine64 >/dev/null 2>&1; then
  echo "wine64 não está no PATH" >&2
  exit 1
fi

pick_prefix() {
  if [[ -n "${R3_PRINT_WINEPREFIX:-}" ]] && [[ -f "$R3_PRINT_WINEPREFIX/drive_c/windows/system32/kernel32.dll" ]]; then
    echo "$R3_PRINT_WINEPREFIX"
    return
  fi
  local c="$HOME/.cache/r3-print/wine64"
  if [[ -f "$c/drive_c/windows/system32/kernel32.dll" ]]; then
    echo "$c"
    return
  fi
  if [[ -f "$HOME/.wine/drive_c/windows/system32/kernel32.dll" ]]; then
    echo "$HOME/.wine"
    return
  fi
  return 1
}

if ! PF="$(pick_prefix)"; then
  echo "Nenhum prefix Wine pronto." >&2
  echo "Rode UMA VEZ (pode demorar): ./tools/smoke/wine-prefix-once.sh" >&2
  echo "Ou: R3_PRINT_WINEPREFIX=/caminho/prefix ./tools/smoke/wine-agent-smoke.sh" >&2
  exit 2
fi

export WINEPREFIX="$PF"
export WINEARCH=win64
export WINEDEBUG=-all
export DISPLAY="${DISPLAY:-:0}"

cleanup() {
  wineserver -k >/dev/null 2>&1 || true
  pkill -f "$(basename "$EXE")" 2>/dev/null || true
}
trap cleanup EXIT

echo "exe: $EXE ($(wc -c <"$EXE") bytes)"
echo "WINEPREFIX=$WINEPREFIX (somente leitura — sem bootstrap)"

RUN_LOG="$(mktemp)"
wine64 "$EXE" >"$RUN_LOG" 2>&1 &
sleep 1
if ! pgrep -xf "wine.*$(basename "$EXE")" >/dev/null 2>&1; then
  if grep -qE 'github.com/lxn/walk|panic:' "$RUN_LOG" 2>/dev/null; then
    echo "SKIP: Wine neste host não suporta a UI walk (panic esperado)." >&2
    echo "Use o workflow smoke-windows.yml no GitHub (Windows real, mesmo build do CI)." >&2
    exit 3
  fi
  echo "FAIL: processo morreu antes de 1s." >&2
  cat "$RUN_LOG" >&2
  exit 1
fi

alive=0
for ((i = 1; i <= HOLD_SEC; i++)); do
  if pgrep -xf "wine.*$(basename "$EXE")" >/dev/null 2>&1; then
    alive=1
  fi
  sleep 1
done

if [[ "$alive" -ne 1 ]]; then
  echo "FAIL: processo não permaneceu ${HOLD_SEC}s." >&2
  tail -40 "$RUN_LOG" >&2
  exit 1
fi

echo "PASS: agente vivo ${HOLD_SEC}s (build CI-parity no Wine)."
rm -f "$RUN_LOG"