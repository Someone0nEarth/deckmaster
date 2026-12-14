package main

import (
	"reflect"
	"testing"

	"github.com/BurntSushi/toml"
	"github.com/godbus/dbus/v5"
)

func TestConvertDBusValue(t *testing.T) {
	tests := []struct {
		value     interface{}
		signature string
		want      interface{}
	}{
		{"text", "s", "text"},
		{"/org/example", "o", dbus.ObjectPath("/org/example")},
		{true, "b", true},
		{int64(200), "y", uint8(200)},
		{int64(-5), "n", int16(-5)},
		{int64(5), "q", uint16(5)},
		{int64(-70000), "i", int32(-70000)},
		{int64(70000), "u", uint32(70000)},
		{int64(1) << 40, "x", int64(1) << 40},
		{int64(7), "t", uint64(7)},
		{1.5, "d", 1.5},
		{int64(2), "d", 2.0},
		{int64(3), "v", dbus.MakeVariant(int32(3))},
		{[]interface{}{"a", "b"}, "as", []string{"a", "b"}},
		{[]interface{}{}, "as", []string{}},
		{[]interface{}{int64(1), int64(2)}, "au", []uint32{1, 2}},
		{
			map[string]interface{}{"urgency": int64(1), "name": "x"}, "a{sv}",
			map[string]dbus.Variant{"urgency": dbus.MakeVariant(int32(1)), "name": dbus.MakeVariant("x")},
		},
		{map[string]interface{}{"k": "v"}, "a{ss}", map[string]string{"k": "v"}},
	}
	for _, tt := range tests {
		got, err := convertDBusValue(tt.value, tt.signature)
		if err != nil {
			t.Errorf("%v as %q: unexpected error: %s", tt.value, tt.signature, err)
			continue
		}
		if !reflect.DeepEqual(got, tt.want) {
			t.Errorf("%v as %q: got %#v (%T), want %#v (%T)", tt.value, tt.signature, got, got, tt.want, tt.want)
		}
	}

	failing := []struct {
		value     interface{}
		signature string
	}{
		{int64(5), "s"},
		{"5", "i"},
		{"no path", "o"},
		{int64(300), "y"},
		{int64(-1), "u"},
		{1.5, "i"},
		{[]interface{}{"a", int64(1)}, "as"},
		{"x", "(ss)"},
		{"x", ""},
	}
	for _, tt := range failing {
		if got, err := convertDBusValue(tt.value, tt.signature); err == nil {
			t.Errorf("%v as %q: got %#v, want an error", tt.value, tt.signature, got)
		}
	}
}

func TestConvertDBusArgs(t *testing.T) {
	if _, err := convertDBusArgs([]interface{}{"a"}, []string{"s", "u"}); err == nil {
		t.Error("wrong number of arguments: want an error")
	}
	if got, err := convertDBusArgs(nil, []string{}); err != nil || len(got) != 0 {
		t.Errorf("no arguments: got %v, %v", got, err)
	}

	// unknown signatures: types are guessed
	got, err := convertDBusArgs([]interface{}{"a", int64(5), []interface{}{"x"}}, nil)
	want := []interface{}{"a", int32(5), []string{"x"}}
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("guessed: got %#v, %v, want %#v", got, err, want)
	}
}

// Calls the bus daemon itself: looks up signatures by introspection and
// converts the arguments.
func TestCallDBusMethod(t *testing.T) {
	initDBus()
	if sessionBus == nil {
		t.Skip("no session bus")
	}

	call := func(method string, args ...interface{}) error {
		return callDBusMethod(DBusConfig{
			Object: "org.freedesktop.DBus",
			Path:   "/org/freedesktop/DBus",
			Method: "org.freedesktop.DBus." + method,
			Args:   args,
		})
	}

	if err := call("NameHasOwner", "org.freedesktop.DBus"); err != nil {
		t.Errorf("string argument: %s", err)
	}
	if err := call("ListNames"); err != nil {
		t.Errorf("no arguments: %s", err)
	}
	// u: the TOML integer has to be converted to uint32
	if err := call("RequestName", "com.github.muesli.deckmaster.Test", int64(4)); err != nil {
		t.Errorf("string and uint32 arguments: %s", err)
	}
	if err := call("NameHasOwner", int64(5)); err == nil {
		t.Error("integer for a string argument: want an error")
	}
	if err := call("NameHasOwner"); err == nil {
		t.Error("missing argument: want an error")
	}

	// the old single string value still works
	if err := callDBusMethod(DBusConfig{
		Object: "org.freedesktop.DBus",
		Path:   "/org/freedesktop/DBus",
		Method: "org.freedesktop.DBus.NameHasOwner",
		Value:  "org.freedesktop.DBus",
	}); err != nil {
		t.Errorf("value: %s", err)
	}
}

func TestDBusConfigFromTOML(t *testing.T) {
	var cfg struct {
		DBus DBusConfig `toml:"dbus"`
	}
	const doc = `
[dbus]
  bus = "system"
  object = "org.example"
  path = "/org/example"
  method = "org.example.Do"
  args = ["text", 5, true, 1.5, ["a", "b"], { key = "value" }]
`
	if _, err := toml.Decode(doc, &cfg); err != nil {
		t.Fatal(err)
	}
	want := []interface{}{
		"text", int64(5), true, 1.5,
		[]interface{}{"a", "b"},
		map[string]interface{}{"key": "value"},
	}
	if cfg.DBus.Bus != "system" || !reflect.DeepEqual(cfg.DBus.Args, want) {
		t.Errorf("got %#v", cfg.DBus)
	}
}
