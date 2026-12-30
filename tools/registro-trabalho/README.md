# CLI — registro de trabalho dos agentes

Fichas YAML, [INDICE.md](../../docs/dev/autoaprendizagem/trabalho/INDICE.md) e
espelho mem-local `agent_trabalho` — com o mínimo de campos digitados pelo
agente.

Norma: [registro-trabalho-agente.md](../../docs/agents/protocols/registro-trabalho-agente.md).
Skill: `r3-registro-trabalho`.

## Atalho

```bash
./tools/registro-trabalho/r3-trabalho --help
```

Python 3.9+ (stdlib + subprocess para mem-local).

## Comandos (preferidos)

```bash
# Abrir — só título (+ módulo opcional)
./tools/registro-trabalho/r3-trabalho abrir \
  --titulo "Corrigir X no módulo Y" --modulo vendas

# Marco na ficha ativa (.ativo)
./tools/registro-trabalho/r3-trabalho marco --nota "Patch em app/Services/..."

# Encerrar — só resumo (default concluido + validacao ok)
./tools/registro-trabalho/r3-trabalho encerrar \
  --resumo "Validado na HML 8088"

# Retomar ficha existente
./tools/registro-trabalho/r3-trabalho retomar --id 2026-11-30-corrigir-x-y

./tools/registro-trabalho/r3-trabalho listar --status em_andamento
```

Automático em `abrir`/`encerrar`: timestamp ISO, id `YYYY-MM-DD-slug`, branch
git, linha no índice, ponteiro `.ativo`, sync mem-local (venv em `MEM_LOCAL_ROOT`).

Opcionais em `abrir`: `--demanda-id`, `--workflow`, `--id` (override).

## Legado

`iniciar`, `evento`, `fechar`, `mostrar` permanecem; preferir `abrir`/`marco`/`encerrar`.

## mem-local

Se aparecer `aviso: mem-local`, a ficha Git foi gravada. Corrigir pilha e
`retomar --id …` para re-sync, ou `upsert_collection_entry` manual uma vez.