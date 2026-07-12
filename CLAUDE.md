# deckmaster — Claude Context

## Project Overview

deckmaster drives an Elgato Stream Deck on Linux. It reads a TOML "deck" file
that says what each key displays and what pressing it does, renders an image per
key (and per touch-screen segment on models that have one), and carries out the
configured action when a key is pressed. It is a single Go `package main` at the
repo root: deck and config loading, one file per widget type, the drawing and
layout helpers, and a desktop-integration layer that performs the actions.
`.claude/architecture.md` covers the structure and its constraints; `README.md`
is the configuration reference for users.

## Collaboration Style

When scope or target location is ambiguous — ask first, don't speculate and act.

A broad answer ("all of it", "everything") does not authorize silently narrowing or reinterpreting it. If applying it literally produces a surprising result, that surprise is itself a new question — take it back to the user with the concrete itemized list instead of picking a subset yourself and moving on. This holds even mid-task, even if an interactive question tool was already rejected once in the session (ask in plain text instead, but still ask) — don't narrate a decision and start writing code in the same turn.

Naming a possibility ("you could model X as Y") or stating a rule/design decision is not an implementation request. Wait for an explicit go before writing code, even once scope is clear.

When the user asks a question that probes an edge case of a proposal ("does this still work if X?") — evaluate whether it's actually worth handling before revising the proposal. State the judgment; don't treat the question as an implicit instruction to expand the draft.

When you weigh options, lead with the one that is genuinely best on the merits — don't default to the conservative "leave it as-is" choice and then rationalize it; if a small change beats the status quo, recommend the change. Prefer a mechanism that enforces a behavior over a promise to remember it: when a rule can be checked by a hook or a test, propose that rather than leaning on your own discipline mid-task.

## When You Learn Something New

Write the change directly to the appropriate `.claude/*.md` file. The convention-review hook runs on every write and reports violations — fix them and rewrite until it passes. Then paste the resulting diff into the reply as a ` ```diff ` block (raw tool-call output gets collapsed in the UI) and wait for confirmation; revert if rejected.

Produce that diff from the bytes on disk, never from memory — a remembered diff can claim edits that never happened, and the reply is the only thing the user gets to review. For a tracked file, `git diff -- <file>` after the write; it shows everything since the last commit, so snapshot the file to the scratchpad first when only the newest edit is of interest. For a file git does not track yet, `git diff` prints nothing at all — snapshot it before writing and use `git diff --no-index <copy> <file>`.

The hook is advisory, not a gate: it fires after the write is already composed and can't block it, and its model-based review can miss violations. Check your own draft against the relevant `.claude/*-conventions.md` before writing — don't rely on the hook to catch what you didn't.

The reverse also holds: when it does fire a finding, verify it against the file before dismissing it as a false positive. A finding is a checkable claim, not noise — Read or grep the target to confirm, rather than overriding it with an assumption about why it must be wrong. Never build that judgment on truncated tool output: a truncation marker means re-run narrowed or read the file directly.

A valid finding on content you mean to keep — often pre-existing text that a newly routed file now runs through a stricter rubric — is resolved by rewording to preserve the substance and clear the trigger, not by dismissing it.

Pick the `.claude/*.md` file whose own title matches the topic — each file states what it covers. Propose a new dedicated file if none fit.

## Locating documents via the conventions config

`conventions.config.json` maps every file glob to its review rubric, so it already records which files play which role in the project. When you know the role you need but not the filename, read that map and match on the rubric — don't scan the filesystem or guess filenames.
