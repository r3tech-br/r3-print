# Contexto operacional obrigatório dos agentes

## Gatilho

Todo agente ou subagente que inicia trabalho neste repositório.

## Antes do primeiro comando

1. Confirmar MCP `mem-local` acessível (`mem-local status` / `on`).
2. `search_memories` com `project_id=r3-print` (proibições + tema).
3. Ler `AGENTS.md` e a linha correspondente em [mapa-contexto-harness.md](../mapa-contexto-harness.md).
4. Se a tarefa citar onboarding ou ERP: abrir [integracao-gestao.md](../integracao-gestao.md).

Sem mem-local operacional: parar e pedir `mem-local on` — não inventar recall.

Limites de VPS, deploy e segredos permanecem nos rules `vps-access-confirmation` e
`deploy-via-git-only`.

## Rule

`.cursor/rules/protocolo-contexto-operacional-agentes.mdc`