package guard

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

// Known has what somebody already looked at and knows. It is one file in the settings of the user.
type Known struct {
	file string
	list map[string]string // the key of a finding → its name
}

// OpenKnown reads the file. If it isn't there, nothing is known yet.
func OpenKnown(file string) (*Known, error) {
	k := &Known{file: file, list: map[string]string{}}
	data, err := os.ReadFile(file)
	if errors.Is(err, os.ErrNotExist) {
		return k, nil
	}
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(data, &k.list); err != nil {
		return nil, fmt.Errorf("%s can't be read, delete it to start again: %w", file, err)
	}
	return k, nil
}

// Has says whether somebody knows this one.
func (k *Known) Has(f Finding) bool { _, ok := k.list[f.key()]; return ok }

// Add remembers findings.
func (k *Known) Add(findings ...Finding) error {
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
	return os.WriteFile(k.file, append(data, '\n'), 0o600)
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

// key changes when the command changes, or the content of the program or of its script. So malware that
// takes the place of a known one is found again.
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
	addContent(h, program)
	if f.Start != nil && filepath.IsAbs(f.Start.Script) { // without its folder, it could be another file
		fmt.Fprint(h, "\x00script\x00")
		addContent(h, f.Start.Script)
	}
	return hex.EncodeToString(h.Sum(nil))
}

func addContent(h io.Writer, name string) {
	if info, err := os.Stat(name); err == nil && info.Mode().IsRegular() {
		if file, err := os.Open(name); err == nil {
			defer file.Close()
			io.Copy(h, file)
		}
	}
}
