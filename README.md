# deckmaster

[![Latest Release](https://img.shields.io/github/release/muesli/deckmaster.svg?style=for-the-badge)](https://github.com/muesli/deckmaster/releases)
[![Go Doc](https://img.shields.io/badge/godoc-reference-blue.svg?style=for-the-badge)](https://pkg.go.dev/github.com/muesli/deckmaster)
[![Software License](https://img.shields.io/badge/license-MIT-blue.svg?style=for-the-badge)](/LICENSE)
[![Build Status](https://img.shields.io/github/actions/workflow/status/muesli/deckmaster/build.yml?branch=master&style=for-the-badge)](https://github.com/muesli/deckmaster/actions)
[![Go ReportCard](https://goreportcard.com/badge/github.com/muesli/deckmaster?style=for-the-badge)](https://goreportcard.com/report/muesli/deckmaster)

An application to control your Elgato Stream Deck on Linux

## Features

- Multiple pages & navigation between decks
- Buttons (icons & text)
- Background images
- Brightness control
- Supports different actions for short & long presses
- Comes with a collection of widgets:
    - Buttons
    - Time (with formatting)
    - CPU/Mem usage
    - Weather
    - Command output
    - Recently used windows (X11-only)
- Lets you trigger several actions:
    - Run commands
    - Emulate a key-press
    - Paste to clipboard
    - Trigger a dbus call

## Installation

### Packages

- Arch Linux: [deckmaster](https://aur.archlinux.org/packages/deckmaster/)
- [Packages](https://github.com/muesli/deckmaster/releases) in Alpine, Debian & RPM formats
- [Binaries](https://github.com/muesli/deckmaster/releases) for various architectures

### From source

Make sure you have a working Go environment (Go 1.26 or higher is required).
See the [install instructions](https://golang.org/doc/install.html).

To install deckmaster, simply run:

    git clone https://github.com/muesli/deckmaster.git
    cd deckmaster
    go build

## System Setup

On Linux you need to set up some `udev` rules to be able to access the device as
a regular user. Edit `/etc/udev/rules.d/99-streamdeck.rules` and add these lines:

```
SUBSYSTEM=="usb", ATTRS{idVendor}=="0fd9", ATTRS{idProduct}=="0060", MODE:="666", GROUP="plugdev", SYMLINK+="streamdeck"
SUBSYSTEM=="usb", ATTRS{idVendor}=="0fd9", ATTRS{idProduct}=="006d", MODE:="666", GROUP="plugdev", SYMLINK+="streamdeck"
SUBSYSTEM=="usb", ATTRS{idVendor}=="0fd9", ATTRS{idProduct}=="0080", MODE:="666", GROUP="plugdev", SYMLINK+="streamdeck"
SUBSYSTEM=="usb", ATTRS{idVendor}=="0fd9", ATTRS{idProduct}=="0063", MODE:="666", GROUP="plugdev", SYMLINK+="streamdeck-mini"
SUBSYSTEM=="usb", ATTRS{idVendor}=="0fd9", ATTRS{idProduct}=="006c", MODE:="666", GROUP="plugdev", SYMLINK+="streamdeck-xl"
SUBSYSTEM=="usb", ATTRS{idVendor}=="0fd9", ATTRS{idProduct}=="0084", MODE:="666", GROUP="plugdev", SYMLINK+="streamdeck-plus"
```

Make sure your user is part of the `plugdev` group and reload the rules with
`sudo udevadm control --reload-rules`. Unplug and re-plug the device, and you
should be good to go.

### Starting deckmaster automatically

If you want deckmaster to be started automatically upon device plugin, you can
use systemd path activation, adding `streamdeck.path` and `streamdeck.service`
files to `$HOME/.config/systemd/user`.

`streamdeck.path` contents:

```ini
[Unit]
Description="Stream Deck Device Path"

[Path]
# the device name will be different if you use streamdeck-mini or streamdeck-xl
PathExists=/dev/streamdeck
Unit=streamdeck.service

[Install]
WantedBy=multi-user.target
```

`streamdeck.service` contents:

```ini
[Unit]
Description=Deckmaster Service

[Service]
# adjust the path to deckmaster and .deck file to suit your needs
ExecStart=/usr/local/bin/deckmaster --deck path-to/some.deck
Restart=on-failure
ExecReload=kill -HUP $MAINPID

[Install]
WantedBy=default.target
```

Then enable and start the `streamdeck.path` unit:

```bash
systemctl --user enable streamdeck.path
systemctl --user start streamdeck.path
```

## Usage

Start `deckmaster` with the initial deck configuration you want to load:

```bash
deckmaster -deck deck/main.deck
```

While the screen is locked or the system is suspended the device sleeps (needs
D-Bus). To keep it on:

```bash
deckmaster -session-sleep=false
```

In a GNOME session the device can sleep and wake up along with the screens
instead:

```bash
deckmaster -screen-sleep
```

It then stays on at the lock screen as long as the screens are lit. Screens that
turn on wake the device even if the sleep timeout or a `sleep` action put it to
sleep. Pressing a key wakes it while the screens are off.

You can control the brightness, in percent:

```bash
deckmaster -brightness 50
```

Control a specific streamdeck:

```bash
deckmaster -device [serial number]
```

Set a sleep timeout after which the screen gets turned off:

```bash
deckmaster -sleep 10m
```

## Configuration

You can find a few example configurations in the [decks](https://github.com/muesli/deckmaster/tree/master/decks)
directory. Edit them to your needs!

### Widgets

Any widget is build up the following way:

```toml
[[keys]]
  index = 0
```

`index` needs to be present in every widget and describes the position of the
widget on the streamdeck. `index` is 0-indexed and counted from top to bottom
and left to right.

#### Update interval for widgets

Optionally, you can configure an update `interval` for each widget:

```toml
[keys.widget]
  id = "button"
  interval = 500 # optional
```

The attribute `interval` defines the time in `ms` between two consecutive
updates of a widget.

#### Touch Screen Segments for widgets

Optionally, you can configure the screen `segment` index for displaying the widget on the screen,
e.g. the touch screen of the Elgato Stream Deck+ device (which has 4 segments).

You can see some config examples in `decks/streamdeck-plus.deck` .

```toml
[keys.widget]
  id = "button"
  segment = 0
```

#### Button

A simple button that can display an image and/or a label.

```toml
[keys.widget]
  id = "button"
  [keys.widget.config]
    icon = "/some/image.png" # optional
    label = "My Button" # optional
    fontsize = 10.0 # optional
    color = "#fefefe" # optional
    flatten = true # optional
```

If `flatten` is `true` all opaque pixels of the icon will have the color `color`.

#### Recent Window (requires X11 or GNOME)

In an X11 session deckmaster reads the windows from the X server. On Wayland
other applications' windows are out of reach, so there window tracking is only
supported on GNOME, via the small Shell extension in `gnome-extension/`: copy
its folder to `~/.local/share/gnome-shell/extensions/`, log in again and enable
it with `gnome-extensions enable deckmaster-windows@Someone0nEarth-on-github`.

The extension may be enabled or disabled while deckmaster runs. As long as
windows can't be tracked the widget shows a crossed-out window.

```toml
[keys.widget]
  id = "recentWindow"
  [keys.widget.config]
    window = 1 # 0 is the active window, 1 the one used before, ...
    selected = true # optional, instead of window: follow the window actions
    showTitle = true # optional
```

If `showTitle` is `true`, the title of the window is shown below the window
icon on a key, and beside it on a touch-screen segment (`segment`). A title too
long for the space shrinks a little and is then cut off with "…".

#### Time

A flexible widget that can display the current time or date.

```toml
[keys.widget]
  id = "time"
  [keys.widget.config]
    format = "%H;%i;%s"
    font = "bold;regular;thin" # optional
    color = "#fefefe" # optional
    layout = "0x0+72x24;0x24+72x24;0x48+72x24" # optional
```

With `layout` custom layouts can be definded in the format `[posX]x[posY]+[width]x[height]`.

Values for `format` are:

| %   | gets replaced with                                                 |
| --- | ------------------------------------------------------------------ |
| %Y  | A full numeric representation of a year, 4 digits                  |
| %y  | A two digit representation of a year                               |
| %F  | A full textual representation of a month, such as January or March |
| %M  | A short textual representation of a month, three letters           |
| %m  | Numeric representation of a month, with leading zeros              |
| %l  | A full textual representation of the day of the week               |
| %D  | A textual representation of a day, three letters                   |
| %d  | Day of the month, 2 digits with leading zeros                      |
| %h  | 12-hour format of an hour with leading zeros                       |
| %H  | 24-hour format of an hour with leading zeros                       |
| %i  | Minutes with leading zeros                                         |
| %s  | Seconds with leading zeros                                         |
| %a  | Lowercase Ante meridiem and Post meridiem                          |
| %t  | Timezone abbreviation                                              |

#### Top

This widget shows the current CPU or memory utilization as a graphite tile
that fills from the bottom, with the percentage and `% CPU` or `% MEM` on it.
Unless `margin` is set, the tile leaves a margin of 1/18 of the key size; on a touch screen segment it
spans the segment, with a margin of 1/18 of the segment height.

```toml
[keys.widget]
  id = "top"
  [keys.widget.config]
    mode = "cpu"
    color = "#fefefe" # optional, the text
    fillColor = "#d497de" # optional, the filled part of the tile
    margin = 10 # optional, pixels around the tile
```

There are two values for `mode`: `cpu` and `memory`.

#### Command

A widget that displays the output of commands.

```toml
[keys.widget]
  id = "command"
  [keys.widget.config]
    command = "echo 'Files:'; ls -a ~ | wc -l"
    font = "regular;bold" # optional
    color = "#fefefe" # optional
    layout = "0x0+72x20;0x20+72x52" # optional
    iconFromOutput = true # optional
```

If `iconFromOutput` is `true`, the first line the (first) command prints is the
path of an image, which is drawn like the icon of a button. The rest of the
output is the text, drawn on top of it. With an empty first line there is no
image. A relative path starts at the folder of the deck.

#### Weather

A widget that displays the weather condition and temperature.

```toml
[keys.widget]
  id = "weather"
  [keys.widget.config]
    location = "MyCity" # optional
    unit = "celsius" # optional
    color = "#fefefe" # optional
    flatten = true # optional
    theme = "openmoji" # optional
```

The supported location types can be found [here](http://wttr.in/:help). The unit
has to be either `celsius` or `fahrenheit`. If `flatten` is `true` all opaque
pixels of the condition icon will have the color `color`. In case `theme` is set
corresponding icons with correct names need to be placed in
`~/.local/share/deckmaster/themes/[theme]`. The default icons with their
respective names can be found [here](https://github.com/muesli/deckmaster/tree/master/assets/weather).

#### Media player (requires D-Bus)

A widget that displays what a media player is playing (via MPRIS). It gets
repainted when the player changes its state and is dimmed while the player is
paused. To control the player with it, give the key an `mpris` action.

```toml
[keys.widget]
  id = "mpris"
  [keys.widget.config]
    player = "spotify" # optional, part of the player's name
    show = "title;artist" # optional: title, artist, album, status, player
    font = "bold;regular" # optional
    color = "#fefefe;#fefefe" # optional
```

A line too long for the key or segment scrolls back and forth.

#### Brightness

A widget that displays brightness level of the stream deck.

```toml
[keys.widget]
  id = "brightness"
  [keys.widget.config]
    icon = "assets/lightmode_white.png" # optional
    bar = true # optional 
    percentage = true # optional
```

The `bar` and `percentage` are both activated as default.
On a touch-screen segment (`segment`), like the ones on the Stream Deck+, the
icon and the percentage sit side by side and the bar spans the whole width
below them.

### Actions

You can hook up any key with several actions. A regular keypress will trigger
the widget's configured `keys.action`, while holding the key will trigger
`keys.action_hold`.

#### Switch deck

```toml
[keys.action]
  deck = "relative/path/to/another.deck"
```

#### Run a command

```toml
[keys.action]
  exec = "some_command --with-parameters"
```

#### Emulate key-presses

```toml
[keys.action]
  keycode = "Leftctrl-C"
```

Emulate a series of key-presses with delay in between:

```toml
[keys.action]
  keycode = "Leftctrl-X+500 / Leftctrl-V / Num1"
```

A list of available `keycodes` can be found here: [keycodes](https://github.com/muesli/deckmaster/blob/master/keycodes.go)

#### Paste to clipboard

```toml
[keys.action]
  paste = "some text"
```

#### Control a media player

Sends a command to a media player via MPRIS (needs D-Bus): `playpause`,
`play`, `pause`, `stop`, `next` or `previous`.

```toml
[keys.action]
  mpris = "playpause"
```

Without further ado the player that is playing gets the command, or else the
one that was used last. To pick a specific one append a part of its name:
`mpris = "next:spotify"`.

#### Switch between windows

Goes through the recently used windows (`next`, `previous`) and switches to
(`activate`) or closes (`close`) the selected one. A `recentWindow` widget with
`selected = true` shows the selection, which starts at the previously used
window.

```toml
[keys.action]
  window = "next"
```

#### Trigger a dbus call

```toml
[keys.action]
  [keys.action.dbus]
    bus = "session" # optional: "session" (default) or "system"
    object = "org.freedesktop.Notifications"
    path = "/org/freedesktop/Notifications"
    method = "org.freedesktop.Notifications.Notify"
    args = ["deckmaster", 0, "", "Hello", "from the deck", [], {}, 5000]
```

`args` are the arguments of the method. Their D-Bus types are looked up from
the service (introspection), so a plain number works for any integer type.
Supported are the basic types, variants, arrays of those and dictionaries with
string keys. If the service can't be introspected the types are guessed:
integers are sent as `int32`, lists of strings as string arrays.

Instead of `args` a single string argument can be given as `value = "..."`.

#### Device actions

Increase the brightness. If no value is specified, it will be increased by 10%:

```toml
[keys.action]
  device = "brightness+5"
```

Decrease the brightness. If no value is specified, it will be decreased by 10%:

```toml
[keys.action]
  device = "brightness-5"
```

Set the brightness to a specific value between 0 and 100:

```toml
[keys.action]
  device = "brightness=50"
```

Put the device into sleep mode, blanking the screen until the next key gets
pressed:

```toml
[keys.action]
  device = "sleep"
```

### Background Image

You can configure each deck to display an individual wallpaper behind its
widgets:

```toml
background = "/some/image.png"
```

### Re-using another deck's configuration

If you specify a `parent` inside a deck's configuration, it will inherit all
of the parent's settings that are not overwritten by the deck's own settings.
This even works recursively:

```toml
parent = "another.deck"
```

## More Decks!

* [deckmaster-emojis](https://github.com/muesli/deckmaster-emojis), an Emoji keyboard deck
* [deckmaster-helldivers2](https://github.com/boj/deckmaster-helldivers2), a deck for calling down Helldivers 2 game stratagems

Made your own useful decks? Submit a pull request!

## Feedback

Got some feedback or suggestions? Please open an issue or drop me a note!

* [Twitter](https://twitter.com/mueslix)
* [The Fediverse](https://mastodon.social/@fribbledom)
