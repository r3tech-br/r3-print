---
name: r3-multi-agentes
description: Use when criar ou disparar um workflow multi-agente, orquestrar subagentes em ondas, propor workflow para tarefa grande (com autorização do proprietário antes do disparo), ou quando dois agentes escreveriam o mesmo arquivo. O agente principal da conversa orquestra. O contrato de cada corte está em docs/workflows/.
---

# r3-multi-agentes

O agente principal desta conversa executa este arquivo. Ele é o orquestrador: coordena e gerencia os subagentes. Cada corte mora em `docs/workflows/<id>/`. O molde é `docs/workflows/_modelo/`. A conduta de todo subagente é `docs/workflows/conduta.md`. O índice, a forma das peças e a ordem de disparo estão em `docs/workflows/README.md`.

## Consulta barata

[mapa-contexto-harness.md](../../../docs/agents/mapa-contexto-harness.md) — intenção
**Workflow multi-agente / orquestrar disparo**. Chat longo:
[economia-contexto.md](../../../docs/agents/protocols/economia-contexto.md).

## Criar um workflow

1. Copiar `docs/workflows/_modelo/` para `docs/workflows/<nn>-<nome>/`. O `nn` é o número de dois dígitos seguinte ao último id do índice.
   Pronto quando o diretório novo existe e `_modelo/` permanece intacto.
2. Preencher `README.md`, `00-restricoes-comuns.md`, `preparacao-ondas.md`, `agentes/`, `andamento.md`, `superficies-regressao.md` e `testes-manuais.md`. Planejar uma onda (ou linha) de prova local real + regressão quando o corte tocar service compartilhado, API pública ou vários módulos. Renomear `agentes/01-linha.md` para `agentes/<nn>-<linha>.md` e apontar a tabela do README para esse arquivo. Cada agente da mesma onda lista caminhos de escrita disjuntos. Norma: [testes-reais-e-regressao.md](../../../docs/workflows/testes-reais-e-regressao.md).
   Pronto quando o diretório copiado não contém a palavra `PREENCHER`.
3. Incluir uma linha no índice de `docs/workflows/README.md`.
   Pronto quando id, corte e caminho dessa linha existem no disco.

## Antes de disparar: autorização

Regra sempre ativa `.cursor/rules/workflow-auto.mdc`: tarefa grande monta o
corte e aguarda autorização explícita do proprietário antes de disparar onda
nenhuma; caso limítrofe, pergunta. Tarefa pequena não cria workflow, a não ser
por pedido explícito do proprietário.

## Contexto entre ondas

A partir da **2ª onda** de um workflow grande, prefira **nova conversa Agent**
no mesmo workspace para o orquestrador (plano e `docs/workflows/` ficam no Git).

## Disparar um workflow

O agente principal executa a seção Disparar de `docs/workflows/README.md` até o critério do passo 4. O prompt de cada subagente é o bloco "Como disparar" do README do corte, com o arquivo daquele agente no lugar de `<arquivo-do-agente>`.

Este workflow termina quando o grupo Fechamento de `andamento.md` está inteiro marcado e a resposta ao usuário traz o que foi verificado.
