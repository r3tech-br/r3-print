# R3 Print — agente Windows de impressão

Cliente desktop Windows (**C# WinForms**, `legacy/`) que imprime jobs enfileirados pelo **R3 Gestão Nouveau** (FOOD e PDV Online). Não há servidor próprio: o binário consome a API `r3-print-agent-api` do Gestão. Código **Go** (`cmd/r3printagent`) permanece para dev Linux/dry-run.

| Peça | Onde |
| --- | --- |
| Fonte Windows (release) | `legacy/R3PrintAgent.cs`, `R3PrintAgent.csproj` |
| Fonte Go (dev) | `cmd/r3printagent`, `internal/*` |
| Build release | CI `dotnet publish` → `R3PrintAgent.exe`; local `tools/build-windows-csharp.ps1` |
| Build Go | `build.ps1` / `build.sh` → `r3printagent` / cross-compile legado |
| Branding compile-time | `assets/r3tech_logo_white.png`, `assets/favicon.ico` |
| Contrato HTTP | `docs/contracts/gestao-print-agent-api.md` |
| Releases | GitHub `r3tech-br/r3-print`, tags `v*` |
| Repositório Gestão (API + fila) | `/run/media/luan/Trabalho/r3-gestao-nouveau` |

Checkout neste PC: `/run/media/luan/Trabalho/r3-print`.

## Princípios

- Regras de fila, pareamento, PDV e FOOD ficam no **Gestão** (`R3PrintAgentService`, migrations). Aqui só cliente, spooler e ACK local.
- Mudança de rota, payload ou auth da API exige ler o Gestão (`app/Controllers/Api/PrintAgent.php`, rotas `r3-print-agent-api`) e atualizar `docs/contracts/gestao-print-agent-api.md` neste repo.
- Distribuição: **GitHub Releases** — o Gestão aponta o download para `releases/latest/download/R3PrintAgent.exe`; não versionar `.exe` em `main` (CI anexa na release).
- Publicar tag/release só com solicitação explícita do proprietário (`deploy-release.mdc`).

## Mapa do ecossistema

| Projeto | Quando consultar |
| --- | --- |
| **R3 Gestão Nouveau** | API print-agent, admin UI, modelos `r3_print_*`, requisitos de versão mínima do agente |
| **R3 PDV Offline** | Harness de release Windows (workflow tags `v*`), convenções de changelog em `Desenvolvimento/ATUALIZACOES/` |
| **R3 Demandas** | Demanda citada na tarefa |

Integração resumida: [docs/agents/integracao-gestao.md](docs/agents/integracao-gestao.md).

## Ambientes

| Alvo | Uso |
| --- | --- |
| **Build local** | `tools/build-windows-csharp.ps1` ou `tools/smoke/ci-build-csharp.sh`; Go: `build.sh linux` |
| **Build CI** | `build-release.yml` — `windows-latest` (C# exe) + Linux (`r3printagent`) |
| **Gestão HML** | `http://127.0.0.1:8088` — pareamento e fila (prova de integração quando o diff tocar protocolo HTTP) |
| **Agente Linux (dev)** | `./build.sh linux` → `R3_PRINT_DRY_RUN=1 ./dist/r3printagent` → UI `http://127.0.0.1:8769` |
| **Gestão PROD** | `https://gestao.r3tech.app.br` — só leitura/diagnóstico quando a tarefa pedir; alterações no ERP seguem o `AGENTS.md` do Gestão |

Arquivos privados, fora do Git: `AGENTS.LUAN.md` (se tokens forem necessários para prova API), credenciais de login HML.

## Versão

Esquema **semver `A.B.C`**: Windows segue `<Version>` em `legacy/R3PrintAgent.csproj`; harness Go usa `internal/version/version.go` (hoje **2.0.0**).

| Item | Valor |
| --- | --- |
| Tag Git | `v2.0.0` |
| Artefato release | `R3PrintAgent.exe` (C# net48) |
| Changelog | `Desenvolvimento/ATUALIZACOES/2.0.0.md` |
| Última publicada (referência) | **2.0.0** |

Próximo patch: incrementar **C**; release menor/média: **B** ou **A** conforme escopo — ver `deploy-release.mdc`.

## Fluxo de trabalho do agente

1. Pré-voo: [contexto-operacional-agentes.md](docs/agents/protocols/contexto-operacional-agentes.md) + mem-local `project_id=r3-print`.
2. Código: skill `r3-desenvolver` → protocolos em [protocols/README.md](docs/agents/protocols/README.md).
3. Fechar: `r3-prova-build-profunda` → `r3-validar` (build CI ou `build.ps1` + smoke HTTP na HML quando couber).
4. Tarefa não trivial no agente Go / workflow: `tools/registro-trabalho/r3-trabalho abrir` antes do patch.

Roteiro: [mapa-contexto-harness.md](docs/agents/mapa-contexto-harness.md).

## Referências por tarefa

| Situação | Abrir |
| --- | --- |
| Mapa do harness | [mapa-contexto-harness.md](docs/agents/mapa-contexto-harness.md) |
| Implementar / corrigir | skill `r3-desenvolver` |
| Contrato API Gestão | [gestao-print-agent-api.md](docs/contracts/gestao-print-agent-api.md) |
| Release / tag | skill `r3-release`, `./tools/release/r3-release`, `deploy-release.mdc` |
| Prova build + integração | [prova-build.md](docs/agents/protocols/prova-build.md), skills `r3-prova-build-profunda`, `r3-validar` |
| Memória persistente | skill `mem-local`, [mem-local.md](docs/agents/mem-local.md) |
| Registro de trabalho | [registro-trabalho-agente.md](docs/agents/protocols/registro-trabalho-agente.md) |

Skills: `.cursor/skills/r3-*`. Rules: `.cursor/rules/`.