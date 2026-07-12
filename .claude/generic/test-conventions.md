# Test Conventions

You are a strict test reviewer. Report every violation you find. Be concise — one line per violation.

Test files also follow the general code conventions; these rules are additions specific to tests.

These rules are language-neutral. Some languages add further rules in `language/<language>/test-conventions.md`; where that file exists it applies in addition to this one.

## Tests Own Their Setup

A test owns its setup. Never assert against production default values — build the exact inputs the test needs and assert against those. Asserting a default constant breaks whenever the default changes and hides what the test actually verifies.

## Test Behavior, Not Constants

To check a fallback/override mechanism without pinning concrete defaults, build a reference from empty input and assert relative to it: an overridden field changed, an untouched field still equals the reference. To check that defaulting happened at all, assert the field has a value — not which one.

## Extract Pure Logic From Hardware/System Reads

Logic entangled with a hardware or system read (clock, environment, device settings, drawing context, network) is not directly testable. Keep the read in a thin wrapper and extract the pure mapping into a separate function that takes the read value as a parameter. Test the pure function across its boundaries; leave the wrapper untested.

## Readability Over Messages

Make intent readable through explicit setup values and descriptive local variable names, not through comments or assertion messages. Pass an assertion message only when the assertion itself is non-trivial — which should be rare.
