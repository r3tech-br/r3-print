#!/usr/bin/env python3
"""Uso interno: upsert agent_trabalho a partir de ficha (venv mem-local)."""

from __future__ import annotations

import sys
from pathlib import Path

from mem_sync import _parse_ficha, COLLECTION, PROJECT_ID

ROOT = Path(
    __import__("os").environ.get(
        "MEM_LOCAL_ROOT",
        "/run/media/luan/Geral/Documentos/Projetos/mem-local",
    )
)
if str(ROOT) not in sys.path:
    sys.path.insert(0, str(ROOT))


def main() -> int:
    ficha = Path(sys.argv[1])
    text = ficha.read_text(encoding="utf-8")
    fields = _parse_ficha(text)
    if not fields.get("id"):
        print("ficha sem id", file=sys.stderr)
        return 1
    modulo = fields.get("modulo") or "geral"
    tags = ["registro-trabalho", modulo]
    content = (
        f"Trabalho {fields['status']}: {fields['titulo']} — {modulo} — id {fields['id']}"
    )
    from src.config import configure_logging, load_settings, prepare_process_env
    from src.memory.manager import MemoryManager

    prepare_process_env()
    settings = load_settings()
    configure_logging(settings)
    mgr = MemoryManager(settings)
    mgr.upsert_entry(
        COLLECTION,
        fields["id"],
        fields=fields,
        content=content,
        scope="project",
        project_id=PROJECT_ID,
        memory_type="fato",
        tags=tags,
    )
    print(f"ok {fields['id']}")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())