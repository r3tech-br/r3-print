# Smoke no seu PC (Linux)

## Windows real aqui (recomendado — não use Wine para o `.exe`)

KVM + Podman baixa e instala Windows; você testa o **mesmo `R3PrintAgent.exe` do CI** no navegador:

```bash
./tools/smoke/windows-vm-prova.sh
```

Abra **http://127.0.0.1:8006** → desktop Windows → execute `R3PrintAgent.exe` em `/shared`.

Downloads (1ª vez): imagem Podman ~230 MB + Windows dentro do VM ~5 GB (automático no container).

Wine **não** serve para UI `walk` (panic). Esta VM é a prova local do `.exe`.

## Build idêntico ao GitHub Actions

```bash
./tools/smoke/ci-build-windows.sh
```

Saída: `artifacts/ci-parity/R3PrintAgent-csharp-2.0.exe` (`ci-build-csharp.sh` / mesmo `dotnet publish` do CI).

## Obrigatório antes de mandar exe (abertura)

```bash
./tools/smoke/verify-abre.sh
```

`go test` (caso `EnumPrinters` needed=0) + build CI + **12s** com Proton do Heronite, falha se `index out of range` / panic.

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