# Manutenção do harness (criar, editar, remover)

Objetivo: **instruções claras** — poucos artefatos, cada um com papel distinto,
sem duplicar corpo entre rule, skill, protocolo, `AGENTS.md` e memória.

A skill `r3-auto-desenvolvimento` tem autonomia para **criar, editar e remover**
qualquer método de instrução listado em [destinos.md](destinos.md), quando a
tarefa for harness ou quando a poda for necessária para cumprir esse objetivo.

## Ciclo de vida

| Ação | Quando | Obrigatório além do arquivo |
| --- | --- | --- |
| **Criar** | Lição estável, escopo novo, gatilho claro | Índice (`protocols/README.md`, hub) e ponteiros em `AGENTS.md` se norma formal |
| **Editar** | Norma mudou, texto confuso, link quebrado, fusão parcial | Atualizar memória contraditória (`update_memory` / `delete_memory`) |
| **Remover** | Redundante, obsoleto, fraco ou substituído | Ver seção [Remoção](#remoção); nunca apagar sem rastreio |

## Sinais de artefato a podar

Remover ou **fundir** (não deixar duas fontes vivas) quando **qualquer** valer:

1. **Duplicata:** o mesmo procedimento aparece em rule + protocolo, duas rules
   `alwaysApply`, ou skill que repete o corpo do protocolo.
2. **Fraco:** não é testável, gatilho indefinido, ou nunca é consultado em tarefas
   reais após duas revisões.
3. **Canal errado:** preferência episódica em rule `alwaysApply`; norma longa só
   em memória sem ponteiro Git; rascunho em `licoes/` promovido mas arquivo
   antigo ainda ativo.
4. **Substituído:** protocolo ou skill nova cobre o tema; ADR ou `docs/dev/`
   tornou a rule desnecessária.
5. **Conflito:** memória contradiz Git — **Git prevalece**; memória obsoleta sai.

Antes de remover rule ou protocolo ativo, preferir **deprecar** uma sessão
(parágrafo “Substituído por …” no corpo) se o proprietário não pediu remoção
imediata.

## Remoção

Proibido apagar silenciosamente. Checklist:

1. **Buscar referências** — `grep` por nome do arquivo, id do protocolo, skill
   `r3-*`, links em `AGENTS.md`, rules, hub e agentes em `.cursor/agents/`.
2. **Escolher substituto** — um único artefato canônico (em geral protocolo ou
   skill com corpo; rule só gatilho + link).
3. **Aplicar no Git** — apagar arquivo ou reduzir rule a ponteiro; atualizar
   índice em `docs/agents/protocols/README.md` e tabela do hub
   [README.md](README.md) se aplicável; ajustar `AGENTS.md`.
4. **Memória** — `delete_memory` ou `update_memory` / `resolve_conflict` nas
   entradas que citavam o artefato removido; não deixar recall apontando para
   caminho morto.
5. **Relatar** — o que saiu, o que ficou como fonte única, como o agente deve
   agir na próxima sessão.

### Por tipo de artefato

| Artefato | Remover | Em vez de remover |
| --- | --- | --- |
| `.cursor/rules/*.mdc` | Duplica protocolo ou skill; ruído `alwaysApply` | Enxugar para gatilho + link; trocar para `globs` |
| `docs/agents/protocols/*.md` | Norma revogada sem código dependente | Marcar revogado no corpo; tirar do índice ativo |
| `.cursor/skills/r3-*/` | Procedimento morto ou fundido em outra skill | Mover passos para skill destino; apagar pasta |
| `licoes/` | Promovido ou falso positivo | `promovidas/` ou apagar com nota no relatório |
| `mem-local` | Contradiz Git ou duplicata semântica | `update_memory`; preferir uma entrada canônica |
| `.cursor/agents/*` | Agente nunca usado e sem dor recorrente | Documentar motivo no commit/relatório |
| `docs/adr/` | Quase nunca — ADR é histórico | Novo ADR que supersede; não apagar |

## Edição para clareza (sem criar arquivo novo)

Durante criar ou promover, se encontrar redundância:

- **Fundir** texto no artefato canônico e **remover** o espelho.
- **Descer** norma de rule para memória + consulta, se não for hábito crítico.
- **Subir** trecho repetido da rule para o protocolo e deixar na rule só o
  gatilho.

Pacote grande (vários arquivos + índice): subagente
`registrador-auto-desenvolvimento`.

## Gatilhos de poda autônoma

O agente **pode** iniciar poda no mesmo turno quando:

- o proprietário pedir formalizar norma e a busca mostrar duplicata óbvia;
- `/r3-auto-desenvolvimento` ou pedido explícito de “limpar rules” / “poda”;
- promoção de lição que torna outro artefato obsoleto.

O agente **deve** propor antes de remover protocolo de **código** em `app/` ou
rule com `globs` que ainda dispara em arquivos vivos — salvo pedido explícito do
proprietário.

Relacionado: critérios de promoção em [promocao.md](promocao.md); roteamento em
[destinos.md](destinos.md).