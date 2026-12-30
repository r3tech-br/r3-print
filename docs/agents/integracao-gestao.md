# Integração com o R3 Gestão

O ERP é a **fonte da verdade** para pareamento, fila, destinos FOOD e políticas de impressão PDV.

| Gestão | Print (este repo) |
| --- | --- |
| `R3PrintAgentService`, tabelas `r3_print_*` | `R3PrintAgent.cs` — HTTP client + spooler |
| Download na UI | URL GitHub Releases (`R3PrintAgentClientRelease` no Gestão) |
| HML `8088` | URL de pareamento para provas |

Ao alterar payload ou código de erro da API, patch **no Gestão** e espelhar em [gestao-print-agent-api.md](../contracts/gestao-print-agent-api.md).

Checkout Gestão neste PC: `/run/media/luan/Trabalho/r3-gestao-nouveau`.