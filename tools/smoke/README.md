# Smoke local (Linux) + Windows real no CI

## Build idêntico ao GitHub Actions

```bash
./tools/smoke/ci-build-windows.sh
```

Saída: `artifacts/ci-parity/R3PrintAgent.exe` (mesmo `rsrc` + `go build` do `build-release.yml`).

## Prova completa nesta máquina

```bash
./tools/smoke/local-prova.sh
```

1. Build CI-parity  
2. `go test ./...`  
3. Wine **somente se** já existir prefix pronto (não trava).

## Wine — sem travar em “configurando prefix”

O smoke **nunca** roda `wineboot` nem cria prefix. Isso evita o `rundll32`/wine.inf infinito.

| Script | Uso |
| --- | --- |
| `wine-prefix-once.sh` | **Uma vez**, manual, se não houver prefix |
| `wine-agent-smoke.sh` | Teste rápido (10s) com prefix existente |
| `wine-kill.sh` | Mata wineserver/processos presos |

Prefix padrão: `~/.cache/r3-print/wine64` (ou `R3_PRINT_WINEPREFIX`, ou `~/.wine` se já existir).

## Prova definitiva (Windows real)

Workflow **`Smoke Windows startup`** (`smoke-windows.yml`): `windows-latest`, mesmo build do release, `Start-Process` + processo vivo 8s.