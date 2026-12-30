# Estrutura e hierarquia de arquivos

Organização por módulo dentro de cada camada. Classes coesas. Adoção gradual:
código novo segue este protocolo. Estrutura antiga permanece até uma mudança
que a mova de propósito. Uma tarefa de regra de negócio não reorganiza o
módulo inteiro.

## Gatilho

Criar, mover ou reorganizar controller, service, model, view, helper ou
library em `app/` ou `public/`.

## Adoção

- Controller e service novos de módulo novo podem nascer na pasta do módulo, com
  `README.md` do módulo na mesma mudança (`_modelo-readme-modulo.md`).
- Model novo permanece em `app/Models/`, no layout atual.
- View nova usa a pasta do módulo em `app/Views/<modulo_snake>/`.
- Mover classe de pasta preserva a URL publicada e o contrato que os
  consumidores já observam (rotas web e API em `app/Config/Routes.php`).

## Organização

| Camada | Pasta | Nome |
| --- | --- | --- |
| Controller | `app/Controllers/` ou `app/Controllers/<Modulo>/` | Classe PascalCase |
| Service | `app/Services/` ou `app/Services/<Modulo>/` | Classe PascalCase (`*Service` ou `*Client`) |
| Model | `app/Models/` | Classe PascalCase, arquivo no layout atual |
| View | `app/Views/<modulo_snake>/` | `index.php`, `form.php`, `show.php`; trechos em `partials/` — layout **100% responsivo**, ver [ui-responsiva.md](ui-responsiva.md) |
| Helper | `app/Helpers/` | Funções de formatação e apresentação |
| Library | `app/Libraries/` | Classe PascalCase da capacidade técnica (`ApiAuth`, etc.) |

Recurso compartilhado fica no service ou library dono da regra. Outro controller
ou command chama essa classe. A implementação existe uma vez.

## Atribuição

| Camada | Responsabilidade |
| --- | --- |
| Controller | Recebe a requisição, interpreta a entrada, obtém a sessão/autenticação, chama a operação e devolve view, JSON ou redirecionamento |
| Service | Reúne a regra e a operação de negócio, coordena models e integrações externas (`GestaoClient`, `ChatApiClient`), e abre transação quando necessário |
| Model | Encapsula consulta e persistência SQLite: SQL, Query Builder, filtro, join e projeção |
| Helper | Função simples de formatação, apresentação ou transformação |
| Library | Capacidade técnica: autenticação API, geração de chave, cliente HTTP |
| View | Renderiza dados já preparados e a interação. Recebe o que o controller entregou |

## Relação

Escrita:

```text
Controller → Service → Models e integrações → SQLite
```

Leitura simples, sem regra nem composição:

```text
Controller → Model → Dados → View ou JSON
```

Leitura com regra ou composição:

```text
Controller → Service → Models → Dados → View ou JSON
```

## Hierarquia

- A operação da mesma responsabilidade amplia o service existente (ex.: `DemandaWorkflowService`, `NotificationQueueService`, `RelatorioDemandasService`).
- Etapa auxiliar fica como método privado.
- Outra classe nasce quando há responsabilidade distinta, reutilização concreta ou dificuldade real de compreensão.
- Extrair classe ou função preserva o contrato que os consumidores já observam.

## Alterar este protocolo

Texto da regra: editar este arquivo. Gatilho: atualizar também o índice em
`docs/agents/protocols/README.md`, a linha em `AGENTS.md` e o frontmatter de
`.cursor/rules/protocolo-estrutura-hierarquia.mdc`.
