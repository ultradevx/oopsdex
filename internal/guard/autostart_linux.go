package guard

import (
	"bytes"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/ultradevx/oopsdex/internal/project"
)

// autostart are the two folders from which the desktops of Linux start programs. A file of the user takes the place of one
// with the same name for all users. That is also how somebody turns such a program off without an administrator:
// https://specifications.freedesktop.org/autostart-spec/latest/
type autostart struct{ user, system string }

const desktopHead = "[Desktop Entry]"

// ours says that Oopsdex turned an entry off, so that it can take back exactly what it wrote.
const ours = "X-Oopsdex-TurnedOff=true\nHidden=true\n"

// onlyOff is a whole file of the user that turns off an entry of all users.
const onlyOff = desktopHead + "\n" + ours

// read gives the programs in both folders. Without the folder of the user, it takes all of the other one.
func (a autostart) read(r *unixReader) {
	byUser := map[string]bool{}       // the name of the file → it says what happens, and not the one for all users
	offHere := map[string]bool{}      // the user only turned the one for all users off
	add := func(f string, off bool) { // off: somebody turned it off in another file
		name, command, on := readDesktop(r.read(f))
		if command == "" {
			return
		}
		if name == "" {
			name = strings.TrimSuffix(filepath.Base(f), ".desktop")
		}
		r.add(name, command, f)
		r.starts[len(r.starts)-1].Off = off || !on
	}
	for _, f := range filesIn(a.user, ".desktop", &r.unread) {
		_, command, on := readDesktop(r.read(f))
		base := filepath.Base(f)
		if command == "" && !on {
			offHere[base] = true
			continue
		}
		byUser[base] = command != ""
		add(f, false)
	}
	for _, f := range filesIn(a.system, ".desktop", &r.unread) {
		if base := filepath.Base(f); !byUser[base] {
			add(f, offHere[base])
		}
	}
}

// who says who can turn a program off. For the ones of all users, it only needs a file of the user.
func (a autostart) who(s Start) TurnsOff {
	if s.Way != WayItself || filepath.Ext(s.From) != ".desktop" {
		return Nobody
	}
	switch filepath.Dir(s.From) {
	case a.user:
		if info, err := os.Lstat(s.From); err == nil && info.Mode().IsRegular() {
			return User
		}
	case a.system:
		// Somebody can put a pipe there, which never answers, or a link to a file that never ends.
		info, err := os.Lstat(a.over(s))
		if errors.Is(err, fs.ErrNotExist) {
			return User
		}
		if err != nil || !info.Mode().IsRegular() {
			return Nobody
		}
		if data, err := project.ReadFile(a.over(s), maxStart); err == nil && string(data) == onlyOff {
			return User
		} // otherwise, somebody else wrote this file, and only they know how it was before
	}
	return Nobody
}

// over is the file of the user that takes the place of an entry for all users.
func (a autostart) over(s Start) string { return filepath.Join(a.user, filepath.Base(s.From)) }

// turn turns a program off or on again. The entry for all users never changes.
func (a autostart) turn(s Start, off bool) error {
	if a.who(s) != User {
		return os.ErrPermission
	}
	data, err := project.ReadFile(s.From, maxStart)
	if errors.Is(err, fs.ErrNotExist) {
		return ErrStartChanged
	} else if err != nil {
		return err
	}
	// Otherwise, somebody would turn off something that they never saw.
	if _, command, _ := readDesktop(data); command != s.Command {
		return ErrStartChanged
	}
	if filepath.Dir(s.From) == a.system {
		file := a.over(s)
		if !off {
			if err := os.Remove(file); !errors.Is(err, fs.ErrNotExist) { // who looked already: it is the one of Oopsdex
				return err
			}
			return nil
		}
		if err := os.MkdirAll(a.user, 0o700); err != nil {
			return err
		}
		f, err := os.OpenFile(file, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644) // never over another file, and never through a link
		if errors.Is(err, fs.ErrExist) {
			return nil // it is off already, see who
		} else if err != nil {
			return err
		}
		_, err = f.WriteString(onlyOff)
		return errors.Join(err, f.Close())
	}
	changed, ok := switched(data, off)
	if !ok {
		return ErrStartChanged
	}
	if bytes.Equal(changed, data) {
		return nil
	}
	return replace(s.From, changed)
}

// switched gives the text of an entry after somebody turned it off or on again. All other lines stay as they are. ok is
// false if it has no place for the switch.
func switched(data []byte, off bool) (out []byte, ok bool) {
	lines := slices.Collect(strings.Lines(string(data)))
	head, end, hidden := -1, len(lines), []int{}
	for i, line := range lines {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "[") {
			if head >= 0 {
				end = i
				break
			}
			if line == desktopHead {
				head = i
			}
			continue
		}
		if key, _, _ := strings.Cut(line, "="); head >= 0 && (strings.TrimSpace(key) == "Hidden" || strings.TrimSpace(key) == "X-GNOME-Autostart-enabled") {
			hidden = append(hidden, i)
		}
	}
	if head < 0 {
		return nil, false
	}
	set := func(i int, value string) {
		key, old, _ := strings.Cut(lines[i], "=")
		if word := strings.TrimSpace(old); word != "" {
			lines[i] = key + "=" + strings.Replace(old, word, value, 1) // the spaces around it stay
		} else {
			lines[i] = key + "=" + value + old
		}
	}
	if !off {
		rest := strings.Join(lines[head+1:end], "")
		if after, ours := strings.CutPrefix(rest, ours); ours {
			out = []byte(strings.Join(lines[:head+1], "") + after + strings.Join(lines[end:], ""))
			if _, _, on := readDesktop(out); !on { // somebody else turned it off too
				return switched(out, false)
			}
			return out, true
		}
	}
	found := false
	for _, i := range hidden {
		if key, _, _ := strings.Cut(strings.TrimSpace(lines[i]), "="); strings.TrimSpace(key) == "Hidden" {
			set(i, map[bool]string{true: "true", false: "false"}[off])
			found = true
		} else if !off {
			set(i, "true")
		}
	}
	if off && !found {
		if !strings.HasSuffix(lines[head], "\n") {
			lines[head] += "\n"
		}
		lines[head] += ours
	}
	return []byte(strings.Join(lines, "")), true
}

// replace writes a file so that nobody ever sees only half of it.
func replace(file string, data []byte) error {
	info, err := os.Lstat(file)
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() {
		return os.ErrPermission
	}
	f, err := os.CreateTemp(filepath.Dir(file), ".oopsdex-*")
	if err != nil {
		return err
	}
	_, err = f.Write(data)
	if err == nil {
		err = f.Chmod(info.Mode().Perm())
	}
	if err == nil {
		err = f.Sync()
	}
	if err = errors.Join(err, f.Close()); err == nil {
		err = os.Rename(f.Name(), file)
	}
	if err != nil {
		os.Remove(f.Name())
	}
	return err
}
