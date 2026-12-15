//go:build linux
// +build linux

package main

import (
	"context"
	"fmt"
	"os"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/godbus/dbus/v5"
)

const (
	mprisPrefix          = "org.mpris.MediaPlayer2."
	mprisPath            = "/org/mpris/MediaPlayer2"
	mprisPlayerInterface = "org.mpris.MediaPlayer2.Player"
	mprisTimeout         = 2 * time.Second

	// playback states as defined by MPRIS
	mprisPlaying = "Playing"
	mprisPaused  = "Paused"
)

// MediaPlayer is the state of a media player, as published via MPRIS.
type MediaPlayer struct {
	Name   string // bus name without the MPRIS prefix
	Status string
	Title  string
	Artist string
	Album  string

	// version of the player list at its last status change
	statusChanged uint64
}

// MediaPlayers keeps track of the media players on the session bus, driven
// by D-Bus signals.
type MediaPlayers struct {
	conn    *dbus.Conn
	mutex   sync.Mutex
	players map[string]MediaPlayer
	version uint64
}

var (
	mediaPlayers     *MediaPlayers
	mediaPlayersOnce sync.Once
)

// watchMediaPlayers starts tracking the media players on first use. Returns
// nil without a session bus.
func watchMediaPlayers() *MediaPlayers {
	mediaPlayersOnce.Do(func() {
		if sessionBus == nil {
			return
		}
		tracker := &MediaPlayers{conn: sessionBus, players: make(map[string]MediaPlayer)}

		// subscribed before the first refresh, so no change gets lost
		signals := make(chan *dbus.Signal, 32)
		tracker.conn.Signal(signals)
		for _, options := range [][]dbus.MatchOption{
			{
				dbus.WithMatchObjectPath(mprisPath),
				dbus.WithMatchInterface("org.freedesktop.DBus.Properties"),
				dbus.WithMatchMember("PropertiesChanged"),
			},
			{
				dbus.WithMatchInterface("org.freedesktop.DBus"),
				dbus.WithMatchMember("NameOwnerChanged"),
				dbus.WithMatchArg0Namespace(strings.TrimSuffix(mprisPrefix, ".")),
			},
		} {
			if err := tracker.conn.AddMatchSignal(options...); err != nil {
				verbosef("Can't watch media players: %s", err)
			}
		}

		tracker.refresh()
		go func() {
			for signal := range signals {
				if signal.Path == mprisPath || signal.Name == nameOwnerChangedSignal {
					tracker.refresh()
				}
			}
		}()

		mediaPlayers = tracker
	})

	return mediaPlayers
}

// Version changes whenever the state of a player changed.
func (m *MediaPlayers) Version() uint64 {
	return atomic.LoadUint64(&m.version)
}

func (m *MediaPlayers) refresh() {
	var busNames []string
	if err := m.conn.BusObject().Call("org.freedesktop.DBus.ListNames", 0).Store(&busNames); err != nil {
		verbosef("Can't list media players: %s", err)
		return
	}

	version := atomic.AddUint64(&m.version, 1)
	players := make(map[string]MediaPlayer)
	for _, busName := range busNames {
		if !strings.HasPrefix(busName, mprisPrefix) {
			continue
		}
		var properties map[string]dbus.Variant
		// a hanging player must not block the others
		timeout, cancel := context.WithTimeout(context.Background(), mprisTimeout)
		err := m.conn.Object(busName, mprisPath).
			CallWithContext(timeout, "org.freedesktop.DBus.Properties.GetAll", 0, mprisPlayerInterface).Store(&properties)
		cancel()
		if err != nil {
			continue
		}
		players[busName] = mediaPlayerFromProperties(strings.TrimPrefix(busName, mprisPrefix), properties)
	}

	m.mutex.Lock()
	defer m.mutex.Unlock()
	for busName, player := range players {
		previous, known := m.players[busName]
		if known && previous.Status == player.Status {
			player.statusChanged = previous.statusChanged
		} else {
			player.statusChanged = version
		}
		players[busName] = player
	}
	m.players = players
}

// mediaPlayerFromProperties reads the MPRIS properties of a player. Players
// are free to leave any of them out.
func mediaPlayerFromProperties(name string, properties map[string]dbus.Variant) MediaPlayer {
	player := MediaPlayer{Name: name}
	player.Status, _ = properties["PlaybackStatus"].Value().(string)

	metadata, _ := properties["Metadata"].Value().(map[string]dbus.Variant)
	player.Title, _ = metadata["xesam:title"].Value().(string)
	player.Album, _ = metadata["xesam:album"].Value().(string)
	if artists, isList := metadata["xesam:artist"].Value().([]string); isList {
		player.Artist = strings.Join(artists, ", ")
	}

	return player
}

// Active returns the player to show and control: of those whose name contains
// the filter, a playing one wins over a paused one over any other, and among
// equals the one whose status changed most recently.
func (m *MediaPlayers) Active(filter string) (MediaPlayer, bool) {
	m.mutex.Lock()
	defer m.mutex.Unlock()

	var candidates []MediaPlayer
	for _, player := range m.players {
		if strings.Contains(strings.ToLower(player.Name), strings.ToLower(filter)) {
			candidates = append(candidates, player)
		}
	}
	if len(candidates) == 0 {
		return MediaPlayer{}, false
	}

	rank := map[string]int{mprisPlaying: 2, mprisPaused: 1}
	sort.Slice(candidates, func(i, j int) bool {
		first, second := candidates[i], candidates[j]
		if rank[first.Status] != rank[second.Status] {
			return rank[first.Status] > rank[second.Status]
		}
		if first.statusChanged != second.statusChanged {
			return first.statusChanged > second.statusChanged
		}
		return first.Name < second.Name
	})
	return candidates[0], true
}

// commands of the mpris action and the MPRIS methods they call
var mprisCommands = map[string]string{
	"playpause": "PlayPause",
	"play":      "Play",
	"pause":     "Pause",
	"stop":      "Stop",
	"next":      "Next",
	"previous":  "Previous",
}

// Control sends a command of the mpris action to the active player.
func (m *MediaPlayers) Control(command, filter string) error {
	method, known := mprisCommands[strings.ToLower(command)]
	if !known {
		return fmt.Errorf("unknown media player command %q", command)
	}
	player, found := m.Active(filter)
	if !found {
		return fmt.Errorf("no media player found")
	}

	return m.conn.Object(mprisPrefix+player.Name, mprisPath).Call(mprisPlayerInterface+"."+method, 0).Err
}

// controlMediaPlayer executes an mpris action: "command" or "command:player".
func controlMediaPlayer(action string) {
	command, filter, _ := strings.Cut(action, ":")
	tracker := watchMediaPlayers()
	if tracker == nil {
		fmt.Fprintln(os.Stderr, "Media player control needs the D-Bus session bus")
		return
	}
	if err := tracker.Control(command, filter); err != nil {
		fmt.Fprintf(os.Stderr, "Media player control failed: %s\n", err)
	}
}
