# Testes reais e regressão recursiva (workflows)

Norma para **todo** workflow em `docs/workflows/<id>/`. Complementa PHPUnit e
ondas de verificação automática; não substitui `testes-manuais.md` do
proprietário.

Corpo canônico aqui. Índice e disparo: [README.md](README.md). Molde:
[`_modelo/superficies-regressao.md`](_modelo/superficies-regressao.md),
[`_modelo/testes-manuais.md`](_modelo/testes-manuais.md).

## Objetivo

1. **Testes reais** — exercitar o **sistema em uso** (HML `8088`: login, telas,
   POST com sessão, SQL de confirmação, browser ou curl), não apenas PHPUnit,
   `php -l` ou leitura de código.
2. **Regressão recursiva** — após mapear o que o corte altera, testar de forma
   explícita **módulos e fluxos adjacentes** que compartilham service,
   condição de regime, rota ou XML e que **não** foram o foco da onda, para
   detectar efeito colateral (ex.: ao entregar Regime Normal, revalidar emissão
   no Simples Nacional na mesma empresa ou em empresa SN de referência).

## Peças obrigatórias no corte

| Arquivo | Quando | Conteúdo |
| --- | --- | --- |
| `superficies-regressao.md` | Criação do workflow | Matriz superfície alterada × fluxos a re-testar |
| `testes-manuais.md` | Criação + cada onda | Seções **Testes reais (sistema)** e **Regressão recursiva** |
| Onda de prova HML | Planejamento | Pelo menos uma onda (ou linha de agente) cujo critério principal é exercício real + regressão |

Ao copiar `_modelo/`, incluir `superficies-regressao.md` no README (tabela de peças).

## Testes reais (sistema)

### O que conta como teste real

| Conta | Não basta sozinho |
| --- | --- |
| Navegar formulário, salvar, listar, filtrar na HML | PHPUnit que mocka service |
| `curl` com cookie de sessão no fluxo HTTP afetado | `php -l` no controller |
| Conferir persistência (`acesso_bd_local`) após ação | Só diff sem rodar fluxo |
| Emissão/transmissão **homologação SEFAZ** quando o corte é fiscal | Ler XML em disco sem transmitir, se a onda pede prova de transmissão |

Runtime: [local-runtime.md](../agents/local-runtime.md), rule `protocolo-prova-hml.mdc`.
Fiscal: só `tpAmb` homologação na HML local.

### Quem executa

| Fase | Executor | Registro |
| --- | --- | --- |
| Durante ondas de implementação/verificação | Subagente (ou `testador-ui-hml`) | Marcar `[x]` em `testes-manuais.md` na seção da onda + evidência no relatório (rota, status HTTP, id) |
| Fechamento / onda de regressão | Agente principal ou agente dedicado | Atualizar `## Regressão recursiva` e `superficies-regressao.md` (coluna Última prova) |
| Pós-feito técnico | Proprietário | `## Aceite final do proprietário` |

**Proibido** fechar workflow ou afirmar corte pronto só com PHPUnit verde sem
pelo menos um caso **real** documentado por onda entregue que tocou `app/` ou
comportamento de tela.

## Regressão recursiva

### Mapear superfícies

Na abertura do corte (README ou `superficies-regressao.md`), listar:

1. **Superfícies diretas** — arquivos/serviços que o workflow altera.
2. **Consumidores compartilhados** — quem chama o mesmo `app/Services/*`.
3. **Ramos de negócio paralelos** — regimes, CRT, tipos de documento, canais
   (PDV, venda rápida, NF-e avulsa) que passam pelo mesmo pipeline.
4. **Fluxos espelho** — o “caminho antigo” que deve permanecer igual.

Atualizar a matriz quando uma onda revelar novo consumidor (recursivo: novo
tópico na matriz → novo caso de teste antes do Fechamento).

### Critério de cobertura

Cada linha da matriz com **Risco** `alto` ou `médio` precisa de caso em
`testes-manuais.md` **Regressão recursiva** com `[x]` na HML (agente) antes do
Fechamento. Risco `baixo` pode ficar só no checklist do proprietário, com
motivo explícito.

### Exemplo (ilustrativo)

| Superfície alterada | Fluxo adjacente a re-testar | Risco |
| --- | --- | --- |
| XML ICMS Regime Normal | NF-e empresa CRT Simples Nacional | alto |
| `PerfilTributacaoPorNcmService` | Venda rápida + PDV sync mesma NCM | médio |

## Integração com ondas

Ao planejar ondas no README:

- Separar **implementação** de **prova HML real** quando o diff for grande.
- Nomear onda explícita de regressão (ex. `12-regressao-fechamento.md`) quando
  o corte toca fiscal, regime ou service compartilhado.
- Agente fixo `testador-ui-hml`: preferir para regressão de UI; relatório alimenta
  `testes-manuais.md` via agente principal.

Falha em teste real ou regressão segue o passo 5 de [README.md](README.md)
(onda de correção + revalidação).

## Relação com outras normas

| Norma | Papel |
| --- | --- |
| `protocolo-prova-hml.mdc` | Prova obrigatória em patch fora de workflow |
| `conduta.md` | Subagente lê prova + testes manuais |
| `r3-validar` | Fechamento de diff; smoke HML |
| PHPUnit | Continua obrigatório onde o corte define; não substitui testes reais |