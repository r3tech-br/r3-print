#!/usr/bin/env bash
# Compila no Fedora + deixa tudo pronto na pasta \\host\Data da VM.
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/../.." && pwd)"
NAME="${R3_PRINT_WIN_CONTAINER:-r3print-win10}"
PORT_WEB="${R3_PRINT_WIN_WEB_PORT:-8006}"
SHARED="$ROOT/artifacts/ci-parity"

"$ROOT/tools/smoke/ci-build-csharp.sh" "$SHARED"
cp -f "$ROOT/tools/smoke/vm-share/ABRIR-AGENTE.bat" "$ROOT/tools/smoke/vm-share/LEIA-ISTO.txt" "$SHARED/"
mkdir -p "$SHARED/agent-src"
cp -f "$SHARED/R3PrintAgent-csharp-2.0.exe" "$SHARED/agent-src/R3PrintAgent-CSharp.exe"
cp -f "$ROOT/tools/smoke/vm-share/agent-src/EXECUTAR-AGENTE.bat" "$SHARED/agent-src/"
printf '%s\n' 'Duplo clique: EXECUTAR-AGENTE.bat' 'Exe C# ~67 KB (nao use os .exe de 22 MB na pasta Shared pai)' \
  >"$SHARED/agent-src/!!!-LEIA.txt"

if command -v podman >/dev/null 2>&1; then
  if podman ps -a --format '{{.Names}}' | grep -qx "$NAME"; then
    podman start "$NAME" >/dev/null 2>&1 || true
    "$ROOT/tools/smoke/windows-vm-samba-rw.sh" 2>/dev/null || true
  fi
fi

cat <<EOF

========================================================================
  Pronto. Agora só na VM:

  1. Navegador:  http://127.0.0.1:${PORT_WEB}
  2. Explorer → barra:  \\\\host\\Data
  3. Duplo clique:  ABRIR-AGENTE.bat

  (Nada de PowerShell nem winget na VM.)
========================================================================
EOF

if command -v xdg-open >/dev/null 2>&1; then
  xdg-open "http://127.0.0.1:${PORT_WEB}" >/dev/null 2>&1 || true
fi