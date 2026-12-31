package guard

import (
	"bytes"
	"context"
	"errors"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

// eicar is the harmless text that all antivirus programs know. In parts, so none stops at the program of the tests.
var eicar = strings.Join([]string{`X5O!P%@AP[4\PZX54(P^)`, `7CC)7}$EICAR-STANDARD`, `-ANTIVIRUS-TEST`, `-FILE!$H+H*`}, "")

// quarantineExample makes a file, examines it and opens an empty quarantine.
func quarantineExample(t *testing.T, name, data string) (q *Quarantine, p Program, root string) {
	t.Helper()
	root = folderExample(t, map[string]string{"downloads/" + name: data})
	file := filepath.Join(root, "downloads", name)
	q, err := OpenQuarantine(filepath.Join(root, "data"))
	if err != nil {
		t.Fatal(err)
	}
	return q, examined(t, file), root
}

func examined(t *testing.T, file string) Program {
	t.Helper()
	p, err := system{scan: func(context.Context, string, int64) Scan { return testAnswer(file) }}.or().examine(context.Background(), file, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

// everything gives all files in a folder with their content, except the ones for locks.
func everything(t *testing.T, root string) map[string]string {
	t.Helper()
	out := map[string]string{}
	filepath.WalkDir(root, func(file string, d fs.DirEntry, err error) error {
		if err == nil && d.Type().IsRegular() && d.Name() != "lock" {
			data, _ := os.ReadFile(file)
			name, _ := filepath.Rel(root, file)
			out[filepath.ToSlash(name)] = string(data)
		}
		return nil
	})
	return out
}

func TestQuarantine(t *testing.T) {
	ctx := context.Background()
	q, p, root := quarantineExample(t, "invoice.pdf.exe", eicar+"malware")
	modified := time.Date(2026, 3, 4, 5, 6, 7, 0, time.UTC)
	os.Chmod(p.File, 0o755)
	marks := map[string][]byte{"user.xdg.origin.url": []byte("https://203.0.113.24/a.exe")}
	switch runtime.GOOS {
	case "windows":
		marks = map[string][]byte{"Zone.Identifier": []byte("[ZoneTransfer]\r\nZoneId=3\r\n")}
	case "darwin":
		marks = map[string][]byte{"com.apple.quarantine": []byte("0083;5f3c1a2b;Safari;")}
	}
	if _, err := writeMarks(p.File, marks); err != nil {
		t.Skip("this disk has no marks: ", err)
	}
	os.Chtimes(p.File, modified, modified) // after the marks, because on Windows a new mark also changes this time
	before, _ := os.Lstat(p.File)
	all, err := readMarks(p.File) // on Windows, this also has its rights
	if err != nil {
		t.Fatal(err)
	}
	for name, data := range marks {
		if !bytes.Equal(all[name], data) {
			t.Errorf("%s: %q", name, all[name])
		}
	}

	k, err := q.Move(ctx, p)
	if err != nil {
		t.Fatal(err)
	}
	if k.File != p.File || k.Name() != "invoice.pdf.exe" || k.Result != Malware || k.Why != "Test Antivirus calls it Trojan:Win32/LummaStealer.A!MTB." || k.Running || !k.Modified.Equal(modified) {
		t.Errorf("%+v", k)
	}
	for name, data := range everything(t, root) {
		if strings.HasPrefix(name, "downloads/") || !strings.HasPrefix(name, "data/quarantine/"+k.ID) {
			t.Errorf("%s is there", name)
		}
		if strings.Contains(data, "EICAR") {
			t.Error("an antivirus program could find it again")
		}
		info, _ := os.Stat(filepath.Join(root, name))
		if folder, _ := os.Stat(q.folder); runtime.GOOS != "windows" && (info.Mode().Perm() != 0o600 || folder.Mode().Perm() != 0o700) {
			t.Errorf("rights: %v in %v", info.Mode(), folder.Mode())
		}
	}
	list, broken, err := q.List()
	if err != nil || len(broken) != 0 || len(list) != 1 || list[0].ID != k.ID || !list[0].Moved.Equal(k.Moved) || list[0].Why != k.Why || list[0].Mode != k.Mode {
		t.Fatalf("%v %v %+v", err, broken, list)
	}

	if back, err := q.Restore(ctx, k.ID); err != nil || back.Note != "" {
		t.Fatal(err, back.Note)
	}
	after, err := os.Lstat(p.File)
	if err != nil || after.Mode() != before.Mode() || !after.ModTime().Equal(modified) {
		t.Errorf("%v: %v, was %v", err, after, before)
	}
	if got, _ := readMarks(p.File); !maps.EqualFunc(got, all, bytes.Equal) {
		t.Errorf("marks: %q, was %q", got, all)
	}
	if got := everything(t, root); len(got) != 1 || got["downloads/invoice.pdf.exe"] != eicar+"malware" {
		t.Errorf("%q", got)
	}
	if _, err := q.Restore(ctx, k.ID); !errors.Is(err, ErrNotKept) {
		t.Errorf("twice: %v", err)
	}

	// Delete is for good.
	k, err = q.Move(ctx, examined(t, p.File))
	if err != nil {
		t.Fatal(err)
	}
	if err := q.Delete(ctx, k.ID); err != nil || len(everything(t, root)) != 0 {
		t.Errorf("%v %q", err, everything(t, root))
	}
	for _, id := range []string{k.ID, "", "..", "../downloads/a", "*", "ABCDEF01", k.ID + "/../x"} {
		if err := q.Delete(ctx, id); !errors.Is(err, ErrNotKept) {
			t.Errorf("%q: %v", id, err)
		}
	}
}

func TestQuarantineRefuses(t *testing.T) {
	ctx := context.Background()
	q, p, root := quarantineExample(t, "a.exe", "malware")
	own, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	app, gone, unread, system, mine, kept := p, p, p, p, p, p
	app.Main, gone.Gone, unread.SHA256, mine.File, kept.File = "x", true, "", own, filepath.Join(q.folder, "a")
	system.File = map[string]string{"windows": `C:\Windows\System32\cmd.exe`}[runtime.GOOS]
	if system.File == "" {
		system.File = "/bin/sh"
	}
	for want, p := range map[error]Program{ErrIsApp: app, fs.ErrNotExist: gone, ErrUnread: unread, ErrSystemFile: system, ErrOwnFile: mine} {
		if _, err := q.Move(ctx, p); !errors.Is(err, want) {
			t.Errorf("%s: %v, want %v", p.File, err, want)
		}
	}
	if _, err := q.Move(ctx, kept); !errors.Is(err, ErrOwnFile) {
		t.Errorf("a file in the quarantine: %v", err)
	}
	before := everything(t, root)

	stopped, stop := context.WithCancel(ctx)
	stop()
	if _, err := q.Move(stopped, p); !errors.Is(err, context.Canceled) {
		t.Errorf("stopped: %v", err)
	}
	if after := everything(t, root); !maps.Equal(before, after) {
		t.Errorf("something changed: %q", after)
	}

	os.WriteFile(p.File, []byte("another one"), 0o600)
	if _, err := q.Move(ctx, p); !errors.Is(err, ErrFileChanged) {
		t.Errorf("another file: %v", err)
	}
	// It changes while Oopsdex copies it.
	p = examined(t, p.File)
	q.step = func(name string) {
		if name == "copied" {
			os.WriteFile(p.File, []byte("a new one"), 0o600)
		}
	}
	if _, err := q.Move(ctx, p); !errors.Is(err, ErrFileChanged) {
		t.Errorf("it changed: %v", err)
	}
	q.step = func(string) {}
	if got := everything(t, root); len(got) != 1 || got["downloads/a.exe"] != "a new one" {
		t.Errorf("%q", got)
	}

	// A link is there now, or in the place of the folder.
	p = examined(t, p.File)
	other := filepath.Join(root, "other")
	if err := os.Rename(p.File, other); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(other, p.File); err != nil {
		t.Skip(err)
	}
	if _, err := q.Move(ctx, p); !errors.Is(err, ErrFileChanged) {
		t.Errorf("a link: %v", err)
	}
	os.Remove(p.File)
	os.Rename(filepath.Dir(p.File), filepath.Join(root, "real"))
	os.Rename(other, filepath.Join(root, "real", "a.exe"))
	os.Symlink(filepath.Join(root, "real"), filepath.Dir(p.File))
	if _, err := q.Move(ctx, p); !errors.Is(err, ErrFileChanged) {
		t.Errorf("a link to a folder: %v", err)
	}
}

// After a crash or a power cut at any moment, the whole file is at its place or in the quarantine.
func TestQuarantineCrash(t *testing.T) {
	ctx := context.Background()
	const data = "malware with a longer text"
	for _, what := range []string{"move", "restore"} {
		q, p, root := quarantineExample(t, "a.exe", data)
		var k Kept
		var err error
		if what == "restore" {
			if k, err = q.Move(ctx, p); err != nil {
				t.Fatal(err)
			}
		}
		snapshots, names := []map[string]string{}, []string{}
		q.step = func(name string) {
			snapshots, names = append(snapshots, everything(t, root)), append(names, name)
			if name == "start" || name == "going back" { // and with only the first part written
				half := everything(t, root)
				if name == "start" {
					half["data/quarantine/0123abcd.part"] = keptStart + "{"
				} else {
					half["downloads/"+helperName(k.ID)] = data[:5]
				}
				snapshots, names = append(snapshots, half), append(names, name+", half")
			}
		}
		if what == "move" {
			_, err = q.Move(ctx, p)
		} else {
			_, err = q.Restore(ctx, k.ID)
		}
		if err != nil || len(names) != map[string]int{"move": 5, "restore": 4}[what] {
			t.Fatalf("%s: %v %q", what, err, names)
		}
		for i, files := range snapshots {
			for _, folder := range []string{"downloads", "data"} {
				if err := os.RemoveAll(filepath.Join(root, folder)); err != nil {
					t.Fatal(err)
				}
			}
			os.MkdirAll(filepath.Join(root, "downloads"), 0o700)
			os.MkdirAll(filepath.Join(root, "data", "quarantine"), 0o700)
			for name, content := range files {
				if err := os.WriteFile(filepath.Join(root, name), []byte(content), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			q, err := OpenQuarantine(filepath.Join(root, "data"))
			if err != nil {
				t.Fatal(err)
			}
			list, broken, err := q.List()
			there := everything(t, root)["downloads/a.exe"]
			if err != nil || len(broken) > 0 || (there == data) == (len(list) == 1) {
				t.Errorf("%s, %s: %v %q, there: %q, kept: %v", what, names[i], err, broken, there, list)
			}
			if len(everything(t, root)) != 1 {
				t.Errorf("%s, %s: something is left: %q", what, names[i], everything(t, root))
			}
			if len(list) == 1 {
				if _, err := q.Restore(ctx, list[0].ID); err != nil || everything(t, root)["downloads/a.exe"] != data {
					t.Errorf("%s, %s: it doesn't come back: %v", what, names[i], err)
				}
			}
		}
	}
}

func TestRestoreNeverOverwrites(t *testing.T) {
	ctx := context.Background()
	q, p, root := quarantineExample(t, "a.exe", "malware")
	k, err := q.Move(ctx, p)
	if err != nil {
		t.Fatal(err)
	}
	taken := func(what string) {
		t.Helper()
		if _, err := q.Restore(ctx, k.ID); !errors.Is(err, ErrPlaceTaken) {
			t.Errorf("%s: %v", what, err)
		}
		if got := everything(t, root); got["downloads/a.exe"] != "mine" || len(got) != 2 {
			t.Errorf("%s: %q", what, got)
		}
	}
	os.WriteFile(p.File, []byte("mine"), 0o600)
	taken("another file")
	os.Remove(p.File)
	q.step = func(name string) {
		if name == "written" { // in the last moment
			os.WriteFile(p.File, []byte("mine"), 0o600)
		}
	}
	taken("in the last moment")
	os.Remove(p.File)

	// The antivirus program takes it away again.
	q.step = func(name string) {
		if name == "back" {
			os.Remove(p.File)
		}
	}
	if _, err := q.Restore(ctx, k.ID); err == nil || !strings.Contains(err.Error(), "still in the quarantine") {
		t.Errorf("it is gone again: %v", err)
	}
	q.step = func(string) {}

	// The folder is gone.
	if err := os.Remove(filepath.Dir(p.File)); err != nil {
		t.Fatal(err)
	}
	if _, err := q.Restore(ctx, k.ID); err != nil || everything(t, root)["downloads/a.exe"] != "malware" {
		t.Errorf("a new folder: %v", err)
	}
}

func TestQuarantineDamaged(t *testing.T) {
	ctx := context.Background()
	q, p, root := quarantineExample(t, "a.exe", "malware")
	k, err := q.Move(ctx, p)
	if err != nil {
		t.Fatal(err)
	}
	file := q.path(k.ID, endKept)
	data, _ := os.ReadFile(file)
	data[len(data)-1] ^= 1
	os.WriteFile(file, data, 0o600)
	if _, err := q.Restore(ctx, k.ID); !errors.Is(err, errBroken) || len(everything(t, root)) != 1 {
		t.Errorf("%v %q", err, everything(t, root))
	}
	os.WriteFile(file, []byte(keptStart+"nonsense"), 0o600)
	os.WriteFile(filepath.Join(q.folder, "mine.txt"), nil, 0o600)
	if list, broken, err := q.List(); err != nil || len(list) != 0 || len(broken) != 1 {
		t.Errorf("%v %v %v", err, list, broken)
	}
}

func TestQuarantineTwoAtOnce(t *testing.T) {
	ctx := context.Background()
	root := folderExample(t, map[string]string{"d/a": "a", "d/b": "b", "d/c": "c", "d/d": "d", "d/e": "e"})
	errs := make(chan error)
	for _, name := range []string{"a", "b", "c", "d", "e"} {
		p := examined(t, filepath.Join(root, "d", name))
		go func() {
			q, err := OpenQuarantine(filepath.Join(root, "data"))
			if err == nil {
				_, err = q.Move(ctx, p)
			}
			errs <- err
		}()
	}
	for range 5 {
		if err := <-errs; err != nil {
			t.Error(err)
		}
	}
	q, _ := OpenQuarantine(filepath.Join(root, "data"))
	if list, broken, err := q.List(); err != nil || len(list) != 5 || len(broken) != 0 {
		t.Errorf("%v %v %v", err, list, broken)
	}
}

func TestIsSystemFile(t *testing.T) {
	for _, tt := range []struct {
		system, file string
		want         bool
	}{
		{"linux", "/usr/bin/ls", true}, {"linux", "/usr/local/bin/x", false}, {"linux", "/usrlocal/x", false}, {"linux", "/home/usr/bin/x", false}, {"linux", "/etc/passwd", true},
		{"darwin", "/System/Library/x", true}, {"darwin", "/system/x", true}, {"darwin", "/Library/LaunchAgents/x", false}, {"darwin", "/Applications/x", false},
		{"windows", `C:\Windows\System32\a.exe`, true}, {"windows", `c:\WINDOWS\a.exe`, true}, {"windows", `C:\Windows\Temp\a.exe`, false}, {"windows", `C:\WindowsApps\a.exe`, false},
		{"windows", `D:\Win\system32\a.exe`, true}, {"windows", `C:\Users\Sara\Windows\a.exe`, false}, {"windows", `C:\bootmgr`, true}, {"windows", `C:\Program Files\App\a.exe`, false},
	} {
		if got := isSystemFile(tt.system, tt.file, `D:\Win`); got != tt.want {
			t.Errorf("%s: %v", tt.file, got)
		}
	}
}
