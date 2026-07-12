# Code Conventions

You are a strict code reviewer. Report every violation you find. Be concise — one line per violation, no explanations unless the fix is non-obvious.

These rules are language-neutral. Some languages add further rules in `language/<language>/code-conventions.md`; where that file exists it applies in addition to this one.

## Comments

Only comment when the WHY is non-obvious: a hidden constraint, a non-obvious invariant, a workaround, or surprising behavior a reader wouldn't expect.

**Forbidden:**
- Comments that repeat what the name already says: `// initialize initializes the view`
- Comments referencing the current task or callers: `// added for X flow`, `// used by Y`
- Edit-session annotations: `// fixed to handle nil case`, `// updated to use new API`, `// now also supports X`
- Multi-line comment blocks explaining what the code does
- Section headers (`// Date`, `// Steps`) that add no information beyond the surrounding names
- Concrete input/output examples a test already pins down — the example belongs in a test; the comment keeps only the WHY the test can't state (external contract, platform-dependent format)

**Allowed:**
- A comment naming an API constraint invisible from the call site
- A comment describing a non-obvious external data format
- A comment explaining a non-obvious unconditional action (e.g. why a subscription or side effect always fires)

The pull to resist: carrying the reason a line was written — the task, the caller, the session it came from — into the comment. That context lived in the conversation; the code reader wasn't there and does not need it. A WHY comment explains behavior that stays surprising forever, not why the code came to exist.

Test: if a comment answers "why was this added / for whom" rather than "what would surprise a reader of this code", delete it.

## Null Handling

No null/nil/None for internal code. Null checks only at system boundaries (external API returns, user-supplied config/JSON parsing, deserialization).

Resolve a boundary null where you read it; don't return a nullable type inward. Accepting null as input is fine at the boundary, but hand internal callers a non-null contract instead of another null check to repeat.

Enforce contracts with the language's assertion/cast mechanism rather than defensive null guards — a null that shouldn't exist must fail fast, not get silently absorbed.

**Sentinels:** Never use raw magic numbers as "not yet set" values. Add a named constant.

## Exhaustive Switches

No `default`/`else` silent fallback when all valid enum values are covered. Handle every case explicitly and fail loudly (throw/panic/error) on the genuinely unexpected.

Before writing a switch over an enum or a library's constant set, look up the full list in the language or library docs so no cases are missed.

## Explicit Mapping Switches

When mapping external enum values to internal ones, list every relevant case explicitly — even if several cases return the same value. No collapsing into `default` for "everything else that fits". `default` is only for genuinely unknown or unexpected values.

## Incidental Similarity Is Not Duplication

Shared structure is not shared logic. Two functions with the same shape are not redundant when they have independent reasons to change. A common helper across them couples things that only look alike and has to be torn apart the moment one side diverges.

Extract into a shared module when the logic is shared, not when the form matches.

## Waiving a Rule at a Site

Prefer fixing the rule over waiving it: when an exception is a whole category, carve it into the rule so every site is covered without markers. Reserve waivers for genuine one-offs where the justifying context isn't visible in the file under review.

A waiver is an inline comment `agent: <rule> waived — <reason>` in the language's line-comment syntax. The `agent:` prefix marks it as reviewer-directed metadata, not a human WHY comment. Never use it to silence a rule the code genuinely breaks.

When reviewing, treat a line carrying such a marker as an accepted exception for the named rule at that line and do not report it.
