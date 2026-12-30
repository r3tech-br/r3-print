# mem-local (neste repositório)

Memória persistente self-hosted usada pelos agentes via MCP (`mem-local`).
Instalação e documentação da pilha:
`/run/media/luan/Geral/Documentos/Projetos/mem-local/README.md`.

Neste workspace, **`project_id` = `r3-print`**. A busca já inclui
`scope=global`. Hub de autoaprendizagem: [autoaprendizagem/](autoaprendizagem/README.md).

## Ferramentas MCP mais usadas

- **Busca no início de sessão / antes de decidir:**
  1. `search_memories` com `memory_type=proibicao`, `limit=3`, `project_id=r3-print`.
  2. `search_memories` ou `search_multiple_memories` com queries do pedido atual (`match_mode=hybrid`, padrão).
- **Leitura exata (rotas, flags, comandos):** `match_mode=literal`.
- **Collections:** `query_collection` (ex.: `harness_ponte` com `project_id=r3-print`).
- **Gravação:** `save_memory` (ou `save_multiple_memories` para 2–3 fatos no fim da sessão).
  - `memory_type` válidos: `decisao`, `preferencia`, `correcao`, `proibicao`, `fato`, `procedimento`.
  - `tags`: **lista de strings** (ex.: `["sqlite", "api"]`).
  - `scope`: `project` (com `project_id="r3-print"`) ou `global` (preferência transversal).
- **Duplicata / conflito:** `duplicate_detected` → `update_memory`; `reconciliation_pending` → `resolve_conflict`.

## Regras para agentes

- **Redigir o fato final** no `content` (a IA local Ollama apenas reconcilia vizinhos; não reescreve o corpo).
- **Não enviar** `user_id`, `importance` nem campos fora do schema MCP.
- **Não gravar** segredos, tokens, senhas, cookies, dumps ou logs brutos.
- Em conflito com texto versionado no Git (`AGENTS.md`, rules, protocolos, skills), **o Git prevalece**; atualizar ou apagar a memória obsoleta.
