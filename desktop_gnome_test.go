package main

import (
	"bytes"
	"image"
	"image/png"
	"testing"
	"time"

	"github.com/godbus/dbus/v5"
)

// fakeShell stands in for the GNOME Shell extension.
type fakeShell struct {
	activated chan uint64
	closed    chan uint64
}

func (f *fakeShell) ActiveWindow() (uint64, string, string, *dbus.Error) {
	return 7, "firefox", "Start page", nil
}

func (f *fakeShell) Icon(id uint64, size uint32) ([]byte, *dbus.Error) {
	if id != 7 {
		return []byte{}, nil
	}
	var buf bytes.Buffer
	_ = png.Encode(&buf, image.NewRGBA(image.Rect(0, 0, int(size), int(size))))
	return buf.Bytes(), nil
}

func (f *fakeShell) Activate(id uint64) *dbus.Error {
	f.activated <- id
	return nil
}

func (f *fakeShell) Close(id uint64) *dbus.Error {
	f.closed <- id
	return nil
}

func TestGnomeDesktop(t *testing.T) {
	// the "shell" and deckmaster use connections of their own
	shell, err := dbus.ConnectSessionBus()
	if err != nil {
		t.Skip("no session bus")
	}
	defer shell.Close() //nolint:errcheck
	client, err := dbus.ConnectSessionBus()
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close() //nolint:errcheck

	if _, err := connectGnome(client, shell.Names()[0]); err == nil {
		t.Fatal("extension is missing: want an error")
	}

	fake := &fakeShell{activated: make(chan uint64, 1), closed: make(chan uint64, 1)}
	if err := shell.Export(fake, gnomePath, gnomeInterface); err != nil {
		t.Fatal(err)
	}

	g, err := connectGnome(client, shell.Names()[0])
	if err != nil {
		t.Fatal(err)
	}
	var desktop Desktop = g
	defer desktop.Close()

	events := make(chan interface{}, 4)
	desktop.TrackWindows(events)

	next := func() interface{} {
		select {
		case e := <-events:
			return e
		case <-time.After(2 * time.Second):
			t.Fatal("no event")
			return nil
		}
	}

	// the window that is active at the start
	e, ok := next().(ActiveWindowChangedEvent)
	if !ok || e.Window.ID != 7 || e.Window.Class != "firefox" || e.Window.Name != "Start page" {
		t.Fatalf("initial window: got %+v", e)
	}
	if e.Window.Icon == nil || e.Window.Icon.Bounds().Dx() != gnomeIconSize {
		t.Errorf("initial window: icon is missing or has the wrong size")
	}

	// another window gets the focus; it has no icon
	if err := shell.Emit(gnomePath, gnomeInterface+".ActiveWindowChanged", uint64(9), "ptyxis", "Terminal"); err != nil {
		t.Fatal(err)
	}
	e, ok = next().(ActiveWindowChangedEvent)
	if !ok || e.Window.ID != 9 || e.Window.Class != "ptyxis" || e.Window.Name != "Terminal" {
		t.Fatalf("focus change: got %+v", e)
	}
	if e.Window.Icon == nil {
		t.Errorf("window without icon: want a placeholder image")
	}

	if err := shell.Emit(gnomePath, gnomeInterface+".WindowClosed", uint64(9)); err != nil {
		t.Fatal(err)
	}
	if c, ok := next().(WindowClosedEvent); !ok || c.Window.ID != 9 {
		t.Fatalf("window closed: got %+v", c)
	}

	if err := desktop.RequestActivation(Window{ID: 7}); err != nil {
		t.Fatal(err)
	}
	if id := <-fake.activated; id != 7 {
		t.Errorf("activate: got %d", id)
	}
	if err := desktop.CloseWindow(Window{ID: 7}); err != nil {
		t.Fatal(err)
	}
	if id := <-fake.closed; id != 7 {
		t.Errorf("close: got %d", id)
	}
}
