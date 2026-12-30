#!/usr/bin/env python3
"""Orquestra versão, changelog, build e publicação GitHub do R3 Print Agent.

Escopo exclusivo do repositório r3-print — não altera Gestão nem outros projetos.
"""

from __future__ import annotations

import argparse
import re
import subprocess
import sys
from dataclasses import dataclass
from datetime import date
from pathlib import Path

REPO = "r3tech-br/r3-print"
WORKFLOW = "build-release.yml"


def root() -> Path:
    return Path(__file__).resolve().parents[2]


def run(cmd: list[str], *, cwd: Path | None = None, check: bool = True) -> subprocess.CompletedProcess[str]:
    return subprocess.run(
        cmd,
        cwd=cwd or root(),
        check=check,
        text=True,
        capture_output=True,
    )


def read_version() -> str:
    csproj = root() / "legacy/R3PrintAgent.csproj"
    if csproj.is_file():
        m = re.search(r"<Version>([^<]+)</Version>", csproj.read_text(encoding="utf-8"))
        if m:
            return m.group(1).strip()
    raise SystemExit("Versão não encontrada em legacy/R3PrintAgent.csproj")


def parse_semver(v: str) -> tuple[int, int, int]:
    parts = v.strip().lstrip("v").split(".")
    if len(parts) != 3 or not all(p.isdigit() for p in parts):
        raise ValueExit(f"Versão inválida: {v}")
    return int(parts[0]), int(parts[1]), int(parts[2])


def format_semver(t: tuple[int, int, int]) -> str:
    return f"{t[0]}.{t[1]}.{t[2]}"


def bump_semver(v: str, kind: str) -> str:
    a, b, c = parse_semver(v)
    if kind == "patch":
        return format_semver((a, b, c + 1))
    if kind == "minor":
        return format_semver((a, b + 1, 0))
    if kind == "major":
        return format_semver((a + 1, 0, 0))
    raise SystemExit(f"--bump inválido: {kind}")


def git_tags() -> list[str]:
    cp = run(["git", "tag", "-l", "v*"], check=False)
    if cp.returncode != 0:
        return []
    return [t.strip() for t in cp.stdout.splitlines() if t.strip()]


def max_semver(versions: list[str]) -> str | None:
    parsed: list[tuple[int, int, int]] = []
    for v in versions:
        try:
            parsed.append(parse_semver(v))
        except SystemExit:
            continue
    if not parsed:
        return None
    return format_semver(max(parsed))


def proposed_version(bump: str) -> str:
    cur = read_version()
    tags = [t.lstrip("v") for t in git_tags()]
    base = max_semver([cur, *tags]) or cur
    return bump_semver(base, bump)


def gh_latest_release() -> str | None:
    cp = run(
        ["gh", "release", "list", "-R", REPO, "--limit", "1", "--json", "tagName", "-q", ".[0].tagName"],
        check=False,
    )
    if cp.returncode != 0 or not cp.stdout.strip():
        return None
    return cp.stdout.strip().lstrip("v")


@dataclass
class Plan:
    current: str
    latest_tag: str | None
    latest_gh: str | None
    proposed: str


def cmd_plan(args: argparse.Namespace) -> None:
    bump = args.bump
    p = Plan(
        current=read_version(),
        latest_tag=max_semver([t.lstrip("v") for t in git_tags()]),
        latest_gh=gh_latest_release(),
        proposed=proposed_version(bump),
    )
    print(f"Versão em código:     {p.current}")
    print(f"Maior tag Git:        {p.latest_tag or '—'}")
    print(f"Última release GitHub: {p.latest_gh or '—'}")
    print(f"Próxima ({bump}):      {p.proposed}  (tag v{p.proposed})")


def set_version(new_ver: str) -> None:
    r = root()
    old_ver = read_version()

    csproj = r / "legacy/R3PrintAgent.csproj"
    if csproj.is_file():
        ct = csproj.read_text(encoding="utf-8")
        ct = re.sub(r"(<Version>)[^<]+(</Version>)", rf"\g<1>{new_ver}\g<2>", ct, count=1)
        parts = new_ver.split(".")
        asm = f"{new_ver}.0" if len(parts) == 3 else new_ver
        ct = re.sub(r"(<AssemblyVersion>)[^<]+(</AssemblyVersion>)", rf"\g<1>{asm}\g<2>", ct, count=1)
        ct = re.sub(r"(<FileVersion>)[^<]+(</FileVersion>)", rf"\g<1>{asm}\g<2>", ct, count=1)
        csproj.write_text(ct, encoding="utf-8")

    for rel in ("README.md", "AGENTS.md"):
        path = r / rel
        if not path.exists():
            continue
        text = path.read_text(encoding="utf-8")
        if old_ver != new_ver:
            text = text.replace(old_ver, new_ver)
        path.write_text(text, encoding="utf-8")


def changelog_path(ver: str) -> Path:
    return root() / "Desenvolvimento/ATUALIZACOES" / f"{ver}.md"


def create_changelog(ver: str, *, force: bool) -> Path:
    path = changelog_path(ver)
    if path.exists() and not force:
        raise SystemExit(f"Changelog já existe: {path}. Use --force para sobrescrever.")
    path.parent.mkdir(parents=True, exist_ok=True)
    today = date.today().isoformat()
    body = f"""# Release {ver} — Repositório r3-print

**Data:** {today}

---

## Resumo

(preencher: o que mudou nesta release)

---

## Áreas

- Agente C# (`legacy/R3PrintAgent.csproj`)
- CI `build-release.yml`

---

## Validação

1. `./tools/smoke/ci-build-csharp.sh` ou workflow **Build Release** na tag `v{ver}`.
2. Windows: `R3PrintAgent.exe` — pareamento e impressão FOOD/PDV.

---

## Atualização

- Tag **`v{ver}`** — artefatos `R3PrintAgent.exe` e `SHA256SUMS.txt` na release GitHub.
"""
    path.write_text(body, encoding="utf-8")
    return path


def cmd_prepare(args: argparse.Namespace) -> None:
    new_ver = args.version or proposed_version(args.bump)
    tag = f"v{new_ver}"
    if tag in git_tags() and not args.force:
        raise SystemExit(f"Tag {tag} já existe. Escolha outra versão ou --force.")
    if changelog_path(new_ver).exists() and not args.force:
        print(f"Changelog existente: {changelog_path(new_ver)}")
    else:
        p = create_changelog(new_ver, force=args.force)
        print(f"Changelog: {p}")
    set_version(new_ver)
    print(f"Versão definida: {new_ver} (tag {tag})")
    print("Revise o changelog antes de publicar.")


def cmd_build(_: argparse.Namespace) -> None:
    script = root() / "tools/smoke/ci-build-csharp.sh"
    out = root() / "artifacts"
    subprocess.run([str(script), str(out)], cwd=root(), check=True)


def confirm(msg: str, assume_yes: bool) -> bool:
    if assume_yes:
        return True
    ans = input(f"{msg} [s/N] ").strip().lower()
    return ans in ("s", "sim", "y", "yes")


def cmd_ship(args: argparse.Namespace) -> None:
    ver = read_version()
    tag = f"v{ver}"
    cl = changelog_path(ver)
    if not cl.exists():
        raise SystemExit(f"Changelog obrigatório: {cl}. Rode: r3-release prepare")

    if "preencher" in cl.read_text(encoding="utf-8").lower():
        if not args.yes and not confirm("Changelog ainda tem placeholder. Continuar mesmo assim?", False):
            raise SystemExit("Abortado: complete o changelog.")

    cp = run(["git", "status", "--porcelain"], check=False)
    if not cp.stdout.strip():
        print("Nenhuma mudança para commit.")
    else:
        if not args.yes and not confirm("Criar commit de release?", False):
            raise SystemExit("Abortado.")
        run(["git", "add", "-A"])
        msg = args.message or f"Release {ver}."
        run(["git", "commit", "-m", msg])

    if tag in git_tags():
        if not args.force:
            raise SystemExit(f"Tag {tag} já existe.")
        run(["git", "tag", "-d", tag], check=False)
        run(["git", "push", "origin", f":refs/tags/{tag}"], check=False)

    if not args.yes and not confirm(f"Criar tag {tag} e push para origin?", False):
        raise SystemExit("Abortado.")
    run(["git", "tag", "-a", tag, "-m", f"Release {ver}"])

    if not args.dry_run:
        run(["git", "push", "origin", "HEAD"])
        run(["git", "push", "origin", tag])
        print(f"Tag {tag} enviada; aguardando CI {WORKFLOW}…")
        watch_ci(tag, args.yes)
        notes = cl.read_text(encoding="utf-8")
        run(
            [
                "gh",
                "release",
                "edit",
                tag,
                "-R",
                REPO,
                "--title",
                f"Release {ver}",
                "--notes-file",
                str(cl),
            ],
            check=False,
        )
        print(f"Release: https://github.com/{REPO}/releases/tag/{tag}")


def watch_ci(tag: str, assume_yes: bool) -> None:
    import json
    import time

    for _ in range(30):
        cp = run(
            [
                "gh",
                "run",
                "list",
                "-R",
                REPO,
                "--workflow",
                WORKFLOW,
                "--limit",
                "15",
                "--json",
                "databaseId,headBranch,status,conclusion",
            ],
            check=False,
        )
        if cp.returncode != 0:
            time.sleep(5)
            continue
        runs = json.loads(cp.stdout or "[]")
        match = next((r for r in runs if r.get("headBranch") == tag), None)
        if match:
            rid = match["databaseId"]
            subprocess.run(["gh", "run", "watch", str(rid), "--exit-status", "-R", REPO], check=True)
            return
        time.sleep(4)
    if not assume_yes and not confirm("Não localizei o run do CI. Continuar sem watch?", True):
        raise SystemExit("CI não encontrado.")


def cmd_all(args: argparse.Namespace) -> None:
    if not args.skip_prepare:
        cmd_prepare(args)
    if not args.skip_build:
        cmd_build(args)
    if not args.prepare_only:
        cmd_ship(args)


def main() -> None:
    parser = argparse.ArgumentParser(description="Release R3 Print Agent")
    parser.add_argument("--bump", choices=("patch", "minor", "major"), default="patch")
    parser.add_argument("--version", help="Versão explícita A.B.C (ignora bump)")
    parser.add_argument("--force", action="store_true")
    parser.add_argument("--yes", "-y", action="store_true", help="Confirma prompts")
    parser.add_argument("--dry-run", action="store_true")
    sub = parser.add_subparsers(dest="cmd", required=True)

    p_plan = sub.add_parser("plan", help="Mostra versão atual e próxima")
    p_plan.set_defaults(func=cmd_plan)

    p_prep = sub.add_parser("prepare", help="Bump versão + changelog + metadados")
    p_prep.set_defaults(func=cmd_prepare)

    p_build = sub.add_parser("build", help="./build.sh (C#)")
    p_build.set_defaults(func=cmd_build)

    p_ship = sub.add_parser("ship", help="commit, tag, push, CI e notas da release")
    p_ship.add_argument("--message", "-m", default="")
    p_ship.set_defaults(func=cmd_ship)

    p_all = sub.add_parser("all", help="prepare → build → ship (release completa)")
    p_all.add_argument("--message", "-m", default="")
    p_all.add_argument("--skip-prepare", action="store_true")
    p_all.add_argument("--skip-build", action="store_true")
    p_all.add_argument("--prepare-only", action="store_true")
    p_all.set_defaults(func=cmd_all)

    args = parser.parse_args()
    if args.cmd in ("prepare", "all") and hasattr(args, "func"):
        pass
    try:
        args.func(args)
    except subprocess.CalledProcessError as e:
        print(e.stderr or e.stdout or str(e), file=sys.stderr)
        raise SystemExit(e.returncode) from e


if __name__ == "__main__":
    main()