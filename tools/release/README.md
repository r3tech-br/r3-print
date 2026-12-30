# Release (`r3-release`)

Orquestra publicação do agente conforme `.cursor/rules/deploy-release.mdc`.

## Pré-requisitos

- `git`, `go`, `gh` autenticado (`gh auth status`)
- Branch limpa ou mudanças prontas para commit
- Changelog revisado antes do `ship`

## Comandos

| Comando | Efeito |
| --- | --- |
| `./tools/release/r3-release plan` | Versão no código, tags, release GitHub, próximo semver |
| `./tools/release/r3-release prepare` | Bump (default patch), metadados, changelog modelo |
| `./tools/release/r3-release build` | `./build.sh` → `artifacts/R3PrintAgent-csharp-2.0.exe` |
| `./tools/release/r3-release ship` | commit, tag `v*`, push, watch CI, notas na release |
| `./tools/release/r3-release all` | `prepare` → `build` → `ship` |

Opções úteis:

- `--bump minor|major` (default `patch`)
- `--version A.B.C` (fixa versão)
- `-y` / `--yes` — menos prompts (use **antes** do subcomando: `r3-release --yes ship`)

**Escopo:** somente o repositório **r3-print** (sem alterar Gestão nem outros projetos).

## Fluxo típico

```bash
./tools/release/r3-release plan
# edite Desenvolvimento/ATUALIZACOES/X.Y.Z.md
./tools/release/r3-release all
```

O workflow `build-release.yml` anexa `R3PrintAgent.exe` e `SHA256SUMS.txt` à release após o push da tag.

Skill do agente: `.cursor/skills/r3-release/SKILL.md`.