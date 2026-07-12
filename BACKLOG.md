# Backlog

## The build needs a local streamdeck fork

`go.mod` requires `github.com/muesli/streamdeck v0.4.0`, which has no Stream
Deck Plus support at all — that tag resolves to commit `c8c6e76`, whose
product-ID list ends at the XL. deckmaster calls `Holdable`,
`SetTouchScreenSegmentImage`, `ScreenSegmentWidth`, `ScreenSegmentHeight` and
`ScreenDPI`, none of which exist there.

Those APIs live on the fork `github.com/Someone0nEarth/streamdeck`, branch
`streamdeck-plus`. A `go.work` wires the two together:

```
use (
	.
	../streamdeck
)
```

It is git-ignored and holds a relative path, so it works on any machine that
checks the two repositories out side by side — but it does have to be recreated
per checkout, since it is not committed. `go.mod` stays untouched, which keeps
the door open for sending this upstream as a pull request.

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

## Untested against hardware

The Stream Deck Plus code compiles but has not run against a device since the
fork's API changed. Watch the brightness widget's touch-screen path: it now
feeds a single `ScreenDPI` into a layout that used to receive the vertical-only
DPI, so text there is sized against 184 instead of 181 — under two percent, and
the fit-to-box logic absorbs most of it, but only the device settles it.

## Optional: lint debt in widget_brightness.go

The convention review flags pre-existing findings there — doc comments that
restate the identifier's name, and nil checks on internal fields. Untouched so
far; none of them affect behaviour.
