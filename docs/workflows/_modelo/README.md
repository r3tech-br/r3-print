# Workflow NN — PREENCHER título

Molde. A skill `r3-multi-agentes` copia este diretório para `docs/workflows/<nn>-<nome>/`. Este id não entra no índice e não é disparado.

Contrato de disparo. PREENCHER: quantas ondas, o que este corte entrega e o que fica para outro workflow.

Os agentes ainda não foram disparados. Este diretório delimita escopo, arquivos, ordem e validação.

**Contrato rico (obrigatório):** antes de pedir autorização de disparo, cada peça deve estar
detalhada o suficiente para o subagente executar **sem** inventar rota, fixture ou critério.
Guia: [guia-contrato-rico.md](../guia-contrato-rico.md). Moldes por tipo de onda:
[agentes/README.md](agentes/README.md). Referência de qualidade: workflow `41-pdv-online-reabrir-editar-venda`.

## Por que este corte

PREENCHER: qual trabalho entra junto, e qual trabalho fica de fora porque divide arquivo ou depende deste corte.

| Dentro | Fora |
| --- | --- |
| PREENCHER | PREENCHER |

## Agentes

Cada agente recebe uma linha. Trabalho de outra linha está no arquivo de outro agente.

| Onda | Agente | Arquivo | Linha (entrega verificável) |
| --- | --- | --- | --- |
| 1 | PREENCHER | [agentes/01-linha.md](agentes/01-linha.md) | PREENCHER frase completa, não só nome do arquivo |

O agente principal prepara o ambiente, dispara a primeira onda ainda aberta no mesmo turno, espera o relatório e a seção `Retorno da situação` de cada subagente, analisa o retorno em poucas frases e só então dispara a onda seguinte. A ordem geral está na seção Disparar de [../README.md](../README.md).

Se uma onda de verificação, validação ou teste falhar, o agente principal acrescenta **uma ou duas** ondas novas ao contrato (correção; opcionalmente revalidação com o mesmo critério da onda que falhou), atualiza esta tabela, `andamento.md` e os arquivos em `agentes/`, e dispara assim que possível — ver passo 5 em [../README.md](../README.md).

O agente principal executa [preparacao-ondas.md](preparacao-ondas.md) no ponto em que este README indicar.

Testes: [testes-manuais.md](testes-manuais.md) e [superficies-regressao.md](superficies-regressao.md) (copiar moldes ao criar). Norma: [testes-reais-e-regressao.md](../testes-reais-e-regressao.md).

## Dono de cada caminho

Um caminho tem um dono por onda. O agente escreve a lista publicada no arquivo dele. Caminho compartilhado (rota, stub, include) pertence ao agente principal.

| Caminho | Dono |
| --- | --- |
| PREENCHER | PREENCHER |

## Como disparar um agente

O agente principal cola o bloco abaixo, troca `<arquivo-do-agente>` e dispara juntos os agentes da mesma onda. Marca [andamento.md](andamento.md) depois da análise breve dessa onda.

```text
Você é um subagente do Workflow NN do R3 Gestão. O agente principal desta conversa orquestra, coordena e gerencia os subagentes.

Leia inteiro, nesta ordem, e só então execute os passos:
1. docs/workflows/conduta.md
2. docs/workflows/NN-PREENCHER/00-restricoes-comuns.md
3. docs/workflows/NN-PREENCHER/agentes/<arquivo-do-agente>.md

Implemente a linha do seu arquivo. A superfície de escrita é a lista desse arquivo.
Mantenha no arquivo da sua linha a seção Retorno da situação, definida em docs/workflows/conduta.md. Atualize essa seção a cada passo.
Termine com o relatório de conclusão definido no seu arquivo.
```

Contrato numerado deste corte (interface, visual, emenda) entra nesta lista, entre as restrições e o arquivo do agente.

## Estado do repositório na abertura

PREENCHER: o que já satisfaz o corte e o que a primeira medição ainda reprova.
