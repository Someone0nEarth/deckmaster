package main

import (
	"fmt"
	"image"
	"os"
	"strings"
)

// Desktop gives access to the windows of the desktop session.
type Desktop interface {
	// TrackWindows monitors the windows: it sends a WindowSourceChangedEvent
	// when it starts or stops to learn about windows, an
	// ActiveWindowChangedEvent when another window got active and a
	// WindowClosedEvent when a window got closed.
	TrackWindows(events chan interface{})
	// RequestActivation requests a window to be focused.
	RequestActivation(w Window) error
	// CloseWindow closes a window.
	CloseWindow(w Window) error
	// Close terminates the connection to the desktop.
	Close()
}

// WindowSourceChangedEvent gets emitted when the desktop starts or stops
// reporting windows. Windows known from before are gone then.
type WindowSourceChangedEvent struct {
	Available bool
}

// ActiveWindowChangedEvent gets emitted when the active window changes.
type ActiveWindowChangedEvent struct {
	Window Window
}

// WindowClosedEvent gets emitted when a window gets closed.
type WindowClosedEvent struct {
	Window Window
}

// Window describes a window of the desktop.
type Window struct {
	ID    uint64
	Class string
	Name  string
	Icon  image.Image
}

// connectDesktop picks the way to talk to the desktop by the kind of session:
// X11, or on Wayland the GNOME Shell extension. Returns nil if the session
// offers no way to track windows.
func connectDesktop() Desktop {
	if os.Getenv("XDG_SESSION_TYPE") == "wayland" || os.Getenv("WAYLAND_DISPLAY") != "" {
		gnome := strings.Contains(strings.ToUpper(os.Getenv("XDG_CURRENT_DESKTOP")), "GNOME")
		if !gnome || sessionBus == nil {
			fmt.Fprintln(os.Stderr, "On Wayland windows can only be tracked on GNOME, via the deckmaster GNOME Shell extension and D-Bus")
			fmt.Fprintln(os.Stderr, "Tracking window manager will be disabled!")
			return nil
		}
		return NewGnome(sessionBus)
	}

	xorg, err := Connect(os.Getenv("DISPLAY"))
	if err != nil {
		fmt.Fprintf(os.Stderr, "Could not connect to X server: %s\n", err)
		fmt.Fprintln(os.Stderr, "Tracking window manager will be disabled!")
		return nil
	}
	return xorg
}
