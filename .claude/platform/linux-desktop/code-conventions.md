# Linux Desktop Platform Conventions

Constraints of the Linux desktop session — X11, D-Bus, and the uinput device — for code that talks to those services, regardless of language or app type. Additions to `generic/code-conventions.md`; language rules live in `language/`, app-type constraints in `project-type/`.

## Optional Session Services

The session services are not guaranteed: the process may run headless, without a session bus, or without permission on a device node. Only a service the program cannot do anything at all without may abort startup. Every other one degrades — write a single warning to stderr naming the missing service and the feature it disables, then run without it.

A degraded service leaves its handle unset for the rest of the run — the one place internal code may hold and check a null, against the generic rule. Guard it at every use site: losing a service disables its feature, never crashes the process.

A service whose presence the bus reports is the exception to "for the rest of the run": a peer that owns a well-known D-Bus name may start after the program, or vanish and return. Follow the name's owner rather than probing once at startup, and treat every change as the feature switching on or off — state learned from the previous owner is stale. Do not paper over the gap with a second source that knows only part of the picture; show that the feature is unavailable.

## Device Node Access

A device node under `/dev` is not readable or writable by an unprivileged user on a fresh install. Code cannot grant itself access, so any new dependency on one ships with its udev rule or group membership documented in the user-facing setup docs.

## Window Properties

Read a window property through its EWMH `_NET_*` atom first and fall back to the legacy ICCCM one; window managers differ in which they set. An absent or empty property is a normal state — treat it as an unknown window rather than an error.

## X11 Event Stream

The event loop survives a failed read: report it under the verbosity gate and keep waiting. One unreadable event is not a reason to tear the connection down.

## Build Tags

A platform-specific implementation lives in its own build-tagged file. Keep X11, D-Bus, and uinput imports out of untagged files, so an unsupported platform fails to build only on the tagged one.
