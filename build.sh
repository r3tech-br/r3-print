#!/usr/bin/env bash
set -euo pipefail
ROOT="$(cd "$(dirname "$0")" && pwd)"
exec "$ROOT/tools/smoke/ci-build-csharp.sh" "${1:-$ROOT/artifacts}"
