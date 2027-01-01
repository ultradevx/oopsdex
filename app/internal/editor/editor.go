// Package editor opens a file of a project at a line, in an editor that is on this computer. A project can come from a
// stranger. So the editor gets the name of a file as one whole path, as it is and without a shell: it never becomes an
// option or another command.
package editor

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"time"
)

// Editor is one that Oopsdex found.
type Editor struct {
	Name    string // like "VS Code", for the button
	program string // the file that starts it
}

// place is where an editor can be.
type place struct{ name, program string }

// Find gives the editors on this computer, each one once. Without an editor, it gives nothing.
func Find() []Editor { return found(places()) }

// found keeps the first place of each editor where its program is.
func found(list []place) []Editor {
	var out []Editor
	for _, p := range list {
		if !filepath.IsAbs(p.program) || !isProgram(p.program) || slices.ContainsFunc(out, func(e Editor) bool { return e.Name == p.name }) {
			continue
		}
		out = append(out, Editor{Name: p.name, program: p.program})
	}
	return out
}

// isProgram says whether a file is there, and can run.
func isProgram(file string) bool {
	info, err := os.Stat(file)
	return err == nil && info.Mode().IsRegular() && (runtime.GOOS == "windows" || info.Mode()&0o111 != 0)
}

// Names gives the names of the editors, in the same order.
func Names(list []Editor) []string {
	names := []string{}
	for _, e := range list {
		names = append(names, e.Name)
	}
	return names
}

// Open opens a file at a line. It doesn't wait for the editor, which can stay open for hours.
func (e Editor) Open(file string, line int) error {
	arguments, err := args(file, line)
	if err != nil {
		return err
	}
	return start(exec.Command(e.program, arguments...))
}

// args are what the editor gets. The file is a whole path, so it never starts with a "-". With --goto, VS Code splits
// "file:line" at each ":", and takes the parts that are numbers for the line and the column. Linux and macOS allow a ":"
// in a name, and then another file could open. So a name with a ":" opens without --goto, at its first line.
func args(file string, line int) ([]string, error) {
	if !filepath.IsAbs(file) {
		return nil, fmt.Errorf("%q isn't a whole path", file)
	}
	if line < 1 || strings.Contains(file[len(filepath.VolumeName(file)):], ":") {
		return []string{file}, nil
	}
	return []string{"--goto", file + ":" + strconv.Itoa(line)}, nil
}

// start runs the editor, like package folder runs a file manager. An editor that can't start at all ends at once.
func start(cmd *exec.Cmd) error {
	if err := cmd.Start(); err != nil {
		return err
	}
	ended := make(chan error, 1)
	go func() { ended <- cmd.Wait() }()
	select {
	case err := <-ended:
		if err != nil {
			return fmt.Errorf("%s: %w", filepath.Base(cmd.Path), err)
		}
	case <-time.After(2 * time.Second):
	}
	return nil
}
