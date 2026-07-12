# /evaluate

Judge whether a proposed feature or change is feasible on this project's platform,
language, and libraries **before any code is written**.

## Argument

`$ARGUMENTS` — the feature or change to evaluate. If empty, ask what to evaluate.

## Steps

1. Gather the known hard constraints first, in this order:
   - `.claude/architecture.md` — the project's structure and any stated limits.
   - The `.claude/*-conventions.md` files — some platform/library facts live there as
     coding rules (what an API allows, what a build/permission model forbids).
   - Any project-specific knowledge file the repo keeps for accumulated platform
     constraints (a `*-knowledge.md` or similar). Read it if present; skip if not.
2. Check the feature against those constraints. If a known constraint rules it out,
   say so and stop — no prototype, no code.
3. For anything the known constraints don't already settle, **verify before
   concluding** — don't guess from memory:
   - The authoritative docs for the platform/library (official docs, or the copy on
     disk if the SDK ships them).
   - A throwaway build/compile or a minimal test is the authoritative check for
     anything the toolchain enforces (manifest, permission, type, and API-availability
     rules) — docs and memory can disagree with what the compiler or runtime accepts.
4. State the verdict: **feasible / feasible-with-limits / not feasible**, naming the
   specific blocker or limit — not a vague "should work."
5. If the evaluation surfaced a new hard constraint worth remembering, capture it in
   the file that owns that knowledge (the project's platform-knowledge file if it has
   one, else `architecture.md` or the matching `*-conventions.md`): principle first,
   then the specific API/rule that enforces it.
