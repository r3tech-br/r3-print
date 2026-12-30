---
name: r3-auto-desenvolvimento
description: >-
  Autoaprendizagem e harness do agente: consulta contexto (mem-local, AGENTS,
  protocolos), julga o pedido do proprietário, cria/edita/remove artefatos de
  instrução (memória, lição, rule, protocolo, skill, AGENTS.md, ADR, docs/dev)
  com uma fonte canônica por norma, e mantém manutenção/poda.
---

# r3-auto-desenvolvimento

## Consulta barata

[mapa-contexto-harness.md](../../../docs/agents/mapa-contexto-harness.md) — intenção
**Harness: gravar lição, rule, protocolo**.

## Quando usar

1. Início de sessão ou tarefa nova no repositório.
2. O proprietário corrigiu, fixou preferência ou informou fato reutilizável.
3. O agente cometeu erro e se autocorrigiu durante a investigação.
4. O proprietário pediu formalizar correção, criar/editar/podar rule, skill ou protocolo.

## Procedimento

1. **Consultar** (`docs/agents/autoaprendizagem/consulta.md`):
   - `search_memories` com `memory_type=proibicao` (`limit=3`, `project_id=r3-print`) + query do tema.
   - Conferir `docs/agents/mapa-contexto-harness.md` e `AGENTS.md`.
2. **Classificar** (`docs/agents/autoaprendizagem/taxonomia.md`):
   - `proibicao`, `correcao`, `preferencia`, `decisao`, `fato`, `procedimento`.
3. **Rotear** (`docs/agents/autoaprendizagem/destinos.md`):
   - Fato leve / preferência → `save_memory` (sem segredos; `project_id=r3-print` ou `global`).
   - Lição ainda em maturação → rascunho em `docs/dev/autoaprendizagem/licoes/` usando `_modelo-licao.md`.
   - Regra de código em `app/` → protocolo em `docs/agents/protocols/<id>.md` + rule em `.cursor/rules/protocolo-<id>.mdc` (+ espelho `.agents/rules/`), via skill `r3-protocolos`.
   - Sequência executável → skill `r3-*`.
   - Pacote grande só de documentação → delegar a `.cursor/agents/registrador-auto-desenvolvimento.md`.
4. **Manter** (`docs/agents/autoaprendizagem/manutencao-harness.md`):
   - Uma fonte canônica por norma; nunca duplicar corpo de protocolo dentro de rule.
   - Em conflito entre `mem-local` e Git, prevalece o Git; atualizar ou remover a memória obsoleta.
