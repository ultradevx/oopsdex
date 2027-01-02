package guard

import (
	"context"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
)

// "Nobody looked" and "nothing found" must never be the same.
func TestScanWithoutAFile(t *testing.T) {
	s, o := scanExample(t)
	none := func(context.Context, questions) {}
	root := folderExample(t, map[string]string{"empty/": "", "only/empty.exe": "", "downloads/paper.pdf": "%PDF-1.7", "downloads/empty.exe": "", "desktop/": ""})
	r, err := s.place(context.Background(), filepath.Join(root, "empty"), o)
	if err != nil || r.Result() != NothingToScan || r.Parts[0].Text() != "0 files" || r.About() != "There was nothing to look at." {
		t.Errorf("an empty folder: %v %s, %s, %s", err, r.Result(), r.Parts[0].Text(), r.About())
	}
	r, _ = s.place(context.Background(), filepath.Join(root, "only"), o)
	if r.Result() != NothingToScan || r.Parts[0].Text() != "0 files, 1 empty" || strings.Contains(r.About(), "knows no malware") {
		t.Errorf("only an empty file: %s, %s, %s", r.Result(), r.Parts[0].Text(), r.About())
	}
	s.many = none
	s.folders = func() (string, string) { return filepath.Join(root, "downloads"), filepath.Join(root, "desktop") }
	r = s.quick(context.Background(), o)
	if r.Result() != NothingToScan || r.Parts[2].Text() != "0 files, 2 other files left out" || strings.Contains(r.About(), "knows no malware") || strings.HasPrefix(r.About(), " looked") {
		t.Errorf("a quick scan with nothing: %s, %q, %s", r.Result(), r.Parts[2].Text(), r.About())
	}
	for _, p := range r.Parts {
		if strings.Contains(p.Text(), "nothing found") {
			t.Errorf("%s: %s", p.ID, p.Text())
		}
	}
}

func TestPartText(t *testing.T) {
	for want, p := range map[string]Part{
		"1 file, nobody looked at it":                                      {ID: PartChosen, Total: 1, Missed: []Missed{{Reason: ReasonSpecial, Count: 1}}},
		"14 programs, nothing found, 2 without a file":                     {ID: PartStarts, Total: 14, Scanned: 12, Missed: []Missed{{Reason: ReasonNoFile, Count: 1}, {Reason: ReasonKept, Count: 1}}},
		"1 program, 1 without a file":                                      {ID: PartStarts, Total: 1, Missed: []Missed{{Reason: ReasonNoFile, Count: 1}}},
		"2 files, 1 not scanned, 1 folder not scanned":                     {ID: PartChosen, Total: 2, Scanned: 1, Missed: []Missed{{Reason: ReasonPermission, Count: 2, Folders: 1}}},
		"3 files, 1 with malware, 1 with a warning, 1 only partly scanned": {ID: PartChosen, Total: 3, Scanned: 2, Malware: 1, Mild: 1, Missed: []Missed{{Reason: ReasonPartly, Count: 1}}},
	} {
		p.Ready = true
		if got := p.Text(); got != want {
			t.Errorf("got %q, want %q", got, want)
		}
	}
}

// fakeEntry is only a name in a folder.
type fakeEntry struct {
	fs.DirEntry
	name string
}

func (f fakeEntry) Name() string { return f.name }

func TestReadEntries(t *testing.T) {
	info, err := os.ReadDir(folderExample(t, map[string]string{"x": "x"}))
	if err != nil {
		t.Fatal(err)
	}
	give := func(pages int, end error) func(int) ([]fs.DirEntry, error) {
		return func(int) ([]fs.DirEntry, error) {
			if pages--; pages < 0 {
				return nil, end
			}
			return []fs.DirEntry{fakeEntry{info[0], "a"}, fakeEntry{info[0], "b"}}, nil
		}
	}
	broken := errors.New("a broken disk")
	for what, tt := range map[string]struct {
		pages int
		end   error
		want  error
		count int
	}{
		"to the end":          {3, io.EOF, nil, 6},
		"a broken disk":       {3, broken, broken, 6},
		"far too many":        {30, io.EOF, errMany, 12},
		"as many as it can":   {5, io.EOF, nil, 10},
		"broken at the start": {0, broken, broken, 0},
		"an empty folder":     {0, io.EOF, nil, 0},
	} {
		if out, err := readEntries(give(tt.pages, tt.end), 10); err != tt.want || len(out) != tt.count {
			t.Errorf("%s: %d entries, %v", what, len(out), err)
		}
	}
}

// Nobody may ask about a folder as a whole if Oopsdex doesn't know everything in it.
func TestScanTooManyInOneFolder(t *testing.T) {
	was := mostEntries
	t.Cleanup(func() { mostEntries = was })
	mostEntries = 3
	s, o := scanExample(t)
	root := folderExample(t, map[string]string{"many/a": "x", "many/b": "x", "many/c": "x", "many/d": "x", "z": "x"})
	var trees []*tree
	many := s.many
	s.many = func(ctx context.Context, q questions) { trees = q.trees; many(ctx, q) }
	r, err := s.place(context.Background(), root, o)
	if err != nil || r.Result() != NotScanned || !slices.Equal(missedIn(root, r.Parts[0]), []string{"too many: many"}) || r.OpenFolders() != 1 {
		t.Errorf("%v %+v", err, r)
	}
	if len(trees) != 1 || !trees[0].folders[0].apart {
		t.Errorf("%+v", trees)
	}
}

func TestFollow(t *testing.T) {
	root := folderExample(t, map[string]string{"real/deep/a.exe": "x", "net/b.exe": "x"})
	in := func(name string) string { return filepath.Join(root, name) }
	for name, target := range map[string]string{
		"link": in("real"), "relative": "real/deep", "real/up": "../real/deep/a.exe", "far": in("net/b.exe"), "far-folder": in("net"), "twice": "far", "round": "round2", "round2": "round", "dead": "nothing",
	} {
		if err := os.Symlink(filepath.FromSlash(target), in(name)); err != nil {
			t.Skip(err)
		}
	}
	d := disks{at: map[string]Reason{in("net"): ReasonNetwork}}
	for name, want := range map[string]string{
		"real/deep/a.exe": "real/deep/a.exe", "link/deep/a.exe": "real/deep/a.exe", "relative/a.exe": "real/deep/a.exe", "link/up": "real/deep/a.exe", "relative/../../net/../real": "network", "relative/../../real": "real",
		"far": "network", "far-folder/b.exe": "network", "twice": "network", "net": "network", "net/b.exe": "network", "round": "error", "dead": "error", "nope": "error",
	} {
		got, err := d.follow(root + string(filepath.Separator) + filepath.FromSlash(name))
		var why reasonError
		switch {
		case errors.As(err, &why):
			got = string(why)
		case err != nil:
			got = "error"
		default:
			got, _ = filepath.Rel(root, got)
		}
		if filepath.ToSlash(got) != want {
			t.Errorf("%s: %q, want %q (%v)", name, got, want, err)
		}
	}
}

// A link can lead to another computer. Already a look at that would send something.
func TestScanLinkToNetwork(t *testing.T) {
	s, o := scanExample(t)
	root := folderExample(t, map[string]string{"net/a.exe": "malware", "here/b.exe": "x"})
	in := func(name string) string { return filepath.Join(root, name) }
	for name, target := range map[string]string{"tool": "net/a.exe", "downloads": "net"} {
		if err := os.Symlink(in(target), in(name)); err != nil {
			t.Skip(err)
		}
	}
	s.disks = func() disks { return disks{at: map[string]Reason{in("net"): ReasonNetwork}} }
	s.starts = func() ([]Start, []string) {
		return []Start{{Name: "a", Command: in("tool"), Program: in("tool"), From: "here"}}, nil
	}
	s.running = func() ([]process, []string) { return []process{{pid: 1, file: in("tool")}}, nil }
	s.folders = func() (string, string) { return in("downloads"), in("here") }
	r := s.quick(context.Background(), o)
	for i := range 3 {
		if p := r.Parts[i]; len(p.Missed) != 1 || p.Missed[0].Reason != ReasonNetwork {
			t.Errorf("%s: %+v", p.ID, p.Missed)
		}
	}
	for _, name := range []string{"tool", "downloads"} {
		if r, err := s.place(context.Background(), in(name), o); err != nil || r.Result() != NotScanned || r.Scanned() != 0 {
			t.Errorf("%s: %v %+v", name, err, r)
		}
	}
	if r, err := s.place(context.Background(), in("net"), o); err != nil || r.Result() != Malware { // they chose it themselves
		t.Errorf("the folder in the network: %v %+v", err, r)
	}
}

func TestCommandFiles(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the paths are from Linux")
	}
	t.Setenv("HOME", "/home/sara")
	for command, want := range map[string][]string{
		"/opt/a --quiet":                           {"/opt/a"},
		"/bin/sh /home/sara/.cache/x":              {"/bin/sh", "/home/sara/.cache/x"},
		"/bin/sh -c '/home/sara/y --now; /opt/z&'": {"/bin/sh", "/home/sara/y", "/opt/z"},
		"/usr/bin/env LD_PRELOAD=/tmp/a.so /opt/b": {"/usr/bin/env", "/tmp/a.so", "/opt/b"},
		"/bin/sh ~/run $HOME/two":                  {"/bin/sh", "/home/sara/run", "/home/sara/two"},
		`/bin/bash -c "exec '/opt/my app/c'"`:      {"/bin/bash", "/opt/my app/c"},
	} {
		s := Start{Command: command, Program: words(command)[0]}
		got := commandFiles(s)
		for _, file := range want { // there can be more, because a word that is no file does no harm
			if !slices.Contains(got, file) {
				t.Errorf("%s: %q isn't in %q", command, file, got)
			}
		}
	}
}

// Everything in a command that is a file on this computer is on the list. The other words are nothing.
func TestScanStartFiles(t *testing.T) {
	s, o := scanExample(t)
	root := folderExample(t, map[string]string{"run": linuxExample, "hidden": "malware", "net/x": "x", "data/quarantine/": ""})
	in := func(name string) string { return filepath.Join(root, name) }
	s.disks = func() disks { return disks{at: map[string]Reason{in("net"): ReasonNetwork}} }
	s.kept = func(string) []string { return []string{in("moved")} }
	o.Data = in("data")
	s.starts = func() ([]Start, []string) {
		return []Start{
			{Name: "a", Command: in("run") + " " + in("hidden") + " " + in("no such word"), Program: in("run"), From: "a"},
			{Name: "b", Command: in("run") + " " + in("net/x") + " " + in("net"), Program: in("run"), From: "b"},
			{Name: "c", Command: in("moved"), Program: in("moved"), From: "c"},
			{Name: "d", Command: in("moved"), Program: in("moved"), From: `HKLM\Winlogon\Shell`, Way: WayLogin, Normal: true, Usual: "explorer.exe"},
		}, nil
	}
	r := s.quick(context.Background(), o)
	if got := missedIn(root, r.Parts[0]); !slices.Equal(got, []string{"in the quarantine: moved", "in the quarantine: moved", "network: net/x"}) {
		t.Errorf("left out %q", got)
	}
	for _, m := range r.Parts[0].Missed { // nobody may remove the entry that Windows needs
		if m.Reason == ReasonKept && strings.Contains(m.Text, "Winlogon") == strings.Contains(m.Text, "Remove that entry") {
			t.Errorf("got %q", m.Text)
		}
	}
	if f := r.Findings[0]; r.Result() != Malware || f.Name() != "hidden" {
		t.Errorf("%+v", r)
	}
}

func TestScanFolders(t *testing.T) {
	root := folderExample(t, map[string]string{"home/a.sh": "echo a", "home/deep/b.sh": "echo b", "downloads/c.sh": "echo c"})
	in := func(name string) string { return filepath.Join(root, name) }
	t.Setenv("HOME", in("home"))
	t.Setenv("USERPROFILE", in("home"))
	if err := os.Symlink(in("nothing"), in("dead")); err != nil {
		t.Skip(err)
	}
	for _, tt := range []struct {
		what, downloads, desktop string
		want                     []string // the texts of both parts
		result                   Result
	}{
		{"the home folder", in("home"), in("downloads"), []string{"1 file, nothing found", "1 file, nothing found"}, NothingFound},
		{"the same folder twice", in("downloads"), in("downloads"), []string{"1 file, nothing found", "1 file, nothing found"}, NothingFound},
		{"nobody needed it until now", in("downloads"), in("new"), []string{"1 file, nothing found", "0 files"}, NothingFound},
		{"the computer doesn't know it", in("downloads"), "", []string{"1 file, nothing found", "0 files, 1 folder not scanned"}, NotScanned},
		{"a link to nothing", in("dead"), in("downloads"), []string{"0 files, 1 folder not scanned", "1 file, nothing found"}, NotScanned},
		{"a disk that isn't there", in("usb/downloads"), in("downloads"), []string{"0 files, 1 folder not scanned", "1 file, nothing found"}, NotScanned},
	} {
		s, o := scanExample(t)
		s.folders = func() (string, string) { return tt.downloads, tt.desktop }
		r := s.quick(context.Background(), o)
		if got := []string{r.Parts[2].Text(), r.Parts[3].Text()}; !slices.Equal(got, tt.want) || r.Result() != tt.result {
			t.Errorf("%s: %q, %s", tt.what, got, r.Result())
		}
	}
}

func TestPlaceError(t *testing.T) {
	err := placeError("/a", &fs.PathError{Op: "open", Path: "/a", Err: fs.ErrPermission})
	if !errors.Is(err, fs.ErrPermission) || !strings.Contains(err.Error(), "administrator account") {
		t.Error(err)
	}
	if err := placeError("/a", fs.ErrNotExist); !errors.Is(err, fs.ErrNotExist) {
		t.Error(err)
	}
}

func TestFilesIn(t *testing.T) {
	root := folderExample(t, map[string]string{"a [b]/x.desktop": "", "a [b]/y.txt": ""})
	if got := filesIn(filepath.Join(root, "a [b]"), ".desktop", nil); len(got) != 1 || filepath.Base(got[0]) != "x.desktop" {
		t.Errorf("%q", got)
	}
}
