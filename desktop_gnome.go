//go:build linux
// +build linux

package main

import (
	"bytes"
	"fmt"
	"image"
	"image/png"
	"os"

	"github.com/godbus/dbus/v5"
)

// The GNOME Shell extension in gnome-extension/ owns this bus name while it is
// enabled and exports the interface below.
const (
	gnomeBusName   = "com.github.deckmaster.Windows"
	gnomePath      = "/com/github/deckmaster/Windows"
	gnomeInterface = "com.github.deckmaster.Windows"

	gnomeIconSize = 144
	// reported by the extension while no window has the focus
	gnomeNoWindow = uint64(0)

	nameOwnerChangedSignal = "org.freedesktop.DBus.NameOwnerChanged"
)

// Gnome provides an interface to a GNOME session via the deckmaster GNOME
// Shell extension. On Wayland the windows of other applications can't be
// reached any other way.
type Gnome struct {
	conn    *dbus.Conn
	busName string
	windows dbus.BusObject
	signals chan *dbus.Signal
}

// NewGnome returns the desktop of a GNOME session. The extension does not have
// to be running yet.
func NewGnome(conn *dbus.Conn) *Gnome {
	return newGnome(conn, gnomeBusName)
}

func newGnome(conn *dbus.Conn, busName string) *Gnome {
	return &Gnome{
		conn:    conn,
		busName: busName,
		windows: conn.Object(busName, gnomePath),
		signals: make(chan *dbus.Signal, 16),
	}
}

// Close stops tracking the windows.
func (g *Gnome) Close() {
	for _, options := range g.matchOptions() {
		_ = g.conn.RemoveMatchSignal(options...)
	}
	g.conn.RemoveSignal(g.signals)
	close(g.signals)
}

func (g *Gnome) matchOptions() [][]dbus.MatchOption {
	return [][]dbus.MatchOption{
		{
			dbus.WithMatchObjectPath(gnomePath),
			dbus.WithMatchInterface(gnomeInterface),
		},
		{
			dbus.WithMatchInterface("org.freedesktop.DBus"),
			dbus.WithMatchMember("NameOwnerChanged"),
			dbus.WithMatchArg(0, g.busName),
		},
	}
}

// TrackWindows monitors the extension and the windows it reports. The
// extension may appear and vanish at any time: it gets enabled later, or the
// shell restarts.
func (g *Gnome) TrackWindows(events chan interface{}) {
	g.conn.Signal(g.signals)
	for _, options := range g.matchOptions() {
		if err := g.conn.AddMatchSignal(options...); err != nil {
			verbosef("Can't watch the windows: %s", err)
		}
	}

	go func() {
		var running bool
		if err := g.conn.BusObject().Call("org.freedesktop.DBus.NameHasOwner", 0, g.busName).Store(&running); err != nil {
			verbosef("Can't look for the GNOME Shell extension: %s", err)
		}
		g.announce(events, running)

		for signal := range g.signals {
			switch signal.Name {
			case nameOwnerChangedSignal:
				var name, previousOwner, owner string
				if err := dbus.Store(signal.Body, &name, &previousOwner, &owner); err != nil || name != g.busName {
					continue
				}
				g.announce(events, owner != "")

			case gnomeInterface + ".ActiveWindowChanged":
				var window Window
				if err := dbus.Store(signal.Body, &window.ID, &window.Class, &window.Name); err != nil {
					continue
				}
				window.Icon = g.icon(window.ID)
				events <- ActiveWindowChangedEvent{Window: window}

			case gnomeInterface + ".WindowClosed":
				var id uint64
				if err := dbus.Store(signal.Body, &id); err != nil {
					continue
				}
				events <- WindowClosedEvent{Window: Window{ID: id}}
			}
		}
	}()
}

// announce reports whether the extension is running, and the window that is
// active when it starts.
func (g *Gnome) announce(events chan interface{}, running bool) {
	events <- WindowSourceChangedEvent{Available: running}
	if !running {
		fmt.Fprintln(os.Stderr, "The deckmaster GNOME Shell extension is not running: windows can't be tracked until it is")
		return
	}

	var window Window
	err := g.windows.Call(gnomeInterface+".ActiveWindow", 0).Store(&window.ID, &window.Class, &window.Name)
	if err != nil || window.ID == gnomeNoWindow {
		return
	}
	window.Icon = g.icon(window.ID)
	events <- ActiveWindowChangedEvent{Window: window}
}

// RequestActivation requests a window to be focused.
func (g *Gnome) RequestActivation(window Window) error {
	return g.windows.Call(gnomeInterface+".Activate", 0, window.ID).Err
}

// CloseWindow closes a window.
func (g *Gnome) CloseWindow(window Window) error {
	return g.windows.Call(gnomeInterface+".Close", 0, window.ID).Err
}

// icon returns the icon of the window's application. An application without
// icon gets a transparent one, so the widget still shows the title.
func (g *Gnome) icon(id uint64) image.Image {
	var data []byte
	err := g.windows.Call(gnomeInterface+".Icon", 0, id, uint32(gnomeIconSize)).Store(&data)
	if err == nil && len(data) > 0 {
		if icon, err := png.Decode(bytes.NewReader(data)); err == nil {
			return icon
		}
	}
	return image.NewRGBA(image.Rect(0, 0, 1, 1))
}
