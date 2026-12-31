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
	"path/filepath"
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
	if err := k.Reload(); err != nil {
		return err
	}
	for _, f := range findings {
		k.list[f.key()] = f.Name()
	}
	data, err := json.MarshalIndent(k.list, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(k.file), 0o700); err != nil {
		return err
	}
	// In two steps, so that the other program never reads half a file.
	part := k.file + ".part"
	if err := os.WriteFile(part, append(data, '\n'), 0o600); err != nil {
		return err
	}
	return os.Rename(part, k.file)
}

// Name is what somebody types to say that they know it.
func (f Finding) Name() string {
	switch {
	case f.Script != nil:
		return f.Script.Package
	case f.Connection != nil:
		return f.Connection.Program // the name alone could be any file
	}
	return f.Start.Name
}

// key changes when the command changes, or the content of the program. So malware that takes the place
// of a known program is found again.
func (f Finding) key() string {
	h := sha256.New()
	if s := f.Script; s != nil {
		fmt.Fprintf(h, "script\x00%s\x00%s\x00%s", s.Package, s.When, s.Command)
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
	if info, err := os.Stat(program); err == nil && info.Mode().IsRegular() {
		if file, err := os.Open(program); err == nil {
			defer file.Close()
			io.Copy(h, file)
		}
	}
	return hex.EncodeToString(h.Sum(nil))
}
