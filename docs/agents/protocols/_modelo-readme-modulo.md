# <Nome do módulo>

Uma ou duas frases sobre o que o módulo faz no negócio e quem usa.

## Arquivos

| Arquivo | Função |
| --- | --- |
| `app/Controllers/<Modulo>/<Classe>.php` | … |
| `app/Services/<Modulo>/<Classe>Service.php` | … |
| `app/Models/<Model>Model.php` | … |
| `app/Views/<modulo_snake>/index.php` | … |

Inclua só as classes que a tarefa criou ou que são entrada do fluxo. Omita
helpers e trechos triviais.

## Entrada

Rotas, menus ou telas que abrem o módulo, quando não forem óbvias pelo nome
da pasta:

- `GET /…` — …

## Regras compartilhadas

Services de outro módulo que este código chama (ou que outros devem chamar em
vez de copiar a regra):

- `App\Services\…` — …

## Referências

Links para protocolo, contrato ou doc externa, se existir:

- `docs/agents/protocols/…`
- `docs/08-api.md`

---

Modelo para copiar ao criar pasta de módulo. Regra:
`docs/agents/protocols/estrutura-hierarquia.md`.
