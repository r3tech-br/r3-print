# Bugs descobertos durante a tarefa

## Gatilho

- Correção, implementação, reformulação ou diagnóstico em andamento.
- Investigação (logs Docker, SQLite, grep, leitura de código, smoke local) que
  revela falha de comportamento **além** do sintoma pedido pelo proprietário.
- Qualquer agente principal ou subagente no meio do fluxo.

## Atribuição

| Situação | O agente faz |
| --- | --- |
| Bug **relacionado** ao trabalho atual | Corrige no mesmo esforço, com a mesma linha de prova |
| Bug **não relacionado** | **Não** ignora: relata no retorno com evidência mínima |
| Bug grande fora do escopo | Relata; não pivota a tarefa sem OK do proprietário |

## O que é "relacionado"

Trate como relacionado quando **qualquer** condição abaixo valer:

1. Mesmo **arquivo, função, service ou tela** já aberto no diff ou na
   investigação desta tarefa.
2. Mesmo **fluxo HTTP** que o smoke ou o diagnóstico já exercitam.
3. **Causa raiz compartilhada** com o problema original.
4. A correção **caberia** na prova já planejada, sem nova demanda nem módulo
   distante.

Dúvida limítrofe: corrigir só se o custo for pequeno e a prova atual cobrir;
caso contrário, **relatar** e seguir o escopo pedido.

## Procedimento

1. **Ao detectar** o segundo problema, classificar: relacionado ou não.
2. **Relacionado** — incluir no patch, validar com o mesmo critério de prova da
   tarefa; mencionar no retorno o que era e o que foi corrigido.
3. **Não relacionado** — **não** fechar a resposta sem relatar. Incluir seção
   **Bugs encontrados (fora do escopo)** com:
   - sintoma em uma linha;
   - onde (arquivo, rota, tabela ou comando);
   - evidência curta (trecho de log, HTTP ou linha de código);
   - sugestão opcional: demanda separada, não compromisso de correção neste turno.
4. **Proibido** — ignorar silenciosamente; misturar correção não relacionada no
   diff sem o proprietário ter pedido ou aceitado o escopo.

## Alterar este protocolo

Texto: este arquivo. Índice: `docs/agents/protocols/README.md`.
Ponteiro: `AGENTS.md` e `.cursor/rules/protocolo-bugs-descobertos.mdc`.
