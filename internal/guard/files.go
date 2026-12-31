package guard

import (
	"cmp"
	"context"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync/atomic"
)

const (
	// mostFiles is how many files a scan takes from one folder. A list with more needs too much memory.
	mostFiles = 200_000
	// mostQuick is how many programs and archives a quick scan takes from the downloads or from the desktop.
	mostQuick = 5000
)

// item is one file that a scan looks at. A macOS app is a folder, but it counts as one file.
type item struct {
	file  string
	named string      // as somebody named it, if they chose this file. Otherwise ""
	info  fs.FileInfo // as it was when the scan found it
	app   bool
	in    []int // the parts of the scan that have it
	left  bool  // the antivirus program doesn't have to look at it here
	done  bool
}

// tree is a folder with what a scan found in it.
type tree struct {
	folder  string
	items   []*item // directly in it, and only what the scan looks at
	folders []*tree
	files   int // all files directly in it
	bytes   int64

	// apart is true if nobody may ask the antivirus program about the whole folder: something in it isn't on
	// the disk of this computer.
	apart bool
}

// disks knows which folders aren't on a disk of this computer.
type disks struct {
	at    map[string]Reason
	drive func(path string) Reason // for Windows, where the path says it. nil elsewhere
}

// of says why nobody should look at a path, or "". It doesn't touch the path, because already that would
// ask another computer.
func (d disks) of(path string) Reason {
	if d.drive != nil {
		return d.drive(path)
	}
	for {
		if why, ok := d.at[path]; ok {
			return why
		}
		up := filepath.Dir(path)
		if up == path {
			return ""
		}
		path = up
	}
}

// walker looks for the files in a folder. It never leaves it: it follows no link, and goes to no other computer.
type walker struct {
	ctx   context.Context
	disks disks
	open  func(file string) (*os.File, error)
	wants func(file string) bool // nil = every file
	part  Part                   // only for what it left out
	all   []*item
	depth map[*item]int
	seen  int
	count atomic.Int64 // how many files it takes. Another goroutine shows it
	full  bool
}

// folder reads one folder. info is what the scan knew about it before.
func (w *walker) folder(name string, info fs.FileInfo, depth int) *tree {
	t := &tree{folder: name}
	dir, err := os.Open(name)
	if err != nil {
		w.missed(err, name)
		t.apart = true
		return t
	}
	defer dir.Close()
	if now, err := dir.Stat(); err != nil || !os.SameFile(now, info) { // somebody put a link in its place
		w.part.miss(ReasonChanged, "", name)
		t.apart = true
		return t
	}
	var entries []fs.DirEntry
	for {
		more, err := dir.ReadDir(1000)
		entries = append(entries, more...)
		if len(more) == 0 || len(entries) > 2*mostFiles || w.ctx.Err() != nil {
			if err != nil && len(entries) == 0 && !errors.Is(err, io.EOF) {
				w.missed(err, name)
			}
			break
		}
	}
	slices.SortFunc(entries, func(a, b fs.DirEntry) int { return strings.Compare(a.Name(), b.Name()) })
	for _, e := range entries {
		if w.ctx.Err() != nil || w.full {
			t.apart = true
			return t
		}
		w.entry(t, filepath.Join(name, e.Name()), e, depth)
	}
	return t
}

func (w *walker) entry(t *tree, name string, e fs.DirEntry, depth int) {
	info, err := e.Info()
	switch {
	case errors.Is(err, fs.ErrNotExist):
	case err != nil:
		w.missed(err, name)
	case leadsAway(info):
		w.part.miss(ReasonLink, "", name)
	case info.IsDir():
		if why, ok := w.disks.at[name]; ok || cloudOnly(info) {
			if !ok {
				why = ReasonCloud
			}
			w.part.miss(why, "", name)
			t.apart = true
			return
		}
		if isApp(name) {
			t.items = append(t.items, w.take(&item{file: name, info: info, app: true}, depth))
			t.files++
			return
		}
		t.folders = append(t.folders, w.folder(name, info, depth+1))
	case !normalFile(info):
		w.part.miss(ReasonSpecial, "", name)
	default:
		t.files++
		t.bytes += info.Size()
		w.seen++
		switch {
		case w.seen > mostFiles:
			w.full = true
			w.part.miss(ReasonMany, "There are more than "+number(mostFiles)+" files. Oopsdex left out the rest. To look at it, choose a smaller folder.", name)
			t.apart = true
		case cloudOnly(info):
			t.apart = true
			if w.wants == nil || startsByName(name) {
				w.part.miss(ReasonCloud, "", name)
			}
		case info.Size() == 0: // there is nothing in it
		case w.wants == nil || w.wants(name):
			t.items = append(t.items, w.take(&item{file: name, info: info}, depth))
		}
	}
}

func (w *walker) take(it *item, depth int) *item {
	w.all = append(w.all, it)
	w.depth[it] = depth
	w.count.Add(1)
	return it
}

func (w *walker) missed(err error, name string) {
	why := ReasonUnreadable
	if errors.Is(err, fs.ErrPermission) {
		why = ReasonPermission
	}
	w.part.miss(why, "", name)
}

// limit leaves out files if there are too many. It keeps the ones that aren't deep in other folders, and of
// these the newest.
func (w *walker) limit(most int) {
	if len(w.all) <= most {
		return
	}
	list := slices.Clone(w.all)
	slices.SortStableFunc(list, func(a, b *item) int {
		return cmp.Or(cmp.Compare(w.depth[a], w.depth[b]), b.info.ModTime().Compare(a.info.ModTime()))
	})
	for _, it := range list[most:] {
		it.left = true
		w.part.miss(ReasonMany, "", it.file)
	}
	w.all = slices.DeleteFunc(w.all, func(it *item) bool { return it.left })
}

// isApp says whether a folder is a macOS app, like in Examine.
func isApp(folder string) bool {
	if !strings.EqualFold(filepath.Ext(folder), ".app") {
		return false
	}
	info, err := os.Lstat(filepath.Join(folder, "Contents", "MacOS"))
	return err == nil && info.IsDir()
}

// openable are more names of files that a computer opens with something that can run what is in it.
var openable = strings.Fields("zip rar 7z gz tgz xz txz bz2 tbz tar zst cab dll sys ocx doc dot xls xlt xla ppt pot docm dotm xlsm xltm xlam xlsb pptm potm ppam ppsm one")

// startsByName says whether the name alone is enough to look at a file.
func startsByName(file string) bool {
	last := ending(filepath.Base(file))
	return scriptEndings[last] != "" || slices.Contains(programEndings, last) || slices.Contains(openable, last)
}

// canStart says whether a quick scan looks at a file: a program, a script, an archive or a document of
// Office. Its name says it, or its content.
func (w *walker) canStart(file string) bool {
	if startsByName(file) {
		return true
	}
	f, err := w.open(file)
	if err != nil {
		return true // the scan says later why nobody can read it
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil || !normalFile(info) {
		return false
	}
	c := readContents(f, info.Size(), filepath.Base(file))
	return c.kind != KindOther && c.of != "PDF"
}
