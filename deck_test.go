package main

import (
	"reflect"
	"testing"
)

func TestSplitCommand_SplitsAtWhitespaceOutsideQuotes(t *testing.T) {
	commands := []struct {
		name      string
		command   string
		arguments []string
	}{
		{"single word", "firefox", []string{"firefox"}},
		{"repeated spaces", "  notify-send   hello  ", []string{"notify-send", "hello"}},
		{"both kinds of quotes", `notify-send "Stream Deck" 'key pressed'`, []string{"notify-send", "Stream Deck", "key pressed"}},
		{"escaped quotes within quotes", `sh -c "echo \"one two\""`, []string{"sh", "-c", `echo "one two"`}},
		{"escaped space", `open my\ file.txt`, []string{"open", "my file.txt"}},
		{"backslash within single quotes", `echo 'one\two' ""`, []string{"echo", `one\two`, ""}},
		{"quotes within a word", `echo one"two three"four`, []string{"echo", "onetwo threefour"}},
	}
	for _, command := range commands {
		t.Run(command.name, func(t *testing.T) {
			arguments, err := splitCommand(command.command)
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(arguments, command.arguments) {
				t.Errorf("got %q", arguments)
			}
		})
	}
}

func TestSplitCommand_RejectsUnfinishedCommands(t *testing.T) {
	commands := map[string]string{
		"empty":                "",
		"only spaces":          "   ",
		"open double quote":    `echo "open`,
		"open single quote":    `echo 'open`,
		"backslash at the end": `echo \`,
	}
	for name, command := range commands {
		t.Run(name, func(t *testing.T) {
			if arguments, err := splitCommand(command); err == nil {
				t.Errorf("got %q", arguments)
			}
		})
	}
}
