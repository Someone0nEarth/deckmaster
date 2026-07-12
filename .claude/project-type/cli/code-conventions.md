# CLI Conventions

Additions to `generic/code-conventions.md` for command-line programs and long-running foreground daemons. Language rules live in `language/`, runtime-substrate constraints in `platform/`.

## Streams and Exit Status

The program's own output goes to stdout; diagnostics, warnings, and errors go to stderr. Failure exits non-zero.

## Exit Only From the Entry Point

Terminating the process anywhere below the top-level entry point skips every deferred cleanup between that call and the exit — devices left un-reset, connections left open. A helper reports failure by returning an error; the entry point prints it and sets the exit status. Deferred cleanup is only trustworthy when the exit is funnelled this way, so this holds even for a failure that looks obviously terminal at the site where it is detected.

## Verbose Output

Diagnostic chatter goes through the verbosity gate. A run that succeeds and is not asked to be verbose prints nothing but the program's output.

## Signals

Interrupt and termination signals return through the normal shutdown path so cleanup runs; they do not exit in place.

Reload on hangup is atomic: build and validate the replacement configuration in full, and keep the running one if it fails. A failed reload leaves the program on its previous configuration — never half-applied.
