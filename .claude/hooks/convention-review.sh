#!/usr/bin/env bash
set -euo pipefail

# Convention review (advisory). Reviews file writes against the project conventions.
#   PreToolUse : reviews the *proposed* content (from tool_input) and surfaces
#                findings as context before the write; never blocks (exit 0).
#   PostToolUse: reviews the file on disk, reports findings on stderr (exit 1).
# Advisory by design: the reviewer is a non-deterministic model, so a hard block
# would stall legitimate writes on a flaky judgment. Fails open on any error.

HOOK_DIR="$(cd "$(dirname "$0")" && pwd)"
CONV_DIR="$(dirname "$HOOK_DIR")"
PROJECT_ROOT="$(dirname "$CONV_DIR")"

TMP="$(mktemp)"
trap 'rm -f "$TMP"' EXIT

# Parse the hook JSON and reconstruct the resulting content (Python: robust
# multiline string replacement that bash/sed handle poorly). Writes the content
# to $TMP and prints three lines: event, absolute file path, status.
PY=$(cat <<'PYEOF'
import sys, json, os
tmp = sys.argv[1]
try:
    d = json.load(sys.stdin)
except Exception:
    print(); print(); print("NO_CONTENT"); sys.exit(0)

event = d.get("hook_event_name", "")
ti = d.get("tool_input", {}) or {}
fp = ti.get("file_path", "") or ""
if fp:
    fp = os.path.abspath(fp)

def disk():
    try:
        return open(fp).read()
    except OSError:
        return None

def edit(text, old, new, all_):
    return text.replace(old, new) if all_ else text.replace(old, new, 1)

content = None
if not fp:
    pass
elif event == "PreToolUse":
    if "content" in ti:                       # Write
        content = ti.get("content", "")
    elif "new_string" in ti:                  # Edit
        content = edit(disk() or "", ti.get("old_string", ""),
                       ti.get("new_string", ""), ti.get("replace_all", False))
    elif "edits" in ti:                        # MultiEdit
        content = disk() or ""
        for e in ti.get("edits", []):
            content = edit(content, e.get("old_string", ""),
                           e.get("new_string", ""), e.get("replace_all", False))
    # else: NotebookEdit etc. -> leave content None
else:                                          # PostToolUse
    content = disk()

print(event)
print(fp)
if content is None:
    print("NO_CONTENT")
else:
    print("HAS_CONTENT")
    with open(tmp, "w") as f:
        f.write(content)
PYEOF
)

OUT="$(python3 -c "$PY" "$TMP" 2>/dev/null || true)"
{ read -r EVENT || true; read -r FP || true; read -r STATUS || true; } <<< "$OUT"

[[ "$STATUS" == "HAS_CONTENT" && -n "$FP" ]] || exit 0

# Only gate files inside this repo (not memory, scratchpad, etc.).
case "$FP" in
    "$PROJECT_ROOT"/*) ;;
    *) exit 0 ;;
esac

# Which rubrics apply is resolved from .claude/conventions.config.json.
RUBRICS=()
while IFS= read -r line; do
    [[ -n "$line" ]] && RUBRICS+=("$line")
done < <(python3 "$CONV_DIR/lib/rubrics.py" rubrics "$FP")
[[ ${#RUBRICS[@]} -gt 0 ]] || exit 0

RUBRIC=""
for r in "${RUBRICS[@]}"; do
    f="$CONV_DIR/$r"
    [[ -f "$f" ]] && RUBRIC+="$(cat "$f")"$'\n\n'
done
[[ -n "$RUBRIC" ]] || exit 0

PROMPT="$RUBRIC
Review the content below against the conventions above. Report every violation, one per line; if there are none, respond with exactly: OK. The complete content is inlined here — do not use tools or read any files.

----- BEGIN $(basename "$FP") -----
$(cat "$TMP")
----- END -----"

REVIEW_MODEL=$(python3 - "$CONV_DIR/conventions.config.json" <<'PY'
import json, sys
try:
    print(json.load(open(sys.argv[1])).get("reviewModel") or "claude-haiku-4-5-20251001")
except Exception:
    print("claude-haiku-4-5-20251001")
PY
)

# Optional per-machine override: run the review against a local Ollama model
# instead of Claude (see .claude/local-llm.example.json). Any failure here
# (disabled, unreachable, no jq/curl) falls through to the claude -p call below.
RESULT=""
LLM_CONFIG="$CONV_DIR/local-llm.json"
if [[ -f "$LLM_CONFIG" ]] && command -v jq >/dev/null 2>&1 && command -v curl >/dev/null 2>&1; then
    if [[ "$(jq -r '.enabled // false' "$LLM_CONFIG" 2>/dev/null)" == "true" ]]; then
        LLM_MODEL=$(jq -r '.model // empty' "$LLM_CONFIG" 2>/dev/null)
        LLM_BASE_URL=$(jq -r '.baseUrl // "http://localhost:11434"' "$LLM_CONFIG" 2>/dev/null)
        LLM_TIMEOUT=$(jq -r '.timeoutSeconds // 30' "$LLM_CONFIG" 2>/dev/null)
        # Raw (typed) value so "30m" (string) and -1 (number) both pass through as-is.
        LLM_KEEP_ALIVE=$(jq -c '.keepAlive // empty' "$LLM_CONFIG" 2>/dev/null)
        if [[ -n "$LLM_MODEL" ]]; then
            # keep_alive is added only when configured, so an unset value leaves Ollama's own default.
            LLM_BODY=$(jq -n --arg model "$LLM_MODEL" --arg prompt "$PROMPT" \
                --argjson keepAlive "${LLM_KEEP_ALIVE:-null}" \
                '{model: $model, prompt: $prompt, stream: false}
                 + (if $keepAlive == null then {} else {keep_alive: $keepAlive} end)')
            # || true: without it, an unreachable/timed-out curl fails the pipeline
            # (pipefail) and set -e aborts the script *before* the claude fallback below.
            RESULT=$(curl -s --max-time "$LLM_TIMEOUT" "$LLM_BASE_URL/api/generate" -d "$LLM_BODY" 2>/dev/null \
                | jq -r '.response // empty' 2>/dev/null) || true
        fi
    fi
fi

if [[ -z "$RESULT" ]]; then
    RESULT=$(claude -p --model "$REVIEW_MODEL" "$PROMPT" 2>/dev/null) || true
fi

# Clean verdict is the single token OK; local models add stray whitespace/case.
VERDICT="$(printf '%s' "$RESULT" | tr -d '[:space:]' | tr '[:lower:]' '[:upper:]')"
[[ -z "$RESULT" || "$VERDICT" == "OK" ]] && exit 0

if [[ "$EVENT" == "PreToolUse" ]]; then
    CONTEXT="Convention findings for $(basename "$FP") (advisory — verify each and fix if valid before continuing; not blocking):
$RESULT"
    python3 -c 'import json,sys; print(json.dumps({"hookSpecificOutput":{"hookEventName":"PreToolUse","additionalContext":sys.argv[1]}}))' "$CONTEXT"
    exit 0
fi

echo "" >&2
echo "⚠  Convention findings in $FP:" >&2
echo "$RESULT" >&2
exit 1
