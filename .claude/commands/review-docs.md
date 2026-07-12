# /review-docs

Sweep the documentation against the documentation conventions, report findings, then offer fixes.

## Steps

1. Enumerate targets: get the docs globs with `python3 .claude/lib/rubrics.py globs docs`, then `git ls-files` those globs (narrow to `$ARGUMENTS` if given). All are reviewed against `generic/docs-conventions.md` (confirm per file with `python3 .claude/lib/rubrics.py rubrics <file>`).
2. Fan the review out across parallel general-purpose subagents (Agent tool, `model: sonnet`) — batch the files so each subagent handles a share; a small repo may need only one. Each subagent reads the applicable rubric file(s) — `python3 .claude/lib/rubrics.py rubrics <file>` — and each target file, then reports every violation as `path:line — what's wrong`, one per line, or `OK` for a clean file. Findings only — the subagent never edits. A subagent sees only its assigned file plus the rubric, so any "belongs in X" or "duplicates X" finding is a hypothesis, not a settled fix.
3. Reconcile cross-file findings with every file in view. For each finding that points at another file, open that file and check: if the content is already there, the fix is to delete the duplicate here; if it is not, the fix is to move it. Resolve this before presenting, since no single subagent could.
4. Present the collected findings grouped by file, most first. Stop here if everything is clean.
5. Number the findings and ask which to fix — all, a subset by number, or none. Wait for the answer.
6. Apply only the approved fixes. The write hook re-reviews each file as it is saved, so don't re-run the sweep.

## Argument

`$ARGUMENTS` — optional path or glob to narrow the sweep. Empty sweeps the whole repo.
