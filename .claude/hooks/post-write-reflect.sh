#!/usr/bin/env bash
# PostToolUse hook: after writing a file the conventions cover, prompt a quick
# reflection about docs to update and non-obvious knowledge to capture.

CLAUDE_DIR="$(cd "$(dirname "$0")/.." && pwd)"

FILE=$(python3 -c 'import sys, json
try:
    print((json.load(sys.stdin).get("tool_input") or {}).get("file_path", "") or "")
except Exception:
    print("")')

[[ -z "$FILE" ]] && exit 0

KIND=$(python3 "$CLAUDE_DIR/lib/rubrics.py" kind "$FILE")
[[ -z "$KIND" ]] && exit 0

printf '{"hookSpecificOutput": {"hookEventName": "PostToolUse", "additionalContext": "Quick reflection after this file change: (1) Does any documentation need updating (README, user-facing docs, backlog)? (2) Was anything non-obvious revealed (API constraint, design decision, mapping rule, architectural pattern) that is not yet captured in the .claude/*.md convention or architecture files? If yes to either, act on it now."}}\n'
