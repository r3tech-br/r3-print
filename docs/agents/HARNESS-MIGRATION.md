# Migração do harness — R3 Print

## 2026-12-30 — Extração do Gestão + release PDV

**Origem código:** `r3-gestao-nouveau/tools/local/r3-print-agent-windows`.

**Harness:**

- Base **R3 App** (`r3-app`) — autoaprendizagem, registro-trabalho, skills `r3-desenvolver` / `r3-validar` / diagnosticar, agents revisor/registrador.
- **R3 PDV Offline** — `.github/workflows` por tag `v*`, rule `deploy-release.mdc` (adaptada semver `1.x.y`), changelog em `Desenvolvimento/ATUALIZACOES/`.

**Destino:** `r3-print` (`project_id` mem-local: `r3-print`).

### Adaptações

| Gestão / App | R3 Print |
| --- | --- |
| `app/` CI4 | `R3PrintAgent.cs` + `build.ps1` |
| HML Podman / prova PHP | `prova-build.md`, skill `r3-prova-build-profunda` |
| Download em `public/assets` | GitHub Releases |
| `deploy-via-git-only` (site) | removido — só release do `.exe` |

### Não trazido

- Fiscal, LogSistema, BD Manager, `tools/acesso/`, contrato PDV Sync, UI responsiva PHP.

### Gestão (mesmo dia)

- `App\Services\R3PrintAgentClientRelease` — URL de download e versão exibida.
- Código-fonte do agente **sai** de `tools/local/r3-print-agent-windows/` (README aponta para este repo).