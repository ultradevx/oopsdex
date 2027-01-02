package guard

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"golang.org/x/sys/windows/registry"
)

// TestTurnOff changes an entry with a name of its own, and reads it with the real code. It starts nothing.
func TestTurnOff(t *testing.T) {
	const name = "Oopsdex test of the switch"
	find := func(from string) (Start, bool) {
		starts, _ := Starts()
		for _, s := range starts {
			if s.Name == name && s.From == from || s.Name == name+".txt" && s.From == from {
				return s, true
			}
		}
		return Start{}, false
	}
	forget := func(place, name string) {
		if key, err := registry.OpenKey(registry.CURRENT_USER, approvedKey+place, registry.SET_VALUE); err == nil {
			key.DeleteValue(name)
			key.Close()
		}
	}
	try := func(from string) {
		t.Helper()
		s, ok := find(from)
		if !ok || s.Off || WhoTurnsOff(s) != User {
			t.Fatalf("%s: got %+v, %v", from, s, ok)
		}
		for _, off := range []bool{true, false, true} {
			if err := TurnOff(s, off); err != nil {
				t.Fatalf("%s: %v", from, err)
			}
			if now, ok := find(from); !ok || now.Off != off || now.Command != s.Command {
				t.Errorf("%s: want off %v, got %+v, %v", from, off, now, ok)
			}
		}
	}

	const run = `Software\Microsoft\Windows\CurrentVersion\Run`
	key, _, err := registry.CreateKey(registry.CURRENT_USER, run, registry.SET_VALUE)
	if err != nil {
		t.Fatal(err)
	}
	defer key.Close()
	t.Cleanup(func() { key.DeleteValue(name); forget("Run", name) })
	if err := key.SetStringValue(name, `"C:\Program Files\Oopsdex test\nothing.exe"`); err != nil {
		t.Fatal(err)
	}
	try(`HKCU\` + run)

	// Another program took its place.
	before, _ := find(`HKCU\` + run)
	if err := key.SetStringValue(name, `"C:\Program Files\Oopsdex test\other.exe"`); err != nil {
		t.Fatal(err)
	}
	if err := TurnOff(before, false); !errors.Is(err, ErrStartChanged) {
		t.Errorf("it is another program now: %v", err)
	}

	folder := startupFolder("APPDATA")
	if err := os.MkdirAll(folder, 0o755); err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(folder, name+".txt")
	if err := os.WriteFile(file, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Remove(file); forget("StartupFolder", name+".txt") })
	try(folder)

	for what, tt := range map[string]struct {
		start Start
		want  TurnsOff
	}{
		"all users":   {Start{Name: "a", From: `HKLM\` + run}, Administrator},
		"only once":   {Start{Name: "a", From: `HKCU\Software\Microsoft\Windows\CurrentVersion\RunOnce`}, Nobody},
		"a task":      {Start{Name: "a", From: "Task Scheduler"}, Nobody},
		"another way": {Start{Name: "a", From: `HKCU\` + run, Way: WayService}, Nobody},
		"nothing":     {Start{}, Nobody},
	} {
		if got := WhoTurnsOff(tt.start); got != tt.want {
			t.Errorf("%s: got %v", what, got)
		}
		if tt.want != User && TurnOff(tt.start, true) == nil {
			t.Errorf("%s: it changed something", what)
		}
	}
}
