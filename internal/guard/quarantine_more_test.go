package guard

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
)

// At each moment of a move, a program can put another file in the place, or write to it. Nothing of that gets lost.
func TestMoveLosesNothing(t *testing.T) {
	ctx := context.Background()
	const newer = "a newer text"
	for what, tt := range map[string]struct {
		step string
		act  func(file string)
		want error
		left map[string]string // what is in the folder afterwards. "away" is the name for a moment
	}{
		"another file before the move":    {"copied", func(f string) { os.Remove(f); os.WriteFile(f, []byte(newer), 0o600) }, ErrFileChanged, map[string]string{"a.exe": newer}},
		"another file in the last moment": {"aside", func(f string) { os.WriteFile(f, []byte(newer), 0o600) }, nil, map[string]string{"a.exe": newer}},
		"it gets another text": {"aside", func(f string) {
			away, _ := filepath.Glob(filepath.Dir(f) + "/.oopsdex-*")
			os.WriteFile(away[0], []byte(newer), 0o600)
		}, ErrFileChanged,
			map[string]string{"a.exe": newer}},
		"both": {"aside", func(f string) {
			away, _ := filepath.Glob(filepath.Dir(f) + "/.oopsdex-*")
			os.WriteFile(away[0], []byte(newer), 0o600)
			os.WriteFile(f, []byte("mine"), 0o600)
		}, ErrFileChanged, map[string]string{"a.exe": "mine", "away": newer}},
		"it is gone already": {"copied", func(f string) { os.Remove(f) }, nil, map[string]string{}},
	} {
		q, p, root := quarantineExample(t, "a.exe", "malware")
		q.step = func(name string) {
			if name == tt.step {
				tt.act(p.File)
			}
		}
		_, err := q.Move(ctx, p)
		if !errors.Is(err, tt.want) || (err == nil) != (tt.want == nil) {
			t.Errorf("%s: %v, want %v", what, err, tt.want)
		}
		got := map[string]string{}
		for name, data := range everything(t, filepath.Join(root, "downloads")) {
			if strings.HasSuffix(name, ".away") {
				if name = "away"; !strings.Contains(err.Error(), "It has another name now") {
					t.Errorf("%s: nobody finds it: %v", what, err)
				}
			}
			got[name] = data
		}
		if len(got) != len(tt.left) || !slices.Equal(sortedPairs(got), sortedPairs(tt.left)) {
			t.Errorf("%s: %q, want %q", what, got, tt.left)
		}
		if list, _, _ := q.List(); len(list) == 1 != (tt.want == nil) {
			t.Errorf("%s: in the quarantine: %v", what, list)
		}
	}
}

func sortedPairs(m map[string]string) (out []string) {
	for k, v := range m {
		out = append(out, k+"="+v)
	}
	slices.Sort(out)
	return out
}

func TestMoveWhileWritten(t *testing.T) {
	ctx := context.Background()
	q, p, root := quarantineExample(t, "a.log", "one line\n")
	f, err := os.OpenFile(p.File, os.O_APPEND|os.O_WRONLY, 0)
	if err != nil {
		t.Fatal(err)
	}
	if isWritten(p.File) { // some disks can't say it
		if _, err := q.Move(ctx, p); !errors.Is(err, ErrFileWritten) {
			t.Errorf("a program writes to it: %v", err)
		}
	} else if runtime.GOOS == "windows" {
		t.Error("Windows always knows it")
	}
	f.Close()              // Windows wouldn't even let anybody rename it, so the third look would never come
	for times := range 3 { // it begins to write at each of these moments
		calls := 0
		q.written = func(context.Context, string) bool { calls++; return calls > times }
		if _, err := q.Move(ctx, p); !errors.Is(err, ErrFileWritten) {
			t.Errorf("at look %d: %v", times, err)
		}
		if got := everything(t, root); len(got) != 1 || got["downloads/a.log"] != "one line\n" {
			t.Errorf("at look %d: %q", times, got)
		}
	}
}

func TestMoveSaysWhatIsLeft(t *testing.T) {
	q, p, _ := quarantineExample(t, "a.exe", "malware")
	if err := os.Link(p.File, p.File+"2"); err != nil {
		t.Skip(err)
	}
	q.running = func() ([]process, []string) { return []process{{pid: 1, file: p.File}}, nil }
	q.starts = func() ([]Start, []string) {
		return []Start{{Command: "sh " + p.File, From: "/etc/crontab"}, {Command: "sh /other", From: "other"}}, nil
	}
	k, err := q.Move(context.Background(), p)
	if err != nil || !k.Running || k.RunningUnknown || k.OtherNames != 1 || len(k.StartedBy) != 1 || k.StartedBy[0].From != "/etc/crontab" {
		t.Errorf("%v %+v", err, k)
	}
	never := make(chan struct{})
	t.Cleanup(func() { close(never) })
	q.running = func() ([]process, []string) { <-never; return nil, nil }
	k, err = q.Move(context.Background(), examined(t, p.File+"2"))
	if err != nil || k.Running || !k.RunningUnknown {
		t.Errorf("the computer doesn't answer: %v %+v", err, k)
	}
}

func TestMoveRefusesPrograms(t *testing.T) {
	q, p, _ := quarantineExample(t, "a.exe", "malware")
	deleted, contained := p, p
	deleted.Deleted, contained.Contained = true, true
	for want, p := range map[error]Program{ErrOnlyRuns: deleted, ErrContained: contained} {
		if _, err := q.Move(context.Background(), p); !errors.Is(err, want) {
			t.Errorf("%v, want %v", err, want)
		}
	}
}

// Nobody can stop a restore any more after the file is back. Otherwise it would be there twice.
func TestRestoreStopped(t *testing.T) {
	q, p, root := quarantineExample(t, "a.exe", "malware")
	k, err := q.Move(context.Background(), p)
	if err != nil {
		t.Fatal(err)
	}
	ctx, stop := context.WithCancel(context.Background())
	q.step = func(name string) {
		if name == "back" {
			stop()
		}
	}
	if _, err := q.Restore(ctx, k.ID); err != nil {
		t.Error(err)
	}
	if got := everything(t, root); len(got) != 1 || got["downloads/a.exe"] != "malware" {
		t.Errorf("%q", got)
	}
}

func TestRestoreFolders(t *testing.T) {
	ctx := context.Background()
	root := folderExample(t, map[string]string{"d/deep/er/a.exe": "malware", "elsewhere/": ""})
	q, err := OpenQuarantine(filepath.Join(root, "data"))
	if err != nil {
		t.Fatal(err)
	}
	k, err := q.Move(ctx, examined(t, filepath.Join(root, "d", "deep", "er", "a.exe")))
	if err != nil {
		t.Fatal(err)
	}
	os.RemoveAll(filepath.Join(root, "d"))
	// It fails in the last moment. Then the new folders go away again.
	stopped, stop := context.WithCancel(ctx)
	stop()
	if _, err := q.Restore(stopped, k.ID); err == nil {
		t.Error("it didn't stop")
	}
	if _, err := os.Lstat(filepath.Join(root, "d")); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("a new folder is left: %v", err)
	}
	// A link is in the place of a folder. Nothing may be made behind it.
	if err := os.Symlink(filepath.Join(root, "elsewhere"), filepath.Join(root, "d")); err != nil {
		t.Skip(err)
	}
	if _, err := q.Restore(ctx, k.ID); err == nil || !strings.Contains(err.Error(), "is a link to another folder now") {
		t.Errorf("behind a link: %v", err)
	}
	if files, _ := os.ReadDir(filepath.Join(root, "elsewhere")); len(files) > 0 {
		t.Errorf("it made something behind a link: %v", files)
	}
	os.Remove(filepath.Join(root, "d"))
	if _, err := q.Restore(ctx, k.ID); err != nil || everything(t, root)["d/deep/er/a.exe"] != "malware" {
		t.Errorf("%v %q", err, everything(t, root))
	}
}

// Some disks can't rename without the risk to overwrite. There, an empty file holds the name for a moment.
func TestRenameSlowly(t *testing.T) {
	root := folderExample(t, map[string]string{"a": "a", "b": "b"})
	place, err := os.OpenRoot(root)
	if err != nil {
		t.Fatal(err)
	}
	defer place.Close()
	for what, rename := range map[string]func(*os.Root, string, string) error{"slowly": renameSlowly, "usual": renameNew} {
		if err := rename(place, "a", "b"); !errors.Is(err, fs.ErrExist) {
			t.Errorf("%s: it overwrites: %v", what, err)
		}
		if err := rename(place, "nope", "c"); !errors.Is(err, fs.ErrNotExist) {
			t.Errorf("%s: %v", what, err)
		}
		if err := errors.Join(rename(place, "a", "c"), rename(place, "c", "a")); err != nil {
			t.Errorf("%s: %v", what, err)
		}
		if got := everything(t, root); len(got) != 2 || got["a"] != "a" || got["b"] != "b" {
			t.Errorf("%s: %q", what, got)
		}
	}
}

// A crash right between the two steps of renameSlowly.
func TestRepairEmptyName(t *testing.T) {
	q, p, root := quarantineExample(t, "a.exe", "malware")
	k, err := q.Move(context.Background(), p)
	if err != nil {
		t.Fatal(err)
	}
	os.Rename(q.path(k.ID, endKept), q.path(k.ID, endBack))
	os.WriteFile(filepath.Join(root, "downloads", helperName(k.ID)), []byte("malware"), 0o600)
	os.WriteFile(p.File, nil, 0o600)
	q, err = OpenQuarantine(filepath.Join(root, "data"))
	if list, _, _ := q.List(); err != nil || len(list) != 1 || len(everything(t, root)) != 1 {
		t.Errorf("%v %v %q", err, list, everything(t, root))
	}
}

func TestMarksLarge(t *testing.T) {
	q, p, _ := quarantineExample(t, "a.exe", "malware")
	name := map[string]string{"windows": "more", "darwin": "dev.example.more"}[runtime.GOOS]
	if name == "" {
		name = "user.more"
	}
	data := []byte(strings.Repeat("x", 3000))
	if missing, err := writeMarks(p.File, map[string][]byte{name: data}); err != nil || len(missing) > 0 {
		t.Skip("this disk has no marks: ", err, missing)
	}
	k, err := q.Move(context.Background(), p)
	if err != nil {
		t.Fatal(err)
	}
	if k, err = q.Restore(context.Background(), k.ID); err != nil || k.Note != "" {
		t.Errorf("%v %q", err, k.Note)
	}
	if got, err := readMarks(p.File); err != nil || string(got[name]) != string(data) {
		t.Errorf("%v: %d bytes", err, len(got[name]))
	}
}

func TestUsualPath(t *testing.T) {
	for _, tt := range []struct {
		file, want string
		odd, own   bool // own: it belongs to Windows
	}{
		{`C:\Users\a.exe`, `C:\Users\a.exe`, false, false}, {`\\?\C:\Windows\a.exe`, `C:\Windows\a.exe`, false, true}, {`\\.\C:\Windows\a.exe`, `C:\Windows\a.exe`, false, true},
		{`\??\C:\Windows\a.exe`, `C:\Windows\a.exe`, false, true}, {`//?/C:/Windows/a.exe`, `C:\Windows\a.exe`, false, true}, {`\\localhost\C$\Windows\a.exe`, `C:\Windows\a.exe`, false, true},
		{`\\?\UNC\127.0.0.1\c$\Windows\a.exe`, `c:\Windows\a.exe`, false, true}, {`\\localhost\share\a.exe`, `\\localhost\share\a.exe`, true, false},
		{`\\?\GLOBALROOT\Device\HarddiskVolume3\Windows\a.exe`, `GLOBALROOT\Device\HarddiskVolume3\Windows\a.exe`, true, false},
		{`\\?\Volume{1}\Windows\a.exe`, `Volume{1}\Windows\a.exe`, true, false}, {`C:\Users\a.txt:b.exe`, `C:\Users\a.txt:b.exe`, true, false}, {`\\nas\share\a.exe`, `\\nas\share\a.exe`, false, false},
	} {
		if got := usualPath("windows", tt.file); got != tt.want || oddPath("windows", tt.file) != tt.odd || isSystemFile("windows", tt.file, "") != tt.own {
			t.Errorf("%s: %s, odd: %v, of Windows: %v", tt.file, got, oddPath("windows", tt.file), isSystemFile("windows", tt.file, ""))
		}
	}
	if oddPath("linux", "/a:b") || usualPath("linux", `/a\b`) != `/a\b` {
		t.Error("Linux has only one kind of path")
	}
}

func TestIsInstalled(t *testing.T) {
	for _, tt := range []struct {
		own, file string
		want      bool
	}{
		{"/p/oopsdex/oopsdex", "/p/oopsdex/uninstall.exe", true}, {"/p/oopsdex/oopsdex", "/p/oopsdex/setup.exe", false}, {"/p/oopsdex/oopsdex", "/p/oopsdex/deep/oopsdex", false},
		{"/a/Oopsdex.app/Contents/MacOS/Oopsdex", "/a/Oopsdex.app/Contents/Resources/x", true}, {"/a/Oopsdex.app/Contents/MacOS/Oopsdex", "/a/other", false}, {"/usr/local/bin/oopsdex", "/usr/local/bin/oopsdex-app", false},
	} {
		if got := isInstalled("darwin", filepath.FromSlash(tt.own), filepath.FromSlash(tt.file)); got != tt.want {
			t.Errorf("%s: %v", tt.file, got)
		}
	}
	root := folderExample(t, map[string]string{"real/x": "x"})
	if err := os.Symlink(filepath.Join(root, "real"), filepath.Join(root, "data")); err != nil {
		t.Skip(err)
	}
	if !isOwnFile(filepath.Join(root, "real", "x"), filepath.Join(root, "data")) {
		t.Error("the folder of Oopsdex is a link")
	}
}

func TestLsofSaysWrites(t *testing.T) {
	for out, want := range map[string]bool{"p12\nf3\naw\n": true, "p12\nf3\nau\n": true, "p12\nftxt\nar\nf4\nar\n": false, "p12\nftxt\na \n": false, "": false} {
		if got := lsofSaysWrites(out); got != want {
			t.Errorf("%q: %v", out, got)
		}
	}
}
