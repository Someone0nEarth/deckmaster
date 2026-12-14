package main

import (
	"fmt"
	"math"
	"os"
	"reflect"
	"strings"

	"github.com/godbus/dbus/v5"
	"github.com/godbus/dbus/v5/introspect"
)

var (
	sessionBus *dbus.Conn
	systemBus  *dbus.Conn
)

// SessionEvent reports that the screen got locked/unlocked or that the system
// is about to suspend/has resumed.
type SessionEvent struct {
	Suspend bool // false: the event is about the screen lock
	Active  bool // screen is locked, or system is about to suspend
}

// initDBus connects to the session bus. D-Bus is optional: without a session
// bus everything depending on it is disabled.
func initDBus() {
	var err error
	sessionBus, err = dbus.SessionBus()
	if err != nil {
		sessionBus = nil
		fmt.Fprintf(os.Stderr, "Could not connect to the D-Bus session bus: %s\n", err)
		fmt.Fprintln(os.Stderr, "D-Bus actions on the session bus will be disabled!")
	}
}

// busConn returns the connection to the named bus ("session", the default,
// or "system"). The system bus gets connected on first use.
func busConn(bus string) (*dbus.Conn, error) {
	switch bus {
	case "", "session":
		if sessionBus == nil {
			return nil, fmt.Errorf("not connected to the session bus")
		}
		return sessionBus, nil

	case "system":
		if systemBus == nil {
			conn, err := dbus.SystemBus()
			if err != nil {
				return nil, fmt.Errorf("could not connect to the system bus: %s", err)
			}
			systemBus = conn
		}
		return systemBus, nil
	}

	return nil, fmt.Errorf("unknown bus %q, expected \"session\" or \"system\"", bus)
}

// executeDBusMethod calls a D-Bus method.
func executeDBusMethod(cfg DBusConfig) {
	if err := callDBusMethod(cfg); err != nil {
		fmt.Fprintf(os.Stderr, "dbus call %s failed: %s\n", cfg.Method, err)
	}
}

func callDBusMethod(cfg DBusConfig) error {
	conn, err := busConn(cfg.Bus)
	if err != nil {
		return err
	}
	path := dbus.ObjectPath(cfg.Path)
	if !path.IsValid() {
		return fmt.Errorf("%q is not a valid object path", cfg.Path)
	}

	args := cfg.Args
	if len(args) == 0 && cfg.Value != "" {
		args = []interface{}{cfg.Value}
	}

	obj := conn.Object(cfg.Object, path)
	signatures, err := methodSignatures(obj, cfg.Method)
	if err != nil {
		verbosef("Can't look up the arguments of %s, guessing their types: %s", cfg.Method, err)
		signatures = nil
	}
	converted, err := convertDBusArgs(args, signatures)
	if err != nil {
		return err
	}

	return obj.Call(cfg.Method, 0, converted...).Err
}

// methodSignatures returns the type signatures of the arguments a method
// expects, looked up via introspection. The method is given with its
// interface: "org.example.Interface.Method".
func methodSignatures(obj dbus.BusObject, method string) ([]string, error) {
	i := strings.LastIndex(method, ".")
	if i < 0 {
		return nil, fmt.Errorf("method has no interface")
	}
	iface, member := method[:i], method[i+1:]

	node, err := introspect.Call(obj)
	if err != nil {
		return nil, err
	}
	for _, in := range node.Interfaces {
		if in.Name != iface {
			continue
		}
		for _, m := range in.Methods {
			if m.Name != member {
				continue
			}
			signatures := []string{}
			for _, a := range m.Args {
				if a.Direction == "" || a.Direction == "in" {
					signatures = append(signatures, a.Type)
				}
			}
			return signatures, nil
		}
	}

	return nil, fmt.Errorf("not found in the introspection data")
}

// convertDBusArgs converts the values of a deck configuration to the types a
// D-Bus method expects. Without signatures the types are guessed.
func convertDBusArgs(args []interface{}, signatures []string) ([]interface{}, error) {
	converted := make([]interface{}, 0, len(args))

	if signatures == nil {
		for _, a := range args {
			converted = append(converted, guessDBusValue(a))
		}
		return converted, nil
	}

	if len(args) != len(signatures) {
		return nil, fmt.Errorf("expects %d arguments (%s), but %d are configured",
			len(signatures), strings.Join(signatures, ", "), len(args))
	}
	for i, a := range args {
		v, err := convertDBusValue(a, signatures[i])
		if err != nil {
			return nil, fmt.Errorf("argument %d: %s", i+1, err)
		}
		converted = append(converted, v)
	}
	return converted, nil
}

var dbusBasicTypes = map[byte]reflect.Type{
	'y': reflect.TypeOf(uint8(0)),
	'b': reflect.TypeOf(false),
	'n': reflect.TypeOf(int16(0)),
	'q': reflect.TypeOf(uint16(0)),
	'i': reflect.TypeOf(int32(0)),
	'u': reflect.TypeOf(uint32(0)),
	'x': reflect.TypeOf(int64(0)),
	't': reflect.TypeOf(uint64(0)),
	'd': reflect.TypeOf(float64(0)),
	's': reflect.TypeOf(""),
	'o': reflect.TypeOf(dbus.ObjectPath("")),
	'g': reflect.TypeOf(dbus.Signature{}),
	'v': reflect.TypeOf(dbus.Variant{}),
}

// convertDBusValue converts a value, as decoded from a TOML file, to the Go
// type matching the D-Bus type signature.
func convertDBusValue(value interface{}, signature string) (interface{}, error) {
	if signature == "" {
		return nil, fmt.Errorf("empty type signature")
	}
	mismatch := fmt.Errorf("%v (%T) does not fit D-Bus type %q", value, value, signature)

	switch signature[0] {
	case 's':
		if s, ok := value.(string); ok {
			return s, nil
		}
		return nil, mismatch

	case 'o':
		s, ok := value.(string)
		if !ok || !dbus.ObjectPath(s).IsValid() {
			return nil, mismatch
		}
		return dbus.ObjectPath(s), nil

	case 'g':
		s, ok := value.(string)
		if !ok {
			return nil, mismatch
		}
		sig, err := dbus.ParseSignature(s)
		if err != nil {
			return nil, mismatch
		}
		return sig, nil

	case 'b':
		if b, ok := value.(bool); ok {
			return b, nil
		}
		return nil, mismatch

	case 'd':
		switch n := value.(type) {
		case float64:
			return n, nil
		case int64:
			return float64(n), nil
		}
		return nil, mismatch

	case 'y', 'n', 'q', 'i', 'u', 'x', 't':
		n, ok := value.(int64)
		if !ok {
			return nil, mismatch
		}
		limits := map[byte][2]int64{
			'y': {0, math.MaxUint8},
			'n': {math.MinInt16, math.MaxInt16},
			'q': {0, math.MaxUint16},
			'i': {math.MinInt32, math.MaxInt32},
			'u': {0, math.MaxUint32},
			'x': {math.MinInt64, math.MaxInt64},
			't': {0, math.MaxInt64},
		}[signature[0]]
		if n < limits[0] || n > limits[1] {
			return nil, mismatch
		}
		return reflect.ValueOf(n).Convert(dbusBasicTypes[signature[0]]).Interface(), nil

	case 'v':
		return dbus.MakeVariant(guessDBusValue(value)), nil

	case 'a':
		if strings.HasPrefix(signature, "a{s") {
			table, ok := value.(map[string]interface{})
			valueType, known := dbusBasicTypes[signature[3]]
			if !ok || !known || len(signature) != 5 {
				return nil, mismatch
			}
			dict := reflect.MakeMap(reflect.MapOf(dbusBasicTypes['s'], valueType))
			for k, v := range table {
				cv, err := convertDBusValue(v, signature[3:4])
				if err != nil {
					return nil, fmt.Errorf("%q: %s", k, err)
				}
				dict.SetMapIndex(reflect.ValueOf(k), reflect.ValueOf(cv))
			}
			return dict.Interface(), nil
		}

		list, ok := value.([]interface{})
		elemType, known := dbusBasicTypes[signature[1]]
		if !ok || !known || len(signature) != 2 {
			return nil, mismatch
		}
		array := reflect.MakeSlice(reflect.SliceOf(elemType), 0, len(list))
		for _, v := range list {
			cv, err := convertDBusValue(v, signature[1:])
			if err != nil {
				return nil, err
			}
			array = reflect.Append(array, reflect.ValueOf(cv))
		}
		return array.Interface(), nil
	}

	return nil, fmt.Errorf("D-Bus type %q is not supported", signature)
}

// guessDBusValue picks a D-Bus type for a value, as decoded from a TOML file,
// if the expected type is unknown: integers become int32 if they fit, lists
// of strings become string arrays, other lists and tables contain variants.
func guessDBusValue(value interface{}) interface{} {
	switch v := value.(type) {
	case int64:
		if v >= math.MinInt32 && v <= math.MaxInt32 {
			return int32(v)
		}
		return v

	case []interface{}:
		strs := make([]string, 0, len(v))
		for _, e := range v {
			if s, ok := e.(string); ok {
				strs = append(strs, s)
			}
		}
		if len(strs) == len(v) {
			return strs
		}
		variants := make([]dbus.Variant, 0, len(v))
		for _, e := range v {
			variants = append(variants, dbus.MakeVariant(guessDBusValue(e)))
		}
		return variants

	case map[string]interface{}:
		dict := make(map[string]dbus.Variant, len(v))
		for k, e := range v {
			dict[k] = dbus.MakeVariant(guessDBusValue(e))
		}
		return dict
	}

	return value
}

// watchSession reports screen lock and suspend events. It returns a channel
// that never fires if neither bus is available.
func watchSession() chan SessionEvent {
	events := make(chan SessionEvent)

	if sessionBus != nil {
		// GNOME and the freedesktop interface (KDE and others) both emit
		// ActiveChanged(boolean)
		for _, iface := range []string{"org.gnome.ScreenSaver", "org.freedesktop.ScreenSaver"} {
			if err := sessionBus.AddMatchSignal(
				dbus.WithMatchInterface(iface),
				dbus.WithMatchMember("ActiveChanged"),
			); err != nil {
				fmt.Fprintf(os.Stderr, "Can't watch the screen lock (%s): %s\n", iface, err)
			}
		}
		forwardSessionSignals(sessionBus, "ActiveChanged", false, events)
	}

	if conn, err := busConn("system"); err == nil {
		if err := conn.AddMatchSignal(
			dbus.WithMatchInterface("org.freedesktop.login1.Manager"),
			dbus.WithMatchMember("PrepareForSleep"),
		); err != nil {
			fmt.Fprintf(os.Stderr, "Can't watch suspend and resume: %s\n", err)
		}
		forwardSessionSignals(conn, "PrepareForSleep", true, events)
	} else {
		verbosef("Not watching suspend and resume: %s", err)
	}

	return events
}

// forwardSessionSignals turns signals with the given member name and a single
// boolean argument into SessionEvents.
func forwardSessionSignals(conn *dbus.Conn, member string, suspend bool, events chan SessionEvent) {
	signals := make(chan *dbus.Signal, 8)
	conn.Signal(signals)

	go func() {
		for s := range signals {
			if !strings.HasSuffix(s.Name, "."+member) || len(s.Body) != 1 {
				continue
			}
			if active, ok := s.Body[0].(bool); ok {
				events <- SessionEvent{Suspend: suspend, Active: active}
			}
		}
	}()
}
