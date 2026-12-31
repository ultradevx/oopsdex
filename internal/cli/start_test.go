package cli

import (
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"
)

func TestTypedCommand(t *testing.T) {
	for text, want := range map[string][]string{
		"check": {"check"}, "guard": {"guard"}, "/doctor": {"doctor"}, "oopsdex list laravel": {"list", "laravel"}, "oopsdex": {"help"}, "quit": {"exit"},
		"econnrefused": nil, "check failed": nil, "npm ERR!": nil, "check\nfailed": nil,
	} {
		if got := typedCommand(text); !reflect.DeepEqual(got, want) {
			t.Errorf("%q: got %q", text, got)
		}
	}
}

// Everything that the start screen offers must be a real command.
func TestStartCommands(t *testing.T) {
	commands := slices.Clone(startCommands)
	for _, item := range startMenu {
		commands = append(commands, item.Args[0])
		if len(item.About) > 78 {
			t.Errorf("the line about %q is too long", item.Title)
		}
	}
	for _, c := range commands {
		if c != "help" && c != "version" && !strings.Contains(usage, "\n  oopsdex "+c) {
			t.Errorf("%q isn't in the help", c)
		}
	}
}

// Without a terminal, oopsdex alone prints the help, as it always did.
func TestStartWithoutTerminal(t *testing.T) {
	var out strings.Builder
	code := App{Handbook: os.DirFS("../.."), Stdin: strings.NewReader(""), Stdout: &out, Stderr: &out}.Run(nil)
	if code != exitOK || out.String() != shortHelp {
		t.Errorf("got %d and %q", code, out.String())
	}
}
