package guard

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

func namesOf(files []string) (out []string) {
	for _, f := range files {
		out = append(out, filepath.Base(f))
	}
	return out
}

// A stopped download can leave its part there for ever. That doesn't keep the complete file back.
func TestDownloadsOldPart(t *testing.T) {
	root := folderExample(t, map[string]string{"old.exe.part": "M"})
	d := downloadsExample(root)
	now := time.Now()
	look := func(after time.Duration) []string {
		t.Helper()
		now = now.Add(after)
		files, err := d.look(context.Background(), now, func() disks { return disks{} })
		if err != nil {
			t.Fatal(err)
		}
		return namesOf(files)
	}
	look(0)
	os.WriteFile(filepath.Join(root, "old.exe"), []byte("MZ"), 0o600)
	look(time.Second)
	if got := look(5 * time.Second); len(got) > 0 {
		t.Errorf("the part could still grow: %q", got)
	}
	if got := look(partPause); !slices.Equal(got, []string{"old.exe"}) {
		t.Errorf("the part is old: %q", got)
	}
	// The part grows and grows. After an hour, the file counts anyway.
	os.WriteFile(filepath.Join(root, "b.exe"), []byte("MZ"), 0o600)
	got := []string{}
	for i := range 65 {
		os.WriteFile(filepath.Join(root, "b.exe.part"), make([]byte, i+1), 0o600)
		if got = look(time.Minute); len(got) > 0 {
			if i < 55 {
				t.Errorf("after %d minutes", i)
			}
			break
		}
	}
	if !slices.Equal(got, []string{"b.exe"}) {
		t.Errorf("after an hour: %q", got)
	}
}

// The folder comes later, for example with a USB disk. What was in it before isn't new.
func TestDownloadsFolderComesLater(t *testing.T) {
	root := folderExample(t, map[string]string{"disk/old.exe": "MZ"})
	d := downloadsExample(filepath.Join(root, "downloads"))
	none := func() disks { return disks{} }
	time.Sleep(20 * time.Millisecond) // the clock of a disk is a bit slower
	start := time.Now()
	if files, err := d.look(context.Background(), start, none); err != nil || files != nil {
		t.Fatal(err, files)
	}
	time.Sleep(20 * time.Millisecond)
	if err := os.Rename(filepath.Join(root, "disk"), d.folder); err != nil {
		t.Fatal(err)
	}
	os.WriteFile(filepath.Join(d.folder, "new.exe"), []byte("MZ"), 0o600)
	var got []string
	for i := range 3 {
		files, err := d.look(context.Background(), start.Add(time.Duration(i+1)*5*time.Second), none)
		if err != nil {
			t.Fatal(err)
		}
		got = append(got, namesOf(files)...)
	}
	if !slices.Equal(got, []string{"new.exe"}) {
		t.Errorf("%q", got)
	}
}

// The folder becomes a link to another computer while Oopsdex watches it.
func TestDownloadsBecomesFar(t *testing.T) {
	root := folderExample(t, map[string]string{"downloads/": "", "net/a.exe": "MZ"})
	d := NewDownloads(filepath.Join(root, "downloads"))
	far := func() disks { return disks{at: map[string]Reason{filepath.Join(root, "net"): ReasonNetwork}} }
	if _, err := d.look(context.Background(), time.Now(), far); err != nil {
		t.Fatal(err)
	}
	os.Remove(d.folder)
	if err := os.Symlink(filepath.Join(root, "net"), d.folder); err != nil {
		t.Skip(err)
	}
	if files, err := d.look(context.Background(), time.Now(), far); !errors.Is(err, ErrFarDownloads) || files != nil {
		t.Errorf("%v %q", err, files)
	}
}

// A disk that doesn't answer keeps nobody.
func TestDownloadsDeadDisk(t *testing.T) {
	root := folderExample(t, nil)
	d := NewDownloads(root)
	never := make(chan struct{})
	t.Cleanup(func() { close(never) })
	d.open = func(string) (*os.File, error) { <-never; return nil, fs.ErrClosed }
	ctx, stop := context.WithTimeout(context.Background(), 4*time.Second)
	defer stop()
	start := time.Now()
	time.AfterFunc(500*time.Millisecond, func() { os.WriteFile(filepath.Join(root, "strange name"), []byte("MZ"), 0o600) })
	err := d.Watch(ctx, 200*time.Millisecond, func(string) {})
	if !errors.Is(err, context.DeadlineExceeded) || time.Since(start) > 10*time.Second {
		t.Errorf("%v after %v", err, time.Since(start))
	}
	if err := watchError(errTooLong); !errors.Is(err, ErrSlowDownloads) {
		t.Error(err)
	}
}
