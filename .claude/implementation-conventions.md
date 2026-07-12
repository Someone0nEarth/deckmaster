# Implementation Conventions

## Prototype Before Promoting Shared Code

Trigger: building something meant to be generic/shared across modules or packages — either designed that way from the start, or promoting something that already exists in one place so others can use it.

Prototype it in a single place first, without touching the shared module. Only once that prototype works, lift the generic mechanics into the shared module and roll it out — a subset of consumers at a time is fine. Confirm with the user before each step of that sequence (prototype done → lift into shared module → which consumers next) rather than running through it unprompted.

## Verify Before Reporting Success

Don't report a build/typecheck/test run as passing ("green") from a run that skipped strict typechecking or the test suite. Run the full check; a partial run can miss errors that strict mode or tests would catch.
