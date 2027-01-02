package web

import (
	"bytes"
	"cmp"
	"errors"
	"io"
	"io/fs"
	"maps"
	"os"
	"path"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/ultradevx/oopsdex/app/internal/watch"
	"github.com/ultradevx/oopsdex/internal/explain"
	"github.com/ultradevx/oopsdex/internal/guard"
	"github.com/ultradevx/oopsdex/internal/handbook"
	"github.com/ultradevx/oopsdex/internal/logs"
	"github.com/ultradevx/oopsdex/internal/project"
	"github.com/ultradevx/oopsdex/internal/redact"
)

// This file reads what was added to the logs of a project. It only reads, and only normal files inside of the folder that
// somebody chose: no link leads out of it, and nothing waits for a pipe.

const (
	mostAdded   = 64 << 10 // bytes of one log for one request
	mostLines   = 400
	mostLine    = 16 << 10 // a longer line is left out. Looking for secrets in it takes too long
	mostBefore  = 16 << 10 // bytes before the new ones. They say if a line, or a private key, began before
	mostFiles   = 5        // logs for one request
	mostSizes   = 100      // logs that it remembers the size of
	mostEntries = 5000     // in one folder with logs
	mostWalked  = 100_000  // files and folders, when it looks for logs
	longestWalk = 5 * time.Second

	longLine = "(Oopsdex leaves out a line of more than 16 KB)"
)

// usualFolders is where logs often are. They don't have to be there yet, so that the first log of a new app counts too.
var usualFolders = []string{".", "log", "logs", "storage/logs", "var/log"}

// folder is where the logs of an app are.
type folder struct {
	place  string // without links in it
	checks []handbook.Check

	mu     sync.Mutex
	looked time.Time
	dirs   []string // that have logs, or that are usual. Relative, with "/"
	known  []string // the logs, the newest first
}

// openFolder looks for the logs in a folder that somebody chose.
func openFolder(place string, checks []handbook.Check) (*folder, error) {
	real, err := guard.FolderOnThisComputer(place)
	if err != nil {
		return nil, watch.ProblemOf("Oopsdex couldn't read this folder.", err)
	}
	home, _ := os.UserHomeDir()
	if h, err := filepath.EvalSymlinks(home); err == nil {
		home = h
	}
	if real == filepath.Dir(real) || home != "" && inside(real, home) {
		return nil, &watch.Problem{Says: "This folder has much more than one project. Choose the folder of your project itself."}
	}
	f := &folder{place: real, checks: checks}
	if err := f.look(); err != nil {
		return nil, watch.ProblemOf("Oopsdex couldn't read this folder.", err)
	}
	return f, nil
}

// inside says whether a path is in a folder, or the folder itself.
func inside(folder, file string) bool {
	rel, err := filepath.Rel(folder, file)
	return err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}

// look finds the logs, like "oopsdex explain" does: without installed packages, tests and links.
func (f *folder) look() error {
	type log struct {
		name string
		at   time.Time
	}
	var found []log
	walked, end := 0, time.Now().Add(longestWalk)
	err := project.Exclude{}.WalkDir(f.place, func(file string, d fs.DirEntry, err error) error {
		if err != nil {
			if file == f.place {
				return err
			}
			return nil
		}
		if walked++; walked > mostWalked || time.Now().After(end) {
			return filepath.SkipAll
		}
		if d.IsDir() {
			if file != f.place && (project.SkipDir(d.Name()) || project.IsTestDir(d.Name())) {
				return filepath.SkipDir
			}
			return nil
		}
		name, _ := filepath.Rel(f.place, file)
		name = filepath.ToSlash(name)
		if !d.Type().IsRegular() || !explain.IsProjectLog(name) {
			return nil
		}
		if info, err := d.Info(); err == nil {
			found = append(found, log{name, info.ModTime()})
		}
		return nil
	})
	if err != nil {
		return err
	}
	slices.SortStableFunc(found, func(a, b log) int { return b.at.Compare(a.at) })
	found = found[:min(len(found), explain.MaxLogs)]
	dirs, known := slices.Clone(usualFolders), []string{}
	for _, l := range found {
		known = append(known, l.name)
		if dir := path.Dir(l.name); !slices.Contains(dirs, dir) {
			dirs = append(dirs, dir)
		}
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	f.dirs, f.known, f.looked = dirs, known, time.Now()
	return nil
}

// lookAgain looks for new logs, but not after each request: a large project takes some time.
func (f *folder) lookAgain() {
	f.mu.Lock()
	old := time.Since(f.looked) > 10*time.Second
	f.mu.Unlock()
	if old {
		f.look()
	}
}

// sizes is how large the logs are at one moment.
type sizes struct {
	logs map[string]fs.FileInfo // nil if it is only known that the log is there
	dirs map[string]bool        // where nothing is missing. A folder that isn't there counts too
}

// sizes looks at the logs. It opens none of them, so it is fast enough for right before a request.
func (f *folder) sizes() (sizes, error) {
	s := sizes{logs: map[string]fs.FileInfo{}, dirs: map[string]bool{}}
	f.mu.Lock()
	dirs, known := f.dirs, f.known
	f.mu.Unlock()
	root, err := os.OpenRoot(f.place)
	if err != nil {
		return s, err
	}
	defer root.Close()
	measured := 0
	measure := func(name string) {
		if info, ok := s.logs[name]; info != nil || ok && measured >= mostSizes {
			return
		}
		if measured >= mostSizes {
			s.logs[name] = nil
			return
		}
		measured++
		info, err := root.Lstat(filepath.FromSlash(name))
		if err != nil || !info.Mode().IsRegular() {
			return
		}
		os.SameFile(info, info) // on Windows, this looks up which file it is. Later there can be another one with this name
		s.logs[name] = info
	}
	for _, name := range known {
		measure(name)
	}
	for _, dir := range dirs {
		names, whole := list(root, dir)
		s.dirs[dir] = whole
		for _, name := range names {
			if name = path.Join(dir, name); explain.IsProjectLog(name) {
				measure(name)
			}
		}
	}
	return s, nil
}

// list gives the normal files of a folder. whole is false if it doesn't know all of them.
func list(root *os.Root, dir string) (names []string, whole bool) {
	info, err := root.Lstat(filepath.FromSlash(dir))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, true
	}
	if err != nil || !info.IsDir() { // a link too
		return nil, false
	}
	d, err := root.Open(filepath.FromSlash(dir))
	if err != nil {
		return nil, false
	}
	defer d.Close()
	entries, err := d.ReadDir(mostEntries)
	for _, e := range entries {
		if e.Type().IsRegular() {
			names = append(names, e.Name())
		}
	}
	return names, (err == nil || err == io.EOF) && len(entries) < mostEntries
}

// same says whether nothing was written between two moments.
func (s sizes) same(other sizes) bool {
	return maps.EqualFunc(s.logs, other.logs, func(a, b fs.FileInfo) bool {
		return a == nil && b == nil || a != nil && b != nil && a.Size() == b.Size() && a.ModTime().Equal(b.ModTime())
	})
}

// added is what is new in one log.
type added struct {
	name string // relative, with "/"
	text string // without secrets
	more bool   // and it has more
}

// since reads what was added between two moments. hide also hides the secrets of the request.
func (f *folder) since(before, now sizes, hide func(string) string) ([]added, error) {
	root, err := os.OpenRoot(f.place)
	if err != nil {
		return nil, err
	}
	defer root.Close()
	type piece struct {
		name     string // of the log
		file     string // where it is now
		from, to int64
		at       time.Time
	}
	var all []piece
	for name, now := range now.logs {
		old, was := before.logs[name]
		switch {
		case now == nil:
		case !was:
			if before.dirs[path.Dir(name)] { // or nobody knows since when it is there
				all = append(all, piece{name, name, 0, now.Size(), now.ModTime()})
			}
		case old == nil:
		case !os.SameFile(old, now), now.Size() < old.Size(): // a new one took its place, or the app emptied it
			all = append(all, piece{name, name, 0, now.Size(), now.ModTime()})
		case now.Size() > old.Size():
			all = append(all, piece{name, name, old.Size(), now.Size(), now.ModTime()})
		}
	}
	// Some apps give a large log another name, like app.log.1, and begin a new one. The last lines are in the old one then.
	for name, old := range before.logs {
		if now := now.logs[name]; old == nil || now != nil && os.SameFile(old, now) {
			continue
		}
		if file, info := moved(root, name, old); info != nil && info.Size() > old.Size() {
			all = append(all, piece{name, file, old.Size(), info.Size(), info.ModTime()})
		}
	}
	slices.SortFunc(all, func(a, b piece) int {
		return cmp.Or(b.at.Compare(a.at), cmp.Compare(a.name, b.name))
	})
	var out []added
	for _, p := range all {
		if p.to <= p.from || len(out) >= mostFiles {
			continue
		}
		text, more, err := f.read(root, p.file, p.from, p.to, hide)
		if err != nil || text == "" {
			continue
		}
		// The old one has the lines before those of the new one.
		if i := slices.IndexFunc(out, func(a added) bool { return a.name == p.name }); i >= 0 {
			out[i].text, out[i].more = text+"\n"+out[i].text, out[i].more || more
			continue
		}
		out = append(out, added{p.name, text, more})
	}
	return out, nil
}

// moved finds the new name of a log in the same folder.
func moved(root *os.Root, name string, old fs.FileInfo) (string, fs.FileInfo) {
	dir := path.Dir(name)
	start := strings.TrimSuffix(path.Base(name), path.Ext(name))
	names, _ := list(root, dir)
	tries := 0
	for _, n := range names {
		if !strings.HasPrefix(n, start) || path.Join(dir, n) == name {
			continue
		}
		if tries++; tries > mostSizes {
			break
		}
		file := path.Join(dir, n)
		if info, err := root.Lstat(filepath.FromSlash(file)); err == nil && os.SameFile(old, info) {
			return file, info
		}
	}
	return "", nil
}

// open opens a log. In the meantime, somebody can have put something else in its place: a root follows no link that leads out
// of it, and a pipe doesn't make it wait.
func open(root *os.Root, name string) (*os.File, error) {
	flags := os.O_RDONLY
	if runtime.GOOS != "windows" {
		flags |= syscall.O_NONBLOCK
	}
	file, err := root.OpenFile(filepath.FromSlash(name), flags, 0)
	if err != nil {
		return nil, err
	}
	if info, err := file.Stat(); err != nil || !info.Mode().IsRegular() {
		file.Close()
		return nil, cmp.Or(err, errors.New("this isn't a normal file"))
	}
	return file, nil
}

// read gives the lines between two places of a log, without secrets.
func (f *folder) read(root *os.Root, name string, from, to int64, hide func(string) string) (text string, more bool, err error) {
	file, err := open(root, name)
	if err != nil {
		return "", false, err
	}
	// Two bytes at the start say that a log is UTF-16, like what ">" writes in Windows PowerShell.
	mark := make([]byte, 2)
	if n, _ := file.ReadAt(mark, 0); n < 2 || !bytes.Equal(mark, []byte{0xFF, 0xFE}) && !bytes.Equal(mark, []byte{0xFE, 0xFF}) {
		mark = nil
	} else {
		from &^= 1
	}
	start := max(0, from-mostBefore) &^ 1
	if to > from+mostAdded {
		to, more = from+mostAdded, true
	}
	data := make([]byte, to-start)
	n, err := file.ReadAt(data, start)
	file.Close() // at once: on Windows, an app can't give its log another name while it is open
	if err != nil && err != io.EOF {
		return "", false, err
	}
	data = data[:n]
	split := int(min(from-start, int64(n)))
	decoded := func(part []byte, first bool) string {
		if mark != nil && !first {
			part = append(slices.Clone(mark), part...)
		}
		all, _ := io.ReadAll(logs.Text(bytes.NewReader(part)))
		return string(all)
	}
	before, added := decoded(data[:split], start == 0), decoded(data[split:], from == 0)

	// A request can begin in the middle of a line. Its start is a part of it: half a secret looks like none.
	half := false
	if start > 0 {
		if i := strings.IndexByte(before, '\n'); i >= 0 {
			before = before[i+1:]
		} else {
			half = true
		}
	}
	i := strings.LastIndexByte(before, '\n') + 1
	before, added = before[:i], before[i:]+added
	if more { // and the end of the last one is missing
		added = added[:strings.LastIndexByte(added, '\n')+1]
		if added == "" {
			return longLine, true, nil
		}
	}

	r := redact.New(f.checks)
	r.Keep = redact.Keep{IPs: true, Emails: true, Users: true} // it's their own computer
	old := strings.Split(before, "\n")
	for _, l := range old[max(0, len(old)-200):] {
		r.Line(string(logs.Clean([]byte(l)))) // a secret that it sees here is hidden later too, and a key can have begun
	}
	var out []string
	for n, l := range strings.Split(strings.TrimRight(added, "\r\n"), "\n") {
		if len(out) >= mostLines {
			more = true
			break
		}
		if n == 0 && half || len(l) > mostLine {
			out = append(out, longLine)
			continue
		}
		out = append(out, plain(hide(r.Line(string(logs.Clean([]byte(strings.TrimSuffix(l, "\r"))))))))
	}
	text = strings.Join(out, "\n")
	if strings.TrimSpace(text) == "" {
		return "", false, nil
	}
	return text, more, nil
}
