package remove

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/ultradevx/oopsdex/internal/guard"
)

// computer has the folders of one user, with everything that Oopsdex makes.
type computer struct {
	t                  *testing.T
	home, config, data string
	web                []string
	startup            *entry
	trashed            []string
	noTrash            error
	did                []string
}

type entry struct{ on bool }

func (e *entry) On() bool          { return e.on }
func (e *entry) Set(on bool) error { e.on = on; return nil }

func newComputer(t *testing.T) *computer {
	t.Helper()
	was := sweepPause
	sweepPause = 0
	t.Cleanup(func() { sweepPause = was })
	home, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	c := &computer{t: t, home: home, config: filepath.Join(home, "settings", "oopsdex"), data: filepath.Join(home, "data", "oopsdex"), startup: &entry{on: true}}
	c.web = []string{filepath.Join(home, "cache", "Window"), filepath.Join(home, "gone")}
	c.write(filepath.Join(c.config, "app.json"), "{}")
	c.write(filepath.Join(c.config, "guard.json"), "{}")
	c.write(filepath.Join(c.web[0], "deep", "page"), "x")
	c.write(filepath.Join(c.data, "history-12.part"), "x")
	if err := guard.OpenHistory(c.data).Add(guard.Record{What: guard.WhatKnown, File: "x"}); err != nil {
		t.Fatal(err)
	}
	return c
}

func (c *computer) write(file, text string) {
	c.t.Helper()
	if err := os.MkdirAll(filepath.Dir(file), 0o700); err != nil {
		c.t.Fatal(err)
	}
	if err := os.WriteFile(file, []byte(text), 0o600); err != nil {
		c.t.Fatal(err)
	}
}

// keep puts a file into the quarantine.
func (c *computer) keep(name string) (file string) {
	c.t.Helper()
	file = filepath.Join(c.home, "Downloads", name)
	c.write(file, "content of "+name)
	c.t.Setenv("PATH", "") // no antivirus program looks at it
	p, err := guard.Examine(context.Background(), file, nil)
	if err != nil {
		c.t.Fatal(err)
	}
	q, err := guard.OpenQuarantine(c.data)
	if err != nil {
		c.t.Fatal(err)
	}
	if _, err := q.Move(context.Background(), p); err != nil {
		c.t.Fatal(err)
	}
	if exists(file) {
		c.t.Fatal("the file is still there")
	}
	return file
}

func (c *computer) remover(p Program) *Remover {
	return New(Options{Config: c.config, Data: c.data, Web: c.web, Program: p, Startup: c.startup,
		Stop: func() { c.did = append(c.did, "stop") },
		Trash: func(place string) error {
			c.trashed = append(c.trashed, place)
			return c.noTrash
		}})
}

// all are the files and folders of the user, without the ones that newComputer needs.
func (c *computer) all() (out []string) {
	filepath.WalkDir(c.home, func(file string, _ os.DirEntry, err error) error {
		name, _ := filepath.Rel(c.home, file)
		if name = filepath.ToSlash(name); err == nil && !slices.Contains([]string{".", "settings", "data", "cache", "Downloads"}, name) {
			out = append(out, name)
		}
		return nil
	})
	return out
}

func (c *computer) has(want ...string) {
	c.t.Helper()
	if got := c.all(); !slices.Equal(got, want) {
		c.t.Errorf("these files are there: %q, want %q", got, want)
	}
}

func TestRemoveEverything(t *testing.T) {
	c := newComputer(t)
	file := c.keep("setup.exe")
	r := c.remover(Program{Kind: AppImage, Place: "/opt/Oopsdex.AppImage"})
	if v := r.View(); v.Files != 1 || v.Unknown || v.Done != nil || v.Kind != AppImage {
		t.Errorf("before: %+v", v)
	}
	r.Sweep() // nobody removed it, so this does nothing
	if !exists(filepath.Join(c.web[0], "deep", "page")) || r.Done() {
		t.Fatal("it removes without a click")
	}
	got := r.Do(context.Background(), Choice{Files: Delete, Settings: true, Known: true})
	if got.Stuck+got.Left != 0 || got.Settings || got.Known || got.Program != "" || got.Command != "" || len(got.Problems) > 0 {
		t.Errorf("got %+v", got)
	}
	if !r.Done() || c.startup.on || !slices.Equal(c.did, []string{"stop"}) || !slices.Equal(c.trashed, []string{"/opt/Oopsdex.AppImage"}) {
		t.Errorf("done %v, starts %v, did %q, trash %q", r.Done(), c.startup.on, c.did, c.trashed)
	}
	// The window is still open, and writes something.
	c.write(filepath.Join(c.config, "app.json"), "{}")
	c.startup.on = true
	r.Sweep()
	c.has()
	if exists(file) || c.startup.on {
		t.Errorf("the file is back: %v, it starts: %v", exists(file), c.startup.on)
	}
	if r.Do(context.Background(), Choice{Files: Delete}); len(c.trashed) != 1 {
		t.Error("a second click does it again")
	}
}

func TestBringBack(t *testing.T) {
	c := newComputer(t)
	file := c.keep("setup.exe")
	c.remover(Program{}).Do(context.Background(), Choice{Files: Back, Settings: true, Known: true})
	if data, err := os.ReadFile(file); err != nil || string(data) != "content of setup.exe" {
		t.Errorf("got %q and %v", data, err)
	}
}

func TestSomethingStays(t *testing.T) {
	c := newComputer(t)
	c.keep("setup.exe")
	r := c.remover(Program{Kind: Package, Command: "sudo apt remove oopsdex-app"})
	got := r.Do(context.Background(), Choice{Files: Keep})
	r.Sweep()
	if got.Left != 1 || got.Folder != c.data || !got.Settings || !got.Known || got.Command == "" || r.Command() != got.Command || r.Place() != "" {
		t.Errorf("got %+v", got)
	}
	if n, err := Count(c.data); n != 1 || err != nil {
		t.Errorf("%d files are in the quarantine: %v", n, err)
	}
	for _, name := range []string{filepath.Join(c.config, "app.json"), filepath.Join(c.config, "guard.json"), filepath.Join(c.data, "history.jsonl")} {
		if !exists(name) {
			t.Errorf("%s is gone", name)
		}
	}
	if text, err := os.ReadFile(filepath.Join(c.data, ReadMe)); err != nil || !strings.Contains(string(text), "1 file is still in its quarantine") {
		t.Errorf("got %q and %v", text, err)
	}
	if exists(c.web[0]) {
		t.Error("the files of the window are still there")
	}
}

// TestRulesStay: an Oopsdex that comes back can still undo what it changed in Windows.
func TestRulesStay(t *testing.T) {
	c := newComputer(t)
	file := filepath.Join(c.config, Control)
	c.write(file, "{}")
	if err := Clear(c.config, c.data, Choice{Files: Keep, Settings: true, Known: true, Rules: 2}, 0); err != nil {
		t.Fatal(err)
	}
	text, err := os.ReadFile(filepath.Join(c.data, ReadMe))
	if err != nil || !strings.Contains(string(text), "2 rules of Oopsdex are still in Windows") || strings.Contains(string(text), "quarantine") {
		t.Errorf("got %q and %v", text, err)
	}
	if !exists(file) || exists(filepath.Join(c.config, "app.json")) {
		t.Error("it forgot what was there before the rules")
	}
	if err := Clear(c.config, c.data, Choice{Files: Keep, Settings: true, Known: true}, 0); err != nil || exists(file) || exists(filepath.Join(c.data, ReadMe)) {
		t.Errorf("the files are still there: %v", err)
	}
}

// If a file can't go where somebody wants, nothing else happens, and nothing gets lost.
func TestStuck(t *testing.T) {
	c := newComputer(t)
	file := c.keep("setup.exe")
	other := c.keep("other.exe")
	c.write(file, "a new one")
	r := c.remover(Program{Kind: AppImage, Place: "/opt/Oopsdex.AppImage"})
	got := r.Do(context.Background(), Choice{Files: Back, Settings: true, Known: true})
	if got.Stuck != 1 || !strings.HasPrefix(got.Why, "There is another file with this name") || r.Done() || len(c.trashed) != 0 || !c.startup.on {
		t.Errorf("got %+v, trash %q", got, c.trashed)
	}
	if data, _ := os.ReadFile(file); string(data) != "a new one" || !exists(other) || !exists(filepath.Join(c.config, "app.json")) {
		t.Errorf("the other file has %q", data)
	}
	if got = r.Do(context.Background(), Choice{Files: Keep, Settings: true, Known: true}); got.Left != 1 || !r.Done() {
		t.Errorf("got %+v", got)
	}
	r.Sweep()
	if n, _ := Count(c.data); n != 1 {
		t.Errorf("%d files are in the quarantine", n)
	}
}

func TestDamaged(t *testing.T) {
	for _, test := range []struct {
		files Files
		stuck int
	}{{Back, 1}, {Delete, 0}} {
		c := newComputer(t)
		c.write(filepath.Join(c.data, "quarantine", "0badc0de.kept"), "nobody can read this")
		if n, err := Count(c.data); n != 1 || err != nil {
			t.Errorf("%d files, %v", n, err)
		}
		if got := c.remover(Program{}).Do(context.Background(), Choice{Files: test.files}); got.Stuck != test.stuck {
			t.Errorf("%s: %+v", test.files, got)
		}
	}
}

// Files that Oopsdex doesn't know stay, together with their folder.
func TestUnknownFiles(t *testing.T) {
	c := newComputer(t)
	c.write(filepath.Join(c.data, "mine.txt"), "x")
	c.write(filepath.Join(c.config, "mine.txt"), "x")
	r := c.remover(Program{})
	r.Do(context.Background(), Choice{Files: Delete, Settings: true, Known: true})
	r.Sweep()
	c.has("data/oopsdex", "data/oopsdex/lock", "data/oopsdex/mine.txt", "settings/oopsdex", "settings/oopsdex/mine.txt")
}

func TestTrashFails(t *testing.T) {
	c := newComputer(t)
	c.noTrash = errors.New("no trash")
	r := c.remover(Program{Kind: App, Place: "/Applications/Oopsdex.app"})
	if got := r.Do(context.Background(), Choice{Files: Delete}); got.Program != "/Applications/Oopsdex.app" || r.Place() != got.Program {
		t.Errorf("got %+v", got)
	}
}

// On a Mac, "Oopsdex" and "oopsdex" are the same folder.
func TestSweepNeverTakesTheQuarantine(t *testing.T) {
	c := newComputer(t)
	c.keep("setup.exe")
	Sweep(c.config, c.data, []string{c.data, c.config}, Choice{Files: Keep})
	if n, _ := Count(c.data); n != 1 || !exists(filepath.Join(c.config, "app.json")) {
		t.Errorf("%d files are in the quarantine", n)
	}
}

func TestFind(t *testing.T) {
	there := func(names ...string) func(string) bool {
		return func(name string) bool { return slices.Contains(names, name) }
	}
	for _, test := range []struct {
		system, program, image string
		files, programs        []string
		want                   Program
	}{
		{"linux", "/usr/bin/oopsdex-app", "", []string{"/var/lib/dpkg/info/oopsdex-app.list"}, []string{"dnf"}, Program{Package, "/usr/bin/oopsdex-app", "sudo apt remove oopsdex-app"}},
		{"linux", "/usr/bin/oopsdex-app", "", nil, []string{"dnf"}, Program{Package, "/usr/bin/oopsdex-app", "sudo dnf remove oopsdex-app"}},
		{"linux", "/usr/bin/oopsdex-app", "", nil, []string{"zypper"}, Program{Package, "/usr/bin/oopsdex-app", "sudo zypper remove oopsdex-app"}},
		{"linux", "/usr/bin/oopsdex-app", "", nil, nil, Program{Package, "/usr/bin/oopsdex-app", "sudo rpm -e oopsdex-app"}},
		{"linux", "/usr/bin/oopsdex-app", "", []string{"/run/ostree-booted"}, []string{"dnf"}, Program{Package, "/usr/bin/oopsdex-app", "rpm-ostree uninstall oopsdex-app"}},
		{"linux", "/home/sara/Oopsdex.AppImage", "/home/sara/Oopsdex.AppImage", nil, nil, Program{Kind: AppImage, Place: "/home/sara/Oopsdex.AppImage"}},
		{"linux", "/home/sara/oopsdex-app", "/home/sara/Other.AppImage", nil, nil, Program{Kind: File, Place: "/home/sara/oopsdex-app"}},
		{"darwin", "/Applications/Oopsdex.app/Contents/MacOS/Oopsdex", "", nil, nil, Program{Kind: App, Place: "/Applications/Oopsdex.app"}},
		{"darwin", "/Volumes/Oopsdex/Oopsdex.app/Contents/MacOS/Oopsdex", "", nil, nil, Program{Kind: File, Place: "/Volumes/Oopsdex/Oopsdex.app/Contents/MacOS/Oopsdex"}},
		{"darwin", "/private/var/folders/x/AppTranslocation/y/d/Oopsdex.app/Contents/MacOS/Oopsdex", "", nil, nil, Program{Kind: File, Place: "/private/var/folders/x/AppTranslocation/y/d/Oopsdex.app/Contents/MacOS/Oopsdex"}},
	} {
		if runtime.GOOS == "windows" {
			break // these paths only have a meaning on the other systems
		}
		if got := find(test.system, test.program, test.image, there(test.files...), there(test.programs...)); got != test.want {
			t.Errorf("%s %s: got %+v, want %+v", test.system, test.program, got, test.want)
		}
	}
	folder := t.TempDir()
	program := filepath.Join(folder, "Oopsdex.exe")
	for _, want := range []Kind{File, Installer} {
		if got := Find("windows", program); got.Kind != want {
			t.Errorf("got %s, want %s", got.Kind, want)
		}
		os.WriteFile(filepath.Join(folder, Uninstaller), nil, 0o600)
	}
}

func TestStartNeedsAnInstaller(t *testing.T) {
	if err := newComputer(t).remover(Program{Kind: App, Place: "/Applications/Oopsdex.app"}).Start(); err == nil {
		t.Error("it starts something")
	}
}

func TestPath(t *testing.T) {
	const bin = `C:\Users\Sara Lee\AppData\Local\Programs\Oopsdex\bin`
	for _, was := range []string{"", `C:\a`, `C:\a;`, `%USERPROFILE%\go\bin;;C:\Oopsdex\bin`, strings.Repeat(`C:\long;`, 500)} {
		on := WithFolder(was, bin)
		if !strings.HasSuffix(on, bin) || !strings.HasPrefix(on, was) || WithFolder(on, bin) != on {
			t.Errorf("%q becomes %q", was, on)
		}
		if back := WithoutFolder(on, bin); back != was {
			t.Errorf("%q comes back as %q", was, back)
		}
	}
	if got := WithoutFolder(`C:\a;"`+strings.ToUpper(bin)+`\";C:\b`, bin); got != `C:\a;C:\b` {
		t.Errorf("got %q", got)
	}
}

func TestTrash(t *testing.T) {
	folder := t.TempDir()
	data, files := filepath.Join(folder, "share"), filepath.Join(folder, "share", "Trash", "files")
	image := filepath.Join(folder, "Oopsdex 1%.AppImage")
	for n, want := range []string{"Oopsdex 1%.AppImage", "Oopsdex 1%.2.AppImage"} {
		os.WriteFile(image, []byte{byte(n)}, 0o700)
		if err := Trash(data, image); err != nil {
			t.Fatal(err)
		}
		if got, err := os.ReadFile(filepath.Join(files, want)); err != nil || len(got) != 1 || got[0] != byte(n) || exists(image) {
			t.Errorf("%s: %v and %v", want, got, err)
		}
		note, err := os.ReadFile(filepath.Join(data, "Trash", "info", want+".trashinfo"))
		if err != nil || !strings.HasPrefix(string(note), "[Trash Info]\nPath=") || !strings.Contains(string(note), "Oopsdex%201%25.AppImage\nDeletionDate=") {
			t.Errorf("got %q and %v", note, err)
		}
	}
	for _, bad := range []string{image, folder} { // it isn't there, and it isn't a file
		if err := Trash(data, bad); err == nil || !exists(folder) {
			t.Errorf("%s: %v", bad, err)
		}
	}
}

func TestWebIsOnlyOfOopsdex(t *testing.T) {
	for _, system := range []string{"darwin", "linux", "windows"} {
		for _, place := range Web(system, "/home/sara", "/home/sara/.config", "/home/sara/.cache") {
			if !strings.Contains(strings.ToLower(filepath.Base(place)), "oopsdex") {
				t.Errorf("%s: %s", system, place)
			}
		}
	}
}
