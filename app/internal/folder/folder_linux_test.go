package folder

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// A $ in a path is only a letter. Next to the folder is a program with the name that the path would
// have if $x were a variable: it must never get to the file manager.
func TestShow(t *testing.T) {
	t.Setenv("DBUS_SESSION_BUS_ADDRESS", "unix:path=/nowhere")
	home, tools := t.TempDir(), t.TempDir()
	got := filepath.Join(tools, "got.txt")
	os.WriteFile(filepath.Join(tools, "xdg-open"), []byte("#!/bin/sh\nprintf '%s' \"$1\" > '"+got+"'\n"), 0o755)
	t.Setenv("PATH", tools+":/usr/bin:/bin")
	folder := filepath.Join(home, "tool$x & more")
	program := filepath.Join(folder, "run")
	if err := os.Mkdir(folder, 0o700); err != nil {
		t.Fatal(err)
	}
	for _, file := range []string{program, filepath.Join(home, "tool")} {
		if err := os.WriteFile(file, nil, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := Show(program); err != nil {
		t.Fatal(err)
	}
	if data, _ := os.ReadFile(got); string(data) != folder {
		t.Errorf("it opens %q, want %q", data, folder)
	}
	if err := Show(filepath.Join(program, "x")); err == nil {
		t.Error("it opens a program as if it were a folder")
	}
	os.WriteFile(filepath.Join(tools, "xdg-open"), []byte("#!/bin/sh\nexit 3\n"), 0o755)
	if err := Show(program); err == nil || !strings.Contains(err.Error(), "xdg-open") {
		t.Errorf("without a file manager: got %v", err)
	}
}
