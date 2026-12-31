package guard

import (
	"os"
	"path/filepath"
	"testing"

	"golang.org/x/sys/windows"
)

// Notepad has no signature inside. Only a catalog of Windows has one for it.
func TestCatalogSignature(t *testing.T) {
	system, err := windows.GetSystemDirectory()
	if err != nil {
		t.Fatal(err)
	}
	notepad := filepath.Join(system, "notepad.exe")
	data, err := os.ReadFile(notepad)
	if err != nil {
		t.Fatal("no file with a catalog to test with:", err)
	}
	if signed, maker := signature(notepad); signed != Valid || maker == "" {
		t.Errorf("Notepad: got %v, %q, want a valid signature with its maker", signed, maker)
	}

	// The same file somewhere else is still the same file. A changed one isn't.
	copied := filepath.Join(t.TempDir(), "notepad.exe")
	if err := os.WriteFile(copied, data, 0o755); err != nil {
		t.Fatal(err)
	}
	if signed, _ := signature(copied); signed != Valid {
		t.Errorf("a copy of Notepad: got %v", signed)
	}
	data[len(data)/2] ^= 1
	if err := os.WriteFile(copied, data, 0o755); err != nil {
		t.Fatal(err)
	}
	if signed, maker := signature(copied); signed != Unsigned || maker != "" {
		t.Errorf("a changed copy: got %v, %q, want no signature", signed, maker)
	}
}
