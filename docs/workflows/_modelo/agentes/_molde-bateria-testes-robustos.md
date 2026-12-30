# Agente NN — Bateria de testes robustos

- **Onda:** PREENCHER
- **Linha:** Unitários + integração real HML `8088`, auditoria MySQL/logs, bordas e concorrência.
- **Entrada de negócio:** Requisito `r3-multi-agentes` — não substituir prova da onda de implementação; **somar** rigor.

## Objetivo

PREENCHER: critério verde (exit 0, 100% PHPUnit nomeado, zero ERRO inesperado em log na janela do teste).

## Ponto de entrada

1. PREENCHER `tests/unit/...` existentes
2. PREENCHER `tests/integration/...` de referência (padrão de sessão HML)
3. PREENCHER services/controllers **somente leitura** salvo correção test-only acordada no README

## Estado que já satisfaz

PREENCHER cobertura atual e lacunas.

## Escopo de escrita

- PREENCHER `tests/unit/...`
- PREENCHER `tests/integration/..._hml.php`
- `docs/workflows/NN-PREENCHER/testes-manuais.md` (`## Onda PREENCHER`, `TR.PREENCHER`)

`app/` e `public/` fora da lista = somente leitura.

## Cenários obrigatórios

### Unitários

| ID | Cenário | Asserção principal |
| --- | --- | --- |
| U1 | PREENCHER | PREENCHER |
| U2 | PREENCHER | PREENCHER |

### Integração HML (empresa PREENCHER)

| ID | Fluxo | Auditoria BD / log |
| --- | --- | --- |
| I1 | PREENCHER (HTTP com sessão) | PREENCHER tabelas antes/depois |
| I2 | PREENCHER concorrência / versão | PREENCHER recusa sem efeito colateral |

## Passos

### 1. Medir

Rodar suíte existente; listar cenários faltantes.

**Conclusão:** tabela coberto vs falta.

### 2. Fechar a linha

Implementar testes; executar no container HML; limpar fixtures.

**Conclusão:** comandos verdes; `testes-manuais.md` atualizado.

## Validação

| Comando | Resultado exigido |
| --- | --- |
| `podman exec r3-gestao-nouveau-hml_app_1 vendor/bin/phpunit PREENCHER` | OK |
| `podman exec r3-gestao-nouveau-hml_app_1 php PREENCHER tests/integration/...` | exit 0 |

## Relatório de conclusão

1. Cenários cobertos (U/I ids).
2. Arquivos criados/alterados.
3. Saída resumida dos comandos.
4. Fixtures e limpeza.
5. Caminho `Retorno da situação`.

## Retorno da situação

(Subagente preenche.)