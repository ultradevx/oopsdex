package check

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/ultradevx/oopsdex/internal/handbook"
	"github.com/ultradevx/oopsdex/internal/project"
)

// FileFix is a file with the certain fixes for it.
type FileFix struct {
	File  string // relative to the project, with "/"
	Lines []FixedLine
	path  string
	data  []byte // the whole file after the fixes
}

// FixedLine is a line that the fixes change.
type FixedLine struct {
	Line     int
	Old, New string   // the whole line, without its line ending
	Titles   []string // of the fixes, like "Check the certificate again"
}

// Unfixed is a file that has fixes, but that Oopsdex doesn't change.
type Unfixed struct {
	File   string
	Reason string
}

// Fixes prepares the fixes of a report, and changes nothing yet. It reads each file again
// and leaves it out if it isn't safe to change, for example because a line has changed since
// the report. Only the lines of the report change, and the rest of the file stays as it was,
// with its line endings. checks must be the same as for the report.
func Fixes(root string, r Report, checks []handbook.Check) ([]FileFix, []Unfixed, error) {
	todo := map[string]map[int]*lineTodo{}
	var files []string
	for _, f := range r.Findings {
		i := -1
		for j := range checks {
			if &checks[j] == f.Check {
				i = j
			}
		}
		if i < 0 {
			return nil, nil, errors.New("the report is from other checks")
		}
		for _, p := range f.Places {
			if p.Fix == nil {
				continue
			}
			if todo[p.File] == nil {
				todo[p.File] = map[int]*lineTodo{}
				files = append(files, p.File)
			}
			if todo[p.File][p.Line] == nil {
				todo[p.File][p.Line] = &lineTodo{old: p.Fix.Old}
			}
			todo[p.File][p.Line].checks = append(todo[p.File][p.Line].checks, i)
		}
	}
	slices.Sort(files)

	var fixes []FileFix
	var unfixed []Unfixed
	for _, name := range files {
		fix, err := fixFile(root, name, todo[name], checks)
		if err != nil {
			unfixed = append(unfixed, Unfixed{File: name, Reason: err.Error()})
			continue
		}
		fixes = append(fixes, fix)
	}
	return fixes, unfixed, nil
}

// lineTodo is a line to fix: how the report has read it, and the checks that found it.
type lineTodo struct {
	old    string
	checks []int // in the order of the handbook
}

// errChanged means that a file isn't as the report has read it.
var errChanged = errors.New("it has changed since Oopsdex read it, or it isn't UTF-8 text")

func fixFile(root, name string, todo map[int]*lineTodo, checks []handbook.Check) (FileFix, error) {
	file, err := insideProject(root, name)
	if err != nil {
		return FileFix{}, err
	}
	data, err := os.ReadFile(file)
	if err != nil {
		return FileFix{}, errors.New("it can't be read")
	}
	var use []int // the checks that read the file
	for i := range checks {
		if checks[i].Reads(name) {
			use = append(use, i)
		}
	}

	fix := FileFix{File: name, path: file}
	var out bytes.Buffer
	prev := "" // the line above
	for number, rest := 1, data; len(rest) > 0; number++ {
		line := rest
		if end := bytes.IndexByte(rest, '\n'); end >= 0 {
			line = rest[:end+1]
		}
		rest = rest[len(line):]
		start := 0
		if number == 1 && bytes.HasPrefix(line, []byte("\xef\xbb\xbf")) {
			start = 3 // the mark of UTF-8, which the report has left out
		}
		text := strings.TrimSuffix(strings.TrimSuffix(string(line[start:]), "\n"), "\r")
		ending := string(line[start+len(text):])
		t, ok := todo[number]
		if !ok {
			out.Write(line)
			prev = text
			continue
		}
		_, above := project.Ignores(name, []byte(prev))
		if this, _ := project.Ignores(name, []byte(text)); text != t.old || this || above {
			return FileFix{}, errChanged
		}
		fixed := FixedLine{Line: number, Old: text, New: text}
		for _, i := range t.checks {
			// After the first fix, another check may not find the line anymore.
			if s, ok := fixLine(fixed.New, i, use, checks); ok {
				fixed.New = s
				fixed.Titles = append(fixed.Titles, checks[i].AutoFix.Title)
			}
		}
		if fixed.New == text {
			return FileFix{}, errChanged
		}
		fix.Lines = append(fix.Lines, fixed)
		out.Write(line[:start])
		out.WriteString(fixed.New + ending)
		prev = text
	}
	if len(fix.Lines) != len(todo) {
		return FileFix{}, errChanged // the file is shorter now
	}
	fix.data = out.Bytes()
	return fix, nil
}

// insideProject returns the path of a file of the project. It must be a normal file, not a
// link, and no link may lead its folder out of the project.
func insideProject(root, name string) (string, error) {
	if !filepath.IsLocal(filepath.FromSlash(name)) {
		return "", errors.New("it isn't in the project folder")
	}
	file := filepath.Join(root, filepath.FromSlash(name))
	info, err := os.Lstat(file)
	if err != nil {
		return "", errors.New("it can't be read")
	}
	if !info.Mode().IsRegular() {
		return "", errors.New("it isn't a normal file, for example a link")
	}
	base, err := filepath.EvalSymlinks(root)
	if err != nil {
		return "", err
	}
	dir, err := filepath.EvalSymlinks(filepath.Dir(file))
	if err != nil {
		return "", errors.New("it can't be read")
	}
	if rel, err := filepath.Rel(base, dir); err != nil || !filepath.IsLocal(rel) && rel != "." {
		return "", errors.New("a link leads its folder out of the project")
	}
	return file, nil
}

// Write saves the fixed file. It writes a new file next to it first, and then puts it in its
// place, so that the file is never half written. The new file gets the same permissions.
func (f FileFix) Write() error {
	info, err := os.Lstat(f.path)
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() {
		return fmt.Errorf("%s isn't a normal file anymore", f.File)
	}
	tmp, err := os.CreateTemp(filepath.Dir(f.path), "."+filepath.Base(f.path)+".oopsdex-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name()) // fails after the rename, which is fine
	if _, err := tmp.Write(f.data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Chmod(tmp.Name(), info.Mode()&fs.ModePerm); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), f.path)
}
