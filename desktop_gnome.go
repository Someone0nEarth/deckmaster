package main

import (
	"bytes"
	"fmt"
	"image"
	"image/png"

	"github.com/godbus/dbus/v5"
)

// The GNOME Shell extension in gnome-extension/ exports this interface on the
// connection of the shell.
const (
	gnomeBusName   = "org.gnome.Shell"
	gnomePath      = "/com/github/deckmaster/Windows"
	gnomeInterface = "com.github.deckmaster.Windows"

	// size the window icons are requested in
	gnomeIconSize = 144
)

// Gnome provides an interface to a GNOME session via the deckmaster GNOME
// Shell extension. It works on Wayland, where the windows of other
// applications can't be accessed otherwise.
type Gnome struct {
	conn    *dbus.Conn
	busName string
	obj     dbus.BusObject
	signals chan *dbus.Signal
}

// ConnectGnome establishes a connection with the GNOME Shell extension.
func ConnectGnome(conn *dbus.Conn) (*Gnome, error) {
	return connectGnome(conn, gnomeBusName)
}

func connectGnome(conn *dbus.Conn, busName string) (*Gnome, error) {
	if conn == nil {
		return nil, fmt.Errorf("not connected to the session bus")
	}

	g := &Gnome{
		conn:    conn,
		busName: busName,
		obj:     conn.Object(busName, gnomePath),
	}
	// fails if the extension is not installed or not enabled
	if _, err := g.activeWindow(); err != nil {
		return nil, err
	}
	return g, nil
}

// Close stops tracking the windows.
func (g *Gnome) Close() {
	if g.signals == nil {
		return
	}
	_ = g.conn.RemoveMatchSignal(g.matchOptions()...)
	g.conn.RemoveSignal(g.signals)
	close(g.signals)
	g.signals = nil
}

func (g *Gnome) matchOptions() []dbus.MatchOption {
	return []dbus.MatchOption{
		dbus.WithMatchObjectPath(gnomePath),
		dbus.WithMatchInterface(gnomeInterface),
	}
}

// TrackWindows monitors the active window.
func (g *Gnome) TrackWindows(ch chan interface{}) {
	g.signals = make(chan *dbus.Signal, 16)
	g.conn.Signal(g.signals)
	if err := g.conn.AddMatchSignal(g.matchOptions()...); err != nil {
		verbosef("Can't watch the windows: %s", err)
	}

	signals := g.signals
	go func() {
		if win, err := g.activeWindow(); err == nil && win.ID != 0 {
			win.Icon = g.icon(win.ID)
			ch <- ActiveWindowChangedEvent{Window: win}
		}

		for s := range signals {
			if s.Path != gnomePath {
				continue
			}

			switch s.Name {
			case gnomeInterface + ".ActiveWindowChanged":
				var win Window
				if err := dbus.Store(s.Body, &win.ID, &win.Class, &win.Name); err != nil {
					continue
				}
				win.Icon = g.icon(win.ID)
				ch <- ActiveWindowChangedEvent{Window: win}

			case gnomeInterface + ".WindowClosed":
				var id uint64
				if err := dbus.Store(s.Body, &id); err != nil {
					continue
				}
				ch <- WindowClosedEvent{Window: Window{ID: id}}
			}
		}
	}()
}

// RequestActivation requests a window to be focused.
func (g *Gnome) RequestActivation(w Window) error {
	return g.obj.Call(gnomeInterface+".Activate", 0, w.ID).Err
}

// CloseWindow closes a window.
func (g *Gnome) CloseWindow(w Window) error {
	return g.obj.Call(gnomeInterface+".Close", 0, w.ID).Err
}

func (g *Gnome) activeWindow() (Window, error) {
	var win Window
	err := g.obj.Call(gnomeInterface+".ActiveWindow", 0).Store(&win.ID, &win.Class, &win.Name)
	return win, err
}

// icon returns the icon of the window's application. If there is none an
// empty image is returned, so the widget still shows the title.
func (g *Gnome) icon(id uint64) image.Image {
	var data []byte
	err := g.obj.Call(gnomeInterface+".Icon", 0, id, uint32(gnomeIconSize)).Store(&data)
	if err == nil && len(data) > 0 {
		if img, err := png.Decode(bytes.NewReader(data)); err == nil {
			return img
		}
	}
	return image.NewRGBA(image.Rect(0, 0, 1, 1))
}
