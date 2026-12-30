---
name: r3-protocolos
description: Aplica ou cria protocolos de código do R3 Print. Use when criar, editar ou registrar um protocolo em docs/agents/protocols, ou when a tarefa cria, move, renomeia ou reorganiza controller, service, model, view, helper ou library — inclusive README do módulo (_modelo-readme-modulo.md).
---

# r3-protocolos

## Consulta barata

[mapa-contexto-harness.md](../../../docs/agents/mapa-contexto-harness.md) — intenção
**Criar ou alterar protocolo**.

## Criar um protocolo

1. Escolher o `id` em minúsculas e hífens (sem colidir com `docs/agents/protocols/README.md`).
2. Copiar `docs/agents/protocols/_modelo.md` para `docs/agents/protocols/<id>.md` e preencher Gatilho, Atribuição, Relação e Hierarquia.
3. Incluir linha no índice de `docs/agents/protocols/README.md`.
4. Incluir linha em "Referências por tarefa" no `AGENTS.md`.
5. Criar `.cursor/rules/protocolo-<id>.mdc` (`alwaysApply: false` + `globs` ou `alwaysApply: true` se conduta transversal) apontando para o corpo, sem duplicar o corpo.
6. Criar o espelho Antigravity em `.agents/rules/protocolo-<id>.md` referenciando `` @[protocolo-<id>](../../.cursor/rules/protocolo-<id>.mdc) ``.
7. Criar skill `.cursor/skills/r3-<id>/SKILL.md` apenas se for uma sequência executável de passos.
