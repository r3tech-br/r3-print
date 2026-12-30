---
name: r3-desenvolver
description: Use when iniciar tarefa de código no R3 Print (site r3tech.app.br) — correção, implementação ou reformulação em public/.
---

# r3-desenvolver

## Consulta

[mapa-contexto-harness.md](../../../docs/agents/mapa-contexto-harness.md) — intenção **Código**.

## Fluxo

1. **Contexto:** mem-local (`project_id=r3-print`), `AGENTS.md`, integração Gestão se tocar `contratar/`.
2. **Classificar:** correção (`r3-diagnosticar`) | implementação | reformulação (mapear links e APIs PHP).
3. **Implementar:** menor diff; `ui-responsiva.md` para layout; não duplicar regras que pertencem ao Gestão.
4. **Provar:** `r3-prova-local-profunda` → `r3-validar` neste turno.
5. **Registro:** tarefa não trivial → `r3-trabalho abrir` antes do patch, `encerrar` antes de “pronto”.

Tarefa grande (vários módulos / ondas): `workflow-auto.mdc` + `r3-multi-agentes`.