# Contrato HTTP — Gestão ↔ R3 Print Agent

Base URL: `{gestao}/r3-print-agent-api` (alias legado `{gestao}/api/print-agent` no Gestão).

Auth pós-pareamento: header `Authorization: Bearer {token}` (256 bits, somente no cliente).

## Endpoints (agente)

| Método | Caminho | Corpo | Resposta |
| --- | --- | --- | --- |
| POST | `/pair` | `pairing_code`, `machine_name`, `printers[]`, `version` | `token`, dados públicos do agente |
| GET | `/jobs/next` | — | job ou vazio |
| POST | `/heartbeat` | `machine_name`, `printers[]`, `version` | agente atualizado |
| POST | `/jobs/{id}/ack` | `{}` | confirma impressão aceita no spooler |
| POST | `/jobs/{id}/fail` | `error` | registra falha |

Implementação canônica no Gestão: `app/Controllers/Api/PrintAgent.php`, `app/Services/R3PrintAgentService.php`.

## Admin (sessão web)

Rotas `food/print-agent/*` e UI em Configurações → Impressões — não usadas pelo `.exe`.

## Versionamento

O campo `version` / `User-Agent: R3PrintAgent/{version}` deve bater com a release GitHub publicada. O Gestão pode exigir versão mínima para jobs PDF do PDV (conferir `R3PrintAgentService` no checkout do Gestão).

### Versão publicada (consulta pública, sem auth)

`GET {gestao}/api/v1/public/apps/r3-print/versao`

Resposta (`ok: true`): `versao`, `download_url`, `publicado_em`, `nome`. Implementação: `AppDownloads::versao` no Gestão (`AppDistribuicaoCatalog::SLUG_R3_PRINT`).

O agente C# compara `versao` com a versão em `R3PrintAgent.csproj` e alerta quando `versao` do servidor é maior.