#!/usr/bin/env bash
set -euo pipefail

# PreToolUse hook: surfaces the convention rubric(s) for the file about to be
# written, so the write is composed with the rules in view. Which rubrics apply
# is resolved from .claude/conventions.config.json via lib/rubrics.py.

CLAUDE_DIR="$(cd "$(dirname "$0")" && pwd)"

INPUT=$(cat)
FILE=$(printf '%s' "$INPUT" | python3 -c 'import sys, json
try:
    print((json.load(sys.stdin).get("tool_input") or {}).get("file_path", "") or "")
except Exception:
    print("")')

[[ -z "$FILE" ]] && exit 0

RUBRICS=()
while IFS= read -r line; do
    [[ -n "$line" ]] && RUBRICS+=("$line")
done < <(python3 "$CLAUDE_DIR/lib/rubrics.py" context "$FILE")

[[ ${#RUBRICS[@]} -eq 0 ]] && exit 0

echo ""
echo "📋 Conventions for $FILE:"
for r in "${RUBRICS[@]}"; do
    f="$CLAUDE_DIR/$r"
    if [[ -f "$f" ]]; then
        echo ""
        cat "$f"
    fi
done
