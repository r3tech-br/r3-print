---
name: r3-pesquisar
description: Use when investigar norma, API externa ou tema técnico no R3 Print; quando o proprietário pedir pesquisa; antes de afirmar especificação externa sem fonte; ou quando tentado a colar síntese longa no chat sem passar por docs/info, mem-local e workspace em chunks.
---

# r3-pesquisar

## Consulta barata

[mapa-contexto-harness.md](../../../docs/agents/mapa-contexto-harness.md) — intenção
**Pesquisa norma/web/info**.

## Procedimento

1. **Checar o que já existe:**
   - `mem-local` (`search_memories` com o tema, `project_id=r3-print`).
   - `docs/info/` e `docs/dev/` no repositório.
   - Projetos irmãos (`r3-gestao-nouveau`, `r3-admin-nouveau`) se for contrato compartilhado.
2. **Pesquisar em chunks** (se tema amplo):
   - Registrar notas de trabalho em `docs/dev/autoaprendizagem/pesquisas/YYYY-MM-DD-<tema>.md`.
   - Guardar achados externos duráveis e reutilizáveis em `docs/info/<tema>/` com **fonte (URL/doc)** e **data de acesso** (`docs/agents/docs-info.md`).
3. **Entregar síntese objetiva** no chat com links para os arquivos gravados e, se durável, salvar resumo curto em `mem-local`.
