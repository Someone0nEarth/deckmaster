#!/usr/bin/env python3
"""Resolve which convention rubrics apply to a file, driven by
.claude/conventions.config.json.

Modes:
  rubrics <path>   rubric .md filenames for reviewing <path>, one per line
  context <path>   like rubrics, plus the architecture file (load-hook context)
  kind <path>      the matched entry's kind (e.g. code, docs), or nothing on no match
  globs [kind]     every configured glob, optionally filtered to one kind

Matching: the first map entry whose glob matches wins, so more specific globs
(e.g. *_test.go) must be listed before general ones (*.go). A glob containing
'/' is matched against the given path; otherwise against the basename.

Fails open: a missing or broken config prints nothing and exits 0, so hooks skip.
"""
import sys
import os
import json
import fnmatch
from pathlib import Path

# Take parents first, resolve last. The claude-tools repo dogfoods this template
# by symlinking its own .claude/lib/rubrics.py -> template/.claude/lib/rubrics.py;
# resolving __file__ first would follow that link into template/ and read the
# wrong (missing) config. Deriving the dir from the symlink path keeps us in the
# invoking .claude/. In installed projects the file is real, so this is identical.
CONV_DIR = Path(__file__).parent.parent.resolve()
CONFIG = CONV_DIR / "conventions.config.json"


def load_config():
    try:
        return json.loads(CONFIG.read_text())
    except Exception:
        return None


def match_entry(cfg, path):
    name = os.path.basename(path)
    for entry in cfg.get("map", []):
        glob = entry.get("glob", "")
        if not glob:
            continue
        target = path if "/" in glob else name
        if fnmatch.fnmatch(target, glob):
            return entry
    return None


def main():
    if len(sys.argv) < 2:
        return
    mode = sys.argv[1]
    cfg = load_config()
    if cfg is None:
        return

    if mode == "globs":
        want = sys.argv[2] if len(sys.argv) > 2 else None
        for entry in cfg.get("map", []):
            if want is None or entry.get("kind") == want:
                glob = entry.get("glob", "")
                if glob:
                    print(glob)
        return

    if len(sys.argv) < 3:
        return
    path = sys.argv[2]
    entry = match_entry(cfg, path)
    if entry is None:
        return

    if mode == "kind":
        print(entry.get("kind", ""))
        return

    rubrics = list(entry.get("rubrics", []))
    if mode == "context":
        arch_kind = cfg.get("loadArchitectureForKind")
        arch_file = cfg.get("architectureFile", "architecture.md")
        if arch_kind and entry.get("kind") == arch_kind and (CONV_DIR / arch_file).is_file():
            rubrics.append(arch_file)

    for r in rubrics:
        print(r)


if __name__ == "__main__":
    try:
        main()
    except Exception:
        pass
