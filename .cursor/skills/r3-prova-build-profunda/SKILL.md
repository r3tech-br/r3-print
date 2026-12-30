---
name: r3-prova-build-profunda
description: Use before r3-validar when R3PrintAgent.cs or build changed — Windows build matrix and optional Gestão HML API smoke.
---

# r3-prova-build-profunda

## Matriz (ajustar ao diff)

| Superfície | Quando | Prova |
| --- | --- | --- |
| `R3PrintAgent.cs` | qualquer patch C# | `build.ps1` ou workflow CI |
| `build.ps1` / `build.sh` / workflow | build | `./build.sh all` ou `build-release.yml` |
| Pareamento / jobs HTTP | alteração de JSON ou rotas | `POST` inválido em `/r3-print-agent-api/pair` na HML `8088` |
| Versão release | tag pedida | tag + artefato na release |

## Execução

1. Listar arquivos do diff.
2. Rodar build aplicável.
3. Se tocou protocolo: curl na HML com análise do corpo JSON.
4. Passar matriz para `r3-validar`.