package main

import (
	"bytes"
	"debug/macho"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"
)

// TestJoin builds a small Go program for both chips of macOS, joins them, and reads the result
// back with Go's own reader of universal programs.
func TestJoin(t *testing.T) {
	if testing.Short() {
		t.Skip("builds programs")
	}
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module hello\n\ngo 1.24\n"), 0o644)
	os.WriteFile(filepath.Join(dir, "main.go"), []byte("package main\n\nfunc main() { println(\"hello\") }\n"), 0o644)
	var programs []string
	for _, arch := range []string{"amd64", "arm64"} {
		out := filepath.Join(dir, "hello_"+arch)
		build := exec.Command("go", "build", "-o", out, ".")
		build.Dir = dir
		build.Env = append(os.Environ(), "GOOS=darwin", "GOARCH="+arch, "CGO_ENABLED=0")
		if msg, err := build.CombinedOutput(); err != nil {
			t.Fatalf("%v: %s", err, msg)
		}
		programs = append(programs, out)
	}

	universal := filepath.Join(dir, "hello")
	if err := join(universal, programs); err != nil {
		t.Fatal(err)
	}
	fat, err := macho.OpenFat(universal)
	if err != nil {
		t.Fatalf("Go can't read the universal program: %v", err)
	}
	defer fat.Close()
	if len(fat.Arches) != 2 || fat.Arches[0].Cpu != macho.CpuAmd64 || fat.Arches[1].Cpu != macho.CpuArm64 {
		t.Fatalf("expected Intel and Apple chips, got %+v", fat.Arches)
	}
	data, _ := os.ReadFile(universal)
	for i, arch := range fat.Arches {
		if arch.Offset%(1<<arch.Align) != 0 {
			t.Errorf("program %d isn't aligned to 2^%d", i, arch.Align)
		}
		want, _ := os.ReadFile(programs[i])
		if !bytes.Equal(data[arch.Offset:arch.Offset+arch.Size], want) {
			t.Errorf("program %d isn't copied unchanged", i)
		}
	}
	// Windows has no permission to run a file.
	if info, _ := os.Stat(universal); runtime.GOOS != "windows" && info.Mode()&0o111 == 0 {
		t.Error("the universal program must be executable")
	}

	if err := join(filepath.Join(dir, "twice"), []string{programs[0], programs[0]}); err == nil {
		t.Error("two programs for the same chip must be refused")
	}
	if err := join(filepath.Join(dir, "wrong"), []string{filepath.Join(dir, "main.go"), programs[1]}); err == nil {
		t.Error("a file that isn't a program for macOS must be refused")
	}
}
