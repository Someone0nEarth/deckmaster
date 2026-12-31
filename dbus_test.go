//go:build linux
// +build linux

package main

import (
	"fmt"
	"os"
	"reflect"
	"testing"
	"time"

	"github.com/BurntSushi/toml"
	"github.com/godbus/dbus/v5"
	"github.com/godbus/dbus/v5/prop"
)

func TestConvertDBusValue_ConvertsToTheSignaturesType(t *testing.T) {
	conversions := []struct {
		signature string
		value     interface{}
		converted interface{}
	}{
		{"s", "text", "text"},
		{"o", "/org/example", dbus.ObjectPath("/org/example")},
		{"b", true, true},
		{"y", int64(200), uint8(200)},
		{"n", int64(-5), int16(-5)},
		{"q", int64(5), uint16(5)},
		{"i", int64(-70000), int32(-70000)},
		{"u", int64(70000), uint32(70000)},
		{"x", int64(1) << 40, int64(1) << 40},
		{"t", int64(7), uint64(7)},
		{"d", 1.5, 1.5},
		{"d", int64(2), 2.0},
		{"v", int64(3), dbus.MakeVariant(int32(3))},
		{"as", []interface{}{"first", "second"}, []string{"first", "second"}},
		{"as", []interface{}{}, []string{}},
		{"au", []interface{}{int64(1), int64(2)}, []uint32{1, 2}},
		{
			"a{sv}", map[string]interface{}{"urgency": int64(1), "name": "deck"},
			map[string]dbus.Variant{"urgency": dbus.MakeVariant(int32(1)), "name": dbus.MakeVariant("deck")},
		},
		{"a{ss}", map[string]interface{}{"key": "value"}, map[string]string{"key": "value"}},
	}
	for _, conversion := range conversions {
		t.Run(conversion.signature, func(t *testing.T) {
			converted, err := convertDBusValue(conversion.value, conversion.signature)
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(converted, conversion.converted) {
				t.Errorf("got %#v", converted)
			}
		})
	}
}

func TestConvertDBusValue_RejectsValuesThatDoNotFit(t *testing.T) {
	mismatches := []struct {
		name      string
		signature string
		value     interface{}
	}{
		{"number for a string", "s", int64(5)},
		{"string for a number", "i", "5"},
		{"invalid object path", "o", "no path"},
		{"number above the range", "y", int64(300)},
		{"negative for unsigned", "u", int64(-1)},
		{"fraction for an integer", "i", 1.5},
		{"mixed list for a string array", "as", []interface{}{"text", int64(1)}},
		{"unsupported struct type", "(ss)", "text"},
		{"empty signature", "", "text"},
	}
	for _, mismatch := range mismatches {
		t.Run(mismatch.name, func(t *testing.T) {
			if converted, err := convertDBusValue(mismatch.value, mismatch.signature); err == nil {
				t.Errorf("got %#v", converted)
			}
		})
	}
}

func TestConvertDBusArgs_RejectsWrongNumberOfArguments(t *testing.T) {
	if _, err := convertDBusArgs([]interface{}{"only one"}, []string{"s", "u"}); err == nil {
		t.Error("got no error")
	}
}

func TestConvertDBusArgs_GuessesTypesWithoutSignatures(t *testing.T) {
	converted, err := convertDBusArgs([]interface{}{"text", int64(5), []interface{}{"element"}}, nil)

	expected := []interface{}{"text", int32(5), []string{"element"}}
	if err != nil || !reflect.DeepEqual(converted, expected) {
		t.Errorf("got %#v, %v", converted, err)
	}
}

// busDaemonCall calls a method of the bus daemon itself, which is there on
// every session bus.
func busDaemonCall(method string, args ...interface{}) DBusConfig {
	return DBusConfig{
		Object: "org.freedesktop.DBus",
		Path:   "/org/freedesktop/DBus",
		Method: "org.freedesktop.DBus." + method,
		Args:   args,
	}
}

func requireSessionBus(t *testing.T) {
	initDBus()
	if sessionBus == nil {
		t.Skip("no session bus")
	}
}

func TestCallDBusMethod_ConvertsIntegerToTheIntrospectedType(t *testing.T) {
	requireSessionBus(t)
	doNotQueue := int64(4)

	// RequestName takes its flags as uint32
	if err := callDBusMethod(busDaemonCall("RequestName", "com.github.muesli.deckmaster.Test", doNotQueue)); err != nil {
		t.Error(err)
	}
}

func TestCallDBusMethod_CallsMethodWithoutArguments(t *testing.T) {
	requireSessionBus(t)

	if err := callDBusMethod(busDaemonCall("ListNames")); err != nil {
		t.Error(err)
	}
}

func TestCallDBusMethod_RejectsArgumentOfTheWrongType(t *testing.T) {
	requireSessionBus(t)

	if err := callDBusMethod(busDaemonCall("NameHasOwner", int64(5))); err == nil {
		t.Error("got no error")
	}
}

func TestCallDBusMethod_AcceptsTheSingleStringValue(t *testing.T) {
	requireSessionBus(t)
	call := busDaemonCall("NameHasOwner")
	call.Value = "org.freedesktop.DBus"

	if err := callDBusMethod(call); err != nil {
		t.Error(err)
	}
}

func TestDBusConfig_DecodesTypedArgumentsFromTOML(t *testing.T) {
	var decoded struct {
		DBus DBusConfig `toml:"dbus"`
	}
	const document = `
[dbus]
  bus = "system"
  method = "org.example.Do"
  args = ["text", 5, true, 1.5, ["first", "second"], { key = "value" }]
`

	if _, err := toml.Decode(document, &decoded); err != nil {
		t.Fatal(err)
	}

	expected := []interface{}{
		"text", int64(5), true, 1.5,
		[]interface{}{"first", "second"},
		map[string]interface{}{"key": "value"},
	}
	if decoded.DBus.Bus != "system" || !reflect.DeepEqual(decoded.DBus.Args, expected) {
		t.Errorf("got %#v", decoded.DBus)
	}
}

func TestToScreenState_UnsupportedPowerSaveModeIsNeitherOnNorOff(t *testing.T) {
	// the values are documented in Mutter's org.gnome.Mutter.DisplayConfig.xml
	states := []struct {
		name          string
		powerSaveMode int32
		screens       ScreenState
	}{
		{"unsupported", -1, ScreensUnknown},
		{"on", 0, ScreensOn},
		{"standby", 1, ScreensOff},
		{"suspend", 2, ScreensOff},
		{"off", 3, ScreensOff},
	}
	for _, state := range states {
		t.Run(state.name, func(t *testing.T) {
			if screens := toScreenState(dbus.MakeVariant(state.powerSaveMode)); screens != state.screens {
				t.Errorf("got %s", screens)
			}
		})
	}
}

// mutterFixture stands in for Mutter on the session bus.
type mutterFixture struct {
	test    *testing.T
	conn    *dbus.Conn
	busName string
}

func newMutterFixture(test *testing.T, powerSaveMode int32) *mutterFixture {
	conn, err := dbus.ConnectSessionBus()
	if err != nil {
		test.Skip("no session bus")
	}
	test.Cleanup(func() { _ = conn.Close() })

	if _, err := prop.Export(conn, mutterPath, prop.Map{
		mutterInterface: {
			powerSaveModeProperty: {Value: powerSaveMode, Writable: true, Emit: prop.EmitTrue},
		},
	}); err != nil {
		test.Fatal(err)
	}
	return &mutterFixture{
		test: test,
		conn: conn,
		// one per test: the bus may release the name of the previous one late
		busName: fmt.Sprintf("com.github.deckmaster.MutterTest%d.%s", os.Getpid(), test.Name()),
	}
}

func (f *mutterFixture) start() {
	if _, err := f.conn.RequestName(f.busName, dbus.NameFlagDoNotQueue); err != nil {
		f.test.Fatal(err)
	}
}

func (f *mutterFixture) stop() {
	if _, err := f.conn.ReleaseName(f.busName); err != nil {
		f.test.Fatal(err)
	}
}

func (f *mutterFixture) setPowerSaveMode(powerSaveMode int32) {
	mutter := f.conn.Object(f.busName, mutterPath)
	if err := mutter.SetProperty(mutterInterface+"."+powerSaveModeProperty, dbus.MakeVariant(powerSaveMode)); err != nil {
		f.test.Fatal(err)
	}
}

func expectScreens(t *testing.T, states chan ScreenState, expected ScreenState) {
	t.Helper()
	select {
	case screens := <-states:
		if screens != expected {
			t.Fatalf("got %s, expected %s", screens, expected)
		}
	case <-time.After(5 * time.Second):
		t.Fatalf("got no report, expected %s", expected)
	}
}

func TestWatchScreens_ReportsTheCurrentStateAndEveryChange(t *testing.T) {
	mutter := newMutterFixture(t, powerSaveOff)
	mutter.start()

	states := watchScreens(mutter.busName)
	expectScreens(t, states, ScreensOff)

	mutter.setPowerSaveMode(powerSaveOn)
	expectScreens(t, states, ScreensOn)

	mutter.setPowerSaveMode(powerSaveOff)
	expectScreens(t, states, ScreensOff)
}

func TestWatchScreens_FollowsMutterThatStartsLaterAndStops(t *testing.T) {
	mutter := newMutterFixture(t, powerSaveOn)

	states := watchScreens(mutter.busName)
	expectScreens(t, states, ScreensUnknown)

	mutter.start()
	expectScreens(t, states, ScreensOn)

	mutter.stop()
	expectScreens(t, states, ScreensUnknown)
}
