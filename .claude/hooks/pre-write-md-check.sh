#!/usr/bin/env bash
# PreToolUse hook: before writing a docs file, prompt a location check against
# the documentation conventions (user-facing vs agent-facing .claude/).

CLAUDE_DIR="$(cd "$(dirname "$0")/.." && pwd)"

FILE=$(python3 -c 'import sys, json
try:
    print((json.load(sys.stdin).get("tool_input") or {}).get("file_path", "") or "")
except Exception:
    print("")')

[[ -z "$FILE" ]] && exit 0

KIND=$(python3 "$CLAUDE_DIR/lib/rubrics.py" kind "$FILE")
[[ "$KIND" == "docs" ]] || exit 0

printf '{"hookSpecificOutput": {"hookEventName": "PreToolUse", "additionalContext": "You are about to write to a documentation file. Verify the target file_path is the correct location per the documentation conventions (user-facing README/docs vs agent-facing .claude/) before writing."}}\n'
