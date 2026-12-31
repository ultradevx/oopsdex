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

func TestDownloads(t *testing.T) {
	root := folderExample(t, map[string]string{"d/old.exe": "MZ", "d/grows.exe": "M"})
	folder := filepath.Join(root, "d")
	d := NewDownloads(folder)
	now := time.Now()
	write := func(name, data string) {
		t.Helper()
		file := filepath.Join(folder, name)
		os.MkdirAll(filepath.Dir(file), 0o700)
		if err := os.WriteFile(file, []byte(data), 0o600); err != nil {
			t.Fatal(err)
		}
		os.Chtimes(file, now, now)
	}
	look := func(what string, want ...string) {
		t.Helper()
		// The antivirus of Windows opens each new file for a moment. Then it isn't complete yet, which is right,
		// but not what this test is about.
		entries, _ := os.ReadDir(folder)
		for end := time.Now().Add(5 * time.Second); time.Now().Before(end) && slices.ContainsFunc(entries, func(e os.DirEntry) bool {
			return e.Type().IsRegular() && isWritten(filepath.Join(folder, e.Name()))
		}); {
			time.Sleep(20 * time.Millisecond)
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
	os.Rename(filepath.Join(folder, "setup.exe.crdownload"), filepath.Join(folder, "setup.exe"))
	look("the browser is finished")
	look("two looks later", "setup.exe")
	look("only once")

	write("a.exe", "") // Firefox makes both
	write("a.exe.part", "MZ")
	look("firefox")
	write("a.exe", "MZ")
	look("firefox, for a moment")
	look("firefox, for a moment")
	os.Remove(filepath.Join(folder, "a.exe.part"))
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
	was, _ := os.Stat(filepath.Join(folder, "setup.exe"))
	os.Rename(filepath.Join(folder, "setup.exe"), filepath.Join(root, "away.exe"))
	look("it is gone")
	os.Rename(filepath.Join(root, "away.exe"), filepath.Join(folder, "setup.exe"))
	look("it comes back")
	look("it comes back")
	os.Remove(filepath.Join(folder, "setup.exe"))
	look("it is gone again")
	write("setup.exe", "MZ") // somebody downloads it again
	look("a new one")
	if is, _ := os.Stat(filepath.Join(folder, "setup.exe")); !is.ModTime().Equal(was.ModTime()) {
		look("a new one is complete", "setup.exe")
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
