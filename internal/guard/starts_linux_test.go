package guard

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"testing"
	"time"
)

// Somebody can put anything into the folder for programs that start by themselves. It must not stop
// the look at the others.
func TestStrangeFiles(t *testing.T) {
	config := t.TempDir()
	t.Setenv("HOME", t.TempDir())
	t.Setenv("XDG_CONFIG_HOME", config)
	folder := filepath.Join(config, "autostart")
	units := filepath.Join(config, "systemd", "user")
	for _, f := range []string{folder, units} {
		if err := os.MkdirAll(f, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	pipe, zero, big := filepath.Join(folder, "a.desktop"), filepath.Join(folder, "b.desktop"), filepath.Join(folder, "c.desktop")
	if err := syscall.Mkfifo(pipe, 0o600); err != nil {
		t.Fatal(err)
	}
	os.Symlink("/dev/zero", zero)
	os.WriteFile(big, []byte("[Desktop Entry]\nExec=/opt/x "+strings.Repeat("x", maxStart)), 0o600)
	os.Symlink("/dev/null", filepath.Join(units, "off.service"))            // this is how systemd turns it off
	os.Symlink("/nowhere/x.desktop", filepath.Join(folder, "gone.desktop")) // starts nothing
	os.WriteFile(filepath.Join(folder, "d.desktop"), []byte("[Desktop Entry]\nName=Loader\nExec=/opt/loader\n"), 0o600)

	type answer struct {
		starts []Start
		unread []string
	}
	got := make(chan answer, 1)
	go func() {
		starts, unread := Starts()
		got <- answer{starts, unread}
	}()
	select {
	case a := <-got:
		if !slices.ContainsFunc(a.starts, func(s Start) bool { return s.Name == "Loader" }) {
			t.Errorf("it doesn't find the program after them: %+v", a.starts)
		}
		for _, file := range []string{pipe, zero, big} {
			if !slices.Contains(a.unread, file) {
				t.Errorf("it doesn't say that it couldn't read %s: %q", file, a.unread)
			}
		}
		for _, u := range a.unread {
			if strings.HasSuffix(u, "off.service") || strings.HasSuffix(u, "gone.desktop") {
				t.Errorf("%s starts nothing, so it isn't missing", u)
			}
		}
	case <-time.After(20 * time.Second):
		t.Fatal("it never ends")
	}
}
