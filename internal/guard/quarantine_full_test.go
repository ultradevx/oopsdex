package guard

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestQuarantineFullDisk needs an empty disk of 1 MB, so it only runs if somebody gives it one. On Linux:
//
//	unshare -rm sh -c 'mount -t tmpfs -o size=1m tmpfs /mnt && OOPSDEX_SMALL_DISK=/mnt go test -run FullDisk ./internal/guard'
func TestQuarantineFullDisk(t *testing.T) {
	disk := os.Getenv("OOPSDEX_SMALL_DISK")
	if disk == "" {
		t.Skip("there is no small disk")
	}
	ctx := context.Background()
	big := strings.Repeat("0123456789abcdef", 40_000) // two of them don't fit
	file, filler := filepath.Join(disk, "d", "big.exe"), filepath.Join(disk, "filler")
	if err := os.MkdirAll(filepath.Dir(file), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, []byte(big), 0o600); err != nil {
		t.Fatal(err)
	}
	only := func(what, name string) {
		t.Helper()
		if got := everything(t, disk); len(got) != 1 || got[name] != big {
			t.Errorf("%s: %d files on the disk", what, len(got))
		}
	}

	q, err := OpenQuarantine(filepath.Join(disk, "data"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err = q.Move(ctx, examined(t, file)); !errors.Is(err, ErrNoSpace) {
		t.Errorf("move: %v", err)
	}
	only("move", "d/big.exe")

	// Now the quarantine is on another disk, and there is no room for the way back.
	if q, err = OpenQuarantine(filepath.Join(t.TempDir(), "data")); err != nil {
		t.Fatal(err)
	}
	k, err := q.Move(ctx, examined(t, file))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filler, []byte(big), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err = q.Restore(ctx, k.ID); !errors.Is(err, ErrNoSpace) {
		t.Errorf("restore: %v", err)
	}
	only("restore", "filler")
	if err := os.Truncate(filler, 0); err != nil {
		t.Fatal(err)
	}
	if _, err = q.Restore(ctx, k.ID); err != nil || everything(t, disk)["d/big.exe"] != big {
		t.Errorf("restore with room: %v", err)
	}
}
