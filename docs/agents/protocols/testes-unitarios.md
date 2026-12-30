# Testes automatizados

## Gatilho

Criar ou alterar código que:

1. Implemente ou altere regra de negócio — função nova ou alterada em
   `app/Services`, `app/Libraries`, ou controller em `app/Controllers` que
   carregue regra;
2. Crie ou altere arquivo em `tests/` — teste novo, alterado ou de apoio.

View sem lógica, rota de passagem e configuração trivial ficam fora deste protocolo.

## Atribuição

Testes moram em `tests/Feature/` (ou `tests/Unit/` quando unitários puros), seguindo o padrão do repositório (`phpunit.xml.dist`):

1. Sufixo `Test.php`;
2. Métodos `test*` descritivos, um comportamento por método;
3. Sem depender de serviços externos reais na suíte local (usar mocks/fakes quando envolver `GestaoClient` ou `ChatApiClient`);
4. Estado de banco de teste isolado (SQLite em memória/temporário conforme `phpunit.xml.dist`), limpo entre testes.

Cobertura: toda função nova ou alterada que implementa regra entra no diff com
teste que a prova — o caso correto e o caso de borda citado pela mudança.
Mudança que altera comportamento atualiza o teste pertinente **no mesmo diff**.
Teste que continua verde mas não descreve mais a regra é falha do diff.

Rodagem: `composer test` (ou `vendor/bin/phpunit`). A prova entra no relatório na
forma da skill `r3-validar`.

Na correção (skill `r3-desenvolver`, tipo Correção), o mesmo comando que
evidenciou o problema na fase 1 prova a correção na fase 3.

## Alterar este protocolo

Texto da regra: editar este arquivo. Gatilho: atualizar também o índice em
`docs/agents/protocols/README.md`, a linha em `AGENTS.md` e o frontmatter de
`.cursor/rules/protocolo-testes-unitarios.mdc`.
