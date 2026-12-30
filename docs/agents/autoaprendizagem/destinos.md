# Destinos (roteamento de lições)

Roteiro por intenção (consulta barata antes de promover): [mapa-contexto-harness.md](../mapa-contexto-harness.md).
Ordem de consulta no início da sessão: [consulta.md](consulta.md).

Uma lição pode existir em mais de um lugar **só** se os papéis forem diferentes:
memória para recall rápido; arquivo versionado para norma do repositório.

## Árvore de decisão

```text
Lição estável e testável?
  NÃO → só mem-local (ou nada, se passageira)
  SIM → é regra de código em app/?
          SIM → protocolo + rule com globs (+ código se for implementação)
        é preferência/procedimento do agente em qualquer tarefa?
          SIM → mem-local scope global ou project; rule curta se alwaysApply
        é sequência longa de passos?
          SIM → skill r3-* ou seção em skill existente
        é decisão com motivo e consequência arquitetural?
          SIM → docs/adr/
        é como o módulo funciona após mudança?
          SIM → docs/dev/<módulo>/
        ainda em maturação?
          SIM → docs/dev/autoaprendizagem/licoes/ até promoção
```

## Tabela de destinos

| Destino | Quando | Quem escreve |
| --- | --- | --- |
| `mem-local` | Recall semântico; preferência; correção de procedimento; proibição | Agente principal na hora do evento |
| `docs/dev/autoaprendizagem/licoes/` | Rascunho datado; autocorreção ainda não validada pelo proprietário | Agente principal |
| `docs/dev/autoaprendizagem/pesquisas/` | Sessão de pesquisa com tópicos e chunks; **não** substituir `docs/info/` | Agente principal; skill `r3-pesquisar` |
| mem-local `harness_ponte` | Intenção → primeiro arquivo (consulta barata) | `upsert_collection_entry` ao alterar [mapa-contexto-harness.md](../mapa-contexto-harness.md) |
| `.cursor/rules/*.mdc` (+ `.agents/rules/*.md`) | Gatilho frequente; texto curto; aponta para corpo se longo | Registrador ou agente após critério em [promocao.md](promocao.md) |
| `docs/agents/protocols/<id>.md` | Norma de implementação ligada a arquivos em `app/` ou conduta formal | Skill `r3-protocolos` |
| `.cursor/skills/r3-*/SKILL.md` | Procedimento com vários passos | Registrador ou skill existente |
| `AGENTS.md` | Ponteiro na tabela "Referências por tarefa" | Junto com protocolo ou hub novo |
| `docs/adr/` | Decisão irreversível ou cara de mudar | Com motivo e consequência |
| `docs/dev/<módulo>/` | Comportamento do produto documentado | Regra `docs-info-dev` |

## Duplicação proibida

- Rule **não** repete o corpo inteiro do protocolo — só gatilho e link.
- Memória **não** copia parágrafo longo de `docs/dev/` — memória aponta e resume.
- Se `save_memory` retornar `duplicate_detected`, usar `update_memory` ou `resolve_conflict`.

## Subagente registrador

Usar `.cursor/agents/registrador-auto-desenvolvimento.md` quando:

- o proprietário pedir formalizar correção;
- workflow tiver onda só de documentação;
- a promoção envolver protocolo novo + índice + `AGENTS.md` em um pacote.
