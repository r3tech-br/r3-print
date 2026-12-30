# Protocolos

Roteiro: [mapa-contexto-harness.md](../mapa-contexto-harness.md).

Antes de criar ou alterar arquivos em `public/`, abrir cada protocolo cujo
gatilho coincida.

## Código (site)

| id | Gatilho | Corpo | Rule |
| --- | --- | --- | --- |
| ui-responsiva | Tela, layout, CSS/JS em `public/` | [ui-responsiva.md](ui-responsiva.md) | `protocolo-ui-responsiva.mdc` |

Protocolos herdados do template CI4 (`estrutura-hierarquia`, `mensagens-erro`,
`testes-unitarios`) **não se aplicam** — este repo não tem `app/` MVC. Não usar
como checklist.

## Conduta (agente)

| id | Gatilho | Corpo | Rule | Skill |
| --- | --- | --- | --- | --- |
| contexto-operacional | Início de sessão / subagente | [contexto-operacional-agentes.md](contexto-operacional-agentes.md) | `protocolo-contexto-operacional-agentes.mdc` | — |
| auto-desenvolvimento | Lições, memória, harness | [auto-desenvolvimento.md](auto-desenvolvimento.md) | `autoaprendizagem.mdc` | `r3-auto-desenvolvimento` |
| prova-local | Mudança comportamental em `public/` | [prova-local.md](prova-local.md) | `protocolo-prova-local.mdc` | `r3-validar` |
| economia-contexto | Chat longo, workflow | [economia-contexto.md](economia-contexto.md) | `protocolo-economia-contexto.mdc` | `r3-multi-agentes` |
| bugs-descobertos | Bug fora do escopo na investigação | [bugs-descobertos.md](bugs-descobertos.md) | `protocolo-bugs-descobertos.mdc` | `r3-diagnosticar` |
| registro-trabalho | Tarefa não trivial em `public/` | [registro-trabalho-agente.md](registro-trabalho-agente.md) | `protocolo-registro-trabalho.mdc` | `r3-registro-trabalho` |
| release agente | Tag / GitHub Release (pedido explícito) | [deploy-release.mdc](../../../.cursor/rules/deploy-release.mdc) | `deploy-release.mdc` | `r3-release` |

Criar protocolo novo: skill `r3-protocolos`. Modelo: [_modelo.md](_modelo.md).