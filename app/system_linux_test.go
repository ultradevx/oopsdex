package main

import (
	"os"
	"path/filepath"
	"testing"
)

// On X11, the window with its own bar jumps away. GTK decides which one it is.
func TestOwnBar(t *testing.T) {
	folder := t.TempDir()
	for _, test := range []struct {
		name, backend, screen, file string
		want                        bool
	}{
		{"X11", "", "", "", false},
		{"Wayland", "", "wayland-1", "wayland-1", true},
		{"Wayland without the variable", "", "", "wayland-0", true},
		{"an old variable", "", "wayland-1", "", false},
		{"somebody wants X11", "x11", "", "wayland-0", false},
		{"somebody wants Wayland", "wayland,x11", "wayland-1", "wayland-1", true},
	} {
		run := filepath.Join(folder, test.name)
		os.Mkdir(run, 0o700)
		if test.file != "" {
			os.WriteFile(filepath.Join(run, test.file), nil, 0o600)
		}
		t.Setenv("XDG_RUNTIME_DIR", run)
		t.Setenv("GDK_BACKEND", test.backend)
		t.Setenv("WAYLAND_DISPLAY", test.screen)
		if got := ownBar(); got != test.want {
			t.Errorf("%s: got %v", test.name, got)
		}
	}
	t.Setenv("GDK_BACKEND", "")
	t.Setenv("XDG_RUNTIME_DIR", "")
	if ownBar() {
		t.Error("without a folder for Wayland, it is X11")
	}
}
