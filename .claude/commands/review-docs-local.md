# /review-docs-local

Same sweep as /review-docs, but the review runs on the local LLM configured in `.claude/local-llm.json` instead of Sonnet subagents. A local model is coarser and produces more false positives — weigh each finding before offering it.

## Steps

1. Enumerate targets: get the docs globs with `python3 .claude/lib/rubrics.py globs docs`, then `git ls-files` those globs (narrow to `$ARGUMENTS` if given). All are reviewed against `generic/docs-conventions.md`.
2. For each file, resolve its rubrics with `python3 .claude/lib/rubrics.py rubrics <file>` and run `.claude/review-file-local.sh <file> <rubric.md ...>` (for docs that is `generic/docs-conventions.md`). Exit code 3 means the local LLM is unavailable (disabled in `.claude/local-llm.json`, unreachable, or missing `jq`/`curl`) — stop and tell the user to enable it or use /review-docs. A lone `OK` means the file is clean. The runner reviews one file at a time, so any "belongs in X" or "duplicates X" finding is a hypothesis, not a settled fix.
3. Reconcile cross-file findings with every file in view. For each finding that points at another file, open that file and check: if the content is already there, the fix is to delete the duplicate here; if it is not, the fix is to move it. Resolve this before presenting, since the per-file runner could not.
4. Present the collected findings grouped by file, most first. Drop findings that are clearly the weaker model misreading a convention, and say you did. Stop here if everything is clean.
5. Number the findings and ask which to fix — all, a subset by number, or none. Wait for the answer.
6. Apply only the approved fixes.

## Argument

`$ARGUMENTS` — optional path or glob to narrow the sweep. Empty sweeps the whole repo.
