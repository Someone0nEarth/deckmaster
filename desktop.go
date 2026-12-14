package main

import (
	"fmt"
	"image"
	"os"
	"strings"
)

// Desktop gives access to the windows of the desktop session.
type Desktop interface {
	// TrackWindows monitors the windows: it sends an
	// ActiveWindowChangedEvent when another window got active and a
	// WindowClosedEvent when a window got closed.
	TrackWindows(ch chan interface{})
	// RequestActivation requests a window to be focused.
	RequestActivation(w Window) error
	// CloseWindow closes a window.
	CloseWindow(w Window) error
	// Close terminates the connection to the desktop.
	Close()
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

// connectDesktop picks the way to talk to the desktop: on a GNOME Wayland
// session the shell extension, else (and as fallback) X11. Returns nil if no
// windows can be tracked.
func connectDesktop() Desktop {
	wayland := os.Getenv("XDG_SESSION_TYPE") == "wayland" || os.Getenv("WAYLAND_DISPLAY") != ""
	gnome := strings.Contains(strings.ToUpper(os.Getenv("XDG_CURRENT_DESKTOP")), "GNOME")

	if wayland && gnome {
		g, err := ConnectGnome(sessionBus)
		if err == nil {
			verbosef("Tracking windows via the GNOME Shell extension")
			return g
		}
		fmt.Fprintf(os.Stderr, "Could not reach the deckmaster GNOME Shell extension: %s\n", err)
		fmt.Fprintln(os.Stderr, "Without it only X11 (XWayland) windows can be tracked on Wayland!")
	}

	x, err := Connect(os.Getenv("DISPLAY"))
	if err == nil {
		verbosef("Tracking windows via X11")
		return x
	}
	fmt.Fprintf(os.Stderr, "Could not connect to X server: %s\n", err)
	fmt.Fprintln(os.Stderr, "Tracking window manager will be disabled!")
	return nil
}
