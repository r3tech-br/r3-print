# Consulta de contexto (anti-achismo)

Consultar os sistemas de informação **antes de decidir**, não como ritual vazio.
No **início de cada sessão ou tarefa nova**, executar o núcleo abaixo; durante o
trabalho, repetir consultas pontuais quando o gatilho aparecer.

## Núcleo obrigatório (início)

Ordem sugerida — parar assim que houver contexto suficiente para o passo atual.

1. **`mem-local`:** duas passadas rápidas — (a) `search_memories` com
   `memory_type=proibicao`, `limit=3`; (b) query do pedido (`search_memories` ou
   `search_multiple_memories`). Opcional: `query_collection` `harness_ponte`
   (**sempre** `project_id=r3-print`). Detalhe: [mem-local.md](../mem-local.md).
2. **Mapa harness:** uma linha em
   [mapa-contexto-harness.md](../mapa-contexto-harness.md) — depois só o corpo
   indicado.
3. **`AGENTS.md`:** princípios no topo, arquitetura e regras de segurança.
4. **Protocolos de código:** `docs/agents/protocols/README.md` — abrir cada
   protocolo cujo gatilho coincida com arquivos da tarefa.
5. **Conduta:** [auto-desenvolvimento.md](../protocols/auto-desenvolvimento.md)
   se houver sinais de correção do proprietário ou repetição de erro conhecido.

## Consultas por situação

| Situação | Abrir |
| --- | --- |
| Arquitetura e contexto companion | `docs/01-companion-context.md`, `docs/02-architecture.md`, `docs/03-domain-model.md` |
| API REST / API Pessoal | `docs/08-api.md`, `docs/08-api-pessoal.md` |
| Sintoma / bug | skill `r3-diagnosticar` |
| Implementação recente de módulo | `docs/dev/<módulo>/` |
| Norma ou referência pesquisada | [docs/agents/docs-info.md](../docs-info.md) → `docs/info/<tema>/` |
| Workflow multi-agente | `docs/workflows/` |
| API de biblioteca incerta | rule `context7-libs.mdc` + Context7 |

## Durante a sessão

Voltar a `search_memories` quando:

- o proprietário contradizer o que o agente fez;
- surgir escolha entre duas abordagens no mesmo módulo;
- o agente perceber que está repetindo tentativa falha.

Não consultar de novo o mesmo documento sem mudança de escopo.
