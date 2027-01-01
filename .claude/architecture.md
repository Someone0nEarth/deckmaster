# Architecture

What this project is: see the Project Overview in `CLAUDE.md`.

## Domain model

A **deck** is one TOML file describing what each key of the Stream Deck shows and
what it does. Loading a deck resolves its parent chain (a child's keys override
the parent's), builds one widget per physical key, and slices the optional
background image into per-key tiles. Deck loading lives in `deck.go`; the config
structs and the TOML-to-Go value conversion live in `config.go`.

A **widget** owns one key — or one touch-screen segment on devices that have a
touch screen — and renders the image for it. Every widget embeds the base widget
in `widget.go`, which holds the device handle, key index, background tile,
repaint interval and the configured actions; widgets that want an icon and label
embed the button widget instead and inherit that. The base type supplies the
default repaint policy (repaint once the interval has elapsed) and composites
background over foreground before pushing the image to the device. A widget that
must repaint when some external state changes overrides the repaint predicate.
The constructor switch in `widget.go` is the single source of truth for the `id`
values a deck config may use.

An **action** is declarative config, not widget code: run a command, emulate key
presses, paste via the clipboard, call a dbus method, control a media player,
switch between windows, switch to another deck, or drive the device itself. All of them are dispatched centrally in `deck.go` off
the key's config. Keep widgets render-only; give one a press hook only when it
has to react to the press itself.

## Layout

Flat `package main` at the repo root, no sub-packages. One file per widget type,
named `widget_<name>.go`; adding a widget means adding such a file plus a case in
the constructor switch. Shared drawing primitives, font lookup and point-size
fitting sit alongside it in the root.

Two layout engines coexist:

- `layouts.go` — frame-based. Splits a key into rectangles, evenly or from the
  config's layout string, and each frame is drawn independently.
- `widget_layout.go` with `widget_element.go` — element/segment-based. A widget
  declares icon, text, scrolling text and bar segments; the engine sizes and places them
  for a key or for a touch-screen segment.

Only the element-based engine handles touch-screen segments. Prefer it for new
widgets, and for anything that has to render to both a key and a screen segment.

## Runtime

`main.go` holds process state as package-level singletons (active deck, dbus
connection, virtual keyboard, desktop connection, recent-window list, parsed
flags) and runs a single event loop: a periodic tick that repaints the widgets
asking for it, key events from the device (short versus long press decided by a
hold threshold), window events from the desktop, changes of the session's lock,
suspend and screen state, SIGHUP to reload the deck config, and a shutdown
channel that fatal errors are posted to rather than panicking.

Window tracking sits behind an interface in `desktop.go`, and the kind
of session alone picks the implementation: the X server in an X11 session, the
GNOME Shell extension from `gnome-extension/` on Wayland. The two are never
mixed — under Wayland the X server only knows the XWayland windows, a subset of
what the extension reports, under IDs of its own. The extension owns a D-Bus
name while it is enabled, and the backend follows that name, so the extension
may start after deckmaster and come and go while it runs. A desktop tells the
event loop whenever it starts or stops reporting windows; the recent-window list
is emptied on every such change.

`session.go` decides when the session puts the device to sleep and wakes it up;
`dbus.go` only reports what happened, and only what the flags ask it to watch. A
reported suspend always counts. The state of the screens outranks the lock as
long as it is known: Mutter has to report it, which it does by signal on every
change. The device also sleeps on its own, by timeout or action: the end of a
lock leaves such a sleep alone, screens that turn on end it.

D-Bus signals pile up while the event loop waits for an unplugged device, and by
default the D-Bus library does not keep the order of signals that pile up. The
last state of the screens has to win, so they are watched on a connection of
their own whose signal handler keeps the order.

Degrade, don't abort: no way to track windows or no access to uinput disables
window tracking or key emulation with a message on stderr and the program runs
on. Only device init and the initial deck load are hard failures. Fonts are the
exception — they load at init and a failure exits.

The brightness flag is the authoritative brightness value at runtime: device
actions write it back and the brightness widget reads it. Nothing reads the value
back from the hardware.

## Platform constraints

Linux only. Window tracking is behind a build tag, and key emulation needs
`/dev/uinput`. Device access goes through the streamdeck library: per-key image
size, DPI, rows, columns and touch-screen geometry all come from the device it
reports — never hardcode them, they differ per Stream Deck model.

That library is not the released upstream one. Touch-screen and dial support
exists only on a fork, which `go.mod` replaces the upstream module with: a
checkout of it has to sit next to this repository. `BACKLOG.md` carries the
current state.

Go 1.26 is the floor (`go.mod`, and CI builds against it).

## Build, run, test

```bash
go build
go test ./...         # some tests talk to the D-Bus session bus and skip without one
golangci-lint run     # .golangci.yml — .golangci-soft.yml is the advisory set
DECKMASTER_RENDER_DIR=<folder> go test -run TestWidgetImages ./...
```

The last line draws widgets at the key sizes of several Stream Deck models and
on a touch-screen segment, and writes them as PNG sheets into the folder.

Run it against a deck config: `./deckmaster -deck decks/main.deck`. Example decks
live in `decks/`; `README.md` is the user-facing configuration reference.
