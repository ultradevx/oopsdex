package guard

import (
	"os"
	"path/filepath"
	"testing"

	"golang.org/x/sys/unix"
)

func TestOriginOf(t *testing.T) {
	file := filepath.Join(t.TempDir(), "a")
	if err := os.WriteFile(file, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if got := originOf(file); got != (Origin{}) {
		t.Errorf("a file of this computer: %+v", got)
	}
	if err := unix.Setxattr(file, "user.xdg.origin.url", []byte("https://example.com/setup.AppImage"), 0); err != nil {
		t.Skipf("this disk can't keep attributes: %v", err)
	}
	if got := originOf(file); got != (Origin{Internet: true, URL: "https://example.com/setup.AppImage"}) {
		t.Errorf("a download: %+v", got)
	}
}
