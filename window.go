package main

import (
	"fmt"
	"os"

	"github.com/muesli/streamdeck"
)

func handleActiveWindowChanged(dev *streamdeck.Device, event ActiveWindowChangedEvent) {
	verbosef("Active window changed to %s (%d, %s)",
		event.Window.Class, event.Window.ID, event.Window.Name)

	// remove dupes
	i := 0
	for _, rw := range recentWindows {
		if rw.ID == event.Window.ID {
			continue
		}

		recentWindows[i] = rw
		i++
	}
	recentWindows = recentWindows[:i]

	keys := int(dev.Keys)
	recentWindows = append([]Window{event.Window}, recentWindows...)
	if len(recentWindows) > keys {
		recentWindows = recentWindows[0:keys]
	}
	// start over with the previously used window
	selectedWindow = 1
	deck.updateWidgets()
}

// windowSourceAvailable tells whether the desktop reports windows at the
// moment. It doesn't without a desktop connection, and on GNOME while the
// shell extension is not running.
var windowSourceAvailable bool

func handleWindowSourceChanged(event WindowSourceChangedEvent) {
	verbosef("Window source available: %t", event.Available)

	windowSourceAvailable = event.Available
	recentWindows = nil
	selectedWindow = 1
	deck.updateWidgets()
}

func handleWindowClosed(event WindowClosedEvent) {
	i := 0
	for _, rw := range recentWindows {
		if rw.ID == event.Window.ID {
			continue
		}

		recentWindows[i] = rw
		i++
	}
	recentWindows = recentWindows[:i]
	selectedWindow = clampWindowSelection(selectedWindow, len(recentWindows))
	deck.updateWidgets()
}

// selectedWindow is the index of the recent window that is selected by the
// window actions "next" and "previous". The active window (index 0) can't be
// selected, as long as there is another one.
var selectedWindow = 1

// clampWindowSelection keeps a selection within count windows.
func clampWindowSelection(selection, count int) int {
	if selection >= count {
		selection = count - 1
	}
	if selection < 1 {
		selection = 1
	}
	return selection
}

// moveWindowSelection moves a selection by delta within count windows,
// wrapping around at both ends and skipping the active window.
func moveWindowSelection(selection, delta, count int) int {
	selectable := count - 1 // all but the active one
	if selectable < 1 {
		return 1
	}
	i := (clampWindowSelection(selection, count) - 1 + delta) % selectable
	if i < 0 {
		i += selectable
	}
	return i + 1
}

// executeWindowAction executes a window action: "next" and "previous" move
// the selection through the recently used windows, "activate" and "close"
// act on the selected one.
func executeWindowAction(action string) {
	switch action {
	case "next":
		selectedWindow = moveWindowSelection(selectedWindow, 1, len(recentWindows))
	case "previous":
		selectedWindow = moveWindowSelection(selectedWindow, -1, len(recentWindows))

	case "activate", "close":
		if desktop == nil {
			fmt.Fprintln(os.Stderr, "Window tracking is disabled!")
			return
		}
		if selectedWindow >= len(recentWindows) {
			return
		}
		win := recentWindows[selectedWindow]
		var err error
		if action == "close" {
			err = desktop.CloseWindow(win)
		} else {
			err = desktop.RequestActivation(win)
		}
		if err != nil {
			fmt.Fprintf(os.Stderr, "Can't %s window %q: %s\n", action, win.Name, err)
		}

	default:
		fmt.Fprintln(os.Stderr, "Unrecognized window action:", action)
	}
}
