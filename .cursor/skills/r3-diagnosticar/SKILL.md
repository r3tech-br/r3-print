---
name: r3-diagnosticar
description: Use when reproduzir bug no site — local 8765 first, then VPS read-only if owner confirmed; loop estado antes/depois.
---

# r3-diagnosticar

## Ordem

1. **Local:** `php -S 127.0.0.1:8765 -t public` + `.env` de teste.
2. **Código:** localizar PHP/HTML/JS em `public/` e proxies em `contratar/api/`.
3. **Gestão:** se falha for resposta da API, ler [integracao-gestao.md](../../../docs/agents/integracao-gestao.md) e código no repo Gestão — não alterar Gestão neste fluxo sem escopo.
4. **PROD/VPS:** só com confirmação explícita; preferir `curl` read-only em `https://r3tech.app.br`.

## Loop

Estado antes (HTTP/log) → hipótese → patch mínimo → mesmo critério depois.

Skill de fechamento após fix: `r3-prova-local-profunda` → `r3-validar`.