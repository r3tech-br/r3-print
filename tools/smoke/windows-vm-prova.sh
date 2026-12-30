#!/usr/bin/env bash
# Windows REAL no seu PC via Podman + KVM (dockurr/windows). Abre no navegador — não use Wine.
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/../.." && pwd)"
NAME="${R3_PRINT_WIN_CONTAINER:-r3print-win10}"
IMAGE="${R3_PRINT_WIN_IMAGE:-docker.io/dockurr/windows:latest}"
PORT_WEB="${R3_PRINT_WIN_WEB_PORT:-8006}"
RAM="${R3_PRINT_WIN_RAM:-4G}"
CPUS="${R3_PRINT_WIN_CPUS:-4}"
VERSION="${R3_PRINT_WIN_VERSION:-10}"

"$ROOT/tools/smoke/ci-build-windows.sh" "$ROOT/artifacts/ci-parity"

SHARED="$ROOT/artifacts/ci-parity"
EXE="$SHARED/R3PrintAgent.exe"
test -f "$EXE"

if [[ ! -r /dev/kvm ]]; then
  echo "Sem acesso a /dev/kvm. Adicione seu usuário ao grupo kvm e faça logout/login:" >&2
  echo "  sudo usermod -aG kvm \"$USER\"" >&2
  exit 1
fi

if ! command -v podman >/dev/null 2>&1; then
  echo "Instale podman: sudo dnf install -y podman" >&2
  exit 1
fi

echo "Baixando imagem (primeira vez ~1 GB) e depois ISO Windows dentro do container (~5 GB)…"
podman pull "$IMAGE"

if podman ps -a --format '{{.Names}}' | grep -qx "$NAME"; then
  echo "Container $NAME já existe — iniciando…"
  podman start "$NAME" >/dev/null || true
else
  podman run -d \
    --name "$NAME" \
    --device /dev/kvm \
    --cap-add NET_ADMIN \
    -p "127.0.0.1:${PORT_WEB}:8006" \
    -p "127.0.0.1:3389:3389" \
    -e "VERSION=${VERSION}" \
    -e "RAM_SIZE=${RAM}" \
    -e "CPU_CORES=${CPUS}" \
    -e "DISK_SIZE=64G" \
    -v "r3print-win-storage:/storage" \
    -v "${SHARED}:/shared:ro,Z" \
    "$IMAGE"
fi

cat <<EOF

========================================================================
  Windows ${VERSION} subindo no seu PC (KVM via Podman)

  1. Abra no navegador:  http://127.0.0.1:${PORT_WEB}
  2. Primeira vez: aguarde o instalador automático (pode levar 20–40 min).
  3. No desktop Windows: abra Explorador → \\\\shared\\ ou unidade montada
     e dê duplo clique em: R3PrintAgent.exe

  Pasta compartilhada (somente leitura): ${SHARED}
  RDP (opcional): 127.0.0.1:3389 usuário/senha que o container mostrar no log.

  Parar:  podman stop ${NAME}
  Logs:   podman logs -f ${NAME}
========================================================================
EOF