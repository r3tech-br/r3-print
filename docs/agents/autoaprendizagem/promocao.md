# Promoção (rascunho → norma versionada)

## Critérios para promover

Promover de `licoes/` ou memória solta para rule/protocolo/skill quando **todas**
valerem:

1. **Recorrência:** o mesmo erro ou dúvida apareceu em duas sessões, ou o
   proprietário pediu que “valha daqui pra frente”.
2. **Testável:** dá para verificar obediência no diff ou no relatório da tarefa.
3. **Escopo claro:** módulo, canal ou gatilho de arquivo definido.
4. **Não redundante:** não repete texto já em protocolo ou rule ativa.

Autocorreção do agente: promover para memória no mínimo; subir para rule só se
o padrão for genérico (ex.: “sempre validar colunas antes de SQL”).

## Passos de promoção

1. Redigir lição final em imperativo (uma página no máximo).
2. Escolher destino com [destinos.md](destinos.md).
3. Aplicar:
   - memória: `update_memory` se já existir id;
   - rule/protocolo: skill `r3-protocolos` ou editar rule existente;
   - skill: editar `SKILL.md` relevante ou criar `r3-*` se justificar.
4. No rascunho em `licoes/`, mover para subpasta `promovidas/` ou apagar com
   nota no commit (se o proprietário pedir commit).
5. Relatar ao proprietário: arquivo tocado, trecho da norma nova, como o
   agente deve agir na próxima vez.

## Revisão e poda

Procedimento completo: [manutencao-harness.md](manutencao-harness.md). A skill
`r3-auto-desenvolvimento` pode **remover** artefatos redundantes, fracos ou
substituídos no mesmo turno em que promove ou formaliza norma nova.

- Mensal ou quando `review_stale_memories` apontar lixo: revisar memórias
  contraditórias com o repositório (`delete_memory` / `update_memory`).
- Duplicata rule ↔ protocolo ↔ skill: fundir no canônico e apagar o espelho.
- Protocolo ou rule que nunca mais se aplica: deprecar no corpo (opcional) e
  remover do índice ativo; atualizar `AGENTS.md` e referências — não apagar
  silenciosamente.
- Rule `alwaysApply` que só repete consulta ou preferência leve: descer para
  memória ou enxugar para link.

## Gargalos evitados

| Gargalo | Mitigação |
| --- | --- |
| Memória semântica não recupera nome exato | Tags + `upsert_collection_entry` para índices pequenos; para tabelas/colunas, `docs/dev/` |
| Explosão de rules `alwaysApply` | Preferir `mem-local` + consulta; rule curta só para hábito crítico |
| Lição presa só no chat | Obrigar rascunho em `licoes/` ou `save_memory` antes de fechar tarefa |
| Protocolo de código misturado com conduta | Conduta em `auto-desenvolvimento.md`; código nos protocolos com globs |
| Agente não consulta no meio da tarefa | Gatilhos em `autoaprendizagem.mdc` e skill `r3-auto-desenvolvimento` |