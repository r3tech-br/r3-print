# Mapa de contexto do harness (entrada única)

Índice para achar protocolo/skill em um salto. Corpo completo só quando o gatilho
pedir. `project_id` mem-local: **r3-print**.

## Núcleo no início da sessão

| Passo | Onde |
| --- | --- |
| 1 | `search_memories` proibição + tema (`project_id=r3-print`) |
| 2 | Este mapa → uma linha abaixo |
| 3 | `AGENTS.md` se ambiente ou integração Gestão |
| 4 | Corpo do protocolo ou skill |

Detalhe: [autoaprendizagem/consulta.md](autoaprendizagem/consulta.md).

## Por intenção

| Intenção | Abrir primeiro | Corpo |
| --- | --- | --- |
| Código: corrigir / implementar | skill `r3-desenvolver` | [protocols/README.md](protocols/README.md) |
| C# / build Windows | `build.ps1`, workflow release | [prova-build.md](protocols/prova-build.md) |
| Sintoma, reproduzir | skill `r3-diagnosticar` | [integracao-gestao.md](integracao-gestao.md) |
| Fechar diff / prova | `r3-prova-build-profunda` → `r3-validar` | [prova-build.md](protocols/prova-build.md) |
| Tag / GitHub Release | skill `r3-release` | `deploy-release.mdc`, `./tools/release/r3-release` |
| API ↔ Gestão | [integracao-gestao.md](integracao-gestao.md) | [gestao-print-agent-api.md](../contracts/gestao-print-agent-api.md) |
| Harness: memória, protocolo | `r3-auto-desenvolvimento` | [autoaprendizagem/](autoaprendizagem/README.md) |
| Workflow multi-agente | `r3-multi-agentes` | [workflows/README.md](../workflows/README.md) |
| Registro de trabalho | `r3-registro-trabalho` | [registro-trabalho-agente.md](protocols/registro-trabalho-agente.md) |
| VPS escrita / SSH | `vps-access-confirmation.mdc` | `AGENTS.md` |
| HML Gestão `8088` (smoke API) | Gestão [local-runtime.md](/run/media/luan/Trabalho/r3-gestao-nouveau/docs/agents/local-runtime.md) | pareamento / jobs |
| Chat longo / tokens | [economia-contexto.md](protocols/economia-contexto.md) | — |

## Índices

| O quê | Caminho |
| --- | --- |
| Protocolos | [protocols/README.md](protocols/README.md) |
| Skills | `.cursor/skills/r3-*/SKILL.md` |
| Rules | `.cursor/rules/*.mdc` |
| Subagentes | `.cursor/agents/*.md` |
| Lições | [licoes/README.md](../dev/autoaprendizagem/licoes/README.md) |