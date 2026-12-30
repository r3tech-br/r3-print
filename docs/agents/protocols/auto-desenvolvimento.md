# Auto-desenvolvimento (conduta do agente)

## Gatilho

- Início de sessão ou tarefa nova no repositório.
- Proprietário corrige, discorda ou fixa preferência ou procedimento.
- Proprietário informa fato reutilizável (ambiente, convenção, nome, canal).
- Agente comete erro, investiga e autocorrige (incluindo campo ou rota errados).
- Fim de tarefa com lição ainda não gravada.
- Pedido explícito de formalizar correção ou promover lição.

Não substitui protocolos de **código** em `app/` — complementa.

## Atribuição

| Artefato | Papel |
| --- | --- |
| Mapa | [mapa-contexto-harness.md](../mapa-contexto-harness.md) — roteiro por intenção |
| Hub | `docs/agents/autoaprendizagem/` — consulta, taxonomia, destinos, promoção |
| Skill | `.cursor/skills/r3-auto-desenvolvimento/` — julgar pedido, captura, roteamento e desenvolvimento de artefatos do harness |
| Rule | `.cursor/rules/autoaprendizagem.mdc` — gatilhos sempre ativos |
| Memória | MCP `mem-local` — recall entre sessões (`project_id=r3-print`) |
| Rascunho | `docs/dev/autoaprendizagem/licoes/` — episódios antes da promoção |
| Subagente | `.cursor/agents/registrador-auto-desenvolvimento.md` — promoção pesada |
| Economia de contexto | [economia-contexto.md](economia-contexto.md) — chat longo, harness pesado |

## Hierarquia

1. **Texto versionado no Git** (`AGENTS.md`, protocolos, rules, skills, docs) —
   fonte de verdade para normas do repositório.
2. **mem-local** — índice semântico e preferências (`scope=global` ou `scope=project` com `project_id=r3-print`).
3. **`licoes/`** — buffer: não é norma até passar por [promocao.md](../autoaprendizagem/promocao.md).

Em conflito entre memória e arquivo versionado, **o Git prevalece**; atualizar
ou apagar memória obsoleta.

## Procedimento resumido

1. **Consultar** — [consulta.md](../autoaprendizagem/consulta.md).
2. **Trabalhar** — skills da tarefa (`r3-desenvolver`, etc.).
3. **Detectar gatilho** — [taxonomia.md](../autoaprendizagem/taxonomia.md).
4. **Registrar** — `save_memory` com `memory_type` adequado; se lição grande,
   rascunho com [_modelo-licao.md](../../dev/autoaprendizagem/_modelo-licao.md).
5. **Promover se cumprir critério** — [destinos.md](../autoaprendizagem/destinos.md)
   e [promocao.md](../autoaprendizagem/promocao.md).
6. **Fim de sessão** — se houve fato durável sem gravação, uma chamada
   `save_memory` ou nota em `licoes/`.

## Alterar este protocolo

Texto: este arquivo. Hub detalhado: `docs/agents/autoaprendizagem/`. Índice:
seção "Protocolos de conduta" em `docs/agents/protocols/README.md`. Ponteiro:
`AGENTS.md` e `.cursor/rules/autoaprendizagem.mdc`.
