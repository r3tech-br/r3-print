#!/usr/bin/env bash
# ÚLTIMO RECURSO: recria o container com /shared :rw. EXIGE backup — senão apaga o Windows.
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/../.." && pwd)"
NAME="${R3_PRINT_WIN_CONTAINER:-r3print-win10}"
IMAGE="${R3_PRINT_WIN_IMAGE:-docker.io/dockurr/windows:latest}"
PORT_WEB="${R3_PRINT_WIN_WEB_PORT:-8006}"
SHARED="${R3_PRINT_WIN_SHARED:-$ROOT/artifacts/ci-parity}"
VOL="${R3_PRINT_WIN_VOLUME:-r3print-win-storage}"
BACKUP_DIR="${R3_PRINT_WIN_BACKUP_DIR:-$ROOT/artifacts/vm-backups}"

die() { echo "ERRO: $*" >&2; exit 1; }

[[ "${CONFIRM_VM_RECREATE:-}" == "1" ]] || die \
  "Isso RECRIA o container e pode REINSTALAR o Windows se data.img sumir ou estiver vazio.\n" \
  "Antes: faça backup manual ou rode:\n" \
  "  $0 backup\n" \
  "Depois:\n" \
  "  CONFIRM_VM_RECREATE=1 $0\n" \
  "Preferível (sem recriar): ./tools/smoke/windows-vm-samba-rw.sh"

if [[ "${1:-}" == "backup" ]]; then
  mkdir -p "$BACKUP_DIR"
  DATA="/home/luan/.local/share/containers/storage/volumes/${VOL}/_data/data.img"
  # Caminho portável via podman
  if ! test -f "$DATA"; then
    DATA=$(podman volume inspect "$VOL" --format '{{.Mountpoint}}')/data.img
  fi
  test -f "$DATA" || die "data.img não encontrado no volume $VOL"
  STAMP=$(date +%Y%m%d-%H%M%S)
  DEST="$BACKUP_DIR/data.img.$STAMP"
  echo "Copiando $DATA → $DEST (pode demorar; disco grande)…"
  cp --reflink=auto -a "$DATA" "$DEST"
  echo "Backup: $DEST"
  exit 0
fi

podman ps -a --format '{{.Names}}' | grep -qx "$NAME" || die "Container $NAME não existe."

mkdir -p "$SHARED"
chmod 777 "$SHARED" 2>/dev/null || true

echo "Parando $NAME…"
podman stop "$NAME" >/dev/null || true

DATA_M=$(podman volume inspect "$VOL" --format '{{.Mountpoint}}')
if test -f "$DATA_M/data.img"; then
  SZ=$(stat -c%s "$DATA_M/data.img")
  if (( SZ < 1048576 )); then
    die "data.img menor que 1 MiB — instalação provavelmente zerada; backup antes de continuar."
  fi
  echo "Volume $VOL: data.img presente ($(numfmt --to=iec "$SZ"))."
else
  die "Sem data.img em $DATA_M — recriar agora força instalação nova do Windows."
fi

echo "Removendo só o container (disco em $VOL)…"
podman rm "$NAME" >/dev/null

echo "Subindo de novo com /shared :rw (mesma imagem e volume)…"
podman run -d \
  --name "$NAME" \
  --device /dev/kvm \
  --cap-add NET_ADMIN \
  -p "127.0.0.1:${PORT_WEB}:8006" \
  -p "127.0.0.1:3389:3389" \
  -e "VERSION=${R3_PRINT_WIN_VERSION:-10}" \
  -e "RAM_SIZE=${R3_PRINT_WIN_RAM:-4G}" \
  -e "CPU_CORES=${R3_PRINT_WIN_CPUS:-4}" \
  -e "DISK_SIZE=64G" \
  -v "${VOL}:/storage" \
  -v "${SHARED}:/shared:rw,Z" \
  "$IMAGE"

sleep 3
"$ROOT/tools/smoke/windows-vm-samba-rw.sh" || true

cat <<EOF

Container recriado. Se o Windows abrir o INSTALADOR de novo, o data.img foi tratado como vazio —
restaure o backup em $BACKUP_DIR e peça ajuda antes de instalar de novo.

Se bootar no desktop habitual: \\\\host\\Data deve gravar.
EOF