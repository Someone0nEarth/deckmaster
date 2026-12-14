package main

import (
	"reflect"
	"testing"
)

func TestSplitCommand(t *testing.T) {
	tests := []struct {
		cmd  string
		want []string
	}{
		{"firefox", []string{"firefox"}},
		{"  notify-send   hello  ", []string{"notify-send", "hello"}},
		{`notify-send "Stream Deck" 'key pressed'`, []string{"notify-send", "Stream Deck", "key pressed"}},
		{`sh -c "echo \"a b\""`, []string{"sh", "-c", `echo "a b"`}},
		{`open my\ file.txt`, []string{"open", "my file.txt"}},
		{`echo 'a\b' ""`, []string{"echo", `a\b`, ""}},
		{`echo a"b c"d`, []string{"echo", "ab cd"}},
	}
	for _, tt := range tests {
		got, err := splitCommand(tt.cmd)
		if err != nil {
			t.Errorf("%q: unexpected error: %s", tt.cmd, err)
			continue
		}
		if !reflect.DeepEqual(got, tt.want) {
			t.Errorf("%q: got %q, want %q", tt.cmd, got, tt.want)
		}
	}

	for _, cmd := range []string{"", "   ", `echo "open`, `echo 'open`, `echo \`} {
		if got, err := splitCommand(cmd); err == nil {
			t.Errorf("%q: got %q, want an error", cmd, got)
		}
	}
}
