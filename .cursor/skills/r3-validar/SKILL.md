---
name: r3-validar
description: Use when fechar diff no R3 Print — build Windows, smoke API Gestão quando couber, release checklist.
---

# r3-validar

**REQUIRED SUB-SKILL:** `verification-before-completion` (quando disponível no harness).

## Checklist

1. **Build:** `build.ps1` no Windows ou workflow **Build Windows Release** verde.
2. **HTTP:** se o diff tocou protocolo, smoke `POST /r3-print-agent-api/pair` na HML Gestão `8088`.
3. **Versão:** se release, `R3PrintAgent.cs`, `README.md`, `AGENTS.md` e `R3PrintAgentClientRelease` no Gestão alinhados.
4. **Higiene:** sem `.exe` commitado em `main`; sem segredos em `git status`.

## Retorno obrigatório

- **Testes:** comando de build e resultado (SHA256 se houver).
- **Smoke:** URL HTTP e status/corpo quando aplicável.
- **Não testado:** itens e motivo (ex.: spooler físico indisponível no Linux).