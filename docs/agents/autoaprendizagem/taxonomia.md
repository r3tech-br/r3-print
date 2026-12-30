# Taxonomia de eventos

Todo evento capturável deve ser classificado. O tipo define **o que gravar** e
**se promover**.

## Tipos principais

| Tipo | Gatilho | Conteúdo mínimo da lição |
| --- | --- | --- |
| `correcao-usuario` | Proprietário diz que está errado, discorda ou corrige procedimento | Situação; o que o agente fez; procedimento correto em imperativo; evidência se houver |
| `preferencia-usuario` | Preferência de trabalho, canal, formato ou ordem | Uma regra testável (“sempre X antes de Y”) |
| `fato-reutilizavel` | Informação crucial dita pelo proprietário, válida além desta tarefa | Fato + escopo (empresa, módulo, ambiente) + validade |
| `decisao` | Escolha de arquitetura ou abordagem fechada com o proprietário | Opções consideradas; decisão; consequência |
| `proibicao` | “Nunca”, “não use”, “proibido” | Ação proibida + alternativa correta |
| `autocorrecao` | Agente errou, investigou e achou o caminho certo sem correção explícita longa | Erro (tentativa); causa; método que funcionou; assertividade futura |
| `autocorrecao-dados` | Campo/tabela/rota inexistente ou canal errado | Onde consultar primeiro neste caso; exemplo do caso que deu certo |

## Modos transversais (tags sugeridas)

Use como `tags` no `mem-local` ou no frontmatter do rascunho em `licoes/`:

| Tag | Uso |
| --- | --- |
| `canal` | HML local vs VPS vs API BD Manager vs SQL local |
| `tempo` | Esperas, snapshot de browser, polling |
| `escopo` | Um módulo, empresa ou fluxo |
| `comunicacao` | Tom, formato de resposta, citação de código |
| `produto` | Regra de negócio do ERP, não procedimento do agente |
| `tela` | UI, Puppeteer, HML |

Regra de negócio do produto **não** vira rule do Cursor: vai para `docs/dev/`,
protocolo de código ou código em `app/Services`, conforme [destinos.md](destinos.md).

## Registro de trabalho (fora da taxonomia de lição)

Execução operacional com início/fim/status **não** é `correcao-usuario` nem
`fato-reutilizavel` de produto. Lições extraídas **depois** do trabalho
continuam nesta taxonomia (`autocorrecao`, etc.).

## Taxonomia → `memory_type` MCP

Na gravação (`save_memory` / `update_memory`), use o tipo **canônico** ou um
**alias** aceito pelo servidor (ex. `correcao-usuario` → `correcao`). Fonte:
`mem-local/src/memory/filters.py` e [mem-local.md](../mem-local.md).

| Tipo de lição (taxonomia) | `memory_type` MCP | Notas |
| --- | --- | --- |
| `correcao-usuario` | `correcao` | Alias com hífen aceito |
| `preferencia-usuario` | `preferencia` | Alias com hífen aceito |
| `fato-reutilizavel` | `fato` | Alias com hífen aceito |
| `decisao` | `decisao` | Mesmo nome |
| `proibicao` | `proibicao` | Mesmo nome |
| `autocorrecao` | `correcao` | Método curto; lição longa → também `licoes/` |
| `autocorrecao-dados` | `procedimento` | Canal/tabela/rota certa antes de SQL/código |

Prefira o canônico na documentação nova; aliases existem para não quebrar
prompts que citam o nome da taxonomia.

## O que não capturar

- Segredo, token, senha, credencial.
- Dado pontual de uma empresa para uma tarefa só (id de venda, linha de log)
  — fica na conversa ou em evidência de diagnóstico, não em memória durável.
- Achismo não validado.
- Duplicata de texto que já está em `AGENTS.md`, protocolo ou rule — **atualizar**
  o artefato existente em vez de nova memória.

## Imperativo testável

Toda lição promovível deve poder virar checklist:

- Ruim: “ser mais cuidadoso com o banco”.
- Bom: “antes de `UPDATE`, listar colunas com
  `information_schema` ou `./.local/acesso_bd_local`”.