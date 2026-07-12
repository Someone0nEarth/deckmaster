#!/usr/bin/env bash
set -euo pipefail

# Review one file against one or more convention rubrics using the local LLM
# configured in .claude/local-llm.json (the same Ollama endpoint the
# convention-review hook uses). Prints the model's findings to stdout, or the
# single token OK for a clean file.
#
# Exit 3 signals the local LLM is unavailable (disabled, unreachable, or jq/curl
# missing) so a caller can report that distinctly from a clean review — the two
# review-*-local commands stop the sweep on exit 3.

CONV_DIR="$(cd "$(dirname "$0")" && pwd)"
TARGET="${1:?usage: review-file-local.sh <target-file> <rubric.md> [rubric.md ...]}"
shift
[[ -f "$TARGET" ]] || { echo "no such file: $TARGET" >&2; exit 2; }

RUBRIC=""
for r in "$@"; do
    f="$CONV_DIR/$r"
    if [[ -f "$f" ]]; then RUBRIC+="$(cat "$f")"$'\n\n'; fi
done
[[ -n "$RUBRIC" ]] || { echo "no rubric supplied" >&2; exit 2; }

LLM_CONFIG="$CONV_DIR/local-llm.json"
command -v jq >/dev/null 2>&1 && command -v curl >/dev/null 2>&1 || exit 3
[[ -f "$LLM_CONFIG" && "$(jq -r '.enabled // false' "$LLM_CONFIG" 2>/dev/null)" == "true" ]] || exit 3

LLM_MODEL=$(jq -r '.model // empty' "$LLM_CONFIG" 2>/dev/null)
LLM_BASE_URL=$(jq -r '.baseUrl // "http://localhost:11434"' "$LLM_CONFIG" 2>/dev/null)
LLM_TIMEOUT=$(jq -r '.timeoutSeconds // 30' "$LLM_CONFIG" 2>/dev/null)
# Raw (typed) value so "30m" (string) and -1 (number) both pass through as-is.
LLM_KEEP_ALIVE=$(jq -c '.keepAlive // empty' "$LLM_CONFIG" 2>/dev/null)
[[ -n "$LLM_MODEL" ]] || exit 3

PROMPT="$RUBRIC
Review the content below against the conventions above. Report every violation as one line, formatted \`line — what's wrong\`; if there are none, respond with exactly: OK. The complete content is inlined here — do not use tools or read any files.

----- BEGIN $(basename "$TARGET") -----
$(cat "$TARGET")
----- END -----"

# keep_alive is added only when configured, so an unset value leaves Ollama's own default.
LLM_BODY=$(jq -n --arg model "$LLM_MODEL" --arg prompt "$PROMPT" \
    --argjson keepAlive "${LLM_KEEP_ALIVE:-null}" \
    '{model: $model, prompt: $prompt, stream: false}
     + (if $keepAlive == null then {} else {keep_alive: $keepAlive} end)')

RAW=$(curl -s --max-time "$LLM_TIMEOUT" "$LLM_BASE_URL/api/generate" -d "$LLM_BODY" 2>/dev/null) || exit 3
[[ -n "$RAW" ]] || exit 3
printf '%s\n' "$(printf '%s' "$RAW" | jq -r '.response // empty' 2>/dev/null)"
