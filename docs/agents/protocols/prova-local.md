# Prova local (conduta do agente)

## Prioridade absoluta

**Proibido** afirmar pronto após alterar comportamento em `public/` **sem prova
neste turno**. Rule: `protocolo-proibicao-retorno-sem-prova.mdc`. Fechamento:
skill `r3-validar`.

## Gatilho

- Mudança em `public/` (PHP, HTML, CSS, JS) com efeito HTTP ou visual.
- Antes de PR ou “corrigido”.

## Prova mínima

1. `php -l` em cada `.php` alterado.
2. Se `public/composer.json` ou lock mudou: `composer install` em `public/`.
3. Subir `php -S 127.0.0.1:8765 -t public` (ou reutilizar servidor já ativo).
4. `curl` nas rotas afetadas — analisar **status e corpo**, não só `%{http_code}`.
5. Se o diff for UI (HTML/CSS/JS/layout): browser ou subagente `testador-ui-local`
   (console, rede, viewport estreita).

Fluxo **contratar** que toca API: validar que o proxy responde sem vazar token;
teste E2E completo só com Gestão HML configurado no `.env` local.

## Proibições

- Fechar só com leitura de código.
- Delegar smoke local ao proprietário.
- Omitir “não testado” na resposta final.

## Referências

| Peça | Onde |
| --- | --- |
| Runtime | [local-runtime.md](../local-runtime.md) |
| Matriz | skill `r3-prova-local-profunda` |
| Validar | skill `r3-validar` |