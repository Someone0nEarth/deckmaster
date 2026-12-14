package main

import (
	"image"
	"image/color"
	"strings"
)

// maximum number of characters shown per line, to keep the text readable
const mprisMaxLineLength = 16

// MprisWidget is a widget displaying what a media player is playing. Pressing
// it toggles play/pause, holding it skips to the next track (unless other
// actions are configured).
type MprisWidget struct {
	*BaseWidget

	player string
	fields []string
	fonts  []string
	frames []image.Rectangle
	colors []color.Color

	players     *MediaPlayers
	lastVersion uint64
	painted     bool
}

// NewMprisWidget returns a new MprisWidget.
func NewMprisWidget(bw *BaseWidget, opts WidgetConfig) *MprisWidget {
	var player string
	_ = ConfigValue(opts.Config["player"], &player)
	var fields, fonts, frameReps []string
	_ = ConfigValue(opts.Config["show"], &fields)
	_ = ConfigValue(opts.Config["font"], &fonts)
	_ = ConfigValue(opts.Config["layout"], &frameReps)
	var colors []color.Color
	_ = ConfigValue(opts.Config["color"], &colors)

	if len(fields) == 0 {
		fields = []string{"title", "artist"}
		if len(fonts) == 0 {
			fonts = []string{"bold", "regular"}
		}
	}

	layout := NewLayout(bw.getMaxImageSize().Dx(), bw.getMaxImageSize().Dy())
	frames := layout.FormatLayout(frameReps, len(fields))

	for i := 0; i < len(fields); i++ {
		if len(fonts) < i+1 {
			fonts = append(fonts, "regular")
		}
		if len(colors) < i+1 {
			colors = append(colors, DefaultColor)
		}
	}

	return &MprisWidget{
		BaseWidget: bw,
		player:     player,
		fields:     fields,
		fonts:      fonts,
		frames:     frames,
		colors:     colors,
		players:    watchMediaPlayers(),
	}
}

// RequiresUpdate returns true when the state of the media players changed.
func (w *MprisWidget) RequiresUpdate() bool {
	if !w.painted {
		return true
	}
	return w.players != nil && w.players.Version() != w.lastVersion
}

// Update renders the widget.
func (w *MprisWidget) Update() error {
	img := image.NewRGBA(w.getMaxImageSize())

	var player MediaPlayer
	found := false
	if w.players != nil {
		w.lastVersion = w.players.Version()
		player, found = w.players.Active(w.player)
	}
	w.painted = true

	for i, field := range w.fields {
		str := ""
		if found {
			str = mprisField(player, field)
		} else if i == 0 {
			str = "-"
		}
		if str == "" {
			continue
		}

		c := w.colors[i]
		if found && player.Status != "Playing" {
			c = dimColor(c)
		}

		drawString(img,
			w.frames[i],
			fontByName(w.fonts[i]),
			str,
			w.dev.DPI,
			-1,
			c,
			image.Pt(-1, -1))
	}

	return w.render(w.dev, img)
}

// TriggerAction gets called when the button is pressed and no action is
// configured for it.
func (w *MprisWidget) TriggerAction(hold bool) {
	command := "playpause"
	if hold {
		command = "next"
	}
	controlMediaPlayer(command + ":" + w.player)
}

// mprisField returns the text of a field ("title", "artist", "album",
// "status", "player") of the player.
func mprisField(p MediaPlayer, field string) string {
	var str string
	switch strings.ToLower(strings.TrimSpace(field)) {
	case "title":
		str = p.Title
	case "artist":
		str = p.Artist
	case "album":
		str = p.Album
	case "status":
		str = p.Status
	case "player":
		str, _, _ = strings.Cut(p.Name, ".")
	}

	runes := []rune(str)
	if len(runes) > mprisMaxLineLength {
		str = strings.TrimSpace(string(runes[:mprisMaxLineLength-1])) + "…"
	}
	return str
}

// dimColor returns the color at half its brightness.
func dimColor(c color.Color) color.Color {
	r, g, b, a := c.RGBA()
	return color.RGBA64{uint16(r / 2), uint16(g / 2), uint16(b / 2), uint16(a)}
}
