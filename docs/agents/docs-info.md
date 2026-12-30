# Uso e manutenção de `docs/info/`

Norma para agentes e humanos. A regra `alwaysApply`
[`.cursor/rules/docs-info-dev.mdc`](../../.cursor/rules/docs-info-dev.mdc)
aponta o gatilho; o corpo está aqui.

## Papel das pastas

| Pasta | Conteúdo | Exemplo |
| --- | --- | --- |
| `docs/info/` | Material **de fora** (norma, especificação, referência externa) | API externa, RFC, guia técnico |
| `docs/dev/` | O que **este repo** implementou ou documentou sobre o produto e lições | `autoaprendizagem/`, módulos |
| `docs/adr/` | Decisão arquitetural com motivo e consequência | ADR numerado |

## Antes de pesquisar na internet

1. Ler `docs/info/README.md` (se existir) e o `README.md` do tema.
2. Buscar no repositório em `docs/info/<tema>/`.
3. Só então buscar na web; material externo reutilizável entra em `docs/info/<tema>/` com fonte e data de acesso.

## Estrutura de tema em `docs/info/`

```text
docs/info/<tema-ou-modulo>/
  README.md    # índice obrigatório com Fonte/URL, Estado e Data de acesso
  *.md         # síntese autoral + fonte e data de acesso
```

Não gravar credencial, token ou dado sensível. Implementação do produto vai em `docs/dev/`, não em `docs/info/`.
