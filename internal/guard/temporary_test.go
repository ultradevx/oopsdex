package guard

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

// Temporary: how often two changes of a folder get the same time, and how far that time is from the clock.
func TestTemporaryFolderTimes(t *testing.T) {
	root := t.TempDir()
	const many = 3000
	same, latest, earliest := 0, time.Duration(-time.Hour), time.Hour
	var before time.Time
	for i := range many {
		if err := os.WriteFile(filepath.Join(root, number(i)+".exe"), []byte("MZ"), 0o600); err != nil {
			t.Fatal(err)
		}
		now := time.Now()
		info, err := os.Stat(root)
		if err != nil {
			t.Fatal(err)
		}
		if info.ModTime().Equal(before) {
			same++
		}
		before = info.ModTime()
		latest, earliest = max(latest, now.Sub(before)), min(earliest, now.Sub(before))
	}
	t.Logf("%d of %d changes left the time of the folder the same. It is %v to %v behind the clock", same, many, earliest, latest)
}
