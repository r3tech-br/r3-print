# Testes manuais — Workflow NN

Checklist do corte: **testes reais no sistema** (agentes na HML durante as ondas),
**regressão recursiva** (fluxos adjacentes em `superficies-regressao.md`) e aceite
do **proprietário** após o Fechamento. PHPUnit e ondas automáticas continuam
obrigatórios; não substituem uso real do ERP. Norma:
[testes-reais-e-regressao.md](../testes-reais-e-regressao.md).

## Governança (quem edita)

| Papel | Quando | O que pode fazer |
| --- | --- | --- |
| Quem abre o corte | Criação do workflow | Esqueleto inicial; um bloco por onda planejada |
| **Subagente da onda N** | Ao fechar a linha | Atualizar **somente** a seção `## Onda N`; acrescentar casos, pré-condições e passos; marcar `[x]` do que validou em HML; não remover caso de outra onda |
| **Subagente / testador** | Prova HML da onda | Preencher **Testes reais (sistema)**; marcar `[x]` com evidência (rota, HTTP, id) |
| **Agente principal** | Fechamento | Cobrir matriz `superficies-regressao.md` (risco alto/médio); consolidar regressão e `## Aceite final do proprietário` |
| **Proprietário** | Pós-feito | Marcar checkboxes finais; registrar falhas na coluna Observação |

Superfície compartilhada: subagentes editam `testes-manuais.md` **apenas** nas seções da própria onda (cite a onda no relatório de conclusão).

## Ambiente

| Item | Valor |
| --- | --- |
| ERP HML | `http://127.0.0.1:8088` — `.cursor/rules/local-hml-podman.mdc` |
| PHPUnit | Container `app` conforme `AGENTS.md` |
| Prova | Sem emissão/transmissão fiscal real salvo o que `00-restricoes-comuns.md` autorizar |

## Legenda de colunas

- **OK** — `[ ]` até o proprietário marcar
- **Observação** — id, SQL, mensagem de erro

---

## Testes reais (sistema) — agentes na HML

Exercício do ERP (login, tela, save, listagem, curl com sessão, SQL de
confirmação). Marcar `[x]` **durante** a onda que implementa ou verifica o fluxo.

| ID | Onda | Fluxo | Passos resumidos | Evidência (rota, status, id) | OK |
| --- | --- | --- | --- | --- | --- |
| TR.1 | 1 | PREENCHER | PREENCHER | | [ ] |

---

## Regressão recursiva — fluxos adjacentes

Casos derivados de [superficies-regressao.md](superficies-regressao.md). Risco
**alto** e **médio**: agente marca `[x]` antes do Fechamento; **baixo**: pode
ficar só para o proprietário, com motivo na matriz.

| ID | Ref matriz | Fluxo adjacente | Por que re-testar | OK (agente) | OK (proprietário) |
| --- | --- | --- | --- | --- | --- |
| R.1 | R01 | PREENCHER | PREENCHER | [ ] | [ ] |

---

## Onda 1 — PREENCHER título

| ID | Pré-condição | Passos | Resultado esperado | OK | Observação |
| --- | --- | --- | --- | --- | --- |
| 1.1 | PREENCHER | PREENCHER | PREENCHER | [ ] | |

---

## Aceite final do proprietário (após todas as ondas)

| ID | Passos resumidos | OK | Observação |
| --- | --- | --- | --- |
| F.1 | PREENCHER | [ ] | |

### Fora do escopo deste workflow

- PREENCHER ou apagar

### Registro da sessão de testes

- **Data:**
- **Versão ERP / commit:**
- **Executor:**
- **Resultado geral:** Aprovado / Aprovado com ressalvas / Reprovado