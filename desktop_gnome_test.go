//go:build linux
// +build linux

package main

import (
	"bytes"
	"fmt"
	"image"
	"image/png"
	"os"
	"testing"
	"time"

	"github.com/godbus/dbus/v5"
)

const (
	fakeWindowID    = uint64(7)
	fakeWindowClass = "firefox"
	fakeWindowTitle = "Start page"
)

// fakeExtension stands in for the GNOME Shell extension.
type fakeExtension struct {
	activated chan uint64
	closed    chan uint64
}

func (f *fakeExtension) ActiveWindow() (uint64, string, string, *dbus.Error) {
	return fakeWindowID, fakeWindowClass, fakeWindowTitle, nil
}

func (f *fakeExtension) Icon(id uint64, size uint32) ([]byte, *dbus.Error) {
	if id != fakeWindowID {
		return []byte{}, nil
	}
	var encoded bytes.Buffer
	_ = png.Encode(&encoded, image.NewRGBA(image.Rect(0, 0, int(size), int(size))))
	return encoded.Bytes(), nil
}

func (f *fakeExtension) Activate(id uint64) *dbus.Error {
	f.activated <- id
	return nil
}

func (f *fakeExtension) Close(id uint64) *dbus.Error {
	f.closed <- id
	return nil
}

// gnomeFixture is a tracked GNOME desktop whose extension the test controls.
type gnomeFixture struct {
	test      *testing.T
	shell     *dbus.Conn
	busName   string
	extension *fakeExtension
	desktop   Desktop
	events    chan interface{}
}

// newGnomeFixture starts tracking while the extension is not running yet.
func newGnomeFixture(test *testing.T) *gnomeFixture {
	shell, err := dbus.ConnectSessionBus()
	if err != nil {
		test.Skip("no session bus")
	}
	deckmaster, err := dbus.ConnectSessionBus()
	if err != nil {
		test.Fatal(err)
	}

	fixture := &gnomeFixture{
		test:    test,
		shell:   shell,
		busName: fmt.Sprintf("com.github.deckmaster.WindowsTest%d", os.Getpid()),
		extension: &fakeExtension{
			activated: make(chan uint64, 1),
			closed:    make(chan uint64, 1),
		},
		events: make(chan interface{}, 8),
	}
	if err := shell.Export(fixture.extension, gnomePath, gnomeInterface); err != nil {
		test.Fatal(err)
	}

	fixture.desktop = newGnome(deckmaster, fixture.busName)
	fixture.desktop.TrackWindows(fixture.events)
	test.Cleanup(func() {
		fixture.desktop.Close()
		_ = deckmaster.Close()
		_ = shell.Close()
	})

	return fixture
}

func (f *gnomeFixture) enableExtension() {
	reply, err := f.shell.RequestName(f.busName, dbus.NameFlagDoNotQueue)
	if err != nil || reply != dbus.RequestNameReplyPrimaryOwner {
		f.test.Fatalf("can't own %s: %v, %v", f.busName, reply, err)
	}
}

func (f *gnomeFixture) disableExtension() {
	if _, err := f.shell.ReleaseName(f.busName); err != nil {
		f.test.Fatal(err)
	}
}

func (f *gnomeFixture) nextEvent() interface{} {
	select {
	case event := <-f.events:
		return event
	case <-time.After(2 * time.Second):
		f.test.Fatal("no event")
		return nil
	}
}

func TestGnome_ExtensionNotRunning(t *testing.T) {
	fixture := newGnomeFixture(t)

	event := fixture.nextEvent()
	if event != (WindowSourceChangedEvent{Available: false}) {
		t.Errorf("got %+v", event)
	}
}

func TestGnome_ExtensionStartsLater(t *testing.T) {
	fixture := newGnomeFixture(t)
	fixture.nextEvent()

	fixture.enableExtension()

	if event := fixture.nextEvent(); event != (WindowSourceChangedEvent{Available: true}) {
		t.Fatalf("got %+v", event)
	}
	active, isActiveWindow := fixture.nextEvent().(ActiveWindowChangedEvent)
	if !isActiveWindow {
		t.Fatalf("got %+v", active)
	}
	window := active.Window
	if window.ID != fakeWindowID || window.Class != fakeWindowClass || window.Name != fakeWindowTitle {
		t.Errorf("got %+v", window)
	}
	placeholderWidth := 1
	if window.Icon.Bounds().Dx() <= placeholderWidth {
		t.Errorf("icon is %d pixels wide", window.Icon.Bounds().Dx())
	}
}

func TestGnome_ExtensionStops(t *testing.T) {
	fixture := newGnomeFixture(t)
	fixture.nextEvent()
	fixture.enableExtension()
	fixture.nextEvent()
	fixture.nextEvent()

	fixture.disableExtension()

	if event := fixture.nextEvent(); event != (WindowSourceChangedEvent{Available: false}) {
		t.Errorf("got %+v", event)
	}
}

func TestGnome_WindowWithoutIconGetsFocus(t *testing.T) {
	fixture := newGnomeFixture(t)
	fixture.nextEvent()
	fixture.enableExtension()
	fixture.nextEvent()
	fixture.nextEvent()

	windowWithoutIcon := uint64(9)
	if err := fixture.shell.Emit(gnomePath, gnomeInterface+".ActiveWindowChanged", windowWithoutIcon, "ptyxis", "Terminal"); err != nil {
		t.Fatal(err)
	}

	active, isActiveWindow := fixture.nextEvent().(ActiveWindowChangedEvent)
	if !isActiveWindow {
		t.Fatalf("got %+v", active)
	}
	window := active.Window
	if window.ID != windowWithoutIcon || window.Class != "ptyxis" || window.Name != "Terminal" {
		t.Errorf("got %+v", window)
	}
	if window.Icon == nil {
		t.Error("got no placeholder icon")
	}
}

func TestGnome_WindowGetsClosed(t *testing.T) {
	fixture := newGnomeFixture(t)
	fixture.nextEvent()
	fixture.enableExtension()
	fixture.nextEvent()
	fixture.nextEvent()

	if err := fixture.shell.Emit(gnomePath, gnomeInterface+".WindowClosed", fakeWindowID); err != nil {
		t.Fatal(err)
	}

	closed, isWindowClosed := fixture.nextEvent().(WindowClosedEvent)
	if !isWindowClosed || closed.Window.ID != fakeWindowID {
		t.Errorf("got %+v", closed)
	}
}

func TestGnome_ActivateAndCloseReachTheExtension(t *testing.T) {
	fixture := newGnomeFixture(t)
	fixture.enableExtension()

	if err := fixture.desktop.RequestActivation(Window{ID: fakeWindowID}); err != nil {
		t.Fatal(err)
	}
	if activated := <-fixture.extension.activated; activated != fakeWindowID {
		t.Errorf("activated %d", activated)
	}

	if err := fixture.desktop.CloseWindow(Window{ID: fakeWindowID}); err != nil {
		t.Fatal(err)
	}
	if closed := <-fixture.extension.closed; closed != fakeWindowID {
		t.Errorf("closed %d", closed)
	}
}
