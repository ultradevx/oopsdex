package guard

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"syscall"
	"testing"
	"time"
)

// desktops makes both folders, with these files in them.
func desktops(t *testing.T, user, system map[string]string) autostart {
	t.Helper()
	a := autostart{filepath.Join(t.TempDir(), "autostart"), t.TempDir()}
	for folder, files := range map[string]map[string]string{a.user: user, a.system: system} {
		for name, text := range files {
			if err := os.MkdirAll(folder, 0o700); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(folder, name), []byte(text), 0o640); err != nil {
				t.Fatal(err)
			}
		}
	}
	return a
}

func (a autostart) list() (out []Start) {
	r := unixReader{}
	a.read(&r)
	return r.starts
}

func (a autostart) says() (out []string) {
	for _, s := range a.list() {
		line := s.Name + ": " + s.Command
		if s.Off {
			line += ", off"
		}
		out = append(out, line)
	}
	return out
}

const chat = "[Desktop Entry]\nType=Application\nName=Chat\nName[de]=Plausch\nExec=/opt/chat --quiet\n"

func TestAutostart(t *testing.T) {
	a := desktops(t, map[string]string{
		"own.desktop": "[Desktop Entry]\nExec=/home/sara/own\n", "other.desktop": "[Desktop Entry]\nName=Mine\nExec=/home/sara/other\n", "gone.desktop": "[Desktop Entry]\nHidden=true\n",
		"gnome.desktop": chat + "X-GNOME-Autostart-enabled=false\n", "nothing.desktop": "[Desktop Entry]\nHidden=true\n", "readme.txt": "x",
	}, map[string]string{"other.desktop": chat, "gone.desktop": chat, "all.desktop": "[Desktop Entry]\nExec=/usr/bin/all\n"})
	// A file of the user takes the place of the one for all users.
	want := []string{"Chat: /opt/chat --quiet, off", "Mine: /home/sara/other", "own: /home/sara/own", "all: /usr/bin/all", "Chat: /opt/chat --quiet, off"}
	if got := a.says(); !slices.Equal(got, want) {
		t.Errorf("got %q", got)
	}
}

// What somebody turns on again is exactly like before, letter by letter.
func TestTurnOffAutostart(t *testing.T) {
	for name, text := range map[string]string{
		"normal": chat, "windows": "[Desktop Entry]\r\nExec=/opt/chat\r\n", "without an end": "[Desktop Entry]\nExec=/opt/chat", "on": chat + "Hidden = false \nX-GNOME-Autostart-enabled=true\n",
		"with an action": "# a note\n\n[Desktop Entry]\nExec=/opt/chat\n\n[Desktop Action new]\nExec=/opt/chat --new\nHidden=false\n",
	} {
		a := desktops(t, map[string]string{"chat.desktop": text}, nil)
		file := filepath.Join(a.user, "chat.desktop")
		before := a.list()[0]
		if a.who(before) != User || before.Off {
			t.Fatalf("%s: got %+v", name, before)
		}
		if err := a.turn(before, true); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		off := a.list()
		if len(off) != 1 || !off[0].Off || off[0].Command != before.Command || off[0].Name != before.Name {
			t.Errorf("%s: got %+v", name, off)
		}
		if info, _ := os.Stat(file); info.Mode().Perm() != 0o640 {
			t.Errorf("%s: other rights: %v", name, info.Mode())
		}
		if err := a.turn(off[0], false); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if got, _ := os.ReadFile(file); string(got) != text {
			t.Errorf("%s: got %q, want %q", name, got, text)
		}
		if left, _ := os.ReadDir(a.user); len(left) != 1 {
			t.Errorf("%s: something is left: %v", name, left)
		}
	}
}

// Somebody can also turn it off in the settings of GNOME or KDE, and on again here.
func TestTurnOnAfterOthers(t *testing.T) {
	for name, text := range map[string]string{"GNOME": chat + "X-GNOME-Autostart-enabled=false\n", "KDE": chat + "Hidden=true\n", "both": "[Desktop Entry]\n" + ours + "Exec=/opt/chat\nX-GNOME-Autostart-enabled=false\n"} {
		a := desktops(t, map[string]string{"chat.desktop": text}, nil)
		if s := a.list()[0]; !s.Off {
			t.Fatalf("%s: got %+v", name, s)
		}
		if err := a.turn(a.list()[0], false); err != nil || a.list()[0].Off {
			t.Errorf("%s: got %v and %+v", name, err, a.list())
		}
	}
}

func TestTurnOffForAllUsers(t *testing.T) {
	a := desktops(t, nil, map[string]string{"chat.desktop": chat})
	s := a.list()[0]
	if a.who(s) != User {
		t.Fatal("a file of the user is enough for this")
	}
	if err := a.turn(s, true); err != nil {
		t.Fatal(err)
	}
	if got := a.list(); len(got) != 1 || !got[0].Off || got[0].From != s.From || a.who(got[0]) != User {
		t.Errorf("got %+v", got)
	}
	if got, _ := os.ReadFile(s.From); string(got) != chat {
		t.Errorf("the file for all users changed: %q", got)
	}
	if err := a.turn(s, true); err != nil {
		t.Errorf("twice: %v", err)
	}
	if err := a.turn(s, false); err != nil || a.list()[0].Off {
		t.Errorf("got %v and %+v", err, a.list())
	}
	if left, _ := os.ReadDir(a.user); len(left) > 0 {
		t.Errorf("something is left: %v", left)
	}
	// The file of somebody else stays.
	const theirs = "[Desktop Entry]\nHidden=true\n"
	if err := os.WriteFile(a.over(s), []byte(theirs), 0o600); err != nil {
		t.Fatal(err)
	}
	if got := a.list()[0]; !got.Off || a.who(got) != Nobody || a.turn(got, false) == nil {
		t.Errorf("got %+v", got)
	}
	if got, _ := os.ReadFile(a.over(s)); string(got) != theirs {
		t.Errorf("it changed: %q", got)
	}
}

// A pipe never answers, and /dev/zero never ends. Neither may stop Oopsdex.
func TestAutostartPipe(t *testing.T) {
	a := desktops(t, map[string]string{"x.desktop": chat}, map[string]string{"pipe.desktop": chat, "zero.desktop": chat})
	if err := syscall.Mkfifo(filepath.Join(a.user, "pipe.desktop"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("/dev/zero", filepath.Join(a.user, "zero.desktop")); err != nil {
		t.Fatal(err)
	}
	done := make(chan bool)
	go func() {
		for _, s := range a.list() {
			if who := a.who(s); filepath.Base(s.From) != "x.desktop" && (who != Nobody || a.turn(s, true) == nil) {
				t.Errorf("%s has a switch", s.From)
			}
		}
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(10 * time.Second):
		t.Fatal("it waits for the pipe")
	}
}

func TestTurnOffNothingElse(t *testing.T) {
	a := desktops(t, map[string]string{"chat.desktop": chat, "real": chat}, nil)
	s := a.list()[0]
	other := s
	other.Command = "/opt/chat"
	if err := a.turn(other, true); !errors.Is(err, ErrStartChanged) {
		t.Errorf("another command: got %v", err)
	}
	if err := os.Symlink(filepath.Join(a.user, "real"), filepath.Join(a.user, "link.desktop")); err != nil {
		t.Fatal(err)
	}
	link := s
	link.From = filepath.Join(a.user, "link.desktop")
	for name, one := range map[string]Start{
		"a link": link, "a service": {Name: "x", Command: "x", From: "/etc/systemd/system/x.service"}, "cron": {Name: "x", Command: "x", From: "crontab"}, "another folder": {Command: s.Command, From: "/tmp/chat.desktop"},
	} {
		if a.who(one) != Nobody || a.turn(one, true) == nil {
			t.Errorf("%s has a switch", name)
		}
	}
	for _, file := range []string{"chat.desktop", "real"} {
		if got, _ := os.ReadFile(filepath.Join(a.user, file)); string(got) != chat {
			t.Errorf("%s changed: %q", file, got)
		}
	}
	if err := os.Remove(s.From); err != nil {
		t.Fatal(err)
	}
	if a.turn(s, true) == nil {
		t.Error("the file is gone")
	}
}

// The same through what the app uses.
func TestTurnOffOnThisComputer(t *testing.T) {
	config := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", config)
	folder := filepath.Join(config, "autostart")
	if err := os.Mkdir(folder, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(folder, "chat.desktop"), []byte(chat), 0o600); err != nil {
		t.Fatal(err)
	}
	find := func() Start {
		starts, _ := Starts()
		n := slices.IndexFunc(starts, func(s Start) bool { return s.Name == "Chat" && filepath.Dir(s.From) == folder })
		if n < 0 {
			t.Fatalf("it isn't in %+v", starts)
		}
		return starts[n]
	}
	if s := find(); s.Off || WhoTurnsOff(s) != User {
		t.Fatalf("got %+v", s)
	}
	for _, off := range []bool{true, false} {
		if err := TurnOff(find(), off); err != nil || find().Off != off {
			t.Errorf("off %v: got %v and %+v", off, err, find())
		}
	}
}
