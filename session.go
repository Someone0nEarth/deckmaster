package main

import (
	"fmt"
	"os"
)

// ScreenState tells whether the screens of the desktop session are lit.
type ScreenState int

const (
	// ScreensUnknown is the state while nothing reports it.
	ScreensUnknown ScreenState = iota
	ScreensOn
	ScreensOff
)

func (s ScreenState) String() string {
	switch s {
	case ScreensUnknown:
		return "unknown"
	case ScreensOn:
		return "on"
	case ScreensOff:
		return "off"
	default:
		panic(fmt.Sprintf("unexpected screen state: %d", int(s)))
	}
}

type sleeper interface {
	Asleep() bool
	Sleep() error
	Wake() error
}

// sessionFollower puts the device to sleep and wakes it up along with the
// desktop session.
type sessionFollower struct {
	device    sleeper
	locked    bool
	suspended bool
	screens   ScreenState

	// asleep because of the session, not by the sleep timeout or an action
	asleepBySession bool
}

func (f *sessionFollower) handleSession(event SessionEvent) {
	wereLit := f.screensLit()
	if event.Suspend {
		f.suspended = event.Active
	} else {
		f.locked = event.Active
	}
	verbosef("Session changed: screen locked %t, suspending %t", f.locked, f.suspended)
	f.follow(wereLit)
}

func (f *sessionFollower) handleScreens(screens ScreenState) {
	wereLit := f.screensLit()
	f.screens = screens
	verbosef("Screens changed: %s", f.screens)
	f.follow(wereLit)
}

// handleReturnedDevice puts a reconnected device, which starts out awake, back
// to sleep if the screens are off. The USB hub of a monitor may reconnect the
// device when the monitor enters standby.
func (f *sessionFollower) handleReturnedDevice() {
	if f.screens == ScreensOff {
		f.sleep()
	}
}

// screensLit is false while suspended, even with the screens reported as on:
// after a resume that report may arrive before the one that the suspend is over.
func (f *sessionFollower) screensLit() bool {
	return f.screens == ScreensOn && !f.suspended
}

func (f *sessionFollower) wantsSleep() bool {
	if f.suspended {
		return true
	}

	switch f.screens {
	case ScreensUnknown:
		return f.locked
	case ScreensOn:
		return false
	case ScreensOff:
		return true
	default:
		panic(fmt.Sprintf("unexpected screen state: %d", int(f.screens)))
	}
}

func (f *sessionFollower) follow(wereLit bool) {
	if f.wantsSleep() {
		f.sleep()
		return
	}

	// screens that turn on wake the device no matter what put it to sleep
	if f.asleepBySession || (f.screensLit() && !wereLit) {
		f.wake()
	}
}

func (f *sessionFollower) sleep() {
	if f.device.Asleep() {
		return
	}
	if err := f.device.Sleep(); err != nil {
		fmt.Fprintln(os.Stderr, "Can't put the device to sleep:", err)
		return
	}
	f.asleepBySession = true
}

func (f *sessionFollower) wake() {
	f.asleepBySession = false
	if !f.device.Asleep() {
		return
	}
	if err := f.device.Wake(); err != nil {
		fmt.Fprintln(os.Stderr, "Can't wake the device:", err)
	}
}
