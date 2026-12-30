# Registro de trabalho (agente principal)

## Gatilho

- Tarefa que altera `app/`, `public/`, `tests/` ou harness versionado com
  escopo não trivial (correção, implementação, reformulação, diagnóstico longo,
  demanda citada, workflow).
- Antes do **primeiro patch** no repositório.
- Antes de afirmar **pronto**, **corrigido** ou abrir PR.

**Dispensa** (não abre ficha): pergunta só leitura; diff só em arquivos já
abertos sem mudança de escopo; ajuste de uma linha explicitamente pedido;
só `.cursor/` ou docs sem impacto em procedimento de produto — salvo esta tarefa
de harness quando o critério de pronto é o próprio harness.

Corpo do modelo de dados e collection:
[registro-trabalho.md](../autoaprendizagem/registro-trabalho.md).

## Comando único (mínimo do agente)

O script preenche data/hora, id, slug, branch git, índice Git, ponteiro `.ativo`
e espelho `agent_trabalho` no mem-local. **O agente só informa texto que só ele
sabe.**

```bash
# Abrir (obrigatório antes do primeiro patch)
./tools/registro-trabalho/r3-trabalho abrir \
  --titulo "Verbo + objeto em uma linha" \
  --modulo slug-modulo

# Opcional: --demanda-id N, --workflow pasta-workflow

# Marco (só em viradas importantes — não a cada arquivo)
./tools/registro-trabalho/r3-trabalho marco --nota "Hipótese X; patch em …"

# Encerrar (obrigatório no fechamento)
./tools/registro-trabalho/r3-trabalho encerrar --resumo "Uma ou duas frases com validação"

# Retomar ficha existente (consulta prévia)
./tools/registro-trabalho/r3-trabalho retomar --id YYYY-MM-DD-slug
```

Sem `--id` em `marco`/`encerrar`: usa o id em
`docs/dev/autoaprendizagem/trabalho/.ativo` da sessão.

## Consulta rápida (antes de duplicar trabalho)

```bash
./tools/registro-trabalho/r3-trabalho listar --status em_andamento
```

Se existir ficha compatível: `retomar`, não `abrir`.

## Portões (com outras skills)

| Momento | Skill / artefato |
| --- | --- |
| Classificar tarefa | `r3-desenvolver` — depois `abrir` ou `retomar` |
| Fechar com diff em `app/` | `r3-validar` — **e** `encerrar` na mesma sessão |
| Lição durável | `r3-auto-desenvolvimento` — **não** substitui ficha |

## Falha mem-local

Se `aviso: mem-local` aparecer, a ficha Git **já foi gravada**. Repetir
`./tools/registro-trabalho/r3-trabalho retomar --id …` quando a pilha voltar, ou
`upsert_collection_entry` uma vez com o mesmo `entry_key`.