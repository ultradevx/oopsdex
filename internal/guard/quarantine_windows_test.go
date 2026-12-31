package guard

import (
	"bytes"
	"context"
	"errors"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"golang.org/x/sys/windows"
)

// icacls is a program of Windows. The tests ask it about the rights, so they don't only believe the code of Oopsdex.
func icacls(t *testing.T, args ...string) string {
	t.Helper()
	out, err := exec.Command("icacls", args...).CombinedOutput()
	if err != nil {
		t.Fatalf("icacls %q: %v\n%s", args, err, out)
	}
	return string(out)
}

func setBasics(t *testing.T, file string, created, changed time.Time, attributes uint32) {
	t.Helper()
	h, err := openMore(file, windows.FILE_WRITE_ATTRIBUTES)
	if err != nil {
		t.Fatal(err)
	}
	a, b := windows.NsecToFiletime(created.UnixNano()), windows.NsecToFiletime(changed.UnixNano())
	err = windows.SetFileTime(h, &a, nil, &b)
	windows.CloseHandle(h)
	name, _ := windows.UTF16PtrFromString(file)
	if err := errors.Join(err, windows.SetFileAttributes(name, attributes)); err != nil {
		t.Fatal(err)
	}
}

// Everything that belongs to a file comes back exactly.
func TestQuarantineKeepsAll(t *testing.T) {
	const everybody, system = "*S-1-1-0", "*S-1-5-18"
	created, changed := time.Date(2020, 1, 2, 3, 4, 5, 678900, time.UTC), time.Date(2021, 2, 3, 4, 5, 6, 123400, time.UTC)
	own := os.Getenv("USERNAME")
	for _, tt := range []struct {
		what   string
		change func(file string)
		notes  []string
		last   bool // after this, nobody can change the times any more
	}{
		{"the usual rights", func(string) {}, nil, false},
		{"a right of its own", func(file string) { icacls(t, file, "/grant", everybody+":(R)") }, nil, false},
		{"only rights of its own", func(file string) { icacls(t, file, "/inheritance:r", "/grant:r", own+":(F)", everybody+":(RX)") }, nil, false},
		{"nobody may change it", func(file string) { icacls(t, file, "/inheritance:r", "/grant:r", own+":(R)", everybody+":(R)") }, nil, true},
		{"nobody may start it", func(file string) { icacls(t, file, "/deny", everybody+":(X)") }, nil, false},
		{"a low label", func(file string) { icacls(t, file, "/setintegritylevel", "L") }, nil, false},
		{"rights from another folder", func(file string) {
			// Windows leaves the rights as they are when somebody moves a file on the same disk.
			other := filepath.Join(filepath.Dir(filepath.Dir(file)), "other")
			if err := os.Mkdir(other, 0o700); err != nil {
				t.Fatal(err)
			}
			icacls(t, other, "/grant", everybody+":(OI)(CI)(M)")
			data, _ := os.ReadFile(file)
			os.Remove(file)
			if err := os.WriteFile(filepath.Join(other, "a.exe"), data, 0o600); err != nil {
				t.Fatal(err)
			}
			if err := os.Rename(filepath.Join(other, "a.exe"), file); err != nil {
				t.Fatal(err)
			}
		}, nil, false},
		{"another owner", func(file string) { icacls(t, file, "/setowner", system) }, []string{lostOwner}, false},
	} {
		t.Run(tt.what, func(t *testing.T) {
			q, p, _ := quarantineExample(t, "a.exe", "malware")
			if !tt.last {
				tt.change(p.File)
			}
			marks := map[string][]byte{zoneMark: []byte("[ZoneTransfer]\r\nZoneId=3\r\n"), "more": []byte("text"), "empty": {}}
			if missing, err := writeMarks(p.File, marks); err != nil || len(missing) > 0 {
				t.Fatal(err, missing)
			}
			setBasics(t, p.File, created, changed, windows.FILE_ATTRIBUTE_HIDDEN|windows.FILE_ATTRIBUTE_READONLY|windows.FILE_ATTRIBUTE_NOT_CONTENT_INDEXED)
			if tt.last {
				tt.change(p.File)
			}
			before, err := readMarks(p.File)
			if err != nil {
				t.Fatal(err)
			}
			rights, info := icacls(t, p.File), lstat(t, p.File)
			t.Logf("before: %q", before)

			k, err := q.Move(context.Background(), examined(t, p.File))
			if err != nil {
				t.Fatal(err)
			}
			// Windows remembers the time of a file for some seconds, and gives it to the next one with the same name. So
			// this one here would hide it if Oopsdex didn't write the time.
			if err := errors.Join(os.WriteFile(p.File, nil, 0o600), os.Remove(p.File)); err != nil {
				t.Fatal(err)
			}
			k, err = q.Restore(context.Background(), k.ID)
			if err != nil {
				t.Fatal(err)
			}
			after, err := readMarks(p.File)
			if err != nil {
				t.Fatal(err)
			}
			for _, note := range tt.notes {
				if !strings.Contains(k.Note, note) {
					t.Errorf("it doesn't say %q: %q", note, k.Note)
				}
			}
			if len(tt.notes) > 0 {
				delete(before, rightsMark) // icacls still compares who may do what
				delete(after, rightsMark)
			} else if k.Note != "" {
				t.Error(k.Note)
			}
			if !maps.EqualFunc(before, after, bytes.Equal) {
				t.Errorf("not the same:\n%q, was\n%q", after, before)
			}
			if got := icacls(t, p.File); got != rights {
				t.Errorf("icacls says:\n%swas:\n%s", got, rights)
			}
			if now := lstat(t, p.File); now.Mode() != info.Mode() || !now.ModTime().Equal(changed) {
				t.Errorf("%v %v, was %v %v", now.Mode(), now.ModTime(), info.Mode(), changed)
			}
		})
	}
}

func lstat(t *testing.T, file string) os.FileInfo {
	t.Helper()
	info, err := os.Lstat(file)
	if err != nil {
		t.Fatal(err)
	}
	return info
}

// TestWaitForEnd is no test. TestMoveInUse starts it as a program that runs.
func TestWaitForEnd(t *testing.T) {
	if os.Getenv("OOPSDEX_TEST_WAIT") == "" {
		t.Skip("only for TestMoveInUse")
	}
	os.Stdout.WriteString("ready\n")
	os.Stdin.Read(make([]byte, 1))
}

// Windows doesn't let anybody move or delete a file that a program uses. Then it stays, and Oopsdex says why.
func TestMoveInUse(t *testing.T) {
	ctx := context.Background()
	q, p, root := quarantineExample(t, "a.exe", "malware")
	stays := func(what string, p Program) {
		t.Helper()
		sum := p.SHA256
		if err := windows.SetFileAttributes(windows.StringToUTF16Ptr(p.File), windows.FILE_ATTRIBUTE_NORMAL); err != nil {
			t.Fatal(err)
		}
		before, _ := readMarks(p.File)
		if _, err := q.Move(ctx, p); !errors.Is(err, ErrFileInUse) {
			t.Errorf("%s: %v", what, err)
		}
		if list, _, _ := q.List(); len(list) > 0 || examined(t, p.File).SHA256 != sum {
			t.Errorf("%s: %v", what, list)
		}
		if files, _ := os.ReadDir(filepath.Join(root, "downloads")); len(files) != 1 || files[0].Name() != "a.exe" {
			t.Errorf("%s: %v", what, files)
		}
		if after, err := readMarks(p.File); err != nil || !maps.EqualFunc(before, after, bytes.Equal) {
			t.Errorf("%s: %v, not the same:\n%q, was\n%q", what, err, after, before)
		}
	}
	f, err := os.Open(p.File) // Go doesn't allow others to delete it, like most programs
	if err != nil {
		t.Fatal(err)
	}
	stays("a program reads it", p)
	f.Close()

	// It writes, and allows others to delete the file.
	h, err := windows.CreateFile(windows.StringToUTF16Ptr(p.File), windows.GENERIC_WRITE, windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE|windows.FILE_SHARE_DELETE, nil, windows.OPEN_EXISTING, 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := q.Move(ctx, p); !errors.Is(err, ErrFileWritten) || everything(t, root)["downloads/a.exe"] != "malware" {
		t.Errorf("a program writes to it: %v", err)
	}
	windows.CloseHandle(h)

	// It runs.
	own, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	program, err := os.ReadFile(own)
	if err == nil {
		err = os.WriteFile(p.File, program, 0o700)
	}
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(p.File, "-test.run=^TestWaitForEnd$")
	cmd.Env = append(os.Environ(), "OOPSDEX_TEST_WAIT=1")
	in, _ := cmd.StdinPipe()
	out, _ := cmd.StdoutPipe()
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer cmd.Process.Kill()
	out.Read(make([]byte, 5))
	p = examined(t, p.File)
	stays("it runs", p)
	q.running = func() ([]process, []string) { return nil, nil }
	stays("it runs, and Windows doesn't say so", p)
	in.Close()
	cmd.Wait()
	if _, err := q.Move(ctx, p); err != nil {
		t.Errorf("it doesn't run any more: %v", err)
	}
}

// A junction is a link to a folder that everybody can make, also without the rights of an administrator.
func TestQuarantineJunction(t *testing.T) {
	ctx := context.Background()
	root := folderExample(t, map[string]string{"real/deep/a.exe": "malware", "elsewhere/": ""})
	link := filepath.Join(root, "link")
	leadTo := func(folder string) {
		t.Helper()
		os.Remove(link)
		if out, err := exec.Command("cmd", "/c", "mklink", "/J", link, folder).CombinedOutput(); err != nil {
			t.Fatalf("%v\n%s", err, out)
		}
	}
	q, err := OpenQuarantine(filepath.Join(root, "data"))
	if err != nil {
		t.Fatal(err)
	}
	leadTo(filepath.Join(root, "real"))
	file := filepath.Join(link, "deep", "a.exe")
	k, err := q.Move(ctx, examined(t, file))
	if err != nil || k.File != file {
		t.Fatal(err, k.File)
	}

	leadTo(filepath.Join(root, "elsewhere"))
	if _, err := q.Restore(ctx, k.ID); err == nil || !strings.Contains(err.Error(), "is a link to another folder now") {
		t.Errorf("it leads to another folder: %v", err)
	}
	if files, _ := os.ReadDir(filepath.Join(root, "elsewhere")); len(files) > 0 {
		t.Errorf("it made something there: %v", files)
	}
	leadTo(filepath.Join(root, "real"))
	os.Remove(filepath.Join(root, "real", "deep")) // Oopsdex makes this one again
	if k, err := q.Restore(ctx, k.ID); err != nil || k.Note != "" || everything(t, root)["real/deep/a.exe"] != "malware" {
		t.Errorf("%v %q %q", err, k.Note, everything(t, root))
	}

	windowsFolder, err := windows.GetSystemWindowsDirectory()
	if err != nil {
		t.Fatal(err)
	}
	leadTo(filepath.Join(windowsFolder, "System32", "drivers"))
	if _, err := q.Move(ctx, Program{File: filepath.Join(link, "etc", "hosts"), SHA256: "x"}); !errors.Is(err, ErrSystemFile) {
		t.Errorf("a file of Windows: %v", err)
	}
	leadTo(filepath.Join(root, "data"))
	if _, err := q.Move(ctx, Program{File: filepath.Join(link, "quarantine", "x"), SHA256: "x"}); !errors.Is(err, ErrOwnFile) {
		t.Errorf("a file of Oopsdex: %v", err)
	}
	os.Remove(link)
}
