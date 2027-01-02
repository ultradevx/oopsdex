package guard

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"path"
	"path/filepath"
	"slices"
)

// Known has what somebody already looked at and knows. It is one file in the settings of the user.
type Known struct {
	file string
	list map[string]string // the key of a finding → its name
}

// OpenKnown reads the file. If it isn't there, nothing is known yet. With an error, too: a program
// that wants to go on can use the empty list.
func OpenKnown(file string) (*Known, error) {
	k := &Known{file: file, list: map[string]string{}}
	return k, k.Reload()
}

// Reload adds what is in the file now. The command line program and the app use the same one, and both
// can run at the same time.
func (k *Known) Reload() error {
	data, err := os.ReadFile(k.file)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	var list map[string]string
	if err := json.Unmarshal(data, &list); err != nil {
		return fmt.Errorf("%s can't be read, delete it to start again: %w", k.file, err)
	}
	maps.Copy(k.list, list)
	return nil
}

// Has says whether somebody knows this one.
func (k *Known) Has(f Finding) bool { _, ok := k.list[f.key()]; return ok }

// Add remembers findings, together with what is in the file by now.
func (k *Known) Add(findings ...Finding) error {
	return k.change(func(list map[string]string) {
		for _, f := range findings {
			list[f.key()] = f.Name()
		}
	})
}

// Remove takes findings back.
func (k *Known) Remove(findings ...Finding) error {
	return k.change(func(list map[string]string) {
		for _, f := range findings {
			delete(list, f.key())
		}
	})
}

// RemoveName takes everything back that has this name.
func (k *Known) RemoveName(name string) error {
	return k.change(func(list map[string]string) {
		maps.DeleteFunc(list, func(_, n string) bool { return n == name })
	})
}

// Names gives the names of everything that somebody knows, each of them once.
func (k *Known) Names() []string {
	return slices.Compact(slices.Sorted(maps.Values(k.list)))
}

// change writes the file. If that fails, nothing has changed.
func (k *Known) change(f func(list map[string]string)) error {
	if err := k.Reload(); err != nil {
		return err
	}
	list := maps.Clone(k.list)
	f(list)
	data, err := json.MarshalIndent(list, "", "  ")
	if err != nil {
		return err
	}
	if inOtherHome(k.file) {
		return ErrOtherHome
	}
	if err := os.MkdirAll(filepath.Dir(k.file), 0o700); err != nil {
		return err
	}
	// In two steps, so that the other program never reads half a file.
	part := k.file + ".part"
	if err := os.WriteFile(part, append(data, '\n'), 0o600); err != nil {
		return err
	}
	if err := os.Rename(part, k.file); err != nil {
		return err
	}
	k.list = list
	return nil
}

// Name is what somebody types to say that they know it.
func (f Finding) Name() string {
	switch {
	case f.Setting != nil:
		return f.Setting.Name
	case f.Script != nil:
		return f.Script.Package
	case f.Connection != nil:
		return f.Connection.Program // the name alone could be any file
	case f.Python != nil:
		if f.Python.Package != "" {
			return f.Python.Package
		}
		return path.Base(f.Python.File) // a file that no package brought, like sitecustomize.py
	}
	return f.Start.Name
}

// maxHash is how much of a program is read. Somebody can make a file that seems to have a million GB.
const maxHash = 1 << 30

// key changes when the command changes, or the content of the program or of its script. So malware that
// takes the place of a known one is found again.
func (f Finding) key() string {
	h := sha256.New()
	if s := f.Setting; s != nil {
		fmt.Fprintf(h, "setting\x00%s\x00%s", s.File, s.Text)
		return hex.EncodeToString(h.Sum(nil))
	}
	if s := f.Script; s != nil {
		fmt.Fprintf(h, "script\x00%s\x00%s\x00%s", s.Package, s.When, s.Command)
		return hex.EncodeToString(h.Sum(nil))
	}
	if p := f.Python; p != nil {
		fmt.Fprintf(h, "python\x00%s\x00%s\x00%s", p.File, p.Via, p.Code)
		return hex.EncodeToString(h.Sum(nil))
	}
	program := ""
	if c := f.Connection; c != nil {
		program = c.Program
		fmt.Fprintf(h, "connection\x00%s\x00", c.id())
	} else {
		program = f.Start.Program
		fmt.Fprintf(h, "start\x00%s\x00%s\x00%s\x00", f.Start.Name, f.Start.From, f.Start.Command)
	}
	addContent(h, program)
	if f.Start != nil && filepath.IsAbs(f.Start.Script) { // without its folder, it could be another file
		fmt.Fprint(h, "\x00script\x00")
		addContent(h, f.Start.Script)
	}
	return hex.EncodeToString(h.Sum(nil))
}

func addContent(h io.Writer, name string) {
	if info, err := stat(name); err == nil && info.Mode().IsRegular() {
		if file, err := os.Open(name); err == nil {
			defer file.Close()
			io.Copy(h, io.LimitReader(file, maxHash))
			if info.Size() > maxHash {
				fmt.Fprint(h, info.Size(), info.ModTime().UnixNano())
			}
		}
	}
}
