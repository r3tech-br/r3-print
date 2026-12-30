# Prova build (R3 Print)

Mudança em `R3PrintAgent.cs`, `build.ps1` ou workflow de release exige evidência **neste turno**.

## Obrigatório

1. **Build Windows**: `build.ps1` local **ou** workflow `Build Windows Release` verde na tag/branch de prova.
2. Quando o diff alterar HTTP (URLs, JSON, ACK): smoke na HML Gestão `8088` — `POST /r3-print-agent-api/pair` com payload inválido → 422 JSON (não precisa parear de fato se o contrato não mudou).

## Proibido

- Fechar só com leitura do C# sem build.
- Afirmar release pronta sem artefato `R3PrintAgent.exe` na GitHub Release quando a tarefa era publicar.

## Evidência

Status HTTP, hash SHA256 do `.exe` (build.ps1 imprime), URL da run Actions ou log `OK: ...exe`.