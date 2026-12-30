# R3 Print

Agente **Windows** do ecossistema R3 para impressão automática:

- Comandas **FOOD** (RAW / ESC-POS)
- Documentos do **PDV Online** (PDF térmico 58/80 mm e A4)

O ERP (**[r3-gestao-nouveau](https://github.com/r3tech-br/r3-gestao-nouveau)**) enfileira trabalhos; o agente pareia por código, consulta a fila e confirma após o spooler aceitar o job.

| Item | Valor |
| --- | --- |
| Repositório | `r3tech-br/r3-print` |
| Versão publicada | **1.3.1** (ver `R3PrintAgent.cs`) |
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

## Build local (Windows)

Requisitos: .NET Framework 4.x (`csc.exe`), Windows SDK 8.1 (`Windows.winmd` para PDF nativo).

```powershell
cd C:\caminho\r3-print
.\build.ps1
```

Saída padrão: `dist\R3PrintAgent.exe`. Use `-OutputPath` para outro caminho.

## Release (GitHub)

Publicação **somente** por tag `v*`:

1. Atualizar versão em `R3PrintAgent.cs` (`Assembly*Version` e constante `Version`).
2. Changelog em `Desenvolvimento/ATUALIZACOES/<versão>.md`.
3. Tag anotada `v1.3.1` → push → workflow **Build Windows Release** gera `R3PrintAgent.exe` na release.

Detalhe: rule `.cursor/rules/deploy-release.mdc` e `AGENTS.md`.

## Agente / harness

Abra este checkout como workspace Cursor. `AGENTS.md` e `docs/agents/mapa-contexto-harness.md` descrevem skills, mem-local (`project_id=r3-print`) e prova (build no CI ou `build.ps1` no Windows).