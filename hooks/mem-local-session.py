#!/usr/bin/env python3
"""Aviso de sessão: memória persistente mem-local.

Emitido no sessionStart. O texto é a fonte do contexto de hooks da sessão;
deve permanecer alinhado à regra `.cursor/rules/mem-local.mdc`.
"""

from pathlib import Path

projeto = Path.cwd().name

print(
    "mem-local está disponível pelo MCP mem-local.\n"
    f"Projeto desta janela: {projeto}. A busca já inclui memórias global.\n"
    "Busque com search_memories só quando a busca pode agregar utilidade à "
    "decisão — não por rotina nem por formalidade (contrato Sync V2, fluxo "
    "fiscal NFC-e, regra espelhada do ERP, demanda citada, decisão entre "
    "abordagens).\n"
    "Grave com save_memory só decisão, convenção, preferência ou correção que "
    "ainda vale numa sessão nova. scope project para este repositório e scope "
    "global para o que vale em qualquer projeto. Não grave segredo.\n"
    "Se a pilha estiver desligada, peça para rodar mem-local on."
)
