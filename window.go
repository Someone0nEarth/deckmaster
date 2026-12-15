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
	selectedWindow = previousWindow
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
	selectedWindow = previousWindow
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

// index of the previously used window in the recent windows; the active one
// comes before it
const previousWindow = 1

// selectedWindow is the index of the recent window the window actions select.
// The active window can't be selected.
var selectedWindow = previousWindow

// clampWindowSelection keeps a selection within count windows.
func clampWindowSelection(selection, count int) int {
	if selection >= count {
		selection = count - 1
	}
	if selection < previousWindow {
		selection = previousWindow
	}
	return selection
}

// moveWindowSelection moves a selection by delta within count windows,
// wrapping around at both ends and skipping the active window.
func moveWindowSelection(selection, delta, count int) int {
	selectable := count - previousWindow
	if selectable < 1 {
		return previousWindow
	}
	position := (clampWindowSelection(selection, count) - previousWindow + delta) % selectable
	if position < 0 {
		position += selectable
	}
	return position + previousWindow
}

// executeWindowAction executes a window action of a deck config.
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
		window := recentWindows[selectedWindow]
		var err error
		if action == "close" {
			err = desktop.CloseWindow(window)
		} else {
			err = desktop.RequestActivation(window)
		}
		if err != nil {
			fmt.Fprintf(os.Stderr, "Can't %s window %q: %s\n", action, window.Name, err)
		}

	default:
		fmt.Fprintln(os.Stderr, "Unrecognized window action:", action)
	}
}
