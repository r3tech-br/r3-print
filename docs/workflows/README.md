# Workflows

Um workflow é o contrato de um corte executado por subagentes em ondas. O corpo mora em `docs/workflows/<id>/`. A skill `r3-multi-agentes` diz quando criar e manda executar a seção Disparar deste arquivo. Este arquivo é o índice e a ordem de disparo.

`_modelo/` é o molde. Copiar para um id novo. `_modelo` não entra na tabela e não é disparado.

A conduta de todo subagente está em [conduta.md](conduta.md).

**Contrato rico:** ao **criar** um corte, preencher agentes, restrições, andamento e
testes com detalhe executável (rotas, protocolos, cenários, comandos de prova).
O subagente não herda o chat do orquestrador — o arquivo da linha é a única fonte.
Guia: [guia-contrato-rico.md](guia-contrato-rico.md); moldes: [`_modelo/agentes/`](_modelo/agentes/README.md).

## Agente principal

O agente principal desta conversa é o orquestrador. Ele coordena e gerencia os subagentes: prepara o ambiente, dispara as ondas, espera cada onda, analisa o retorno e marca o andamento. Subagente executa a linha do próprio arquivo. Onda, andamento e fechamento ficam com o agente principal.

**Depois da autorização do proprietário**, o orquestrador **leva o workflow até o fim** na sessão: próxima onda aberta, passo 5 se prova falhar, Fechamento técnico e checklist de aceite pronto. **Não** pedir “devo continuar?” entre ondas. Parar só com workflow fechado, bloqueio real documentado ou o proprietário interrompendo. Rule `.cursor/rules/workflow-auto.mdc`.

## Disparar

Disparar um workflow é esta ordem, executada pelo agente principal. Andamento já marcado permanece. A ordem retoma no primeiro grupo desmarcado. Se esse grupo é uma onda e a anterior já está marcada, a análise breve da anterior vem antes do disparo.

1. Preparar o ambiente dos subagentes. Ler o README e o andamento do corte. Executar cada grupo Preparação que antecede a primeira onda ainda aberta, pelo trecho de `preparacao-ondas.md`.
   Pronto quando o critério de cada trecho vale e a caixa desse grupo está marcada.
2. Disparar a primeira onda ainda aberta. No mesmo turno, um subagente por arquivo cujo item está desmarcado. O prompt é o bloco "Como disparar" do README do corte.
   Pronto quando o turno de disparo contém um subagente por item desmarcado dessa onda.
3. Aguardar a finalização dessa onda. Analisar o retorno em poucas frases: o que cada relatório confirma, o que falta, e se a onda seguinte ainda cabe no corte. Marcar o item cujo relatório cobre cada conclusão do agente e cuja seção `Retorno da situação` está no arquivo da linha. Item incompleto permanece desmarcado, com a falha na linha de baixo.
   Pronto quando a análise está na resposta do agente principal e o andamento dessa onda reflete o que voltou.
   Se a onda recém-concluída for de **verificação, validação ou teste** e ficar incompleta, o passo 5 vem antes de continuar o andamento planejado.
4. Seguir o andamento. Para cada onda ainda aberta, disparar, esperar e analisar antes da próxima. Preparação nomeada entre ondas entra antes da onda que ela abre. O grupo Fechamento entra depois da última onda: o agente principal roda os comandos listados nele, **consolida** `testes-manuais.md` (aceite final) e informa ao proprietário que o checklist manual está pronto para execução.
   Pronto quando o andamento está inteiro marcado, ou quando um relatório deixa o grupo seguinte fechado.
5. **Falha em onda de verificação, validação ou teste.** Quando uma onda cuja entrega principal é provar o corte — testes PHPUnit, checagem na HML, comandos do Fechamento, ou agente cuja linha só valida o trabalho anterior — termina com item desmarcado, prova vermelha ou relatório que deixa a verificação incompleta, o agente principal não trata o workflow como fechado. Ele abre **uma ou duas ondas novas** no contrato do corte e as dispara assim que os pré-requisitos permitirem (correção antes de revalidação quando forem duas ondas).
   - **Uma onda:** correção do que a verificação reprovou e nova validação no mesmo turno, quando o escrito couber numa linha coerente (poucos caminhos, mesmo critério de prova da onda que falhou).
   - **Duas ondas:** (1) correções necessárias nas superfícies já donas do corte; (2) repetir a verificação, validação ou teste que falhou, com o mesmo critério da onda original.
   Para abrir as ondas: atualizar a tabela de agentes do `README.md` do corte, criar ou ajustar arquivos em `agentes/`, registrar grupos em `andamento.md` e, se precisar, trechos em `preparacao-ondas.md`. Cada onda nova mantém caminhos de escrita disjuntos entre agentes do mesmo turno. Depois de registrar o contrato, retomar o passo 1 neste arquivo a partir da primeira onda nova ainda aberta.
   Pronto quando o contrato lista as ondas novas, o andamento as reflete, e o disparo delas já ocorreu ou está bloqueado por falta explícita (dado, ambiente, confirmação) descrita na resposta do agente principal.

## Índice

| id | Estado | Corte | Corpo |
| --- | --- | --- | --- |
| 01 | arquivado | Vendas com item de preço unitário zero nas empresas 114, 115 e 116 | [arquivados/01-vendas-unitario-zero](arquivados/01-vendas-unitario-zero/README.md) |
| 03 | arquivado | Mapeamento da Reforma Tributária do Consumo e do Regime Normal | [arquivados/03-mapeamento-rtc-regime-normal](arquivados/03-mapeamento-rtc-regime-normal/README.md) |
| 02 | arquivado | LogService em Vendas, Produtos, Pedidos e Orçamentos | [arquivados/02-logservice-comercial](arquivados/02-logservice-comercial/README.md) |
| 04 | arquivado | LogService em Venda Rápida, PDV Online e PDV Offline (Sync V2) | [arquivados/04-logservice-venda-pdv](arquivados/04-logservice-venda-pdv/README.md) |
| 05 | arquivado | LogService em Caixas, Contas a Receber, Contas a Pagar e Romaneios | [arquivados/05-logservice-caixas-financeiro-romaneios](arquivados/05-logservice-caixas-financeiro-romaneios/README.md) |
| 06 | arquivado | LogService no módulo Fiscal (exceto MD-e) | [arquivados/06-logservice-fiscal](arquivados/06-logservice-fiscal/README.md) |
| 07 | arquivado | Regime Normal — cadastro CRT/CST e XML de ICMS (Fases 2–3 do WF03) | [arquivados/07-regime-normal-cadastro-xml-icms](arquivados/07-regime-normal-cadastro-xml-icms/README.md) |
| 08 | arquivado | Vínculos de romaneio no Romaneio Novo: exclusão total de vínculos, movimento de venda de romaneio aberto e LogService | [arquivados/08-vinculos-romaneio-novo](arquivados/08-vinculos-romaneio-novo/README.md) |
| 09 | arquivado | Correção dos erros reais de edição de vendas observados na produção | [arquivados/09-correcao-erros-vendas-producao](arquivados/09-correcao-erros-vendas-producao/README.md) |
| 10 | arquivado | Captura de XML rejeitado e diagnóstico da NF-e — venda 1324637 | [arquivados/10-captura-xml-rejeitado-nfe](arquivados/10-captura-xml-rejeitado-nfe/README.md) |
| 11 | arquivado | Logs, catches e erros em NF-e/NFC-e | [arquivados/11-logs-nfe-nfce](arquivados/11-logs-nfe-nfce/README.md) |
| 12 | arquivado | LogSistema completo, payload/raw de erros e try/catch nos controllers operacionais | [arquivados/12-logs-catches-operacoes](arquivados/12-logs-catches-operacoes/README.md) |
| 13 | arquivado | PDV Off Sync — suporte offline-first (ERP / testes manuais par do PDV WF01) | [arquivados/13-pdv-off-sync-offline-first](arquivados/13-pdv-off-sync-offline-first/README.md) |
| 14 | aberto | Erros produção 26/11 — combustível NFC-e avulsa, ICMS monofásico NFC-e, `Clientes::listarAjax` | [14-correcao-erros-fiscal-combustivel-2026-11-26](14-correcao-erros-fiscal-combustivel-2026-11-26/README.md) |
| 15 | arquivado | Grupo CRT misto — perfil híbrido (matriz RN, filiais SN, produtos compartilhados) | [arquivados/15-grupo-crt-misto-perfil-hibrido](arquivados/15-grupo-crt-misto-perfil-hibrido/README.md) |
| 16 | arquivado | Reposições — entrada XML fiscal completa, RTC e devolução de compra SN/RN | [arquivados/16-reposicoes-entrada-devolucao-rtc-rn](arquivados/16-reposicoes-entrada-devolucao-rtc-rn/README.md) |
| 17 | arquivado | Simples Nacional híbrido — opção IBS/CBS fora do DAS (NT 2026.005) | [arquivados/17-simples-nacional-hibrido](arquivados/17-simples-nacional-hibrido/README.md) |
| 18 | arquivado | Guia de Uso R3 Gestão — atualização com base em módulos utilizados (PROD) | [arquivados/18-guia-uso-r3-gestao](arquivados/18-guia-uso-r3-gestao/README.md) |
| 19 | arquivado | Conexões do harness — mapa de contexto, mem-local e índices para agentes | [arquivados/19-harness-conexoes-contexto](arquivados/19-harness-conexoes-contexto/README.md) |
| 20 | arquivado | LogService e try/catch — cobertura global (controllers, services, views ativas) | [arquivados/20-logservice-cobertura-global](arquivados/20-logservice-cobertura-global/README.md) |
| 21 | arquivado | Emissão em Contingência (config, aviso SEFAZ, numeração atômica, NF-e/NFC-e/Avulsas, Controle Fiscal individual/lote e bateria robusta) | [arquivados/21-emissao-contingencia](arquivados/21-emissao-contingencia/README.md) |
| 22 | arquivado | Erros produção 11–14/12 — `Cartoes::compensar`, reserva idempotente PDV Sync V2, `corrigir_recebimento` estoque e certificado A1 legado NFC-e | [arquivados/22-correcao-erros-prod-2026-12-14](arquivados/22-correcao-erros-prod-2026-12-14/README.md) |
| 23 | arquivado | Devolução de entrada — Regime Normal + RTC (IBS/CBS), `LogService`, preview DANFE/XML e vínculo de estoque (`xml_nitem`) | [arquivados/23-devolucao-entrada-rtc-preview-log](arquivados/23-devolucao-entrada-rtc-preview-log/README.md) |
| 24 | arquivado | Cadastro opcional do contador na empresa (`empresas`) e leitura no registro `0100` do SPED Fiscal | [arquivados/24-cadastro-contador-sped](arquivados/24-cadastro-contador-sped/README.md) |
| 25 | arquivado | Auditoria e otimização do harness de agentes | [arquivados/25-harness-eficiencia](arquivados/25-harness-eficiencia/README.md) |
| 26 | arquivado | Correção completa do financeiro de OS Simples | [arquivados/26-correcao-os-simples-financeiro](arquivados/26-correcao-os-simples-financeiro/README.md) |
| 27 | arquivado | Uso e Consumo em Venda Rápida, PDV Online e Relatórios | [arquivados/27-uso-consumo-venda-relatorios](arquivados/27-uso-consumo-venda-relatorios/README.md) |
| 28 | arquivado | Correção dos bugs do PDV e recebimentos | [arquivados/28-correcao-bugs-pdv-recebimentos](arquivados/28-correcao-bugs-pdv-recebimentos/README.md) |
| 29 | arquivado | Recebimento de Conta a Receber (Fiado/Crediário) em Voucher — empresa 131 | [arquivados/29-recebimento-cr-fiado-voucher](arquivados/29-recebimento-cr-fiado-voucher/README.md) |
| 30 | arquivado | Reformulação total do Sistema de Controle de Acesso (Módulos + Controle de Usuário) | [arquivados/30-reformulacao-controle-acesso](arquivados/30-reformulacao-controle-acesso/README.md) |
| 31 | arquivado | Performance do `/inicio` e Polling Unificado | [arquivados/31-performance-inicio-polling-unificado](arquivados/31-performance-inicio-polling-unificado/README.md) |
| 32 | aberto | Separação e supervisão matriz/filiais (vendas, estoque, cadastros) | [32-separacao-supervisao-matriz-filiais](32-separacao-supervisao-matriz-filiais/README.md) |
| 33 | aberto | Revisão e refatoração dos módulos e flags de permissão (`Secure` / Admin, descendente do WF30) | [33-revisao-refatoracao-modulos-permissoes](33-revisao-refatoracao-modulos-permissoes/README.md) |
| 34 | aberto | Pacote de Melhorias R3 Gestão — 15 frentes optativas (Caixa, Cartões, Pagamentos, Contas a Pagar, Asaas, OS Simples, Comodato, Agenda, R3 Chat) | [34-pacote-melhorias-gestao](34-pacote-melhorias-gestao/README.md) |
| 35 | arquivado | Módulo Logs da Empresa (`sistema_logs_empresa`, leitura diária sob demanda do `LogService`, nomes resolvidos, destaques JSON e `Secure`) | [arquivados/35-modulo-logs-empresa](arquivados/35-modulo-logs-empresa/README.md) |
| 36 | arquivado | Aba de Atualizações para Clientes (`atualizacoes` pública por data + label, API CRUD aberta e skill `r3-atualizacoes`) | [arquivados/36-modulo-atualizacoes-cliente](arquivados/36-modulo-atualizacoes-cliente/README.md) |
| 37 | aberto | Repasse da Taxa de Cartão para o Cliente (opção por pagamento + padrão operadora/forma; compensação com taxa R\$ 0,00 mantendo `data_prevista` e baixa CR) | [37-repasse-taxa-cartao-cliente](37-repasse-taxa-cartao-cliente/README.md) |
| 38 | aberto | Bonificação na O.S. Simples (`eh_bonificacao`: seletor Normal/Bonificação nos pagamentos, sem gerar Contas a Receber e com diferenciação visual/filtro) | [38-bonificacao-os-simples](38-bonificacao-os-simples/README.md) |
| 39 | aberto | Alíquota interestadual no perfil de tributação (`aliquota_icms_interestadual`), prioridade sobre fallback, dispensa de CSOSN/CST isento e segunda confirmação na pré-validação NF-e | [39-aliquota-interestadual-perfil-prevalidacao](39-aliquota-interestadual-perfil-prevalidacao/README.md) |
| 40 | aberto | Usuário Único Multi-Empresa (`login_empresas`) e fim definitivo de múltiplos logins e `esse_usuario_e_admin` | [40-usuario-unico-multi-empresa](40-usuario-unico-multi-empresa/README.md) |
| 41 | aberto | Puxar e editar vendas finalizadas no PDV Online (reabrir no carrinho principal e atualizar ao finalizar) | [41-pdv-online-reabrir-editar-venda](41-pdv-online-reabrir-editar-venda/README.md) |
| 42 | aberto | Atacadista BA — flag emitente, motor ICMS item, emissão XML, SPED e regressão Batata | [42-atacadista-ba-suporte-definitivo](42-atacadista-ba-suporte-definitivo/README.md) |

## Arquivamento

Corte com o Fechamento marcado vira `arquivado`: mover a pasta para
`arquivados/`, atualizar o Corpo na linha do índice e marcar o Estado. O `id`
não se reutiliza — o corte novo segue o número seguinte ao último id. As
referências internas do corte arquivado não são reescritas: são registro
histórico. Referências de documento vivo apontam o caminho em `arquivados/`.

## Peças

| Arquivo | Quem mexe | Função |
| --- | --- | --- |
| `README.md` | quem abre o corte; o agente principal lê | Escopo, ondas, dono de cada caminho, bloco de disparo |
| `00-restricoes-comuns.md` | quem abre o corte | O que este corte acrescenta à conduta |
| `preparacao-ondas.md` | o agente principal executa | Stub e rota para agentes da onda escreverem arquivos diferentes |
| `andamento.md` | o agente principal marca | Quadro do ciclo |
| `testes-manuais.md` | quem abre o corte; subagentes por onda; agente principal no Fechamento | Testes reais, regressão recursiva e aceite do **proprietário**; ver governança |
| `superficies-regressao.md` | quem abre o corte; agente principal no Fechamento | Matriz de fluxos adjacentes a re-testar ([norma](testes-reais-e-regressao.md)) |
| `agentes/<nn>-<linha>.md` | o subagente executa | Uma linha de trabalho (contrato rico — ver [guia-contrato-rico.md](guia-contrato-rico.md)) |

### Testes manuais, reais e regressão

Corpo: [testes-reais-e-regressao.md](testes-reais-e-regressao.md). Molde:
[`_modelo/testes-manuais.md`](_modelo/testes-manuais.md),
[`_modelo/superficies-regressao.md`](_modelo/superficies-regressao.md).

1. Ao **criar** o workflow, copiar os moldes; em `testes-manuais.md`, uma seção
   `## Onda N` por onda e as seções **Testes reais (sistema)** e **Regressão
   recursiva**; preencher `superficies-regressao.md` (ex.: RN alterado → caso SN).
2. **Subagente** ao fechar a linha: atualizar **apenas** a seção da própria onda;
   exercitar o sistema na HML quando a linha tocar `app/` ou tela; marcar `[x]`
   em testes reais com evidência; citar no relatório de conclusão.
3. **Agente principal** no **Fechamento**: linhas de risco alto/médio da matriz
   cobertas em regressão; consolidar `## Aceite final do proprietário`.
4. O **proprietário** executa o aceite **depois** do Fechamento técnico. O
   workflow só arquiva com Fechamento marcado; registro em `testes-manuais.md`.

Não fechar corte só com PHPUnit: cada onda que altera comportamento precisa
prova de **uso real** documentada, salvo justificativa explícita no README do corte.

Contrato que só parte dos agentes lê (interface, visual, emenda) entra como arquivo numerado ao lado do README. O bloco de disparo e o ponto de entrada de quem o usa citam esse arquivo, entre as restrições e o arquivo do agente.

## Onda

Uma onda é o conjunto de agentes que gravam no mesmo turno. Dois agentes da mesma onda publicam listas de caminhos disjuntas. A onda seguinte começa quando a anterior está marcada e a análise breve dela já está na resposta do agente principal.

Um caminho tem um dono por onda. Caminho compartilhado (rota, stub, include) pertence ao agente principal, no `preparacao-ondas.md`.

### Agente fixo numa onda

Onda cujo papel coincide com um agente fixo de `.cursor/agents/`
(`revisor-codigo`, `testador-ui-hml`) pode disparar o agente fixo no lugar do
subagente ad-hoc. O corte continua criando o arquivo da linha em `agentes/`,
mas ele carrega só o que é do corte: o que verificar, fixtures, comandos e
critérios específicos. Procedimento, cerimonial e forma de relatório são do
agente fixo. Nos arquivos `.cursor/agents/revisor-codigo.md` e
`testador-ui-hml.md`, o frontmatter usa **`readonly: false`** para forçar
**Agent mode** no disparo (shell, browser, PHPUnit) — **proibido** revisão/teste
UI do workflow só em Ask/Plan. O subagente **não corrige** código de produto;
quem grava `Retorno da situação` no arquivo da linha continua sendo o agente
principal, com o relatório recebido na resposta.

### Verificação, validação e teste

Onda de **verificação** exercita fluxo ou ambiente (por exemplo HML, equivalência log × banco). Onda de **validação** ou **teste** aplica critério automático ou estático (PHPUnit, `php -l`, tabela de comandos do agente). O **Fechamento** do `andamento.md` conta como validação conjunta.

Falha nessas ondas não encerra o workflow: o agente principal segue o passo 5 da seção Disparar. Ondas de correção devolvem o critério que a verificação original pedia; ondas de revalidação repetem esse critério sem afrouxá-lo. Subagente de verificação não corrige implementação fora da própria linha — a correção pertence à onda de correção (ou à onda única que junta correção e nova prova).
