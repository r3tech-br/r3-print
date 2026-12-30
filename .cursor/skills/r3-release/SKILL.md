---
name: r3-release
description: >-
  Publicar release do R3 Print Agent — bump semver, changelog, build, tag Git,
  push e CI GitHub. Use somente quando o proprietário pedir release, tag ou
  deploy do agente. Escopo exclusivo deste repositório (r3-print).
---

# r3-release

Corpo normativo: [deploy-release.mdc](../../../.cursor/rules/deploy-release.mdc).

Ferramenta: `./tools/release/r3-release` ([README](../../../tools/release/README.md)).

## Escopo (obrigatório)

- **Somente `r3-print`:** versionamento, changelog, build, tag, push, release GitHub.
- **Proibido** alterar, commitar ou deployar **R3 Gestão** (ou qualquer outro repo) neste fluxo.

## Quando usar

- Pedido explícito de **release**, **tag** `v*`, ou publicar `R3PrintAgent.exe`.
- **Não** usar em tarefa de código comum nem sem OK do proprietário.

## Pré-voo

1. `project_id=r3-print` — mem-local proibição em release.
2. Diff pronto em `main`; prova: `./build.sh all` ou último CI verde.
3. `gh auth status` e remoto `origin` correto.

## Fluxo (agente)

1. **Plano:** `./tools/release/r3-release plan` (ou `plan --bump minor`).
2. **Preparar:** `./tools/release/r3-release prepare` — cria `Desenvolvimento/ATUALIZACOES/A.B.C.md` e atualiza `internal/version/version.go`, manifest, `README.md`, `AGENTS.md`.
3. **Editar changelog** — remover placeholders; listar mudanças reais.
4. **Build local (opcional):** `./tools/release/r3-release build`.
5. **Publicar:** `./tools/release/r3-release ship -m "Release A.B.C."`  
   Ou: `./tools/release/r3-release all`.
6. **Confirmar:** release GitHub com `R3PrintAgent.exe`, `r3printagent`, `SHA256SUMS.txt`.

## Subcomandos

| Subcomando | Uso |
| --- | --- |
| `plan` | Só leitura |
| `prepare` | Bump + arquivos versionados |
| `build` | Artefatos em `artifacts/` |
| `ship` | Git tag + push + `gh run watch` + notas |
| `all` | Pipeline completo (confirmar com proprietário antes de `ship`) |

## Proibido

- Tag ou push sem pedido explícito nesta sessão.
- `ship` com changelog vazio/placeholder sem OK do proprietário.
- Reutilizar tag existente (script bloqueia; `--force` só com OK).
- **Qualquer patch/commit no Gestão** como parte desta skill ou de `r3-release`.

## Fechamento

- Resumo: versão, tag, URL `releases/tag/vA.B.C`, SHA256 dos artefatos.
- Skill `r3-validar` / prova-build se o diff da release alterou código além de versão.