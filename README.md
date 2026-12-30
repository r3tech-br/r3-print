# R3 Print

Agente **Windows** do ecossistema R3 para impressão automática:

- Comandas **FOOD** (RAW / ESC-POS)
- Documentos do **PDV Online** (PDF térmico 58/80 mm e A4)

O ERP (**[r3-gestao-nouveau](https://github.com/r3tech-br/r3-gestao-nouveau)**) enfileira trabalhos; o agente pareia por código, consulta a fila e confirma após o spooler aceitar o job.

| Item | Valor |
| --- | --- |
| Repositório | `r3tech-br/r3-print` |
| Versão publicada | **2.0.0** (WinForms C# em `legacy/`; `internal/version/version.go` alinhado) |
| Download | [Última release](https://github.com/r3tech-br/r3-print/releases/latest/download/R3PrintAgent.exe) |
| Checkout neste PC | `/run/media/luan/Trabalho/r3-print` |

Documentação do agente para operação e pareamento: seções abaixo e `docs/contracts/gestao-print-agent-api.md`.

## Fluxo (operador)

1. No Gestão: **Configurações da empresa → Impressões → Central R3 Print Agent**.
2. Gere o código de pareamento (8 caracteres, 10 min, uso único).
3. Execute `R3PrintAgent.exe` no PC das impressoras.
4. Informe a URL do Gestão e o código.
5. No ERP, vincule impressoras e destinos; use **Testar impressão**.

Perfil local: `%LOCALAPPDATA%\R3Tech\PrintAgent\config.json` (token de 256 bits; no servidor só SHA-256).

## Build local

**Windows (release):** .NET SDK 8+, `legacy/R3PrintAgent.csproj`:

```powershell
.\tools\build-windows-csharp.ps1
```

Linux com SDK: `./tools/smoke/ci-build-csharp.sh`.

**Linux (teste local):** worker + UI web; impressão via CUPS ou simulação:

```bash
./build.sh linux
R3_PRINT_DRY_RUN=1 ./dist/r3printagent
# abra http://127.0.0.1:8769 — pareamento contra HML (ex.: http://127.0.0.1:8088)
```

Com CUPS e fila real, omita `R3_PRINT_DRY_RUN` para usar `lp`.

**Cross-compile Windows:**

```bash
./build.sh windows
```

Saída: `dist/r3printagent` (Linux) ou `dist/R3PrintAgent.exe` (Windows).

## Release (GitHub)

Publicação **somente** por tag `v*`:

1. Versão em `legacy/R3PrintAgent.csproj` e `internal/version/version.go`.
2. Changelog em `Desenvolvimento/ATUALIZACOES/<versão>.md`.
3. Tag `v*` → workflow **Build Release** publica `R3PrintAgent.exe` (C#), `r3printagent` e `SHA256SUMS.txt`.

Detalhe: `./tools/release/r3-release`, skill `r3-release`, `.cursor/rules/deploy-release.mdc` e `AGENTS.md`.

## Agente / harness

Abra este checkout como workspace Cursor. `AGENTS.md` e `docs/agents/mapa-contexto-harness.md` descrevem skills, mem-local (`project_id=r3-print`) e prova (build no CI ou `build.ps1` no Windows).