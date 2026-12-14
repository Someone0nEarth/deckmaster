package main

import (
	"fmt"
	"image"
	"os"
)

// RecentWindowWidget is a widget displaying a recently activated window.
type RecentWindowWidget struct {
	*ButtonWidget

	window    uint8
	selected  bool // show the window selected by the window actions instead
	showTitle bool

	lastID uint64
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

	return &RecentWindowWidget{
		ButtonWidget: widget,
		window:       uint8(window),
		selected:     selected,
		showTitle:    showTitle,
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
	if w.index() < len(recentWindows) {
		return w.lastID != recentWindows[w.index()].ID
	}

	// the window it showed is gone
	return w.lastID != 0 || w.BaseWidget.RequiresUpdate()
}

// Update renders the widget.
func (w *RecentWindowWidget) Update() error {
	img := image.NewRGBA(w.getMaxImageSize())

	if i := w.index(); i < len(recentWindows) {
		if w.lastID == recentWindows[i].ID {
			return nil
		}
		w.lastID = recentWindows[i].ID

		var name string
		if w.showTitle {
			name = recentWindows[i].Name
			runes := []rune(name)
			if len(runes) > 10 {
				name = string(runes[:10])
			}
		}

		w.label = name
		w.SetImage(recentWindows[i].Icon)
		return w.ButtonWidget.Update()
	}

	w.lastID = 0
	return w.render(w.dev, img)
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
