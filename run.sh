#!/usr/bin/env bash
# Desenvolvimento Linux: compila (opcional), sobe UI web + worker do agente.
set -euo pipefail

ROOT="$(cd "$(dirname "$0")" && pwd)"
BIN="$ROOT/dist/r3printagent"
BUILD=1
DRY_RUN=1

usage() {
	cat <<'EOF'
Uso: ./run.sh [opções]

Sobe o R3 Print Agent em modo desenvolvimento (Linux):
  - UI:    http://127.0.0.1:8769  (R3_PRINT_UI_ADDR para mudar)
  - Fila:  worker real contra o Gestão (pareamento na UI)
  - Print: simulado por padrão (R3_PRINT_DRY_RUN=1)

Opções:
  -n, --no-build     Usa dist/r3printagent sem recompilar
  -r, --real-print   Envia para o CUPS (lp) em vez de dry-run
  -h, --help         Mostra esta ajuda

Exemplos:
  ./run.sh
  ./run.sh -n
  ./run.sh --real-print
  R3_PRINT_UI_ADDR=127.0.0.1:8770 ./run.sh -n
EOF
}

while [[ $# -gt 0 ]]; do
	case "$1" in
		-h | --help)
			usage
			exit 0
			;;
		-n | --no-build)
			BUILD=0
			shift
			;;
		-r | --real-print)
			DRY_RUN=0
			shift
			;;
		--)
			shift
			break
			;;
		*)
			echo "Opção desconhecida: $1" >&2
			usage >&2
			exit 1
			;;
	esac
done

if [[ "$(uname -s)" != "Linux" ]]; then
	echo "run.sh é para desenvolvimento no Linux (UI web em !windows)." >&2
	echo "No Windows: .\\build.ps1 e execute .\\dist\\R3PrintAgent.exe" >&2
	exit 1
fi

if [[ "$BUILD" -eq 1 ]]; then
	"$ROOT/build.sh" linux "$BIN"
elif [[ ! -f "$BIN" ]]; then
	echo "Binário ausente: $BIN (rode ./run.sh sem --no-build)" >&2
	exit 1
fi

if [[ "$DRY_RUN" -eq 1 ]]; then
	export R3_PRINT_DRY_RUN=1
else
	unset R3_PRINT_DRY_RUN
fi

ADDR="${R3_PRINT_UI_ADDR:-127.0.0.1:8769}"
echo "→ UI:     http://${ADDR}/"
echo "→ Gestão: informe a URL na UI (HML local costuma ser http://127.0.0.1:8088)"
if [[ "$DRY_RUN" -eq 1 ]]; then
	echo "→ Print:  DRY-RUN (não chama o spooler). Use --real-print para CUPS."
else
	echo "→ Print:  CUPS (lp)"
fi
echo

exec "$BIN" "$@"