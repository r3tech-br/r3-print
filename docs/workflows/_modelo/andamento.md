# Andamento — Workflow NN

O agente principal marca este arquivo. O subagente entrega o relatório na resposta e mantém a seção `Retorno da situação` no arquivo da linha.

A ordem dos grupos é a ordem de execução. Preparação que antecede uma onda fica acima dela.

## Preparação da onda 1

- [ ] PREENCHER critério de `preparacao-ondas.md`. Apagar este grupo quando o corte não tiver preparação aqui.

## Onda 1

Cada item: `NN — título curto: entrega verificável` (espelha a coluna Linha do README).

- [ ] PREENCHER — PREENCHER entrega (ex.: migration coluna X + backfill HML + TR.1)

## Onda N — Correção (só se uma onda de verificação, validação ou teste falhar)

O agente principal cria este grupo ao abrir ondas de recuperação (passo 5 de `docs/workflows/README.md`). Apagar se o corte nunca precisar.

- [ ] PREENCHER agente — corrigir o que a verificação reprovou

## Onda N+1 — Revalidação (só com duas ondas de recuperação)

Repete o critério da onda de verificação, validação ou teste que falhou. Apagar se a recuperação couber numa onda só.

- [ ] PREENCHER agente — mesma prova da onda que falhou

## Fechamento

- [ ] PREENCHER comando de validação conjunta
- [ ] `testes-manuais.md` consolidado (aceite final) — pronto para o proprietário executar
- [ ] Proprietário informado de que os testes manuais são pós-build (opcional marcar após execução humana)
