#!/usr/bin/env bash
set -euo pipefail
wineserver -k 2>/dev/null || true
pkill -9 -f 'R3PrintAgent\.exe|wine.*ci-parity|winedevice|rundll32.*wine\.inf|quickget' 2>/dev/null || true
echo "Encerrados Wine/R3Print órfãos."