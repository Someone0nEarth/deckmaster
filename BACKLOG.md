# Backlog

## The build needs a local streamdeck fork

Upstream's `github.com/muesli/streamdeck v0.4.0` has no Stream Deck Plus support
at all — that tag resolves to commit `c8c6e76`, whose product-ID list ends at
the XL. deckmaster calls `Holdable`, `SetTouchScreenSegmentImage`,
`ScreenSegmentWidth`, `ScreenSegmentHeight` and `ScreenDPI`, none of which exist
there.

Those APIs live on the fork `github.com/Someone0nEarth/streamdeck`. Since
2026-12-15 the branch `desktop` of both repositories is where development
happens, and its `go.mod` carries

```
replace github.com/muesli/streamdeck => ../streamdeck
```

so the two repositories have to be checked out side by side; CI clones the
library next to the checkout for that. The earlier wiring through a git-ignored
`go.work` is gone: a fresh clone and CI could not build with it.

The `replace` line has to come out again on any branch that is sent upstream as
a pull request.

## Open: the fork's branch was never merged upstream

The `streamdeck-plus` branch carries 17 commits on top of `master`. Fourteen are
Someone0nEarth's (March–May 2023); the top three are Christian Muehlhaeuser's
(June–July 2023), so upstream had already taken the branch up as a pull request
and was editing it directly. Then it stopped, and `muesli/streamdeck` still has
no release containing it — `v0.4.0` remains the newest tag.

As long as that holds, deckmaster cannot depend on a released `streamdeck` and
every checkout needs the workspace above. Worth checking whether upstream's
`master` has since merged the branch, and if not, whether the pull request can
be revived.

## What the macOS machine can and cannot do

A full typecheck of every file, including the Linux build-tagged ones, runs
there:

```bash
GOOS=linux CGO_ENABLED=0 $GO build ./...
```

A plain `go build` on macOS fails on the Linux-only files with `undefined: Xorg`,
`undefined: Window` and `undefined: Connect`. Those are not defects — the files
carry a Linux build tag and are skipped on darwin.

Linking and running need cgo (`karalabe/hid`) and the device itself, so the
functional test belongs on the Linux machine. The build and typecheck do not.

The Go toolchain is not on `PATH` on the macOS machine. Its location is stored as
`$GO` in `.claude/settings.local.json`, which is git-ignored because the path is
machine-local.

## Keep the fork additive — and leave the single ScreenDPI alone

Upstream's condition for taking the branch was that `streamdeck` gains no
breaking changes. The agreement was a Discord conversation and left no written
record, so the commits are the only witness — and they bear it out: every public
change is an addition. `Device` gains screen and knob fields, `Key` gains
`Holdable`, and nothing released is renamed or removed. Hold any further work to
that line.

The condition also explains upstream's own three commits, which shrank the *new*
surface before it could be frozen — a public field that ships can never be
withdrawn again without causing exactly the break being avoided. That is why
`ScreenVerticalDPI` and `ScreenHorizontalDPI` became a single `ScreenDPI`.

Do not "restore" the split. The touch screen genuinely has non-square pixels —
800x100 px over 108x14 mm works out to 188 dpi across and 181 down — but the
only consumer is freetype's point-size-to-pixel conversion, which takes one
scalar. A second field could never be read, and would be dead public API in
perpetuity. The surviving `ScreenDPI` is the average of the two, 184.

## Tested against hardware

Since 2026-12-14 the `desktop` branch runs against a Stream Deck Plus (firmware
2.0.3.5): keys, knobs with one event per tick, touch, long touch, the touch
screen segments, reconnect after unplugging, sleep on screen lock. Sleep and
wake around a system suspend have not been tried.

## Go 1.26 is the floor

Both forks require Go 1.26 since 2026-12-15, because `golang.org/x/image`
v0.49.0 does. For the library that is a burden on its importers; lower it on a
branch meant for upstream by pinning an older `x/image`.

## Open: the GNOME Shell extension has no release channel

`gnome-extension/` is copied by hand (or by the setup repository's install
script) to `~/.local/share/gnome-shell/extensions/`. On Wayland the shell only
finds a new or changed extension after the next login.

## Open: let a deck bring its own images for widgets that draw themselves

`top` draws its tile in code: shape, gloss, margin and text positions are fixed
in `widget_top.go`. On 2026-12-27 the key icons of a deck were made 6 px smaller,
which took new images for the icon keys but a code change, the `margin` option,
for the CPU and memory keys.

A deck should be able to restyle such a widget from its own files. A starting
point for `top`:

- an image for the empty tile and one for the filled tile; the widget shows the
  filled one from the bottom up to the current value
- a `layout` for the number and the label, as `time` and `command` have
- without these options the widget draws its tile as it does today

`margin` is not needed for a deck that brings its own images. Which other
widgets should take images is undecided; the percentage bar of `brightness` is
also drawn in code.

## Optional: lint debt in widget_brightness.go

The convention review flags pre-existing findings there — doc comments that
restate the identifier's name, and nil checks on internal fields. Untouched so
far; none of them affect behaviour.
