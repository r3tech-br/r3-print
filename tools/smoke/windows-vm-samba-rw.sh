#!/usr/bin/env bash
# Deixa o share \\host\Data gravável SEM recriar o container (não mexe no disco Windows).
set -euo pipefail
NAME="${R3_PRINT_WIN_CONTAINER:-r3print-win10}"

if ! podman ps --format '{{.Names}}' | grep -qx "$NAME"; then
  echo "Container $NAME não está rodando. Inicie com: podman start $NAME" >&2
  exit 1
fi

if podman exec "$NAME" test -f /etc/samba/smb.conf && podman exec "$NAME" grep -q 'read only = yes' /etc/samba/smb.conf 2>/dev/null; then
  podman exec "$NAME" sed -i 's/read only = yes/read only = no/' /etc/samba/smb.conf
  echo "Samba: read only = no"
elif podman exec "$NAME" grep -q 'read only = no' /etc/samba/smb.conf 2>/dev/null; then
  echo "Samba já está gravável (read only = no)."
else
  echo "Aviso: não foi possível ajustar smb.conf (pode estar bind-mount só leitura)." >&2
  echo "Se gravação falhar, recrie o container só com windows-vm-share-rw.sh (com backup!)." >&2
fi

podman exec "$NAME" smbcontrol smbd reload-config 2>/dev/null || podman exec "$NAME" pkill -HUP smbd 2>/dev/null || true

MOUNT_RW=$(podman inspect "$NAME" --format '{{range .Mounts}}{{if eq .Destination "/shared"}}{{.RW}}{{end}}{{end}}')
if [[ "$MOUNT_RW" != "true" ]]; then
  echo ""
  echo "ERRO: bind /shared no host ainda é somente leitura (RW=false)." >&2
  echo "Samba gravável não basta — é preciso mount :rw na criação do container." >&2
  echo "Pare aqui. Faça backup de data.img e só então: CONFIRM_VM_RECREATE=1 ./tools/smoke/windows-vm-share-rw.sh" >&2
  exit 2
fi

echo "OK. No Windows use \\\\host\\Data (F5) e teste criar um .txt."