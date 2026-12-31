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
	"time"
)

const (
	// mostFiles is how many files a scan takes from one folder. A list with more needs too much memory.
	mostFiles = 200_000
	// mostQuick is how many programs and archives a quick scan takes from the downloads or from the desktop.
	mostQuick = 5000
	// headLimit is how long a disk may need to give the start of a file.
	headLimit = 10 * time.Second
)

// mostEntries is how many files and folders a scan reads directly in one folder.
var mostEntries = 2 * mostFiles

// item is one file that a scan looks at. A macOS app is a folder, but it counts as one file.
type item struct {
	file    string
	named   string      // as somebody named it, if they chose this file. Otherwise ""
	info    fs.FileInfo // as it was when the scan found it
	held    *os.File    // for a program that runs, but whose file isn't at its place any more. Otherwise nil
	app     bool
	deleted bool  // only with held
	in      []int // the parts of the scan that have it
	left    bool  // the antivirus program doesn't have to look at it here
	done    bool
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

// follow gives the real place of a path, like filepath.EvalSymlinks. But it goes from link to link, and asks before each
// step whether the next place is on another computer: already a look there would send something. Then it gives a
// reasonError.
func (d disks) follow(name string) (string, error) {
	const mostLinks = 40
	if why := d.of(name); why != "" {
		return "", reasonError(why)
	}
	top := filepath.VolumeName(name)
	at, rest := top+string(filepath.Separator), pathParts(name[len(top):])
	for links := 0; len(rest) > 0; {
		part := rest[0]
		if rest = rest[1:]; part == "." {
			continue
		} else if part == ".." {
			at = filepath.Dir(at)
			continue
		}
		next := filepath.Join(at, part)
		if why := d.of(next); why != "" {
			return "", reasonError(why)
		}
		info, err := os.Lstat(next)
		if err != nil {
			return "", err
		}
		target := ""
		if leadsAway(info) {
			target, err = os.Readlink(next)
		}
		switch {
		case err != nil && info.Mode()&fs.ModeSymlink != 0:
			return "", err
		case err != nil, target == "", strings.HasPrefix(target, `\\?\Volume{`): // a disk that Windows shows in a folder
			at = next
			continue
		}
		if links++; links > mostLinks {
			return "", errors.New(name + " is a link that leads to itself")
		}
		if top := filepath.VolumeName(target); top != "" || os.IsPathSeparator(target[0]) {
			if top == "" {
				top = filepath.VolumeName(at)
			} else {
				target = target[len(top):]
			}
			if at = top + string(filepath.Separator); d.of(at) != "" {
				return "", reasonError(d.of(at))
			}
		}
		rest = append(pathParts(target), rest...)
	}
	return realFile(at) // on Windows, this also gives the right names for short ones
}

func pathParts(path string) []string {
	return strings.FieldsFunc(path, func(r rune) bool { return r < 0x80 && os.IsPathSeparator(uint8(r)) })
}

// walker looks for the files in a folder. It never leaves it: it follows no link, and goes to no other computer.
type walker struct {
	ctx   context.Context
	disks disks
	open  func(file string) (*os.File, error)
	wants func(file string) bool // nil = every file
	flat  bool                   // only what is directly in the folder
	part  Part                   // only for what it left out
	all   []*item
	depth map[*item]int
	seen  int
	count atomic.Int64 // how many files it takes. Another goroutine shows it
	full  bool
}

// entry is something in a folder, with what the disk says about it.
type entry struct {
	name string
	info fs.FileInfo
	err  error
}

var errMany = errors.New("too many files in one folder")

// readEntries reads until the end of a folder. After an error, it also gives what it has until there.
func readEntries(read func(n int) ([]fs.DirEntry, error), most int) (out []entry, err error) {
	for {
		more, err := read(1000)
		for _, e := range more {
			info, err := e.Info()
			out = append(out, entry{e.Name(), info, err})
		}
		switch {
		case errors.Is(err, io.EOF):
			return out, nil
		case err != nil:
			return out, err
		case len(out) > most:
			return out, errMany
		}
	}
}

// list reads what is directly in a folder. info is what the scan knew about it before.
func (w *walker) list(name string, info fs.FileInfo) ([]entry, error) {
	return patiently(w.ctx, ownLimit, func() ([]entry, error) {
		dir, err := os.Open(name)
		if err != nil {
			return nil, err
		}
		defer dir.Close()
		if now, err := dir.Stat(); err != nil || !os.SameFile(now, info) { // somebody put a link in its place
			return nil, errChanged
		}
		return readEntries(func(n int) ([]fs.DirEntry, error) {
			if err := w.ctx.Err(); err != nil {
				return nil, err
			}
			return dir.ReadDir(n)
		}, mostEntries)
	})
}

// folder reads one folder and everything in it.
func (w *walker) folder(name string, info fs.FileInfo, depth int) *tree {
	t := &tree{folder: name}
	entries, err := w.list(name, info)
	switch {
	case err == nil:
	case errors.Is(err, errMany):
		t.apart = true
		w.part.missFolder(ReasonMany, "There are more than "+number(mostEntries)+" files and folders directly in this folder. Oopsdex left out the rest.", name)
	default:
		t.apart = true
		if w.ctx.Err() == nil {
			why, text := whyMissed(err)
			w.part.missFolder(why, text, name)
		}
	}
	slices.SortFunc(entries, func(a, b entry) int { return strings.Compare(a.name, b.name) })
	for _, e := range entries {
		if w.ctx.Err() != nil || w.full {
			t.apart = true
			return t
		}
		w.entry(t, filepath.Join(name, e.name), e, depth)
	}
	return t
}

func (w *walker) entry(t *tree, name string, e entry, depth int) {
	info := e.info
	switch {
	case errors.Is(e.err, fs.ErrNotExist):
	case e.err != nil:
		why, text := whyMissed(e.err)
		w.part.miss(why, text, name)
		t.apart = true
	case leadsAway(info):
		w.part.miss(ReasonLink, "", name)
	case info.IsDir():
		if why, ok := w.disks.at[name]; ok || cloudOnly(info) {
			if !ok {
				why = ReasonCloud
			}
			w.part.missFolder(why, "", name)
			t.apart = true
			return
		}
		if isApp(name) {
			t.items = append(t.items, w.take(&item{file: name, info: info, app: true}, depth))
			t.files++
			return
		}
		if w.flat {
			t.apart = true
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
			w.part.missFolder(ReasonMany, "There are more than "+number(mostFiles)+" files. Oopsdex left out the rest. To look at it, choose a smaller folder.", t.folder)
			t.apart = true
		case cloudOnly(info):
			t.apart = true
			if w.wants == nil || startsByName(name) {
				w.part.miss(ReasonCloud, "", name)
			} else {
				w.part.miss(ReasonOther, "", name)
			}
		case info.Size() == 0:
			w.part.miss(ReasonEmpty, "", name)
		case w.wants == nil || w.wants(name):
			t.items = append(t.items, w.take(&item{file: name, info: info}, depth))
		default:
			w.part.miss(ReasonOther, "", name)
		}
	}
}

func (w *walker) take(it *item, depth int) *item {
	w.all = append(w.all, it)
	w.depth[it] = depth
	w.count.Add(1)
	return it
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
	starts, err := patiently(w.ctx, headLimit, func() (bool, error) {
		f, err := w.open(file)
		if err != nil {
			return false, err
		}
		defer f.Close()
		info, err := f.Stat()
		if err != nil || !normalFile(info) {
			return false, nil
		}
		c := readContents(f, info.Size(), filepath.Base(file))
		return c.kind != KindOther && c.of != "PDF", nil
	})
	return starts || err != nil // the scan says later why nobody can read it
}
