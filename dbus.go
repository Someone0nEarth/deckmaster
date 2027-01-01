//go:build linux
// +build linux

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

// Mutter, the compositor of GNOME Shell, reports here whether the screens are
// lit.
const (
	mutterBusName   = "org.gnome.Mutter.DisplayConfig"
	mutterPath      = "/org/gnome/Mutter/DisplayConfig"
	mutterInterface = "org.gnome.Mutter.DisplayConfig"

	powerSaveModeProperty = "PowerSaveMode"

	powerSaveUnsupported = int32(-1)
	powerSaveOn          = int32(0)
	powerSaveStandby     = int32(1)
	powerSaveSuspend     = int32(2)
	powerSaveOff         = int32(3)

	propertiesChangedSignal = "org.freedesktop.DBus.Properties.PropertiesChanged"
)

var (
	sessionBus *dbus.Conn
	systemBus  *dbus.Conn
)

// SessionEvent reports a change of the screen lock, or with Suspend set of the
// system's suspend state. Active means locked, respectively about to suspend.
type SessionEvent struct {
	Suspend bool
	Active  bool
}

// initDBus connects to the session bus.
func initDBus() {
	var err error
	sessionBus, err = dbus.SessionBus()
	if err != nil {
		sessionBus = nil
		fmt.Fprintf(os.Stderr, "Could not connect to the D-Bus session bus: %s\n", err)
		fmt.Fprintln(os.Stderr, "D-Bus actions on the session bus will be disabled!")
	}
}

// busConn returns the connection to the bus named in a deck config. The
// system bus gets connected on first use.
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

	object := conn.Object(cfg.Object, path)
	signatures, err := methodSignatures(object, cfg.Method)
	if err != nil {
		verbosef("Can't look up the arguments of %s, guessing their types: %s", cfg.Method, err)
		signatures = nil
	}
	converted, err := convertDBusArgs(args, signatures)
	if err != nil {
		return err
	}

	return object.Call(cfg.Method, 0, converted...).Err
}

// methodSignatures returns the type signatures of the arguments a method
// expects, looked up via introspection. The method is given with its
// interface, as in a deck config.
func methodSignatures(object dbus.BusObject, qualifiedMethod string) ([]string, error) {
	separator := strings.LastIndex(qualifiedMethod, ".")
	if separator < 0 {
		return nil, fmt.Errorf("method has no interface")
	}
	interfaceName, methodName := qualifiedMethod[:separator], qualifiedMethod[separator+1:]

	node, err := introspect.Call(object)
	if err != nil {
		return nil, err
	}
	for _, candidate := range node.Interfaces {
		if candidate.Name != interfaceName {
			continue
		}
		for _, method := range candidate.Methods {
			if method.Name != methodName {
				continue
			}
			signatures := []string{}
			for _, argument := range method.Args {
				// the direction is optional and defaults to "in"
				if argument.Direction == "" || argument.Direction == "in" {
					signatures = append(signatures, argument.Type)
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
		for _, argument := range args {
			converted = append(converted, guessDBusValue(argument))
		}
		return converted, nil
	}

	if len(args) != len(signatures) {
		return nil, fmt.Errorf("expects %d arguments (%s), but %d are configured",
			len(signatures), strings.Join(signatures, ", "), len(args))
	}
	for index, argument := range args {
		value, err := convertDBusValue(argument, signatures[index])
		if err != nil {
			return nil, fmt.Errorf("argument %d: %s", index+1, err)
		}
		converted = append(converted, value)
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
		if text, isString := value.(string); isString {
			return text, nil
		}
		return nil, mismatch

	case 'o':
		text, isString := value.(string)
		if !isString || !dbus.ObjectPath(text).IsValid() {
			return nil, mismatch
		}
		return dbus.ObjectPath(text), nil

	case 'g':
		text, isString := value.(string)
		if !isString {
			return nil, mismatch
		}
		parsed, err := dbus.ParseSignature(text)
		if err != nil {
			return nil, mismatch
		}
		return parsed, nil

	case 'b':
		if flag, isBool := value.(bool); isBool {
			return flag, nil
		}
		return nil, mismatch

	case 'd':
		switch number := value.(type) {
		case float64:
			return number, nil
		case int64:
			return float64(number), nil
		}
		return nil, mismatch

	case 'y', 'n', 'q', 'i', 'u', 'x', 't':
		number, isInteger := value.(int64)
		if !isInteger {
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
		if number < limits[0] || number > limits[1] {
			return nil, mismatch
		}
		return reflect.ValueOf(number).Convert(dbusBasicTypes[signature[0]]).Interface(), nil

	case 'v':
		return dbus.MakeVariant(guessDBusValue(value)), nil

	case 'a':
		if strings.HasPrefix(signature, "a{s") {
			table, isTable := value.(map[string]interface{})
			valueType, known := dbusBasicTypes[signature[3]]
			if !isTable || !known || len(signature) != len("a{sv}") {
				return nil, mismatch
			}
			dict := reflect.MakeMap(reflect.MapOf(dbusBasicTypes['s'], valueType))
			for key, entry := range table {
				converted, err := convertDBusValue(entry, signature[3:4])
				if err != nil {
					return nil, fmt.Errorf("%q: %s", key, err)
				}
				dict.SetMapIndex(reflect.ValueOf(key), reflect.ValueOf(converted))
			}
			return dict.Interface(), nil
		}

		list, isList := value.([]interface{})
		elementType, known := dbusBasicTypes[signature[1]]
		if !isList || !known || len(signature) != len("as") {
			return nil, mismatch
		}
		array := reflect.MakeSlice(reflect.SliceOf(elementType), 0, len(list))
		for _, element := range list {
			converted, err := convertDBusValue(element, signature[1:])
			if err != nil {
				return nil, err
			}
			array = reflect.Append(array, reflect.ValueOf(converted))
		}
		return array.Interface(), nil
	}

	return nil, fmt.Errorf("D-Bus type %q is not supported", signature)
}

// guessDBusValue picks a D-Bus type for a value, as decoded from a TOML file,
// if the expected type is unknown: integers become int32 if they fit, lists
// of strings become string arrays, other lists and tables contain variants.
func guessDBusValue(value interface{}) interface{} {
	switch typed := value.(type) {
	case int64:
		if typed >= math.MinInt32 && typed <= math.MaxInt32 {
			return int32(typed)
		}
		return typed

	case []interface{}:
		texts := make([]string, 0, len(typed))
		for _, element := range typed {
			if text, isString := element.(string); isString {
				texts = append(texts, text)
			}
		}
		if len(texts) == len(typed) {
			return texts
		}
		variants := make([]dbus.Variant, 0, len(typed))
		for _, element := range typed {
			variants = append(variants, dbus.MakeVariant(guessDBusValue(element)))
		}
		return variants

	case map[string]interface{}:
		dict := make(map[string]dbus.Variant, len(typed))
		for key, element := range typed {
			dict[key] = dbus.MakeVariant(guessDBusValue(element))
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
		// GNOME has an interface of its own, other desktops implement the
		// freedesktop one; both emit ActiveChanged(boolean)
		for _, screenSaver := range []string{"org.gnome.ScreenSaver", "org.freedesktop.ScreenSaver"} {
			if err := sessionBus.AddMatchSignal(
				dbus.WithMatchInterface(screenSaver),
				dbus.WithMatchMember("ActiveChanged"),
			); err != nil {
				fmt.Fprintf(os.Stderr, "Can't watch the screen lock (%s): %s\n", screenSaver, err)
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
		for signal := range signals {
			if !strings.HasSuffix(signal.Name, "."+member) || len(signal.Body) != 1 {
				continue
			}
			if active, isBool := signal.Body[0].(bool); isBool {
				events <- SessionEvent{Suspend: suspend, Active: active}
			}
		}
	}()
}

// watchScreens reports whether the screens are lit, first the current state and
// then every change. It returns a channel that never fires without a session
// bus. Mutter does not have to be running yet.
func watchScreens(busName string) chan ScreenState {
	states := make(chan ScreenState)

	// Changes pile up while the event loop waits for an unplugged device. Only
	// this handler keeps their order then, and the shared connection has another.
	conn, err := dbus.ConnectSessionBus(dbus.WithSignalHandler(dbus.NewSequentialSignalHandler()))
	if err != nil {
		fmt.Fprintln(os.Stderr, "Can't follow the screens:", err)
		return states
	}

	for _, options := range [][]dbus.MatchOption{
		{
			dbus.WithMatchSender(busName),
			dbus.WithMatchObjectPath(mutterPath),
			dbus.WithMatchInterface("org.freedesktop.DBus.Properties"),
			dbus.WithMatchMember("PropertiesChanged"),
			dbus.WithMatchArg(0, mutterInterface),
		},
		{
			dbus.WithMatchInterface("org.freedesktop.DBus"),
			dbus.WithMatchMember("NameOwnerChanged"),
			dbus.WithMatchArg(0, busName),
		},
	} {
		if err := conn.AddMatchSignal(options...); err != nil {
			fmt.Fprintln(os.Stderr, "Can't follow the screens:", err)
			_ = conn.Close()
			return states
		}
	}
	signals := make(chan *dbus.Signal, 8)
	conn.Signal(signals)

	go func() {
		mutter := conn.Object(busName, mutterPath)
		states <- currentScreenState(mutter)

		for signal := range signals {
			switch signal.Name {
			case nameOwnerChangedSignal:
				states <- currentScreenState(mutter)

			case propertiesChangedSignal:
				var interfaceName string
				var changed map[string]dbus.Variant
				var invalidated []string
				if err := dbus.Store(signal.Body, &interfaceName, &changed, &invalidated); err != nil {
					continue
				}
				if mode, isReported := changed[powerSaveModeProperty]; isReported {
					states <- toScreenState(mode)
				}
			}
		}
	}()

	return states
}

func currentScreenState(mutter dbus.BusObject) ScreenState {
	mode, err := mutter.GetProperty(mutterInterface + "." + powerSaveModeProperty)
	if err != nil {
		fmt.Fprintln(os.Stderr, "Can't follow the screens until GNOME Shell reports their state:", err)
		return ScreensUnknown
	}
	return toScreenState(mode)
}

func toScreenState(powerSaveMode dbus.Variant) ScreenState {
	switch powerSaveMode.Value() {
	case powerSaveOn:
		return ScreensOn
	case powerSaveStandby, powerSaveSuspend, powerSaveOff:
		return ScreensOff
	case powerSaveUnsupported:
		return ScreensUnknown
	default:
		verbosef("Unexpected power save mode of the screens: %s", powerSaveMode)
		return ScreensUnknown
	}
}
