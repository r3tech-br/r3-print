# Autoaprendizagem dos agentes

Sistema para **reduzir a margem de erro** entre sessões: capturar correções do
proprietário, fatos reutilizáveis, autocorreções do agente e promover o que for
durável para o canal certo (`mem-local`, rule, protocolo, skill, ADR ou
`docs/dev/`).

| Documento | Função |
| --- | --- |
| [mapa-contexto-harness.md](../mapa-contexto-harness.md) | Entrada única por intenção (baixo custo de tokens) |
| [consulta.md](consulta.md) | O que consultar, quando e em qual ordem |
| [taxonomia.md](taxonomia.md) | Tipos de evento e gatilhos de captura |
| [destinos.md](destinos.md) | Para qual artefato promover cada lição |
| [promocao.md](promocao.md) | Do rascunho à regra versionada |
| [manutencao-harness.md](manutencao-harness.md) | Criar, editar e remover instruções; evitar redundância |

## Peças no repositório

| Peça | Caminho |
| --- | --- |
| Regra sempre ativa | `.cursor/rules/autoaprendizagem.mdc` (e espelho `.agents/rules/autoaprendizagem.md`) |
| Skill operacional | `.cursor/skills/r3-auto-desenvolvimento/SKILL.md` |
| Protocolo (corpo) | [docs/agents/protocols/auto-desenvolvimento.md](../protocols/auto-desenvolvimento.md) |
| Memória episódica | [licoes/README.md](../../dev/autoaprendizagem/licoes/README.md) (índice; antes da promoção) |
| Pesquisa em chunks | `docs/dev/autoaprendizagem/pesquisas/` + skill `r3-pesquisar` |
| Subagente registrador | `.cursor/agents/registrador-auto-desenvolvimento.md` |
| Memória semântica | MCP `mem-local` ([mem-local.md](../mem-local.md), rule `mem-local.mdc`) |

## Fluxo resumido

```text
Início da tarefa
  → consulta (mem-local + AGENTS + protocolos + docs relevantes)
Durante o trabalho
  → detectar gatilho (correção, fato, autocorreção)
  → gravar memória leve e/ou rascunho em licoes/
Fim da tarefa ou fim da sessão
  → promover se a lição for durável e testável
  → ou delegar ao registrador-auto-desenvolvimento em workflow
```

A skill `r3-auto-desenvolvimento` **julga o pedido** e desenvolve o artefato
adequado (memória, lição, rule, protocolo, skill, etc.). O agente **não** promove
tudo para rule ou protocolo: excesso de regra gera ruído. Ver [destinos.md](destinos.md).
