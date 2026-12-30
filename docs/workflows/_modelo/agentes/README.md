# Moldes de arquivo de agente

Ao criar um workflow, **não** deixe só `01-linha.md` genérico renomeado. Escolha
o molde pelo **tipo** da onda, copie para `agentes/<nn>-<nome>.md`, preencha
até não restar `PREENCHER`, e aponte a tabela do README do corte.

Guia completo: [guia-contrato-rico.md](../../guia-contrato-rico.md).

| Molde | Quando usar |
| --- | --- |
| [_molde-implementacao.md](_molde-implementacao.md) | Onda que altera `app/`, `public/` ou `tests/` de produto |
| [_molde-bateria-testes-robustos.md](_molde-bateria-testes-robustos.md) | Bateria unitária + integração HML + auditoria BD/logs |
| [_molde-revisor-codigo.md](_molde-revisor-codigo.md) | Onda com agente fixo `revisor-codigo` |
| [_molde-testador-ui-hml.md](_molde-testador-ui-hml.md) | Onda com agente fixo `testador-ui-hml` |
| [_molde-mapeamento.md](_molde-mapeamento.md) | Diagnóstico, mapa de superfícies, ADR, sem implementação |
| [_molde-correcao.md](_molde-correcao.md) | Onda de recuperação após falha de verificação |

`01-linha.md` na raiz do molde espelha `_molde-implementacao.md` para o fluxo
`cp _modelo/` — prefira renomear para `01-<nome>.md` já a partir do molde certo.