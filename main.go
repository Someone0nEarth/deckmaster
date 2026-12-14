package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"sync"
	"syscall"
	"time"

	"github.com/bendahl/uinput"
	"github.com/mitchellh/go-homedir"
	"github.com/muesli/streamdeck"
)

var (
	// Version contains the application version number. It's set via ldflags
	// when building.
	Version = ""

	// CommitSHA contains the SHA of the commit that this application was built
	// against. It's set via ldflags when building.
	CommitSHA = ""

	deck *Deck

	keyboard uinput.Keyboard
	shutdown = make(chan error)

	xorg          *Xorg
	recentWindows []Window

	deckFile     = flag.String("deck", "main.deck", "path to deck config file")
	device       = flag.String("device", "", "which device to use (serial number)")
	brightness   = flag.Uint("brightness", 80, "brightness in percent")
	sleep        = flag.String("sleep", "", "sleep timeout")
	sessionSleep = flag.Bool("session-sleep", true, "sleep while the screen is locked or the system is suspended")
	verbose      = flag.Bool("verbose", false, "verbose output")
	version      = flag.Bool("version", false, "display version")
)

const (
	fadeDuration      = 250 * time.Millisecond
	longPressDuration = 350 * time.Millisecond
	reconnectInterval = time.Second
)

func fatal(v ...interface{}) {
	go func() { shutdown <- errors.New(fmt.Sprint(v...)) }()
}

func verbosef(format string, a ...interface{}) {
	if !*verbose {
		return
	}

	fmt.Printf(format+"\n", a...)
}

func expandPath(base, path string) (string, error) {
	var err error
	path, err = homedir.Expand(path)
	if err != nil {
		return "", err
	}
	if base == "" {
		return path, nil
	}

	if !filepath.IsAbs(path) {
		path = filepath.Join(base, path)
	}

	return filepath.Abs(path)
}

func eventLoop(dev *streamdeck.Device, tch chan interface{}, sch chan SessionEvent) error {
	sigs := make(chan os.Signal, 1)
	signal.Notify(sigs, syscall.SIGINT, syscall.SIGTERM)

	hup := make(chan os.Signal, 1)
	signal.Notify(hup, syscall.SIGHUP)

	var keyStates sync.Map

	// why the session wants the device to sleep, and whether it is asleep
	// because of that (and not on its own or by an action)
	var locked, suspended, sleptBySession bool
	keyTimestamps := make(map[uint8]time.Time)

	kch, err := dev.ReadKeys()
	if err != nil {
		return err
	}
	for {
		select {
		case <-time.After(100 * time.Millisecond):
			deck.updateWidgets()

		case k, ok := <-kch:
			if !ok {
				// the device is gone (unplugged, suspended): wait for it
				// to come back
				fmt.Fprintln(os.Stderr, "Lost connection to the Stream Deck, waiting for it to return...")
				kch, err = reconnect(dev, sigs)
				if err != nil {
					return err
				}
				if kch == nil {
					fmt.Println("Shutting down...")
					return nil
				}
				keyStates = sync.Map{}
				continue
			}

			if !k.Holdable {
				verbosef("Triggering action for non holdable key %d", k.Index)
				deck.triggerAction(dev, k.Index, false)
				continue
			}

			var state bool
			if ks, ok := keyStates.Load(k.Index); ok {
				state = ks.(bool)
			}
			keyStates.Store(k.Index, k.Pressed)

			if state && !k.Pressed {
				// key was released
				if time.Since(keyTimestamps[k.Index]) < longPressDuration {
					verbosef("Triggering short action for key %d", k.Index)
					deck.triggerAction(dev, k.Index, false)
				}
			}
			if !state && k.Pressed {
				// key was pressed
				go func() {
					// launch timer to observe keystate
					time.Sleep(longPressDuration)

					if state, ok := keyStates.Load(k.Index); ok && state.(bool) {
						// key still pressed
						verbosef("Triggering long action for key %d", k.Index)
						deck.triggerAction(dev, k.Index, true)
					}
				}()
			}
			keyTimestamps[k.Index] = time.Now()

		case e := <-tch:
			switch event := e.(type) {
			case WindowClosedEvent:
				handleWindowClosed(event)

			case ActiveWindowChangedEvent:
				handleActiveWindowChanged(dev, event)
			}

		case e := <-sch:
			if e.Suspend {
				suspended = e.Active
			} else {
				locked = e.Active
			}
			verbosef("Session changed: screen locked %t, suspending %t", locked, suspended)

			switch {
			case (locked || suspended) && !dev.Asleep():
				if err := dev.Sleep(); err != nil {
					fmt.Fprintln(os.Stderr, "Can't put the device to sleep:", err)
					continue
				}
				sleptBySession = true

			case !locked && !suspended && sleptBySession:
				sleptBySession = false
				if dev.Asleep() {
					if err := dev.Wake(); err != nil {
						fmt.Fprintln(os.Stderr, "Can't wake the device:", err)
					}
				}
			}

		case err := <-shutdown:
			return err

		case <-hup:
			verbosef("Received SIGHUP, reloading configuration...")

			nd, err := LoadDeck(dev, ".", deck.File)
			if err != nil {
				verbosef("The new configuration is not valid, keeping the current one.")
				fmt.Fprintf(os.Stderr, "Configuration Error: %s\n", err)
				continue
			}

			deck = nd
			deck.updateWidgets()

		case <-sigs:
			fmt.Println("Shutting down...")
			return nil
		}
	}
}

// reconnect waits for the device to return, opens it again and repaints the
// current deck. The device is looked up anew, because it gets a new path when
// it is plugged in again. Returns a nil channel if a signal asked to quit
// while waiting.
func reconnect(dev *streamdeck.Device, sigs chan os.Signal) (chan streamdeck.Key, error) {
	serial := dev.Serial
	_ = dev.Close()

	for {
		select {
		case <-sigs:
			return nil, nil
		case <-time.After(reconnectInterval):
		}

		devs, err := streamdeck.Devices()
		if err != nil {
			continue
		}
		for _, d := range devs {
			if d.Serial != serial {
				continue
			}
			if err := d.Open(); err != nil {
				verbosef("Stream Deck is back, but can't be opened yet: %s", err)
				break
			}
			if err := setupDevice(&d); err != nil {
				verbosef("Stream Deck is back, but can't be set up yet: %s", err)
				_ = d.Close()
				break
			}

			// widgets hold on to the device pointer
			*dev = d
			kch, err := dev.ReadKeys()
			if err != nil {
				return nil, err
			}

			nd, err := LoadDeck(dev, ".", deck.File)
			if err != nil {
				return nil, fmt.Errorf("Can't load deck: %s", err)
			}
			deck = nd
			deck.updateWidgets()

			verbosef("Reconnected to device with serial %s", serial)
			return kch, nil
		}
	}
}

// setupDevice resets an opened device and applies brightness and sleep
// settings.
func setupDevice(dev *streamdeck.Device) error {
	if err := dev.Reset(); err != nil {
		return err
	}

	if *brightness > 100 {
		*brightness = 100
	}
	if err := dev.SetBrightness(uint8(*brightness)); err != nil {
		return err
	}

	dev.SetSleepFadeDuration(fadeDuration)
	if len(*sleep) > 0 {
		timeout, err := time.ParseDuration(*sleep)
		if err != nil {
			return err
		}

		dev.SetSleepTimeout(timeout)
	}

	return nil
}

func closeDevice(dev *streamdeck.Device) {
	if err := dev.Reset(); err != nil {
		fmt.Fprintln(os.Stderr, "Unable to reset Stream Deck")
	}
	if err := dev.Close(); err != nil {
		fmt.Fprintln(os.Stderr, "Unable to close Stream Deck")
	}
}

func initDevice() (*streamdeck.Device, error) {
	d, err := streamdeck.Devices()
	if err != nil {
		return nil, err
	}
	if len(d) == 0 {
		return nil, fmt.Errorf("no Stream Deck devices found")
	}

	dev := d[0]
	if len(*device) > 0 {
		found := false
		for _, v := range d {
			if v.Serial == *device {
				dev = v
				found = true
				break
			}
		}
		if !found {
			fmt.Fprintln(os.Stderr, "Can't find device. Available devices:")
			for _, v := range d {
				fmt.Fprintf(os.Stderr, "Serial %s (%d buttons)\n", v.Serial, dev.Keys)
			}
			os.Exit(1)
		}
	}

	if err := dev.Open(); err != nil {
		return nil, err
	}
	ver, err := dev.FirmwareVersion()
	if err != nil {
		return &dev, err
	}
	verbosef("Found device with serial %s (%d buttons, firmware %s)",
		dev.Serial, dev.Keys, ver)

	if err := setupDevice(&dev); err != nil {
		return &dev, err
	}

	return &dev, nil
}

func run() error {
	// initialize device
	dev, err := initDevice()
	if dev != nil {
		defer closeDevice(dev)
	}
	if err != nil {
		return fmt.Errorf("Unable to initialize Stream Deck: %s", err)
	}

	// initialize dbus connection and watch screen lock and suspend
	initDBus()
	var sch chan SessionEvent
	if *sessionSleep {
		sch = watchSession()
	}

	// initialize xorg connection and track window focus
	tch := make(chan interface{})
	xorg, err = Connect(os.Getenv("DISPLAY"))
	if err == nil {
		defer xorg.Close()
		xorg.TrackWindows(tch, time.Second)
	} else {
		fmt.Fprintf(os.Stderr, "Could not connect to X server: %s\n", err)
		fmt.Fprintln(os.Stderr, "Tracking window manager will be disabled!")
	}

	// initialize virtual keyboard
	keyboard, err = uinput.CreateKeyboard("/dev/uinput", []byte("Deckmaster"))
	if err != nil {
		fmt.Fprintf(os.Stderr, "Could not create virtual input device (/dev/uinput): %s\n", err)
		fmt.Fprintln(os.Stderr, "Emulating keyboard events will be disabled!")
	} else {
		defer keyboard.Close() //nolint:errcheck
	}

	// load deck
	deck, err = LoadDeck(dev, ".", *deckFile)
	if err != nil {
		return fmt.Errorf("Can't load deck: %s", err)
	}
	deck.updateWidgets()

	return eventLoop(dev, tch, sch)
}

func main() {
	flag.Parse()

	if *version {
		if len(CommitSHA) > 7 {
			CommitSHA = CommitSHA[:7]
		}
		if Version == "" {
			Version = "(built from source)"
		}

		fmt.Printf("deckmaster %s", Version)
		if len(CommitSHA) > 0 {
			fmt.Printf(" (%s)", CommitSHA)
		}

		fmt.Println()
		os.Exit(0)
	}

	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
