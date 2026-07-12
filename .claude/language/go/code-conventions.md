# Go Code Conventions

Go-specific additions to `generic/code-conventions.md`. Both apply to `.go` files; the rules here do not repeat the generic ones.

## Naming

Local variables and parameters use full descriptive names — avoid single-letter names like `d`, `b`, `k`, `m`.

Receiver names are the exception: a short abbreviation of the type name is fine, since the type is visible next to it.

**Forbidden:**
- `t` as a receiver name — clashes with `*testing.T`
- A receiver name that matches a parameter name in the same method

## Exhaustive Switches

The generic rule covers the principle. In Go, fail the impossible `default` with `panic(fmt.Sprintf("unexpected value: %v", x))` so an invalid state surfaces at once.

## iota Enums

Every `iota`-based type enum starts with a `NONE` sentinel, so the zero value is never a valid member and an unset value can be told apart from a real one.

Exception: a bit-flag set (mask) needs no `NONE` — its zero value is the empty set, a real and meaningful state. Because the single-file reviewer can't see how the mask is used, mark the site with a one-line reason so the omission reads as deliberate.

## Dead Error Paths

Some functions return `(T, error)` only to satisfy an interface or to leave room for a future error, and never actually produce one. Their callers carry error branches that are unreachable. Note these when you meet them — do not write tests for the dead branch.
