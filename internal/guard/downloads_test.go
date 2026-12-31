package guard

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"testing"
	"time"
)

// downloadsExample watches a folder where nobody has a file open. The antivirus of Windows opens each new one for a
// moment, and then it isn't complete yet. That is right, but not what these tests are about. See TestDownloadsWritten.
func downloadsExample(folder string) *Downloads {
	d := NewDownloads(folder)
	d.written = func(string) bool { return false }
	return d
}

func TestDownloads(t *testing.T) {
	root := folderExample(t, map[string]string{"d/old.exe": "MZ", "d/grows.exe": "M"})
	folder := filepath.Join(root, "d")
	d := downloadsExample(folder)
	now := time.Now()
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	write := func(name, data string) {
		t.Helper()
		file := filepath.Join(folder, name)
		must(os.MkdirAll(filepath.Dir(file), 0o700))
		must(os.WriteFile(file, []byte(data), 0o600))
		must(os.Chtimes(file, now, now))
	}
	var before []string
	look := func(what string, want ...string) {
		t.Helper()
		// The clock of this test is far ahead of the one of the disk. On Windows, two changes of the folder can get the
		// same time from the disk, and here they would be many seconds apart. So the folder gets its time from this test
		// too, but only if a name came or went: a disk does the same. See TestDownloadsSameTime.
		var names []string
		entries, err := os.ReadDir(folder)
		must(err)
		for _, e := range entries {
			names = append(names, e.Name())
		}
		if !slices.Equal(names, before) {
			must(os.Chtimes(folder, now, now))
			before = names
		}
		now = now.Add(5 * time.Second)
		files, err := d.look(context.Background(), now, func() disks { return disks{} })
		var got []string
		for _, file := range files {
			got = append(got, filepath.Base(file))
		}
		if err != nil || !slices.Equal(got, want) {
			t.Errorf("%s: %v %q, want %q", what, err, got, want)
		}
	}
	look("the start")
	look("nothing new")

	write("setup.exe.crdownload", "MZ")
	write("grows.exe", "MZ and more")
	look("one more comes, and one changed")
	look("it is complete", "grows.exe")
	must(os.Rename(filepath.Join(folder, "setup.exe.crdownload"), filepath.Join(folder, "setup.exe")))
	look("the browser is finished")
	look("two looks later", "setup.exe")
	look("only once")

	write("a.exe", "") // Firefox makes both
	write("a.exe.part", "MZ")
	look("firefox")
	write("a.exe", "MZ")
	look("firefox, for a moment")
	look("firefox, for a moment")
	must(os.Remove(filepath.Join(folder, "a.exe.part")))
	look("firefox is finished", "a.exe")

	for size := range 3 {
		write("wget.zip", zipExample(t, false, "a.txt")[:10+size])
		look("it grows")
	}
	look("it is complete", "wget.zip")

	write("photo.jpg", "\xff\xd8\xff")
	write("program.jpg", windowsExample(false))
	write("letter.pdf", "%PDF-1.7")
	write("invoice.docm", "PK")
	write("folder/inside.exe", "MZ")
	write("Tool.app/Contents/MacOS/Tool", "x")
	os.Symlink(filepath.Join(folder, "old.exe"), filepath.Join(folder, "link.exe"))
	look("many files")
	write("Tool.app/Contents/lib", "xyz") // an app still grows inside
	look("only what can start something", "invoice.docm", "program.jpg")
	look("the app is complete", "Tool.app")

	// The same file comes back, for example from the quarantine.
	was, err := os.Stat(filepath.Join(folder, "setup.exe"))
	must(err)
	must(os.Rename(filepath.Join(folder, "setup.exe"), filepath.Join(root, "away.exe")))
	look("it is gone")
	must(os.Rename(filepath.Join(root, "away.exe"), filepath.Join(folder, "setup.exe")))
	look("it comes back")
	look("it comes back")
	must(os.Remove(filepath.Join(folder, "setup.exe")))
	look("it is gone again")
	write("setup.exe", "MZ") // somebody downloads it again
	look("a new one")
	is, err := os.Stat(filepath.Join(folder, "setup.exe"))
	must(err)
	if is.ModTime().Equal(was.ModTime()) {
		t.Fatal("the new one needs another time, or it is the same file again")
	}
	look("a new one is complete", "setup.exe")
}

// The clock of a disk goes in steps, so a file can come right after a look without a new time of the folder. Look must
// find it anyway, and not only with the next list a minute later.
func TestDownloadsSameTime(t *testing.T) {
	root := folderExample(t, map[string]string{"old.exe": "MZ"})
	d := downloadsExample(root)
	changed := time.Now().Truncate(time.Second)
	look := func(after time.Duration) []string {
		t.Helper()
		if err := os.Chtimes(root, changed, changed); err != nil {
			t.Fatal(err)
		}
		files, err := d.look(context.Background(), changed.Add(after), func() disks { return disks{} })
		if err != nil {
			t.Fatal(err)
		}
		return namesOf(files)
	}
	look(time.Second)
	if err := os.WriteFile(filepath.Join(root, "new.exe"), []byte("MZ"), 0o600); err != nil {
		t.Fatal(err)
	}
	if got := look(6 * time.Second); len(got) > 0 {
		t.Errorf("it could still grow: %q", got)
	}
	if got := look(11 * time.Second); !slices.Equal(got, []string{"new.exe"}) {
		t.Errorf("a new file in the same step of the clock: %q", got)
	}
}

func TestDownloadsWritten(t *testing.T) {
	if runtime.GOOS != "linux" && runtime.GOOS != "windows" {
		t.Skip("this system can't say it")
	}
	root := folderExample(t, nil)
	file := filepath.Join(root, "a.exe")
	f, err := os.Create(file)
	if err != nil {
		t.Fatal(err)
	}
	f.WriteString("MZ")
	if !isWritten(file) {
		f.Close()
		t.Skip("this disk can't say it")
	}
	f.Close()
	if isWritten(file) {
		t.Error("nobody writes any more")
	}
}

func TestDownloadsFolders(t *testing.T) {
	root := folderExample(t, map[string]string{"file": "x"})
	far := NewDownloads(root)
	if _, err := far.look(context.Background(), time.Now(), func() disks { return disks{at: map[string]Reason{root: ReasonNetwork}} }); !errors.Is(err, ErrFarDownloads) {
		t.Errorf("on another computer: %v", err)
	}
	if _, err := NewDownloads(filepath.Join(root, "file")).Look(context.Background()); err == nil {
		t.Error("a file is no folder")
	}
	// The folder isn't there yet. Then the first file in it is new.
	later := NewDownloads(filepath.Join(root, "later"))
	if files, err := later.Look(context.Background()); err != nil || files != nil {
		t.Errorf("not there: %v %v", err, files)
	}
	os.MkdirAll(later.folder, 0o700)
	os.WriteFile(filepath.Join(later.folder, "a.exe"), []byte("MZ"), 0o600)
	ctx, stop := context.WithTimeout(context.Background(), 20*time.Second)
	defer stop()
	var got []string
	err := later.Watch(ctx, 300*time.Millisecond, func(file string) { got = append(got, file); stop() })
	if !errors.Is(err, context.Canceled) || !slices.Equal(got, []string{filepath.Join(later.folder, "a.exe")}) {
		t.Errorf("%v %q", err, got)
	}
}

func BenchmarkDownloads(b *testing.B) {
	root := b.TempDir()
	for i := range 5000 {
		os.WriteFile(filepath.Join(root, number(i)+".exe"), []byte("MZ"), 0o600)
	}
	d := NewDownloads(root)
	d.Look(context.Background())
	for _, pause := range []time.Duration{time.Millisecond, listPause} {
		b.Run(pause.String(), func(b *testing.B) {
			now := time.Now().Add(time.Hour)
			for b.Loop() {
				now = now.Add(pause)
				if files, err := d.look(context.Background(), now, disksNow); err != nil || len(files) > 0 {
					b.Fatal(err, files)
				}
			}
		})
	}
}
