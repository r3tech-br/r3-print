---
name: r3-registro-trabalho
description: >-
  Abrir, atualizar e consultar registro do que agentes estão fazendo ou já
  fizeram (início, fim, status), via fichas Git e collection mem-local
  agent_trabalho. Use no início de tarefa não trivial, antes de refazer trabalho,
  ao pausar/concluir/cancelar, e em ondas de workflow.
---

# r3-registro-trabalho

Corpo: [registro-trabalho-agente.md](../../../docs/agents/protocols/registro-trabalho-agente.md)
(dia a dia) e [registro-trabalho.md](../../../docs/agents/autoaprendizagem/registro-trabalho.md)
(modelo de dados).

**Registro de trabalho ≠ lição ≠ commit.**

Papéis sem duplicação:

- **Ficha:** episódio operacional, status, branch e marcos.
- **Relatório/teste:** evidência técnica antes/depois e limitações da tarefa.
- **Lição/memória:** decisão ou procedimento reutilizável em sessões futuras.
- **Commit:** unidade versionada de integração, somente quando solicitado.

Não copie o relatório inteiro para a ficha ou a lição; cada registro aponta para
o outro quando necessário.

## Consulta barata

Linha **Trabalho já feito / em andamento** em
[mapa-contexto-harness.md](../../../docs/agents/mapa-contexto-harness.md) → este
skill. `query_collection` `agent_trabalho` (`modulo`, `status`) ou
`harness_ponte` `intencao=trabalho_agente` (`entry_key` `registro-trabalho`).

## 1. Consulta rápida (antes de abrir duplicata)

```bash
./tools/registro-trabalho/r3-trabalho listar --status em_andamento
```

Opcional: `query_collection` `agent_trabalho` se mem-local já estiver espelhado.

| Situação | Ação |
| --- | --- |
| Ficha compatível `em_andamento` / `pausado` | `retomar --id …` |
| Concluído e ainda válido | Informar; só refazer se o proprietário pedir |
| Nova abordagem | `superseded` na antiga (via `fechar`) + `abrir` |
| Nada compatível | `abrir` |

## 2. Abrir — só o agente informa título (+ módulo)

```bash
./tools/registro-trabalho/r3-trabalho abrir \
  --titulo "Verbo + objeto" \
  --modulo vendas
```

Automático: timestamp, id, branch, índice, `.ativo`, sync `agent_trabalho`.

## 3. Durante

Marcos relevantes apenas:

```bash
./tools/registro-trabalho/r3-trabalho marco --nota "…"
```

## 4. Encerrar

```bash
./tools/registro-trabalho/r3-trabalho encerrar --resumo "…"
```

Default: `status=concluido`, `validacao=ok`, `terminado_em` agora.

Outros status: `encerrar --status pausado --resumo "…"` (sem `--validacao`).

## 5. Checklist

- [ ] `abrir`/`retomar` antes do primeiro patch?
- [ ] `encerrar` antes de afirmar pronto?
- [ ] Nenhum segredo na ficha?

## Proibições

- Trabalho em `app/` só com `save_memory`.
- `em_andamento` fantasma ao mudar de tarefa.