# Go Test Conventions

Go-specific additions to `generic/test-conventions.md`. Both apply to `*_test.go` files.

## Test Function Names

A reader unfamiliar with the code must understand the scenario from the name alone. Use `TestSubject_Scenario`, both parts plain English.

**Forbidden:**
- Numeric suffixes: `TestFoo2`, `TestBar3`
- Jargon that names a mechanism instead of a behaviour: `FormsPair`, `IsClaimed`, `FormatsCorrectly`, `HandlesCase`, `WorksCorrectly`
- Vague verbs without context: `TestFoo_Works`, `TestFoo_IsValid`

## Testing Panics

Test a panic only when it marks a reachable limitation — a valid input the code does not yet handle (e.g. "not yet implemented"). Do not test panics that need a manually constructed invalid value to reach, since valid source can never produce that state.
