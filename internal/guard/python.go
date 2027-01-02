package guard

import (
	"context"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/ultradevx/oopsdex/internal/handbook"
	"github.com/ultradevx/oopsdex/internal/logs"
	"github.com/ultradevx/oopsdex/internal/project"
	"github.com/ultradevx/oopsdex/internal/reveal"
)

// maxPython is the largest file of an environment that is read, like a .pth file or a RECORD. Python also
// reads a bigger one, so that one is in Unread.
const maxPython = 5 << 20

// PythonLine is a line of code that Python runs at each start of an environment, also if nobody imports
// anything.
type PythonLine struct {
	Package, Version string // of the package that has the file in its RECORD. Both are "" if no package has it
	File             string // relative to the folder of the project, with "/"
	Line             int
	Code             string
	Via              string // the .start file that names the module in File, relative like File. "" for the others
	ViaLine          int    // the line of Via
}

// Python is what the Python environments in the folder of a project run at each start.
type Python struct {
	Findings     []Finding
	Environments []string // the folders with a file pyvenv.cfg, relative to the project, with "/"
	Packages     int      // how many it has looked at
	Project      bool     // whether the folder has the files of a Python project. Then its environment may be somewhere else
	Unread       []string // the files that it couldn't read, with the reason. Nobody knows what they run
}

// pythonProject are the files that only a Python project has. requirements*.txt counts too.
var pythonProject = []string{"pyproject.toml", "setup.py", "setup.cfg", "Pipfile", "uv.lock", "poetry.lock", "pdm.lock", "environment.yml"}

// PythonStarts reads what the Python environments in a folder run at each start, and looks for the signs
// of handbook/guard/python/ in that. It never starts Python to ask it, because that would already run it.
func PythonStarts(root string, exclude project.Exclude, signs []handbook.Sign) (Python, error) {
	p := &pythonReader{root: root, exclude: exclude, counted: map[string]bool{}}
	for _, s := range signs {
		if s.About == handbook.SignPython {
			p.signs = append(p.signs, s)
		}
	}
	err := filepath.WalkDir(root, func(file string, d fs.DirEntry, err error) error {
		name := p.rel(file)
		if err != nil {
			if file == root {
				return err
			}
			return nil // a folder that can't be read
		}
		if name != "." && exclude.Has(name, d.IsDir()) {
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if !d.IsDir() {
			if slices.Contains(pythonProject, d.Name()) || strings.HasPrefix(d.Name(), "requirements") && strings.HasSuffix(d.Name(), ".txt") {
				p.out.Project = true
			}
			return nil
		}
		if name != "." && (d.Name() == ".git" || d.Name() == "node_modules") {
			return filepath.SkipDir
		}
		if info, err := os.Stat(filepath.Join(file, "pyvenv.cfg")); err != nil || !info.Mode().IsRegular() {
			return nil
		}
		p.out.Environments = append(p.out.Environments, name)
		p.environment(file)
		return filepath.SkipDir // its packages have files like setup.py, but they aren't the project
	})
	return p.out, err
}

type pythonReader struct {
	root    string
	exclude project.Exclude
	signs   []handbook.Sign // only the ones for Python
	counted map[string]bool // the folders .dist-info, so that a package in two environments counts once, like npm
	out     Python
}

// rel is a file relative to the folder of the project, with "/".
func (p *pythonReader) rel(file string) string {
	name, err := filepath.Rel(p.root, file)
	if err != nil {
		return filepath.ToSlash(file)
	}
	return filepath.ToSlash(name)
}

func (p *pythonReader) unread(file, why string) {
	p.out.Unread = append(p.out.Unread, p.rel(file)+": "+why)
}

// excluded says whether --exclude leaves out a file of an environment, or one of the folders on its way.
// The walk over the project checks the folders itself, but it doesn't go into an environment.
func (p *pythonReader) excluded(file string, dir bool) bool {
	name := p.rel(file)
	for i := range len(name) {
		if name[i] == '/' && p.exclude.Has(name[:i], true) {
			return true
		}
	}
	return p.exclude.Has(name, dir)
}

// environment reads each folder site-packages of an environment. lib64 is often a link to lib.
func (p *pythonReader) environment(dir string) {
	var seen []os.FileInfo
	for _, site := range sitePackages(dir) {
		info, err := os.Stat(site)
		if err != nil || !info.IsDir() || slices.ContainsFunc(seen, func(s os.FileInfo) bool { return os.SameFile(s, info) }) {
			continue
		}
		seen = append(seen, info)
		if !p.excluded(site, true) {
			p.site(site)
		}
	}
}

// sitePackages are the folders where an environment can have its packages: Lib\site-packages on Windows,
// and lib/python3.13/site-packages on the other systems.
func sitePackages(dir string) []string {
	out := []string{filepath.Join(dir, "Lib", "site-packages")}
	for _, lib := range []string{"lib", "lib64"} {
		entries, _ := os.ReadDir(filepath.Join(dir, lib))
		for _, e := range entries {
			out = append(out, filepath.Join(dir, lib, e.Name(), "site-packages"))
		}
	}
	return out
}

// site reads one folder site-packages. Python only reads the .pth and .start files in such a folder.
func (p *pythonReader) site(dir string) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		p.unread(dir, "the folder can't be read")
		return
	}
	owners := &owners{site: dir, p: p}
	for _, e := range entries {
		name, file := e.Name(), filepath.Join(dir, e.Name())
		switch {
		case p.excluded(file, e.IsDir()):
		case strings.HasSuffix(name, ".dist-info") || strings.HasSuffix(name, ".egg-info"):
			if !p.counted[name] {
				p.counted[name] = true
				p.out.Packages++
			}
		case strings.HasSuffix(name, ".pth"): // also one whose name begins with a dot: Python 3.12 and older run it too
			p.pth(file, owners)
		case strings.HasSuffix(name, ".start"):
			p.start(file, owners)
		}
	}
	for _, module := range []string{"sitecustomize", "usercustomize"} { // Python imports them at each start
		files, compiled, _ := moduleFiles(dir, module)
		for _, f := range files {
			if !p.excluded(f, false) {
				p.module(f, owners, "", 0)
			}
		}
		for _, c := range compiled {
			if !p.excluded(c, false) {
				p.unread(c, "Python runs it at each start, but it is compiled, so Oopsdex can't read it")
			}
		}
	}
}

// pth looks for the signs in the lines of a .pth file that Python runs: the ones that begin with "import".
// Every other line only adds a folder.
func (p *pythonReader) pth(file string, owners *owners) {
	text, ok := p.read(file)
	if !ok {
		return
	}
	seen := map[string]bool{}
	var imports []codeLine
	var code strings.Builder // the same lines, each one in one line
	for _, line := range pythonLines(text) {
		if !strings.HasPrefix(line.text, "import ") && !strings.HasPrefix(line.text, "import\t") {
			continue
		}
		imports = append(imports, line)
		code.WriteString(strings.ReplaceAll(line.text, "\n", " ") + "\n")
		for i := range p.signs {
			s := &p.signs[i]
			if !s.Finds(line.text) {
				continue
			}
			if !seen[s.Title] {
				seen[s.Title] = true
				p.found(file, owners, s, PythonLine{Line: line.number, Code: logs.Shorten([]byte(strings.TrimSpace(line.text)), maxCode)})
			}
			break // the clearest reason is enough
		}
	}
	// Malware in such a line is mostly in Base64, because all of it has to be in this one line.
	r := reveal.Script(context.Background(), []byte(code.String()), "Python")
	eachHidden(r, p.signs, func(t reveal.Text, hidden string, s *handbook.Sign) {
		if line := imports[t.Line-1]; !seen[s.Title] {
			seen[s.Title] = true
			p.found(file, owners, s, PythonLine{Line: line.number, Code: logs.Shorten([]byte(strings.TrimSpace(line.text)), maxCode)})
			p.out.Findings[len(p.out.Findings)-1].Hidden = &Hidden{logs.Shorten([]byte(strings.TrimSpace(hidden)), maxCode), hiddenHow(t)}
		}
	})
	if r.Closed > 0 {
		p.unread(file, fmt.Sprintf("line %d "+closedHidden, imports[r.Closed-1].number))
	}
	if r.Cut {
		p.unread(file, lowerFirst(strings.TrimSuffix(unreadHidden, ".")))
	}
}

// dotted is the name of a module or a function in a .start file, like evil.begin.
var dotted = regexp.MustCompile(`^[\p{L}_][\p{L}\p{N}_]*(\.[\p{L}_][\p{L}\p{N}_]*)*$`)

// start reads a .start file of Python 3.15 and newer, see PEP 829. It has no code, only the names of
// functions like evil.begin:run. Python imports their modules at each start, so the code is in evil/begin.py.
func (p *pythonReader) start(file string, owners *owners) {
	text, ok := p.read(file)
	if !ok {
		return
	}
	read := map[string]bool{}
	for _, line := range pythonLines(text) {
		entry := strings.TrimSpace(line.text)
		if entry == "" || strings.HasPrefix(entry, "#") {
			continue
		}
		module, function, ok := strings.Cut(entry, ":")
		if !ok || !dotted.MatchString(module) || !dotted.MatchString(function) {
			continue // Python leaves out such a line too
		}
		files, compiled, missing := moduleFiles(owners.site, module)
		for _, f := range files {
			if !read[f] && !p.excluded(f, false) {
				read[f] = true
				p.module(f, owners, p.rel(file), line.number)
			}
		}
		for _, c := range compiled {
			inside, _ := filepath.Rel(owners.site, c)
			p.unread(file, fmt.Sprintf("line %d names %s, but its code is compiled in %s, so Oopsdex can't read it", line.number, module, filepath.ToSlash(inside)))
		}
		if missing {
			p.unread(file, fmt.Sprintf("line %d names %s, but it isn't in the environment, so Oopsdex can't read it", line.number, module))
		}
	}
}

// moduleFiles are the files of an environment that Python runs when it imports a module: the __init__.py of
// each package on the way, and the module. compiled are the ones that Oopsdex can't read, and missing says that
// the module isn't in the environment. Python looks in this order: a package, a compiled module, a .py file,
// and then a .pyc file without its .py file.
func moduleFiles(site, module string) (files, compiled []string, missing bool) {
	parts := strings.Split(module, ".")
	dir := site
	for i, part := range parts {
		last, pkg := i == len(parts)-1, filepath.Join(dir, part)
		init := filepath.Join(pkg, "__init__.py")
		switch {
		case isDir(pkg) && extension(pkg, "__init__") != "":
			compiled = append(compiled, extension(pkg, "__init__"))
		case isDir(pkg) && isFile(init):
			files = append(files, init)
		case isDir(pkg) && isFile(filepath.Join(pkg, "__init__.pyc")):
			compiled = append(compiled, filepath.Join(pkg, "__init__.pyc"))
		case last && extension(dir, part) != "":
			return files, append(compiled, extension(dir, part)), false
		case last && isFile(pkg+".py"):
			return append(files, pkg+".py"), compiled, false
		case last && isFile(pkg+".pyc"):
			return files, append(compiled, pkg+".pyc"), false
		case isDir(pkg): // a package without __init__.py runs no code of its own
		default:
			return files, compiled, true
		}
		dir = pkg
	}
	return files, compiled, false
}

// module looks for the signs in a module that Python runs at each start. via is the .start file that names it.
func (p *pythonReader) module(file string, owners *owners, via string, viaLine int) {
	text, ok := p.read(file)
	if !ok {
		return
	}
	warnings, unread, _ := scriptWarnings(context.Background(), strings.NewReader(text), "Python", "", p.signs) // what it found before an error counts too
	lines := strings.Split(text, "\n")
	for _, w := range warnings {
		code := w.Code
		if w.Hidden != "" && w.Line <= len(lines) {
			code = logs.Shorten([]byte(strings.TrimSpace(lines[w.Line-1])), maxCode)
		}
		p.found(file, owners, w.Sign, PythonLine{Line: w.Line, Code: code, Via: via, ViaLine: viaLine})
		if w.Hidden != "" {
			p.out.Findings[len(p.out.Findings)-1].Hidden = &Hidden{w.Code, w.Hidden}
		}
	}
	for _, u := range unread {
		p.unread(file, lowerFirst(strings.TrimSuffix(u, ".")))
	}
}

func (p *pythonReader) found(file string, owners *owners, s *handbook.Sign, line PythonLine) {
	line.File = p.rel(file)
	line.Package, line.Version = owners.of(file)
	p.out.Findings = append(p.out.Findings, Finding{Python: &line, Sign: s, Why: s.Why, Do: s.Do})
}

// read reads a file of an environment as text, without a BOM. ok is false if it can't, and then the file is in
// Unread. A file that isn't there, like a broken link, is no problem: Python leaves it out too.
func (p *pythonReader) read(file string) (text string, ok bool) {
	info, err := os.Stat(file)
	switch {
	case errors.Is(err, fs.ErrNotExist) || err == nil && info.IsDir():
		return "", false
	case err != nil:
		p.unread(file, "it can't be read")
		return "", false
	case !info.Mode().IsRegular():
		p.unread(file, "it isn't a normal file")
		return "", false
	case info.Size() > maxPython:
		p.unread(file, fmt.Sprintf("it is bigger than %d MB", maxPython>>20))
		return "", false
	}
	data, err := project.ReadFile(file, maxPython)
	if err != nil {
		p.unread(file, "it can't be read")
		return "", false
	}
	return strings.TrimPrefix(string(data), "\ufeff"), true
}

type codeLine struct {
	number int
	text   string
}

// pythonLines splits a file into the lines that Python reads. Python 3.13 and newer split it with
// str.splitlines, the ones before only at \n and \r, so a line counts if one of them says so. The numbers are
// the ones of an editor, which counts \n, \r\n and \r.
func pythonLines(text string) []codeLine {
	var out []codeLine
	number, first, start := 1, 1, 0
	valid := utf8.ValidString(text)
	for i, r := range text {
		switch r {
		case '\n', '\r', '\v', '\f', '\x1c', '\x1d', '\x1e', '\u0085', '\u2028', '\u2029':
		case utf8.RuneError:
			if valid || text[i] != 0x85 { // Python reads such a file in the encoding of the computer, and in Latin-1, it is U+0085
				continue
			}
		default:
			continue
		}
		out = append(out, codeLine{first, text[start:i]})
		if r == '\n' || r == '\r' && !strings.HasPrefix(text[i+1:], "\n") {
			number++
		}
		start, first = i+utf8.RuneLen(r), number
		if r == utf8.RuneError {
			start = i + 1
		}
	}
	return append(out, codeLine{first, text[start:]})
}

// owners says which package brought a file of a folder site-packages. It reads the RECORD of each package
// only when it is asked the first time, because most folders have nothing to show.
type owners struct {
	site  string
	p     *pythonReader
	files map[string]string // by the path in a RECORD, with "/": the folder .dist-info of the package
}

func (o *owners) of(file string) (name, version string) {
	if o.files == nil {
		o.files = map[string]string{}
		o.read()
	}
	rel, err := filepath.Rel(o.site, file)
	if err != nil {
		return "", ""
	}
	folder := o.files[path.Clean(filepath.ToSlash(rel))]
	if folder == "" {
		return "", ""
	}
	return metadata(filepath.Join(o.site, folder), folder)
}

func (o *owners) read() {
	entries, _ := os.ReadDir(o.site)
	for _, e := range entries {
		if !e.IsDir() || !strings.HasSuffix(e.Name(), ".dist-info") {
			continue
		}
		dir := filepath.Join(o.site, e.Name())
		text, ok := o.p.read(filepath.Join(dir, "RECORD"))
		if !ok {
			continue
		}
		files, err := readRecord(text)
		if err != nil {
			o.p.unread(filepath.Join(dir, "RECORD"), "it isn't a list like a RECORD, so nobody knows which files the package brought")
			continue
		}
		for _, f := range files {
			if _, ok := o.files[f]; !ok {
				o.files[f] = e.Name()
			}
		}
	}
}

// readRecord gives the files in a RECORD: it is a CSV file with the path, the hash and the size of each.
func readRecord(text string) ([]string, error) {
	r := csv.NewReader(strings.NewReader(text))
	r.FieldsPerRecord = -1
	var files []string
	for {
		row, err := r.Read()
		if errors.Is(err, io.EOF) {
			return files, nil
		}
		if err != nil {
			return nil, err
		}
		if row[0] != "" {
			files = append(files, path.Clean(strings.ReplaceAll(row[0], `\`, "/")))
		}
	}
}

// metadata reads the name and the version of a package from its METADATA, or else from the name of its
// folder, like evil-1.0.1.dist-info.
func metadata(dir, folder string) (name, version string) {
	name, version, _ = strings.Cut(strings.TrimSuffix(folder, ".dist-info"), "-")
	data, err := project.ReadFile(filepath.Join(dir, "METADATA"), maxPython)
	if err != nil {
		return name, version
	}
	var fromFile [2]string
	for line := range strings.Lines(string(data)) {
		line = strings.TrimRight(line, "\r\n")
		if line == "" {
			break // the fields end here, and the description begins
		}
		for i, key := range []string{"Name:", "Version:"} {
			if value, ok := strings.CutPrefix(line, key); ok && fromFile[i] == "" {
				fromFile[i] = strings.TrimSpace(value)
			}
		}
	}
	if fromFile[0] != "" && fromFile[1] != "" {
		return fromFile[0], fromFile[1]
	}
	return name, version
}

// extension is the compiled module of a folder, like evil.cpython-313-x86_64-linux-gnu.so or
// evil.cp313-win_amd64.pyd. "" if it has none.
func extension(dir, module string) string {
	entries, _ := os.ReadDir(dir)
	for _, e := range entries {
		rest, ok := strings.CutPrefix(e.Name(), module+".")
		if ok && !e.IsDir() && (rest == "so" || rest == "pyd" || strings.HasSuffix(rest, ".so") || strings.HasSuffix(rest, ".pyd")) {
			return filepath.Join(dir, e.Name())
		}
	}
	return ""
}

func isDir(name string) bool {
	info, err := os.Stat(name)
	return err == nil && info.IsDir()
}
