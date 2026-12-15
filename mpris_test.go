//go:build linux
// +build linux

package main

import (
	"testing"

	"github.com/godbus/dbus/v5"
)

func TestMediaPlayerFromProperties_ReadsStatusAndMetadata(t *testing.T) {
	properties := map[string]dbus.Variant{
		"PlaybackStatus": dbus.MakeVariant("Playing"),
		"Metadata": dbus.MakeVariant(map[string]dbus.Variant{
			"xesam:title":  dbus.MakeVariant("Song"),
			"xesam:artist": dbus.MakeVariant([]string{"First", "Second"}),
			"xesam:album":  dbus.MakeVariant("Album"),
		}),
	}

	player := mediaPlayerFromProperties("spotify", properties)

	expected := MediaPlayer{Name: "spotify", Status: "Playing", Title: "Song", Artist: "First, Second", Album: "Album"}
	if player != expected {
		t.Errorf("got %+v", player)
	}
}

func TestMediaPlayerFromProperties_PlayerPublishesNothing(t *testing.T) {
	player := mediaPlayerFromProperties("silent", map[string]dbus.Variant{})

	if player != (MediaPlayer{Name: "silent"}) {
		t.Errorf("got %+v", player)
	}
}

func playersForSelection() *MediaPlayers {
	return &MediaPlayers{players: map[string]MediaPlayer{
		"paused most recently":   {Name: "firefox.instance_1", Status: "Paused", statusChanged: 9},
		"playing for a while":    {Name: "spotify", Status: "Playing", statusChanged: 2},
		"playing since recently": {Name: "vlc", Status: "Playing", statusChanged: 5},
		"stopped last":           {Name: "mpv", Status: "Stopped", statusChanged: 10},
	}}
}

func TestMediaPlayers_ActiveIsTheOneThatStartedPlayingLast(t *testing.T) {
	player, found := playersForSelection().Active("")

	if !found || player.Name != "vlc" {
		t.Errorf("got %q", player.Name)
	}
}

func TestMediaPlayers_ActiveMatchesTheFilterIgnoringCase(t *testing.T) {
	player, found := playersForSelection().Active("FireFox")

	if !found || player.Name != "firefox.instance_1" {
		t.Errorf("got %q", player.Name)
	}
}

func TestMediaPlayers_ActiveFindsNoPlayerForUnknownFilter(t *testing.T) {
	if player, found := playersForSelection().Active("winamp"); found {
		t.Errorf("got %q", player.Name)
	}
}

func TestMediaPlayers_ControlRejectsUnknownCommand(t *testing.T) {
	if err := playersForSelection().Control("rewind", ""); err == nil {
		t.Error("got no error")
	}
}

func TestMprisField_PlayerDropsTheInstanceSuffix(t *testing.T) {
	player := MediaPlayer{Name: "chromium.instance42"}

	if application := mprisField(player, mprisFieldPlayer); application != "chromium" {
		t.Errorf("got %q", application)
	}
}

func TestWatchMediaPlayers_ReadsTheSessionsPlayers(t *testing.T) {
	initDBus()
	tracker := watchMediaPlayers()
	if tracker == nil {
		t.Skip("no session bus")
	}

	if tracker.Version() == 0 {
		t.Error("players were not read")
	}
}
