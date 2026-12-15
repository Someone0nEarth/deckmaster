package main

import (
	"fmt"
	"image"
	"image/color"
	"strings"
	"time"

	"github.com/golang/freetype/truetype"
)

// fields of a media player the mpris widget can show
const (
	mprisFieldTitle  = "title"
	mprisFieldArtist = "artist"
	mprisFieldAlbum  = "album"
	mprisFieldStatus = "status"
	mprisFieldPlayer = "player"
)

// shown in place of the first field while no player is running
const mprisNoPlayer = "-"

// MprisWidget is a widget displaying what a media player is playing.
type MprisWidget struct {
	*BaseWidget

	player string
	fields []string
	fonts  []string
	colors []color.Color

	players     *MediaPlayers
	lastVersion uint64
	painted     bool

	lastText  string
	textSince time.Time
	scrolling bool
}

// NewMprisWidget returns a new MprisWidget.
func NewMprisWidget(bw *BaseWidget, opts WidgetConfig) (*MprisWidget, error) {
	var player string
	_ = ConfigValue(opts.Config["player"], &player)
	var fields, fonts []string
	_ = ConfigValue(opts.Config["show"], &fields)
	_ = ConfigValue(opts.Config["font"], &fonts)
	var colors []color.Color
	_ = ConfigValue(opts.Config["color"], &colors)

	if len(fields) == 0 {
		fields = []string{mprisFieldTitle, mprisFieldArtist}
		if len(fonts) == 0 {
			fonts = []string{"bold", "regular"}
		}
	}
	for index, field := range fields {
		fields[index] = strings.ToLower(strings.TrimSpace(field))
		switch fields[index] {
		case mprisFieldTitle, mprisFieldArtist, mprisFieldAlbum, mprisFieldStatus, mprisFieldPlayer:
		default:
			return nil, fmt.Errorf("unknown field %q in the show option of the mpris widget", field)
		}
	}

	for len(fonts) < len(fields) {
		fonts = append(fonts, "regular")
	}
	for len(colors) < len(fields) {
		colors = append(colors, DefaultColor)
	}

	return &MprisWidget{
		BaseWidget: bw,
		player:     player,
		fields:     fields,
		fonts:      fonts,
		colors:     colors,
		players:    watchMediaPlayers(),
	}, nil
}

// RequiresUpdate returns true when the state of the media players changed,
// or a line is scrolling.
func (w *MprisWidget) RequiresUpdate() bool {
	if !w.painted {
		return true
	}
	if w.scrolling && time.Since(w.lastUpdate) >= tickerInterval {
		return true
	}
	return w.players != nil && w.players.Version() != w.lastVersion
}

// tickerLayout is what the layouts for a key and for a touch screen segment
// have in common.
type tickerLayout interface {
	AddTicker(text string, font *truetype.Font, fontColor color.Color, elapsed time.Duration)
	CreateImage(bounds image.Rectangle) image.Image
	Scrolls() bool
}

// Update renders the widget.
func (w *MprisWidget) Update() error {
	var player MediaPlayer
	found := false
	if w.players != nil {
		w.lastVersion = w.players.Version()
		player, found = w.players.Active(w.player)
	}
	w.painted = true

	lines := make([]string, len(w.fields))
	for index, field := range w.fields {
		if found {
			lines[index] = mprisField(player, field)
		}
	}
	if !found {
		lines[0] = mprisNoPlayer
	}

	// a new text starts scrolling from its beginning
	if text := strings.Join(lines, "\n"); text != w.lastText {
		w.lastText = text
		w.textSince = time.Now()
	}
	elapsed := time.Since(w.textSince)

	var layout tickerLayout
	if w.screenSegmentIndex != nil {
		layout = NewScreenSegmentLayout(w.dev.ScreenDPI)
	} else {
		layout = NewButtonLayout(w.dev.DPI)
	}
	for index, line := range lines {
		lineColor := w.colors[index]
		if found && player.Status != mprisPlaying {
			lineColor = dimColor(lineColor)
		}
		layout.AddTicker(line, fontByName(w.fonts[index]), lineColor, elapsed)
	}

	img := layout.CreateImage(w.getMaxImageSize())
	w.scrolling = layout.Scrolls()

	return w.render(w.dev, img)
}

// mprisField returns the text of a field of the player.
func mprisField(player MediaPlayer, field string) string {
	switch field {
	case mprisFieldTitle:
		return player.Title
	case mprisFieldArtist:
		return player.Artist
	case mprisFieldAlbum:
		return player.Album
	case mprisFieldStatus:
		return player.Status
	case mprisFieldPlayer:
		// browsers append an instance: "firefox.instance_1_23"
		application, _, _ := strings.Cut(player.Name, ".")
		return application
	default:
		panic(fmt.Sprintf("unexpected value: %v", field))
	}
}

// dimColor returns the color at half its brightness.
func dimColor(original color.Color) color.Color {
	red, green, blue, alpha := original.RGBA()
	// RGBA returns 16 bit values in 32 bits
	return color.RGBA64{uint16(red / 2), uint16(green / 2), uint16(blue / 2), uint16(alpha)} //nolint:gosec
}
