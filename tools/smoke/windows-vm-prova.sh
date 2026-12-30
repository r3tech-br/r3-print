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

"$ROOT/tools/smoke/ci-build-csharp.sh" "$ROOT/artifacts/ci-parity"

SHARED="$ROOT/artifacts/ci-parity"
EXE="$SHARED/R3PrintAgent-csharp-2.0.exe"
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

mkdir -p "$SHARED"
chmod 777 "$SHARED" 2>/dev/null || true

if podman ps -a --format '{{.Names}}' | grep -qx "$NAME"; then
  echo "Container $NAME já existe — iniciando…"
  echo "Share gravável (sem recriar VM): ./tools/smoke/windows-vm-samba-rw.sh"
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
    -v "${SHARED}:/shared:rw,Z" \
    "$IMAGE"
  sleep 5
  "$ROOT/tools/smoke/windows-vm-samba-rw.sh" || true
fi

cat <<EOF

========================================================================
  Windows ${VERSION} subindo no seu PC (KVM via Podman)

  1. Abra no navegador:  http://127.0.0.1:${PORT_WEB}
  2. Primeira vez: aguarde o instalador automático (pode levar 20–40 min).
  3. No Windows: Explorer → barra de endereço → \\\\host\\Data  (NÃO confie só no ícone
     "Shared" da área de trabalho — pode ser cópia antiga). F5 para atualizar.
  4. Pasta no Fedora para copiar arquivos: ${SHARED}

  Pasta compartilhada (leitura+gravação): ${SHARED}
  Share gravável: \\\\host\\Data  — ajuste: ./tools/smoke/windows-vm-samba-rw.sh
  NUNCA recriar a VM sem backup de data.img (ver windows-vm-share-rw.sh backup).
  RDP (opcional): 127.0.0.1:3389 usuário/senha que o container mostrar no log.

  Parar:  podman stop ${NAME}
  Logs:   podman logs -f ${NAME}
========================================================================
EOF