# Agente 1 — PREENCHER título curto

Molde padrão ao copiar `_modelo/` (implementação). Outros tipos: ver
[README.md](README.md) e [guia-contrato-rico.md](../../guia-contrato-rico.md).
Conteúdo canônico: [_molde-implementacao.md](_molde-implementacao.md) — manter
`01-linha.md` alinhado ao molde de implementação ou substituir por cópia do
molde adequado ao renomear.

- **Onda:** PREENCHER (número)
- **Linha:** PREENCHER uma frase — o que este agente entrega ao fechar.
- **Entrada de negócio:** PREENCHER (demanda, chat, erro LogSistema, link interno).
- **Tipo (`r3-desenvolver`):** correção | implementação | reformulação

## Objetivo

PREENCHER: estado verificável do repositório quando a linha fecha (rotas, campos, testes, prova HML).

## Ponto de entrada

Leitura obrigatória antes de editar:

1. PREENCHER `docs/...` ou `docs/workflows/NN-.../contrato.md`
2. PREENCHER `caminho/arquivo.php` — `Classe::metodo()` / rota `VERB /modulo/...`
3. PREENCHER service compartilhado já usado por outros módulos

## Estado que já satisfaz a linha

PREENCHER: o que **não** precisa ser refeito; o trabalho fecha só o que a medição ainda reprova.

## Escopo de escrita

- PREENCHER `app/...`
- `docs/workflows/NN-PREENCHER/testes-manuais.md` (apenas `## Onda PREENCHER` e linhas `TR.PREENCHER`)

Caminho ausente desta lista permanece. `andamento.md` e `preparacao-ondas.md` ficam com o agente principal.

## Dependências

- **Ondas anteriores:** PREENCHER (ex.: “Onda 1 publicou coluna X; esta onda consome em `FooService`”).
- **Contrato consumido:** PREENCHER (shape JSON, query params, permissão `Secure`).
- **Checkout externo:** PREENCHER ou “não se aplica”.

## Fora do escopo (esta linha)

- PREENCHER (ex.: views da onda 2, emissão fiscal, DML PROD).

## Protocolos neste diff

Marque o que **exige ação** nesta linha (não basta citar):

| Protocolo | O que fazer aqui |
| --- | --- |
| [log-service.md](../../../agents/protocols/log-service.md) | PREENCHER (ex.: `try/catch (\Throwable)` + `LogService::registrar_erro` em todo POST novo) |
| [secure-service.md](../../../agents/protocols/secure-service.md) | PREENCHER módulo/permissão |
| [mensagens-erro.md](../../../agents/protocols/mensagens-erro.md) | PREENCHER |
| [sql-dados-gestao.md](../../../agents/protocols/sql-dados-gestao.md) | PREENCHER tabelas/colunas validadas |
| Outros | PREENCHER |

## Passos

### 1. Medir

1. PREENCHER comando ou rota que mostra o estado atual (`curl` HML, `rg`, SQL leitura local).
2. PREENCHER: comparar com critério de negócio (tabela lacuna → arquivo → regra).

**Conclusão:** lista numerada do que falta, cada item apontando arquivo e regra.

### 2. Fechar a linha

1. PREENCHER mudança principal (comportamento, não só nome de método).
2. PREENCHER: reutilizar `app/Services/...` existente; proibido duplicar regra em controller.
3. PREENCHER testes (`tests/unit/...`) se regra de negócio nova ou regressão.
4. Exercitar fluxo real HML `8088` (sessão ou browser) quando alterar comportamento; marcar `TR.PREENCHER` em `testes-manuais.md`.
5. Atualizar `Retorno da situação` a cada passo ([conduta.md](../../conduta.md)).

**Conclusão:** PREENCHER fato observável (HTTP, SQL, saída PHPUnit).

## Cenários e bordas

| # | Cenário | Entrada / estado | Resultado exigido |
| --- | --- | --- | --- |
| 1 | PREENCHER | PREENCHER | PREENCHER |
| 2 | PREENCHER | PREENCHER | PREENCHER |

## Dados de prova (HML local)

| Item | Valor |
| --- | --- |
| Health | `curl -s http://127.0.0.1:8088/r3-health` |
| Login | `Rafael.teste` / `102030` |
| Empresa | PREENCHER (`2` preferida) |
| Fixture | PREENCHER como criar e como reverter (SQL ou UI) |

## Validação

| Comando | Resultado exigido |
| --- | --- |
| `podman exec r3-gestao-nouveau-hml_app_1 php -l PREENCHER` | Sem erros de sintaxe |
| PREENCHER phpunit / curl / SQL | PREENCHER |

## Relatório de conclusão

Entregue, nesta ordem:

1. Linha concluída e o critério que a prova cobre.
2. Arquivos alterados.
3. Saída resumida dos comandos de validação.
4. Fatos conservados de propósito.
5. Caminho da seção `Retorno da situação`.

## Retorno da situação

(Subagente preenche durante a execução.)