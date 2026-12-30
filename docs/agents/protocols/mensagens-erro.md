# Mensagens de erro específicas

## Gatilho

Criar ou alterar código que:

1. Devolva erro ao usuário (JSON, HTML, flash, resposta de API);
2. Lance ou capture exceção com mensagem voltada ao operador (`DomainException`,
   `InvalidArgumentException` ou equivalente de validação);
3. Defina texto de fallback em `catch` ou em ramo de falha (`message`,
   `mensagem`, `error`, `erro`).

## Atribuição

| Peça | Responsabilidade |
| --- | --- |
| Service / regra de negócio | Origem da mensagem: **o que** falhou, **onde** e **por quê** na linguagem do operador |
| Controller / handler HTTP | Propagar mensagem específica conhecida; não substituir por texto vago |
| View / JS | Exibir a mensagem retornada pela API/sessão; fallback genérico só se a resposta não enviou detalhe |
| `catch` operacional | Registrar detalhe técnico via `log_message('error', ...)` sem expor segredos/tokens; resposta ao usuário **específica no limite do que é seguro expor** |

## Proibido

1. Usar mensagem **genérica como única informação**, por exemplo:
   - “Ocorreu um erro inesperado”;
   - “Algo deu errado”;
   - “Erro inesperado” / “Erro genérico” sem campo, etapa, entidade ou causa.
2. Em falha **já classificada** (validação, `DomainException`, transição de status
   inválida, retorno HTTP da API do Gestão/Chat), trocar ou mascarar a causa por
   texto vago.
3. `catch` que devolve `$e->getMessage()` de exceção técnica interna ao usuário
   quando a mensagem expõe caminho de arquivo, SQL, token JWT, `API_SECRET` ou
   stack trace; nesse caso, registrar com `log_message` e devolver mensagem
   contextualizada e segura ao operador.

## Obrigatório

1. **Especificidade máxima possível** na mensagem exibida ou retornada:
   - validação: campo, regra ou limite violado;
   - entidade: demanda, subtarefa, anexo, usuário, cliente, tipo, notificação;
   - etapa: transição de status, envio para validação, sincronização com o Gestão, upload de anexo;
   - integração: motivo retornado pela API externa quando seguro (nunca tokens ou headers).
2. **Condição esperada de domínio** → exceção de domínio/validação com frase acionável.
3. **Falha imprevista** → no `log_message('error', ...)`: contexto, arquivo/linha e ids relevantes (sem segredos); para o usuário: mínimo de **módulo + ação + contexto**.

## Alterar este protocolo

Texto da regra: editar este arquivo. Gatilho: atualizar também o índice em
`docs/agents/protocols/README.md`, a linha em `AGENTS.md` e o frontmatter de
`.cursor/rules/protocolo-mensagens-erro.mdc`.
