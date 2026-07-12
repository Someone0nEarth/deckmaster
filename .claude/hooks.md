# Claude Code Hooks

## File-type filtering

Hook `matcher` only filters by tool name, not by file path. File-type filtering happens inside the scripts, which resolve each written file to its applicable conventions via `.claude/lib/rubrics.py` (driven by `.claude/conventions.config.json`). Use `type: "command"` hooks for conditional logic; `type: "prompt"` hooks fire unconditionally and cost tokens on every matched tool call.

## Convention mapping

`.claude/conventions.config.json` maps file globs to convention rubrics and a kind. `lib/rubrics.py` resolves, for any path, which rubric files apply — the first matching glob wins, so list more specific globs before general ones. The config is seeded per project at install time.

## Local LLM override for model-based hooks

`hooks/convention-review.sh` reviews every `Edit`/`Write` against the applicable rubric, by default via `claude -p` (using the review model set in `conventions.config.json`). Since it fires on every file write, it's the most expensive hook to run through the API.

On a machine with [Ollama](https://ollama.com), it can run against a local model instead, configured per machine via `.claude/local-llm.json` (see the README for setup). If that config is absent or disabled, `jq`/`curl` aren't installed, or the Ollama request fails or times out, the hook falls through to the `claude -p` call — so a machine with no local-LLM config keeps the default behavior.
