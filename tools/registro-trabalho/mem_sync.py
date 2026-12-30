"""Espelha ficha YAML na collection agent_trabalho (mem-local), se a pilha estiver acessível."""

from __future__ import annotations

import os
import subprocess
import sys
from pathlib import Path
from typing import Any

PROJECT_ID = "r3-gestao-nouveau"
COLLECTION = "agent_trabalho"

DEFAULT_MEM_LOCAL_ROOT = Path(
    os.environ.get(
        "MEM_LOCAL_ROOT",
        "/run/media/luan/Geral/Documentos/Projetos/mem-local",
    )
)
SYNC_ONCE = Path(__file__).resolve().parent / "sync_once.py"


def _parse_ficha(text: str) -> dict[str, Any]:
    def field(key: str) -> str:
        import re

        m = re.search(rf"^{key}:\s*(.+)$", text, re.M)
        if not m:
            return ""
        val = m.group(1).strip()
        if val == "null":
            return ""
        if val.startswith('"') and val.endswith('"'):
            return val[1:-1].replace('\\"', '"')
        return val

    modulos: list[str] = []
    import re

    mm = re.search(
        r"escopo:\n(?:.*\n)*?  modulos:\n((?:    - .+\n|    \[\]\n)?)",
        text,
    )
    if mm:
        for line in mm.group(1).splitlines():
            line = line.strip()
            if line.startswith("- "):
                modulos.append(line[2:].strip('"'))

    modulo = modulos[0] if modulos else ""

    workflow = ""
    wm = re.search(r"^  workflow_id:\s*(.+)$", text, re.M)
    if wm:
        workflow = wm.group(1).strip().strip('"')
        if workflow == "null":
            workflow = ""

    demanda = ""
    dm = re.search(r"^  demanda_id:\s*(.+)$", text, re.M)
    if dm:
        demanda = dm.group(1).strip().strip('"')
        if demanda == "null":
            demanda = ""

    branch = ""
    bm = re.search(r"^  branch:\s*(.+)$", text, re.M)
    if bm:
        branch = bm.group(1).strip().strip('"')
        if branch == "null":
            branch = ""

    agente = "cursor"
    am = re.search(r"^  tipo:\s*(.+)$", text, re.M)
    if am:
        agente = am.group(1).strip().strip('"') or "cursor"

    work_id = field("id")
    titulo = field("titulo")
    status = field("status")
    iniciado = field("iniciado_em")
    terminado = field("terminado_em")

    ficha_rel = ""
    if work_id:
        ficha_rel = f"docs/dev/autoaprendizagem/trabalho/fichas/{work_id}.yaml"

    return {
        "id": work_id,
        "titulo": titulo,
        "status": status,
        "iniciado_em": iniciado,
        "terminado_em": terminado or "",
        "modulo": modulo,
        "demanda_id": demanda,
        "workflow_id": workflow,
        "ficha": ficha_rel,
        "branch": branch,
        "agente_tipo": agente,
    }


def sync_ficha_file(ficha_path: Path) -> tuple[bool, str]:
    """Retorna (ok, mensagem). Falha não deve abortar o registro Git."""
    if not ficha_path.is_file():
        return False, f"ficha inexistente: {ficha_path}"

    root = DEFAULT_MEM_LOCAL_ROOT
    venv_py = root / ".venv/bin/python"
    if not venv_py.is_file():
        return False, "mem-local .venv não encontrado (MEM_LOCAL_ROOT); use MCP upsert_collection_entry"

    env = {**os.environ, "MEM_LOCAL_ROOT": str(root), "PYTHONPATH": str(root)}
    try:
        out = subprocess.run(
            [str(venv_py), str(SYNC_ONCE), str(ficha_path)],
            cwd=str(root),
            env=env,
            capture_output=True,
            text=True,
            timeout=120,
            check=False,
        )
    except (OSError, subprocess.SubprocessError) as exc:
        return False, f"mem-local: {exc}"

    if out.returncode == 0:
        line = (out.stdout or "").strip().splitlines()[-1:] or [""]
        return True, line[0] or f"collection {COLLECTION}"

    err = (out.stderr or out.stdout or "erro desconhecido").strip()
    return False, f"mem-local: {err}"