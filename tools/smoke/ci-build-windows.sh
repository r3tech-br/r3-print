#!/usr/bin/env bash
# Reproduz o passo de build Windows do workflow .github/workflows/build-release.yml
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/../.." && pwd)"
OUT_DIR="${1:-$ROOT/artifacts/ci-parity}"
cd "$ROOT"
export CGO_ENABLED=0
export GOFLAGS="${GOFLAGS:--buildvcs=false -trimpath}"
go mod download
go install github.com/akavel/rsrc@latest
rsrc -manifest cmd/r3printagent/r3printagent.manifest \
  -ico assets/favicon.ico \
  -o cmd/r3printagent/rsrc.syso
mkdir -p "$OUT_DIR"
GOOS=windows GOARCH=amd64 go build \
  -ldflags "-s -w -H windowsgui" \
  -o "$OUT_DIR/R3PrintAgent.exe" \
  ./cmd/r3printagent
(cd "$OUT_DIR" && sha256sum R3PrintAgent.exe)
echo "OK: $OUT_DIR/R3PrintAgent.exe (mesmos flags e rsrc do CI)"