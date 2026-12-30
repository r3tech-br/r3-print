#!/usr/bin/env python3
"""Registro de trabalho dos agentes — fichas YAML + INDICE.md (sem mem-local)."""

from __future__ import annotations

import argparse
import re
import subprocess
import sys
import unicodedata
from datetime import datetime, timezone, timedelta
from pathlib import Path

from mem_sync import sync_ficha_file

REPO_ROOT = Path(__file__).resolve().parents[2]
TRABALHO = REPO_ROOT / "docs/dev/autoaprendizagem/trabalho"
FICHAS = TRABALHO / "fichas"
INDICE = TRABALHO / "INDICE.md"
MODELO = TRABALHO / "_modelo-trabalho.yaml"
ATIVO = TRABALHO / ".ativo"

STATUSES = frozenset(
    {
        "planejado",
        "em_andamento",
        "pausado",
        "concluido",
        "cancelado",
        "superseded",
    }
)
VALIDACOES = frozenset({"pendente", "ok", "falhou", "nao_aplicavel"})

try:
    TZ = datetime.now().astimezone().tzinfo
except Exception:
    TZ = timezone(timedelta(hours=-3))


def now_iso() -> str:
    return datetime.now(TZ).strftime("%Y-%m-%dT%H:%M:%S%z")


def today() -> str:
    return datetime.now(TZ).strftime("%Y-%m-%d")


def git_branch() -> str:
    try:
        out = subprocess.run(
            ["git", "rev-parse", "--abbrev-ref", "HEAD"],
            cwd=REPO_ROOT,
            capture_output=True,
            text=True,
            timeout=5,
            check=False,
        )
        if out.returncode == 0:
            return out.stdout.strip()
    except (OSError, subprocess.SubprocessError):
        pass
    return ""


def read_ativo() -> str | None:
    if not ATIVO.is_file():
        return None
    val = ATIVO.read_text(encoding="utf-8").strip()
    return val or None


def write_ativo(work_id: str) -> None:
    TRABALHO.mkdir(parents=True, exist_ok=True)
    ATIVO.write_text(work_id + "\n", encoding="utf-8")


def clear_ativo() -> None:
    if ATIVO.is_file():
        ATIVO.unlink()


def resolve_work_id(explicit: str | None) -> str:
    if explicit:
        return explicit
    ativo = read_ativo()
    if ativo:
        return ativo
    print(
        "erro: informe --id ou abra/retome um trabalho (abrir/retomar gravam .ativo)",
        file=sys.stderr,
    )
    sys.exit(1)


def sync_mem(work_id: str, quiet: bool = False) -> None:
    ok, msg = sync_ficha_file(ficha_path(work_id))
    if ok:
        if not quiet:
            print(f"mem-local: {msg}")
    else:
        print(f"aviso: {msg}", file=sys.stderr)


def slugify(text: str, max_len: int = 48) -> str:
    text = unicodedata.normalize("NFKD", text)
    text = "".join(c for c in text if not unicodedata.combining(c))
    text = text.lower()
    text = re.sub(r"[^a-z0-9]+", "-", text).strip("-")
    if not text:
        text = "trabalho"
    return text[:max_len].rstrip("-")


def yaml_quote(s: str) -> str:
    if not s:
        return '""'
    if re.search(r'[:\n#"\'\\]', s) or s.strip() != s:
        esc = s.replace("\\", "\\\\").replace('"', '\\"')
        return f'"{esc}"'
    return s


def yaml_list(items: list[str], indent: int = 2) -> str:
    if not items:
        return "[]"
    pad = " " * indent
    lines = [f"{pad}- {yaml_quote(x)}" for x in items]
    return "\n".join(lines)


def read_modelo() -> str:
    if MODELO.is_file():
        return MODELO.read_text(encoding="utf-8")
    return ""


def ficha_path(work_id: str) -> Path:
    return FICHAS / f"{work_id}.yaml"


def write_iniciar_ficha(
    work_id: str,
    titulo: str,
    modulo: str,
    demanda_id: str | None,
    workflow_id: str | None,
    branch: str | None,
    agente: str,
) -> None:
    FICHAS.mkdir(parents=True, exist_ok=True)
    path = ficha_path(work_id)
    if path.exists():
        print(f"erro: ficha já existe: {path}", file=sys.stderr)
        sys.exit(1)
    started = now_iso()
    modulos = [modulo] if modulo else []
    body = f"""id: {work_id}
titulo: {yaml_quote(titulo)}
status: em_andamento

iniciado_em: {yaml_quote(started)}
terminado_em: null

contexto:
  demanda_id: {yaml_quote(demanda_id or "") or "null"}
  workflow_id: {yaml_quote(workflow_id or "") or "null"}
  branch: {yaml_quote(branch or "") or "null"}
  sessao_ref: null

agente:
  tipo: {yaml_quote(agente)}
  onda: null
  responsavel: null

escopo:
  modulos:
{yaml_list(modulos, 4) if modulos else "    []"}
  arquivos: []
  tags: []

eventos:
  - em: {yaml_quote(started)}
    nota: Registro aberto via registro_trabalho.py

resultado:
  resumo: null
  validacao: pendente
  commits: []
  pr: null
  prova: []

relacionado:
  supersede: null
  superseded_by: null
  licoes: []
  demanda_url: null
"""
    path.write_text(body, encoding="utf-8")


def upsert_indice_row(
    work_id: str,
    titulo: str,
    status: str,
    inicio: str,
    fim: str,
    agente: str,
    demanda: str,
) -> None:
    if not INDICE.is_file():
        print(f"erro: INDICE não encontrado: {INDICE}", file=sys.stderr)
        sys.exit(1)
    rel = f"fichas/{work_id}.yaml"
    demanda_disp = demanda or "—"
    inicio_disp = inicio[:10] if inicio else "—"
    fim_disp = fim[:10] if fim else "—"
    row = (
        f"| {work_id} | {titulo} | {status} | {inicio_disp} | {fim_disp} "
        f"| {agente} | {demanda_disp} | [ficha]({rel}) |"
    )
    text = INDICE.read_text(encoding="utf-8")
    pattern = re.compile(r"^\| " + re.escape(work_id) + r" \|.*$", re.M)
    if pattern.search(text):
        text = pattern.sub(row, text, count=1)
    else:
        marker = "Legenda de status:"
        if marker in text:
            text = text.replace(marker, row + "\n\n" + marker)
        else:
            text = text.rstrip() + "\n" + row + "\n"
    INDICE.write_text(text, encoding="utf-8")


def parse_simple_field(text: str, key: str) -> str | None:
    m = re.search(rf"^{key}:\s*(.+)$", text, re.M)
    if not m:
        return None
    val = m.group(1).strip()
    if val == "null":
        return None
    if val.startswith('"') and val.endswith('"'):
        return bytes(val[1:-1], "utf-8").decode("unicode_escape")
    return val


def cmd_iniciar(args: argparse.Namespace) -> None:
    slug = slugify(args.titulo)
    work_id = args.id or f"{today()}-{slug}"
    branch = args.branch or git_branch()
    write_iniciar_ficha(
        work_id,
        args.titulo,
        args.modulo or "",
        args.demanda_id,
        args.workflow,
        branch,
        args.agente,
    )
    upsert_indice_row(
        work_id,
        args.titulo,
        "em_andamento",
        today(),
        "",
        args.agente,
        args.demanda_id or "",
    )
    write_ativo(work_id)
    sync_mem(work_id)
    print(work_id)
    print(f"ficha: {ficha_path(work_id).relative_to(REPO_ROOT)}")


def append_evento(path: Path, nota: str) -> None:
    text = path.read_text(encoding="utf-8")
    if "eventos:" not in text:
        print("erro: ficha sem bloco eventos", file=sys.stderr)
        sys.exit(1)
    stamp = now_iso()
    block = f"  - em: {yaml_quote(stamp)}\n    nota: {yaml_quote(nota)}\n"
    text = re.sub(
        r"(eventos:\n)((?:  - .+\n(?:    .+\n)*)*)",
        lambda m: m.group(1) + m.group(2) + block,
        text,
        count=1,
    )
    path.write_text(text, encoding="utf-8")


def cmd_evento(args: argparse.Namespace) -> None:
    work_id = resolve_work_id(getattr(args, "id", None) or None)
    path = ficha_path(work_id)
    if not path.is_file():
        print(f"erro: ficha inexistente: {path}", file=sys.stderr)
        sys.exit(1)
    append_evento(path, args.nota)


def cmd_abrir(args: argparse.Namespace) -> None:
    """Só o agente informa título (+ módulo/demanda opcionais); o resto é automático."""
    ns = argparse.Namespace(
        titulo=args.titulo,
        modulo=args.modulo or "",
        demanda_id=args.demanda_id or "",
        workflow=args.workflow or "",
        branch="",
        agente="cursor",
        id=args.id or "",
    )
    cmd_iniciar(ns)


def cmd_marco(args: argparse.Namespace) -> None:
    ns = argparse.Namespace(id=args.id or None, nota=args.nota)
    cmd_evento(ns)


def cmd_encerrar(args: argparse.Namespace) -> None:
    work_id = resolve_work_id(args.id or None)
    ns = argparse.Namespace(
        id=work_id,
        status=args.status,
        resumo=args.resumo,
        validacao=args.validacao or ("ok" if args.status == "concluido" else ""),
    )
    cmd_fechar(ns)


def cmd_retomar(args: argparse.Namespace) -> None:
    path = ficha_path(args.id)
    if not path.is_file():
        print(f"erro: ficha inexistente: {path}", file=sys.stderr)
        sys.exit(1)
    text = path.read_text(encoding="utf-8")
    if parse_simple_field(text, "status") not in {"em_andamento", "pausado", "planejado"}:
        text = re.sub(
            r"^status:.*$",
            "status: em_andamento",
            text,
            count=1,
            flags=re.M,
        )
        path.write_text(text, encoding="utf-8")
        titulo = parse_simple_field(text, "titulo") or args.id
        inicio = parse_simple_field(text, "iniciado_em") or today()
        agente_m = re.search(r"^  tipo:\s*(.+)$", text, re.M)
        agente = (agente_m.group(1).strip() if agente_m else "cursor").strip('"')
        demanda_m = re.search(r"^  demanda_id:\s*(.+)$", text, re.M)
        dem = demanda_m.group(1).strip().strip('"') if demanda_m else ""
        if dem in ("null", ""):
            dem = ""
        upsert_indice_row(args.id, titulo, "em_andamento", inicio, "", agente, dem)
        sync_mem(args.id)
    write_ativo(args.id)
    nota = args.nota or "Retomado nesta sessão"
    append_evento(path, nota)
    print(args.id)


def cmd_fechar(args: argparse.Namespace) -> None:
    work_id = resolve_work_id(getattr(args, "id", None) or None)
    if args.status not in STATUSES:
        print(f"erro: status inválido: {args.status}", file=sys.stderr)
        sys.exit(1)
    if args.validacao and args.validacao not in VALIDACOES:
        print(f"erro: validacao inválida: {args.validacao}", file=sys.stderr)
        sys.exit(1)
    path = ficha_path(work_id)
    if not path.is_file():
        print(f"erro: ficha inexistente: {path}", file=sys.stderr)
        sys.exit(1)
    text = path.read_text(encoding="utf-8")
    text = re.sub(
        r"^status:.*$",
        f"status: {args.status}",
        text,
        count=1,
        flags=re.M,
    )
    term = now_iso() if args.status in {"concluido", "cancelado", "superseded"} else ""
    if term:
        text = re.sub(
            r"^terminado_em:.*$",
            f"terminado_em: {yaml_quote(term)}",
            text,
            count=1,
            flags=re.M,
        )
    if args.resumo:
        text = re.sub(
            r"^  resumo:.*$",
            f"  resumo: {yaml_quote(args.resumo)}",
            text,
            count=1,
            flags=re.M,
        )
    if args.validacao:
        text = re.sub(
            r"^  validacao:.*$",
            f"  validacao: {args.validacao}",
            text,
            count=1,
            flags=re.M,
        )
    path.write_text(text, encoding="utf-8")
    titulo = parse_simple_field(text, "titulo") or work_id
    agente_m = re.search(r"^  tipo:\s*(.+)$", text, re.M)
    agente = (agente_m.group(1).strip() if agente_m else "cursor").strip('"')
    inicio_m = re.search(r"^iniciado_em:\s*(.+)$", text, re.M)
    inicio = inicio_m.group(1).strip().strip('"') if inicio_m else today()
    demanda_m = re.search(r"^  demanda_id:\s*(.+)$", text, re.M)
    dem = demanda_m.group(1).strip() if demanda_m else ""
    if dem in ("null", '""', ""):
        dem = ""
    fim_disp = term or ""
    upsert_indice_row(work_id, titulo, args.status, inicio, fim_disp, agente, dem)
    sync_mem(work_id)
    if args.status in {"concluido", "cancelado", "superseded"}:
        if read_ativo() == work_id:
            clear_ativo()
    print(f"status={args.status}")


def cmd_listar(args: argparse.Namespace) -> None:
    text = INDICE.read_text(encoding="utf-8")
    for line in text.splitlines():
        if not line.startswith("|") or line.startswith("| ---"):
            continue
        if "ID |" in line or line.startswith("| ID"):
            continue
        if args.status:
            parts = [p.strip() for p in line.split("|")]
            if len(parts) > 3 and parts[3] != args.status:
                continue
        print(line)


def cmd_mostrar(args: argparse.Namespace) -> None:
    path = ficha_path(args.id)
    if not path.is_file():
        print(f"erro: ficha inexistente: {path}", file=sys.stderr)
        sys.exit(1)
    print(path.read_text(encoding="utf-8"))


def main() -> None:
    parser = argparse.ArgumentParser(description="Registro de trabalho dos agentes")
    sub = parser.add_subparsers(dest="cmd", required=True)

    p_ab = sub.add_parser(
        "abrir",
        help="Nova ficha (mínimo: --titulo); sync mem-local; grava .ativo",
    )
    p_ab.add_argument("--titulo", required=True)
    p_ab.add_argument("--modulo", default="")
    p_ab.add_argument("--demanda-id", default="")
    p_ab.add_argument("--workflow", default="")
    p_ab.add_argument("--id", default="", help="Override do id YYYY-MM-DD-slug")
    p_ab.set_defaults(func=cmd_abrir)

    p_mk = sub.add_parser("marco", help="Evento na ficha ativa (--nota); id em .ativo")
    p_mk.add_argument("--nota", required=True)
    p_mk.add_argument("--id", default="")
    p_mk.set_defaults(func=cmd_marco)

    p_en = sub.add_parser(
        "encerrar",
        help="Fecha ficha ativa; default status=concluido validacao=ok",
    )
    p_en.add_argument("--resumo", required=True)
    p_en.add_argument("--id", default="")
    p_en.add_argument("--status", default="concluido")
    p_en.add_argument("--validacao", default="")
    p_en.set_defaults(func=cmd_encerrar)

    p_rt = sub.add_parser("retomar", help="Aponta .ativo para ficha existente")
    p_rt.add_argument("--id", required=True)
    p_rt.add_argument("--nota", default="")
    p_rt.set_defaults(func=cmd_retomar)

    p_ini = sub.add_parser("iniciar", help="Nova ficha + linha no índice (legado)")
    p_ini.add_argument("--titulo", required=True)
    p_ini.add_argument("--modulo", default="")
    p_ini.add_argument("--demanda-id", default="")
    p_ini.add_argument("--workflow", default="")
    p_ini.add_argument("--branch", default="")
    p_ini.add_argument("--agente", default="cursor")
    p_ini.add_argument("--id", default="")
    p_ini.set_defaults(func=cmd_iniciar)

    p_ev = sub.add_parser("evento", help="Acrescenta evento na ficha")
    p_ev.add_argument("--id", default="")
    p_ev.add_argument("--nota", required=True)
    p_ev.set_defaults(func=cmd_evento)

    p_f = sub.add_parser("fechar", help="Muda status e atualiza índice")
    p_f.add_argument("--id", required=True)
    p_f.add_argument("--status", required=True)
    p_f.add_argument("--resumo", default="")
    p_f.add_argument("--validacao", default="")
    p_f.set_defaults(func=cmd_fechar)

    p_l = sub.add_parser("listar", help="Linhas do INDICE")
    p_l.add_argument("--status", default="")
    p_l.set_defaults(func=cmd_listar)

    p_m = sub.add_parser("mostrar", help="Imprime ficha")
    p_m.add_argument("--id", required=True)
    p_m.set_defaults(func=cmd_mostrar)

    args = parser.parse_args()
    args.func(args)


if __name__ == "__main__":
    main()