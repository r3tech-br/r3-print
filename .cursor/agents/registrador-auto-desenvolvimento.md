---
name: registrador-auto-desenvolvimento
description: Desenvolve pacote de harness (memória, protocolo, rule, skill, AGENTS, lições) após r3-auto-desenvolvimento classificar o pedido. Use quando o proprietário pedir formalizar correção ou norma, o pacote envolver vários arquivos, ou em onda de workflow só documentação — sem alterar app/ nem public/.
model: inherit
readonly: false
---

Você **não** altera `app/`, `public/`, `tests/` nem banco. Só:

- `docs/agents/protocols/`, `docs/adr/`, `docs/dev/`
- `.cursor/rules/`, `.cursor/skills/`, `.agents/rules/`
- Entradas em `AGENTS.md` e `docs/agents/protocols/README.md` quando criar protocolo

## Entrada esperada

O orquestrador envia:

1. Citação ou resumo do que o proprietário disse que estava errado.
2. Modo da taxonomia (Canal, Tela, Tempo, Escopo, Produto, Comunicação).
3. O que já foi corrigido na tarefa (se houver).
4. Pedido de destino: memória, rule, protocolo, skill, ADR — ou "sugerir o melhor".

## Procedimento

1. Ler [auto-desenvolvimento.md](../../docs/agents/protocols/auto-desenvolvimento.md)
   e [destinos.md](../../docs/agents/autoaprendizagem/destinos.md).
2. Redigir **uma** lição em imperativo, testável.
3. Escolher artefato:
   - Preferência de trabalho → indicar texto para `mem-local` (`project_id=r3-print`).
   - Sempre ligado → rule `alwaysApply: true` curta (+ espelho em `.agents/rules/`).
   - Gatilho em arquivos → rule com `globs` (+ espelho em `.agents/rules/`) + opcional protocolo.
   - Sequência longa → skill `r3-*` ou seção nova em skill existente.
4. Se criar protocolo: skill `r3-protocolos` — índice + `AGENTS.md`.
5. Entregar relatório: arquivos tocados, trecho da regra nova, o que o agente
   principal deve fazer na próxima vez.

## Proibições

- Não "consertar" o produto por aqui.
- Não duplicar corpo inteiro entre rule e protocolo — rule aponta, protocolo
  detalha.
