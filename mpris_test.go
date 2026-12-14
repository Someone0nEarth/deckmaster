package main

import (
	"testing"

	"github.com/godbus/dbus/v5"
)

func TestMediaPlayerFromProperties(t *testing.T) {
	p := mediaPlayerFromProperties("spotify", map[string]dbus.Variant{
		"PlaybackStatus": dbus.MakeVariant("Playing"),
		"Metadata": dbus.MakeVariant(map[string]dbus.Variant{
			"xesam:title":  dbus.MakeVariant("Song"),
			"xesam:artist": dbus.MakeVariant([]string{"A", "B"}),
			"xesam:album":  dbus.MakeVariant("Album"),
		}),
	})
	want := MediaPlayer{Name: "spotify", Status: "Playing", Title: "Song", Artist: "A, B", Album: "Album"}
	if p != want {
		t.Errorf("got %+v, want %+v", p, want)
	}

	// players may leave out anything
	p = mediaPlayerFromProperties("x", map[string]dbus.Variant{})
	if p != (MediaPlayer{Name: "x"}) {
		t.Errorf("empty properties: got %+v", p)
	}
}

func TestActiveMediaPlayer(t *testing.T) {
	m := &MediaPlayers{players: map[string]MediaPlayer{
		"a": {Name: "firefox.instance_1", Status: "Paused", changed: 9},
		"b": {Name: "spotify", Status: "Playing", changed: 2},
		"c": {Name: "vlc", Status: "Playing", changed: 5},
		"d": {Name: "mpv", Status: "Stopped", changed: 10},
	}}

	tests := []struct {
		filter string
		want   string
	}{
		{"", "vlc"}, // playing, most recently started
		{"spotify", "spotify"},
		{"Firefox", "firefox.instance_1"},
		{"mpv", "mpv"},
	}
	for _, tt := range tests {
		p, ok := m.Active(tt.filter)
		if !ok || p.Name != tt.want {
			t.Errorf("filter %q: got %q (%t), want %q", tt.filter, p.Name, ok, tt.want)
		}
	}

	if p, ok := m.Active("nothing"); ok {
		t.Errorf("unknown player: got %+v", p)
	}
	if err := m.Control("rewind", ""); err == nil {
		t.Error("unknown command: want an error")
	}
}

func TestMprisField(t *testing.T) {
	p := MediaPlayer{
		Name:   "chromium.instance42",
		Status: "Paused",
		Title:  "A very long title that does not fit",
		Artist: "Artist",
	}
	tests := map[string]string{
		"title":   "A very long title that does not fit",
		"artist":  "Artist",
		" Status": "Paused",
		"player":  "chromium",
		"album":   "",
		"unknown": "",
	}
	for field, want := range tests {
		if got := mprisField(p, field); got != want {
			t.Errorf("%q: got %q, want %q", field, got, want)
		}
	}
}

// Reads the players of the running session, whatever they are.
func TestWatchMediaPlayers(t *testing.T) {
	initDBus()
	m := watchMediaPlayers()
	if m == nil {
		t.Skip("no session bus")
	}
	if m.Version() == 0 {
		t.Error("players were not read")
	}
	if p, ok := m.Active(""); ok {
		t.Logf("active player: %s, %s, title set: %t", p.Name, p.Status, p.Title != "")
	}
}
