#!/usr/bin/env bash
# Prova de abertura: build CI + testes + exe sob Proton/Heronite (sem panic de impressora).
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/../.." && pwd)"
cd "$ROOT"

echo "== testes (incl. EnumPrinters needed=0) =="
go test ./...

echo "== build CI =="
"$ROOT/tools/smoke/ci-build-windows.sh" "$ROOT/artifacts/ci-parity"

LOG="$(mktemp)"
trap 'rm -f "$LOG"' EXIT

set +e
"$ROOT/tools/smoke/heronite-proton.sh" >"$LOG" 2>&1
RC=$?
set -e
cat "$LOG"

if grep -qE 'index out of range|panic:.*runtime error' "$LOG"; then
  echo "FAIL: panic de abertura ainda presente no log." >&2
  exit 1
fi

case "$RC" in
  0) echo "PASS: verify-abre — processo manteve aberto ${SMOKE_SECS:-12}s." ;;
  3)
    if grep -q 'index out of range' "$LOG"; then
      exit 1
    fi
    echo "PASS: verify-abre — sem panic de impressora (walk/Proton skip aceitável)." ;;
  *) echo "FAIL: heronite-proton rc=$RC" >&2; exit "$RC" ;;
esac