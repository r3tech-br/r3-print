#!/usr/bin/env bash
# Prova local: build idêntico ao CI + testes Go + smoke Wine opcional (prefix já pronto).
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/../.." && pwd)"
cd "$ROOT"
"$ROOT/tools/smoke/ci-build-windows.sh"
go test ./...
if "$ROOT/tools/smoke/wine-agent-smoke.sh"; then
  echo "OK: local-prova completa (build CI + tests + Wine)."
else
  rc=$?
  if [[ $rc -eq 2 ]]; then
    echo "AVISO: Wine sem prefix — build e testes OK; opcional: ./tools/smoke/wine-prefix-once.sh" >&2
    exit 0
  fi
  if [[ $rc -eq 3 ]]; then
    echo "OK: build + testes; Wine skip (UI walk). Próximo: push e workflow smoke-windows.yml." >&2
    exit 0
  fi
  exit "$rc"
fi