package main

import "testing"

type fakeDevice struct {
	asleep bool
}

func (f *fakeDevice) Asleep() bool {
	return f.asleep
}

func (f *fakeDevice) Sleep() error {
	f.asleep = true
	return nil
}

func (f *fakeDevice) Wake() error {
	f.asleep = false
	return nil
}

var (
	lock    = SessionEvent{Active: true}
	unlock  = SessionEvent{Active: false}
	suspend = SessionEvent{Suspend: true, Active: true}
	resume  = SessionEvent{Suspend: true, Active: false}
)

// sessionFixture is an awake device in an unlocked session.
type sessionFixture struct {
	test     *testing.T
	device   *fakeDevice
	follower *sessionFollower
}

func newSessionFixture(test *testing.T, screens ScreenState) *sessionFixture {
	device := &fakeDevice{}
	return &sessionFixture{
		test:     test,
		device:   device,
		follower: &sessionFollower{device: device, screens: screens},
	}
}

func (f *sessionFixture) expectAsleep(moment string) {
	f.test.Helper()
	if !f.device.asleep {
		f.test.Errorf("the device is awake %s", moment)
	}
}

func (f *sessionFixture) expectAwake(moment string) {
	f.test.Helper()
	if f.device.asleep {
		f.test.Errorf("the device is asleep %s", moment)
	}
}

func TestSessionFollower_DeviceSleepsAndWakesWithTheScreens(t *testing.T) {
	session := newSessionFixture(t, ScreensOn)

	session.follower.handleScreens(ScreensOff)
	session.expectAsleep("with the screens off")

	session.follower.handleScreens(ScreensOn)
	session.expectAwake("with the screens on again")
}

func TestSessionFollower_LockScreenKeepsDeviceAwakeWhileTheScreensAreLit(t *testing.T) {
	session := newSessionFixture(t, ScreensOn)

	session.follower.handleSession(lock)
	session.expectAwake("on the lit lock screen")

	session.follower.handleScreens(ScreensOff)
	session.expectAsleep("on the dark lock screen")

	session.follower.handleScreens(ScreensOn)
	session.expectAwake("on the lock screen that is lit again")
}

func TestSessionFollower_LockingWithTheScreensOffKeepsDeviceAsleep(t *testing.T) {
	session := newSessionFixture(t, ScreensOn)

	session.follower.handleScreens(ScreensOff)
	session.follower.handleSession(lock)
	session.follower.handleSession(unlock)

	session.expectAsleep("with the screens still off")
}

func TestSessionFollower_ScreensWakeDeviceThatTheUserPutToSleep(t *testing.T) {
	session := newSessionFixture(t, ScreensOn)
	session.device.asleep = true

	session.follower.handleScreens(ScreensOff)
	session.follower.handleScreens(ScreensOn)

	session.expectAwake("with the screens on again")
}

func TestSessionFollower_LockingLeavesDeviceThatTheUserPutToSleepAsleep(t *testing.T) {
	for _, screens := range []ScreenState{ScreensUnknown, ScreensOn} {
		t.Run(screens.String(), func(t *testing.T) {
			session := newSessionFixture(t, screens)
			session.device.asleep = true

			session.follower.handleSession(lock)
			session.follower.handleSession(unlock)

			session.expectAsleep("after unlocking")
		})
	}
}

func TestSessionFollower_SuspendPutsDeviceToSleep(t *testing.T) {
	for _, screens := range []ScreenState{ScreensUnknown, ScreensOn} {
		t.Run(screens.String(), func(t *testing.T) {
			session := newSessionFixture(t, screens)

			session.follower.handleSession(suspend)
			session.expectAsleep("while suspending")

			session.follower.handleSession(resume)
			session.expectAwake("after the resume")
		})
	}
}

func TestSessionFollower_ResumeWakesDeviceOnceTheScreensAreLit(t *testing.T) {
	t.Run("suspend ends before the screens turn on", func(t *testing.T) {
		session := newSessionFixture(t, ScreensOn)
		session.follower.handleSession(suspend)
		session.follower.handleScreens(ScreensOff)

		session.follower.handleSession(resume)
		session.expectAsleep("with the screens still off")
		session.follower.handleScreens(ScreensOn)
		session.expectAwake("after the resume")
	})

	t.Run("screens turn on before the suspend ends", func(t *testing.T) {
		session := newSessionFixture(t, ScreensOn)
		session.follower.handleSession(suspend)
		session.follower.handleScreens(ScreensOff)

		session.follower.handleScreens(ScreensOn)
		session.expectAsleep("before the suspend ends")
		session.follower.handleSession(resume)
		session.expectAwake("after the resume")
	})

	t.Run("device was put to sleep by the user", func(t *testing.T) {
		session := newSessionFixture(t, ScreensOn)
		session.device.asleep = true

		session.follower.handleSession(suspend)
		session.follower.handleSession(resume)
		session.expectAwake("after the resume")
	})
}

func TestSessionFollower_DeviceFollowsTheLockWhileTheScreensAreUnknown(t *testing.T) {
	session := newSessionFixture(t, ScreensUnknown)

	session.follower.handleSession(lock)
	session.expectAsleep("while locked")

	session.follower.handleSession(unlock)
	session.expectAwake("after unlocking")
}

func TestSessionFollower_DeviceWakesWhenTheScreensAreNoLongerReported(t *testing.T) {
	session := newSessionFixture(t, ScreensOn)
	session.follower.handleScreens(ScreensOff)

	session.follower.handleScreens(ScreensUnknown)

	session.expectAwake("without a report of the screens")
}

func TestSessionFollower_ReturnedDeviceSleepsOnlyWhileTheScreensAreOff(t *testing.T) {
	session := newSessionFixture(t, ScreensOff)
	session.follower.handleReturnedDevice()
	session.expectAsleep("with the screens off")

	session = newSessionFixture(t, ScreensOn)
	session.follower.handleReturnedDevice()
	session.expectAwake("with the screens on")
}
