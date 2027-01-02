// Package startup lets the system start Oopsdex together with the computer. It writes one entry for
// the user who is logged in, so nobody has to be an administrator: a value in the registry of
// Windows, a LaunchAgent on macOS, a file in ~/.config/autostart on Linux.
package startup

import (
	"errors"
	"os"
	"path/filepath"
	"strings"

	"github.com/ultradevx/oopsdex/internal/guard"
)

const (
	// Hidden is the argument that the system starts Oopsdex with. It then begins without a window.
	Hidden = "--hidden"

	name  = "Oopsdex"               // the name of the entry on Windows and Linux
	label = "dev.ultradevx.oopsdex" // and on macOS, the same as in Info.plist
)

// Advice is an error with a sentence for the user, who can do something about it.
type Advice string

func (a Advice) Error() string { return string(a) }

// Advice tells it to a package that doesn't know this type.
func (a Advice) Advice() string { return string(a) }

// place is where the entry is. Each system has another one.
type place interface {
	read() (string, error) // "" if there is no entry
	write(content string) error
	remove() error
}

// switched is a place where the system can turn an entry off, and leave it there. Only Windows has this, in its Task
// Manager and its settings.
type switched interface {
	off() bool
	turnOn() error
}

// Startup is the entry for one program.
type Startup struct {
	program string
	place   place
	content func(program string) (string, error)
	start   func(program string) guard.Start // how package guard sees the entry
}

// New gives the entry for this program on this computer.
func New() (*Startup, error) {
	program, err := Program()
	if err != nil {
		return nil, err
	}
	return onThisSystem(program)
}

// Program is the file that the system has to start.
func Program() (string, error) {
	program, err := os.Executable()
	if err != nil {
		return "", err
	}
	// The program of an AppImage is in a folder with another name at each start. The file that
	// somebody downloaded is in APPIMAGE.
	if image, folder := os.Getenv("APPIMAGE"), os.Getenv("APPDIR"); image != "" && folder != "" && strings.HasPrefix(program, folder+"/") {
		return image, nil
	}
	return program, nil
}

// On says whether the system starts this program.
func (s *Startup) On() bool {
	place, ok := s.place.(switched)
	return s.Has() && !(ok && place.off())
}

// Has says whether there is an entry for this program, also if somebody turned it off in the system.
func (s *Startup) Has() bool {
	want, err := s.content(s.program)
	if err != nil {
		return false
	}
	got, err := s.place.read()
	return err == nil && got == want
}

// Set writes the entry, or removes it.
func (s *Startup) Set(on bool) error {
	if !on {
		return s.place.remove()
	}
	if err := s.write(); err != nil {
		return err
	}
	if place, ok := s.place.(switched); ok && place.off() {
		return place.turnOn()
	}
	return nil
}

func (s *Startup) write() error {
	if err := stays(s.program); err != nil {
		return err
	}
	content, err := s.content(s.program)
	if err != nil {
		return err
	}
	return s.place.write(content)
}

// Follow writes the entry again if it is still for the old file, and that is gone. This happens with
// an AppImage, which has another name after an update. It never touches an entry that Oopsdex
// didn't write, and if somebody turned the entry off in the system, it stays off.
func (s *Startup) Follow(old string) error {
	if old == "" || old == s.program {
		return nil
	}
	if _, err := os.Stat(old); !errors.Is(err, os.ErrNotExist) {
		return nil
	}
	was, err := s.content(old)
	if err != nil {
		return nil
	}
	if got, err := s.place.read(); err != nil || got != was {
		return nil
	}
	return s.write()
}

// Mine says whether this is the entry of this program. An entry with the same name and another
// command isn't: a bad program could use that name too.
func (s *Startup) Mine(start guard.Start) bool {
	mine := s.start(s.program)
	return start.Name == mine.Name && start.From == mine.From && start.Command == mine.Command
}

// stays says whether a program will still be in its folder after a restart.
func stays(program string) error {
	if strings.HasPrefix(program, "/Volumes/") || strings.Contains(program, "/AppTranslocation/") {
		return Advice("First move Oopsdex to your Applications folder, and open it from there.")
	}
	return nil
}

// file is an entry that is a file.
type file string

func (f file) read() (string, error) {
	data, err := os.ReadFile(string(f))
	if errors.Is(err, os.ErrNotExist) {
		return "", nil
	}
	return string(data), err
}

func (f file) write(content string) error {
	if err := os.MkdirAll(filepath.Dir(string(f)), 0o700); err != nil {
		return err
	}
	return os.WriteFile(string(f), []byte(content), 0o644)
}

func (f file) remove() error {
	if err := os.Remove(string(f)); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return nil
}
