# R3 Print — agente Windows de impressão (C#)

Cliente desktop **WinForms** (`legacy/R3PrintAgent.cs`) para impressão FOOD/PDV enfileirada pelo **R3 Gestão Nouveau**. Consome a API `r3-print-agent-api`. Sem servidor próprio.

| Peça | Onde |
| --- | --- |
| Fonte | `legacy/R3PrintAgent.cs`, `legacy/R3PrintAgent.csproj` |
| Versão | `<Version>` em `R3PrintAgent.csproj` |
| Build local | `tools/build-windows-csharp.ps1`, `build.sh`, `tools/smoke/ci-build-csharp.sh` |
| Contrato HTTP | `docs/contracts/gestao-print-agent-api.md` |
| Releases | GitHub `r3tech-br/r3-print`, tags `v*` → `R3PrintAgent.exe` |
| Gestão (API) | `/run/media/luan/Trabalho/r3-gestao-nouveau` |

Checkout: `/run/media/luan/Trabalho/r3-print`.

## Ambientes

| Alvo | Uso |
| --- | --- |
| **Build** | Linux/Windows com .NET SDK 8+ — `dotnet publish legacy/R3PrintAgent.csproj` |
| **CI release** | `.github/workflows/build-release.yml` (tag `v*`) |
| **VM smoke** | `./tools/smoke/vm-facil.sh` → `\\host\Data\agent-src\EXECUTAR-AGENTE.bat` |
| **Gestão HML** | `http://127.0.0.1:8088` — pareamento quando o contrato HTTP mudar |

## Release

Somente com pedido explícito: skill `r3-release`, `./tools/release/r3-release`, `.cursor/rules/deploy-release.mdc`.

## Referências

- [mapa-contexto-harness.md](docs/agents/mapa-contexto-harness.md)
- [gestao-print-agent-api.md](docs/contracts/gestao-print-agent-api.md)