# /init-docs

Draft this project's `.claude/architecture.md` and the Project Overview in
`CLAUDE.md` from the code. Run it **inside the target project**, after the
convention tooling is installed.

## When to run

The project has the convention tooling and a composed `conventions.config.json`,
but `.claude/architecture.md` and the `CLAUDE.md` Project Overview are still the
empty scaffolds.

## Steps

1. Read the project: `README.md`, any product brief or design doc, the build and
   dependency manifests, and the source layout.
2. Draft `.claude/architecture.md` from the code, following the scaffold's own
   guidance — domain model and key abstractions, module/package layout with the
   rule for where new code goes, design decisions and their constraints, and
   build/run/test entry points. Principle-first; point to a single source of
   truth for lists that change.
3. Draft the Project Overview in `CLAUDE.md` — one paragraph: what the project
   is, its language(s), and where the main pieces live, pointing to
   `architecture.md` for structural detail. If a `.claude/CLAUDE.snippet.md` is
   present, the project already had a `CLAUDE.md`; fold the snippet's generic
   sections in and delete it.
4. Each write runs through the convention-review hook. Treat every finding as a
   checkable claim: verify it against the draft, fix what is valid, and rewrite
   until the review is clean.
5. Verify review fires: resolve the rubrics for a real source file and confirm a
   review runs against it.
6. Report the drafts for the user to review.

## Not this command's job

Copying or refreshing the tooling and composing `conventions.config.json` are
done when the tooling is installed. This command only drafts the two docs, and
only from inside the target project.
