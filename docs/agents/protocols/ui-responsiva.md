# UI responsiva (sem dimensões fixas de layout)

## Gatilho

Criar ou alterar qualquer superfície de interface do R3 Print:

- arquivo em `public/` (HTML, CSS, JS, layouts, modais, `<style>` embutido);
- asset de apresentação em `public/` (CSS, JS que define largura/altura de
  contêineres);
- markup ou estilo inline em PHP que controle **layout** (não só cor ou ícone).

Abrir este protocolo **antes** do patch. Combinar com
[estrutura-hierarquia.md](estrutura-hierarquia.md) quando criar view nova e com
[prova-local.md](prova-local.md) ao fechar mudança visível.

## Princípio

Toda UI deve ser **100% responsiva**: adaptar-se a qualquer resolução,
proporção e redimensionamento de janela, sem cortar cabeçalho/rodapé, sem
overflow horizontal não tratado e sem depender de um monitor "padrão".

**Nunca** usar **valores fixos** (em especial `px` / `pt` absolutos) para
**dimensões de layout** de contêineres, colunas, modais, painéis, áreas de
rolagem ou tabelas que definem o envelope da tela.

Preservar os padrões visuais existentes do R3 Print: CI4 Views, Bootstrap 5,
JavaScript Vanilla e ícones Lucide.

## Atribuição

| Peça | O que fazer |
| --- | --- |
| View / partial | Markup Bootstrap 5 (`row` / `col-*`, `table-responsive`, utilitários de spacing); dimensões fluidas |
| CSS em view ou `public/` | Unidades relativas; limites com `min()` / `max()` / `clamp()` / `%` / `rem` / `em` / unidades de viewport **com teto** (`max-height`), não altura única forçada |
| JS de tela | Não fixar `width`/`height` em px no dialog, painel ou wrapper principal; preferir classes Bootstrap |
| Controller | Não devolver fragmentos HTML com `style="width:NNNpx"` em layout |

## Proibido (layout)

- `width`, `height`, `min-width`, `min-height` em **px** (ou pt) em contêineres de
  página, card, modal-dialog, modal-content, colunas principais, sidebars,
  wrappers de formulário longo.
- Forçar `height: 100vh` no **dialog inteiro** quando o conteúdo pode crescer.
- Tabela larga sem `.table-responsive` ou área de scroll interna limitada à viewport.

## Permitido (não é "layout de envelope")

- Bordas `1px`, radius pequenos, sombras do tema.
- Ícones Lucide, badges e avatares com tamanho fixo **pequeno**.
- Classes e breakpoints do Bootstrap 5 (`modal-lg`, `col-md-6`, etc.).
- `max-width` / `max-height` em **%**, **rem**, **vh/vw** dentro de `min(…, calc(…))`.

## Verificação (prova)

Mudança em tela ou modal:

1. Exercitar na stack local (`http://127.0.0.1:8765`, [prova-local.md](prova-local.md)) o fluxo afetado.
2. No browser, **reduzir a largura** da janela (ou viewport estreita): conteúdo
   permanece utilizável; ações e cabeçalho do modal visíveis; scroll só onde
   previsto (body da modal / `table-responsive`).

## Alterar este protocolo

Editar este arquivo; atualizar índice em `docs/agents/protocols/README.md`, linha
em `AGENTS.md` e frontmatter de `.cursor/rules/protocolo-ui-responsiva.mdc`.
