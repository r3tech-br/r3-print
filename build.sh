#!/usr/bin/env bash
set -euo pipefail
ROOT="$(cd "$(dirname "$0")" && pwd)"
TARGET="${1:-linux}"
cd "$ROOT"
export CGO_ENABLED=0
export GOFLAGS="${GOFLAGS:--buildvcs=false -trimpath}"

case "$TARGET" in
  all)
    OUT_DIR="${2:-$ROOT/artifacts}"
    mkdir -p "$OUT_DIR"
    if command -v rsrc >/dev/null 2>&1 || go install github.com/akavel/rsrc@latest; then
      rsrc -manifest cmd/r3printagent/r3printagent.manifest -ico assets/favicon.ico -o cmd/r3printagent/rsrc.syso
    fi
    (go build -ldflags "-s -w" -o "$OUT_DIR/r3printagent" ./cmd/r3printagent) &
    p1=$!
    (GOOS=windows GOARCH=amd64 go build -ldflags "-s -w -H windowsgui" -o "$OUT_DIR/R3PrintAgent.exe" ./cmd/r3printagent) &
    p2=$!
    wait "$p1" "$p2"
    (cd "$OUT_DIR" && sha256sum r3printagent R3PrintAgent.exe > SHA256SUMS.txt)
    echo "OK: $OUT_DIR/r3printagent + R3PrintAgent.exe"
    ;;
  windows)
    OUT="${2:-$ROOT/dist/R3PrintAgent.exe}"
    mkdir -p "$(dirname "$OUT")"
    if command -v rsrc >/dev/null 2>&1 || go install github.com/akavel/rsrc@latest; then
      rsrc -manifest cmd/r3printagent/r3printagent.manifest -ico assets/favicon.ico -o cmd/r3printagent/rsrc.syso
    fi
    GOOS=windows GOARCH=amd64 go build -trimpath -ldflags "-H windowsgui -s -w" -o "$OUT" ./cmd/r3printagent
    echo "OK: $OUT"
    ;;
  linux|native|"")
    OUT="${2:-$ROOT/dist/r3printagent}"
    mkdir -p "$(dirname "$OUT")"
    GOOS=linux GOARCH=amd64 go build -trimpath -o "$OUT" ./cmd/r3printagent
    echo "OK: $OUT"
    echo "Teste: R3_PRINT_DRY_RUN=1 $OUT"
    echo "UI: http://127.0.0.1:8769"
    ;;
  *)
    echo "Uso: $0 [linux|windows] [caminho-saída]" >&2
    exit 1
    ;;
esac
sha256sum "${2:-}" 2>/dev/null || true