#!/usr/bin/env bash
# Prova do R3 Print Agent NO SEU PC (Linux): build igual ao CI + VM Windows real (KVM).
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/../.." && pwd)"
VM_DIR="${R3_PRINT_VM_DIR:-$ROOT/.vm/windows-10}"
export PATH="$ROOT/tools/smoke/windows-vm/bin:$PATH"

echo "== 1/4 Build Windows (igual CI) =="
"$ROOT/tools/smoke/ci-build-windows.sh" "$ROOT/artifacts/ci-parity"

echo "== 2/4 ISO só com o agente (montar no Windows) =="
STAGE="$ROOT/artifacts/ci-parity/iso"
rm -rf "$STAGE"
mkdir -p "$STAGE"
cp "$ROOT/artifacts/ci-parity/R3PrintAgent.exe" "$STAGE/"
AGENT_ISO="$ROOT/artifacts/ci-parity/R3PrintAgent-smoke.iso"
if command -v genisoimage >/dev/null 2>&1; then
  genisoimage -quiet -J -o "$AGENT_ISO" "$STAGE"
elif command -v mkisofs >/dev/null 2>&1; then
  mkisofs -quiet -J -o "$AGENT_ISO" "$STAGE"
else
  echo "Instale genisoimage: sudo dnf install genisoimage" >&2
  exit 2
fi
echo "OK: $AGENT_ISO"

echo "== 3/4 Dependências KVM / quickemu =="
MISS=()
for pkg in qemu-system-x86 qemu-img wimlib-utils cabextract genisoimage; do
  if ! rpm -q "$pkg" >/dev/null 2>&1; then
    MISS+=("$pkg")
  fi
done
if ! rpm -q virtio-win >/dev/null 2>&1; then
  MISS+=("virtio-win")
fi
if ! command -v quickemu >/dev/null 2>&1; then
  echo "quickemu em tools/smoke/windows-vm/bin"
fi
if ((${#MISS[@]} > 0)); then
  echo ""
  echo "FALTAM pacotes (rode UMA VEZ com sudo):" >&2
  echo "  sudo dnf install -y qemu-kvm qemu-system-x86 qemu-img wimlib-utils cabextract virtio-win spice-gtk-tools genisoimage tigervnc" >&2
  echo "  (grupo @virtualization se libvirt quiser depois)" >&2
  exit 2
fi

CONF="$ROOT/.vm/windows-10/windows-10.conf"
if [[ ! -f "$CONF" ]]; then
  echo "== 4/4 Criar VM Windows 10 (download ~5–6 GB na primeira vez) =="
  mkdir -p "$ROOT/.vm"
  cd "$ROOT/.vm"
  echo "Baixando catálogo/ISO via quickget…"
  quickget windows 10
  cd "$ROOT"
fi

if [[ ! -f "$CONF" ]]; then
  CONF="$(find "$ROOT/.vm" -name 'windows-10.conf' 2>/dev/null | head -1)"
fi
if [[ -z "$CONF" || ! -f "$CONF" ]]; then
  echo "windows-10.conf não encontrado. Coloque o ISO manualmente se quickget falhou:" >&2
  echo "  https://www.microsoft.com/software-download/windows10ISO" >&2
  exit 1
fi

echo "== 4/4 Subir VM (instale o Windows na 1ª vez; depois só duplo clique no .exe) =="
echo "ISO do agente: $AGENT_ISO → monte no Windows e execute R3PrintAgent.exe"
echo "Conf: $CONF"
exec quickemu --vm "$CONF" --display spice