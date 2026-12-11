#!/usr/bin/env python3
# Copyright (c) 2026 kk
#
# This software is released under the MIT License.
# https://opensource.org/licenses/MIT
"""Mirror kk-aiops/kkelk into this repo with a vendored kkcore snapshot.

kkelk is the source of truth. Edit there, then run:

    python3 scripts/sync_kkelk.py [--src ~/projects/src/kk-aiops]
"""

import argparse
import shutil
import subprocess
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent

# Source prefix in kk-aiops -> destination prefix here.
SOURCES = {
    "kkelk/": "",
    "kkcore/go/": "third_party/kkcore/go/",
    "kkcore/web/src/": "third_party/kkcore/web/src/",
    "kkcore/web/package.json": "third_party/kkcore/web/package.json",
    "scripts/docker/writeversion/": "third_party/writeversion/",
}

# Helper-only files that the mirror must never delete.
KEEP = (".github/", "AGENTS.md", "scripts/sync_kkelk.py")

# Monorepo-relative paths -> vendored paths. Every pattern must match, so a
# drifted kkelk layout fails the sync instead of shipping a broken build.
REWRITES = {
    "backend/go.mod": [("../../kkcore/go", "../third_party/kkcore/go")],
    "frontend/vite.config.ts": [
        ("../../kkcore/web/src", "../third_party/kkcore/web/src")
    ],
    "frontend/tsconfig.json": [
        ("../../kkcore/web/src", "../third_party/kkcore/web/src")
    ],
    "backend/Dockerfile": [
        (
            "monorepo root (docker-compose context: ..)",
            "repo root (kkcore vendored in third_party/)",
        ),
        (
            "COPY kkcore/web /kkcore/web",
            "COPY third_party/kkcore/web /third_party/kkcore/web",
        ),
        (
            "COPY kkcore/go /kkcore/go",
            "COPY third_party/kkcore/go /third_party/kkcore/go",
        ),
        ("COPY scripts/docker/writeversion", "COPY third_party/writeversion"),
        (" kkelk/", " "),
    ],
    "docker-compose.yml": [
        ("context: ..", "context: ."),
        ("dockerfile: kkelk/backend/Dockerfile", "dockerfile: backend/Dockerfile"),
    ],
    "README.md": [("cd kkelk/frontend", "cd frontend"), ("cd kkelk\n", "")],
}


def git(repo, *args):
    return subprocess.run(
        ["git", "-C", str(repo), *args], check=True, capture_output=True, text=True
    ).stdout


def destination(path):
    for src, dst in SOURCES.items():
        if path == src or (src.endswith("/") and path.startswith(src)):
            return dst + path[len(src) :]
    return None


def plan(src):
    listed = git(
        src,
        "ls-files",
        "-z",
        "--cached",
        "--others",
        "--exclude-standard",
        "--",
        *SOURCES,
    )
    files = {}
    for path in filter(None, listed.split("\0")):
        dst = destination(path)
        if dst and (src / path).is_file():
            files[dst] = src / path
    return files


def rewrite(rel, pairs):
    target = ROOT / rel
    text = target.read_text()
    for old, new in pairs:
        if old not in text:
            raise SystemExit(f"sync: {rel} no longer contains {old!r}; update REWRITES")
        text = text.replace(old, new)
    target.write_text(text)


def stamp_readme(src):
    commit = git(src, "rev-parse", "--short", "HEAD").strip()
    dirty = (
        "，含未提交改动"
        if git(src, "status", "--porcelain", "--", *SOURCES).strip()
        else ""
    )
    readme = ROOT / "README.md"
    title, _, body = readme.read_text().partition("\n")
    note = f"> 由 kk-aiops `kkelk` 同步生成（{commit}{dirty}）。改代码请回 kk-aiops，再运行 `python3 scripts/sync_kkelk.py`。"
    readme.write_text(f"{title}\n\n{note}\n{body}")


def prune(files):
    removed = 0
    for rel in filter(None, git(ROOT, "ls-files", "-z").split("\0")):
        target = ROOT / rel
        if rel in files or rel.startswith(KEEP) or not target.exists():
            continue
        target.unlink()
        removed += 1
        for parent in target.parents:
            if parent == ROOT or any(parent.iterdir()):
                break
            parent.rmdir()
    return removed


def main():
    parser = argparse.ArgumentParser(description=__doc__.splitlines()[0])
    parser.add_argument(
        "--src",
        type=Path,
        default=Path.home() / "projects/src/kk-aiops",
        help="kk-aiops checkout",
    )
    src = parser.parse_args().src.expanduser().resolve()
    if not (src / "kkelk").is_dir() or not (src / "kkcore").is_dir():
        raise SystemExit(f"sync: {src} is not a kk-aiops checkout")

    files = plan(src)
    removed = prune(files)
    for rel, origin in files.items():
        target = ROOT / rel
        target.parent.mkdir(parents=True, exist_ok=True)
        shutil.copy2(origin, target)
    for rel, pairs in REWRITES.items():
        rewrite(rel, pairs)
    stamp_readme(src)
    print(f"sync: {len(files)} files from {src}, {removed} stale removed")


if __name__ == "__main__":
    main()
