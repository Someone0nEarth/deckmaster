package main

import (
	"bytes"
	_ "embed" // for the icon below
	"fmt"
	"image"
	"image/png"
	"os"
)

//go:embed assets/window-unavailable.png
var windowUnavailableIcon []byte

// window IDs are never zero, neither on X11 nor on GNOME
const noWindowShown = uint64(0)

// RecentWindowWidget is a widget displaying a recently activated window.
type RecentWindowWidget struct {
	*ButtonWidget

	window    uint8
	selected  bool // show the window selected by the window actions instead
	showTitle bool

	// noWindowShown while the widget is blank or shows the unavailable icon
	lastID uint64

	unavailableIcon  image.Image
	showsUnavailable bool
}

// NewRecentWindowWidget returns a new RecentWindowWidget.
func NewRecentWindowWidget(bw *BaseWidget, opts WidgetConfig) (*RecentWindowWidget, error) {
	var selected bool
	_ = ConfigValue(opts.Config["selected"], &selected)
	var window int64
	if err := ConfigValue(opts.Config["window"], &window); err != nil && !selected {
		return nil, err
	}
	var showTitle bool
	_ = ConfigValue(opts.Config["showTitle"], &showTitle)

	widget, err := NewButtonWidget(bw, opts)
	if err != nil {
		return nil, err
	}
	unavailableIcon, err := png.Decode(bytes.NewReader(windowUnavailableIcon))
	if err != nil {
		return nil, err
	}

	return &RecentWindowWidget{
		ButtonWidget: widget,
		window:       uint8(window),
		selected:     selected,

		unavailableIcon: unavailableIcon,
		showTitle:       showTitle,
	}, nil
}

// index returns which of the recent windows the widget shows.
func (w *RecentWindowWidget) index() int {
	if w.selected {
		return selectedWindow
	}
	return int(w.window)
}

// RequiresUpdate returns true when the widget wants to be repainted.
func (w *RecentWindowWidget) RequiresUpdate() bool {
	if w.showsUnavailable == windowSourceAvailable {
		return true
	}
	if !windowSourceAvailable {
		return false
	}

	if w.index() < len(recentWindows) {
		return w.lastID != recentWindows[w.index()].ID
	}

	// the window it showed is gone
	return w.lastID != noWindowShown || w.BaseWidget.RequiresUpdate()
}

// Update renders the widget.
func (w *RecentWindowWidget) Update() error {
	img := image.NewRGBA(w.getMaxImageSize())

	if !windowSourceAvailable {
		w.showsUnavailable = true
		w.lastID = noWindowShown
		unavailable, err := w.unavailableImage()
		if err != nil {
			return err
		}
		return w.render(w.dev, unavailable)
	}
	w.showsUnavailable = false

	if i := w.index(); i < len(recentWindows) {
		if w.lastID == recentWindows[i].ID {
			return nil
		}
		w.lastID = recentWindows[i].ID

		window, err := w.windowImage(recentWindows[i])
		if err != nil {
			return err
		}
		return w.render(w.dev, window)
	}

	w.lastID = noWindowShown
	return w.render(w.dev, img)
}

// unavailableImage draws the icon telling that windows can't be tracked.
func (w *RecentWindowWidget) unavailableImage() (image.Image, error) {
	w.label = ""
	w.SetImage(w.unavailableIcon)
	return w.ButtonWidget.image()
}

// windowImage draws the icon and, with showTitle, the name of a window.
func (w *RecentWindowWidget) windowImage(window Window) (image.Image, error) {
	var name string
	if w.showTitle {
		name = window.Name
		runes := []rune(name)
		if len(runes) > 10 {
			name = string(runes[:10])
		}
	}

	w.label = name
	w.SetImage(window.Icon)
	return w.ButtonWidget.image()
}

// TriggerAction gets called when a button is pressed.
func (w *RecentWindowWidget) TriggerAction(hold bool) {
	if desktop == nil {
		fmt.Fprintln(os.Stderr, "Window tracking is disabled!")
		return
	}

	if i := w.index(); i < len(recentWindows) {
		if hold {
			_ = desktop.CloseWindow(recentWindows[i])
			return
		}

		_ = desktop.RequestActivation(recentWindows[i])
	}
}
