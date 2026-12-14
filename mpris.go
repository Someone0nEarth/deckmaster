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
)

// MediaPlayer is the state of a media player, as published via MPRIS.
type MediaPlayer struct {
	Name   string // bus name without the MPRIS prefix, e.g. "spotify"
	Status string // "Playing", "Paused" or "Stopped"
	Title  string
	Artist string
	Album  string

	changed uint64 // version of the last status change, to find the most recent player
}

// MediaPlayers keeps track of the media players on the session bus. It is
// driven by D-Bus signals, nothing gets polled.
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
		m := &MediaPlayers{conn: sessionBus, players: make(map[string]MediaPlayer)}

		// subscribe before the first refresh, so no change gets lost
		signals := make(chan *dbus.Signal, 32)
		m.conn.Signal(signals)
		for _, opts := range [][]dbus.MatchOption{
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
			if err := m.conn.AddMatchSignal(opts...); err != nil {
				verbosef("Can't watch media players: %s", err)
			}
		}

		m.refresh()
		go func() {
			for s := range signals {
				if s.Path == mprisPath || s.Name == "org.freedesktop.DBus.NameOwnerChanged" {
					m.refresh()
				}
			}
		}()

		mediaPlayers = m
	})

	return mediaPlayers
}

// Version changes whenever the state of a player changed.
func (m *MediaPlayers) Version() uint64 {
	return atomic.LoadUint64(&m.version)
}

// refresh reads the state of all players.
func (m *MediaPlayers) refresh() {
	var names []string
	if err := m.conn.BusObject().Call("org.freedesktop.DBus.ListNames", 0).Store(&names); err != nil {
		verbosef("Can't list media players: %s", err)
		return
	}

	version := atomic.AddUint64(&m.version, 1)
	players := make(map[string]MediaPlayer)
	for _, name := range names {
		if !strings.HasPrefix(name, mprisPrefix) {
			continue
		}
		var props map[string]dbus.Variant
		// a hanging player must not block the others
		ctx, cancel := context.WithTimeout(context.Background(), mprisTimeout)
		err := m.conn.Object(name, mprisPath).
			CallWithContext(ctx, "org.freedesktop.DBus.Properties.GetAll", 0, mprisPlayerInterface).Store(&props)
		cancel()
		if err != nil {
			continue
		}
		players[name] = mediaPlayerFromProperties(strings.TrimPrefix(name, mprisPrefix), props)
	}

	m.mutex.Lock()
	defer m.mutex.Unlock()
	for name, p := range players {
		old, known := m.players[name]
		if known && old.Status == p.Status {
			p.changed = old.changed
		} else {
			p.changed = version
		}
		players[name] = p
	}
	m.players = players
}

func mediaPlayerFromProperties(name string, props map[string]dbus.Variant) MediaPlayer {
	p := MediaPlayer{Name: name}
	p.Status, _ = props["PlaybackStatus"].Value().(string)

	metadata, _ := props["Metadata"].Value().(map[string]dbus.Variant)
	p.Title, _ = metadata["xesam:title"].Value().(string)
	p.Album, _ = metadata["xesam:album"].Value().(string)
	if artists, ok := metadata["xesam:artist"].Value().([]string); ok {
		p.Artist = strings.Join(artists, ", ")
	}

	return p
}

// Active returns the player to show and control: of those whose name contains
// the filter, a playing one wins over a paused one over a stopped one, and
// among equals the one whose status changed most recently.
func (m *MediaPlayers) Active(filter string) (MediaPlayer, bool) {
	m.mutex.Lock()
	defer m.mutex.Unlock()

	var candidates []MediaPlayer
	for _, p := range m.players {
		if strings.Contains(strings.ToLower(p.Name), strings.ToLower(filter)) {
			candidates = append(candidates, p)
		}
	}
	if len(candidates) == 0 {
		return MediaPlayer{}, false
	}

	rank := map[string]int{"Playing": 2, "Paused": 1}
	sort.Slice(candidates, func(i, j int) bool {
		a, b := candidates[i], candidates[j]
		if rank[a.Status] != rank[b.Status] {
			return rank[a.Status] > rank[b.Status]
		}
		if a.changed != b.changed {
			return a.changed > b.changed
		}
		return a.Name < b.Name
	})
	return candidates[0], true
}

var mprisCommands = map[string]string{
	"playpause": "PlayPause",
	"play":      "Play",
	"pause":     "Pause",
	"stop":      "Stop",
	"next":      "Next",
	"previous":  "Previous",
}

// Control sends a command ("playpause", "play", "pause", "stop", "next",
// "previous") to the active player.
func (m *MediaPlayers) Control(command, filter string) error {
	method, ok := mprisCommands[strings.ToLower(command)]
	if !ok {
		return fmt.Errorf("unknown media player command %q", command)
	}
	p, ok := m.Active(filter)
	if !ok {
		return fmt.Errorf("no media player found")
	}

	return m.conn.Object(mprisPrefix+p.Name, mprisPath).Call(mprisPlayerInterface+"."+method, 0).Err
}

// controlMediaPlayer executes an mpris action: "command" or "command:player".
func controlMediaPlayer(action string) {
	command, filter, _ := strings.Cut(action, ":")
	m := watchMediaPlayers()
	if m == nil {
		fmt.Fprintln(os.Stderr, "Media player control needs the D-Bus session bus")
		return
	}
	if err := m.Control(command, filter); err != nil {
		fmt.Fprintf(os.Stderr, "Media player control failed: %s\n", err)
	}
}
