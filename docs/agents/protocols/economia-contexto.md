# Economia de contexto (Agent)

## Gatilho

- Iniciar ou continuar tarefa no Agent (implementar, corrigir, harness, workflow).
- Conversa longa no mesmo chat (muitos turnos ou assuntos distintos).
- Exploração ampla no repositório antes de patch.
- Anexar export, log grande ou arquivo com muitas linhas.

## Atribuição

Norma de **conduta** do agente principal e orquestrador. Não altera contrato
de código, prova local, diagnóstico nem bloqueios de VPS/produção.

## Princípio

**Velocidade e qualidade primeiro.** Medidas abaixo evitam contexto redundante.
Nunca adiar prova local (`127.0.0.1:8765`), testes PHPUnit (`composer test`),
confirmação VPS ou leitura obrigatória de protocolo de código.

## O agente deve

1. **Exploração ampla:** subagente `research` / `explore` ou buscas focadas (`rg`)
   em vez de dezenas de `read_file` no agente principal. Índice de intenção antes
   de exploração longa: [mapa-contexto-harness.md](../mapa-contexto-harness.md).
2. **Arquivos grandes:** localizar com `rg`; ler apenas o trecho relevante (`StartLine`/`EndLine`).
3. **Dados volumosos:** informar caminho e filtrar com script/comando; não colar
   dump ou log inteiro no chat.
4. **Mudança de assunto material:** sugerir **novo chat**; se o fluxo está quente
   e o escopo é um só, continuar.
5. **Workflow multi-onda:** a partir da **2ª onda**, preferir **nova conversa**
   do orquestrador; plano e `docs/workflows/` permanecem no Git.
6. **`search_memories`:** início de sessão ou mudança de escopo; não repetir a
   cada micro-passo (regra `autoaprendizagem.mdc`).

## O agente não deve

- Pular `r3-diagnosticar`, prova local ou `r3-validar` para "poupar tokens".
- Criar nova rule `alwaysApply` por cada dica de economia (infla todo turno).
- Disparar dezenas de subagentes no mesmo turno sem plano.

## Alterar este protocolo

Atualizar este arquivo, o índice em `docs/agents/protocols/README.md`, a linha
em `AGENTS.md` e o link na rule `protocolo-economia-contexto.mdc`.
