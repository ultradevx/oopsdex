package guard

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// A scan and Home look for ClamAV in the same way. Otherwise Home says that there is none while a scan uses it.
func TestSameAntivirus(t *testing.T) {
	folder := t.TempDir()
	t.Setenv("PATH", folder)
	l := thisLinux()
	l.root = t.TempDir() // without the antivirus programs and the lists of this computer
	for _, name := range []string{"clamscan", "clamdscan"} {
		if installed(name) != "" {
			t.Skip("this computer has ClamAV")
		}
	}
	says := func() string { a := l.antivirus(context.Background()); return a.name + ": " + a.text + " " + a.reason }
	if got := says(); hasScanner() || !strings.Contains(got, "found none") {
		t.Errorf("without one: %v, %q", hasScanner(), got)
	}
	program := filepath.Join(folder, "clamscan")
	if err := os.WriteFile(program, []byte("#!/bin/sh\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	if got := says(); !hasScanner() || !strings.HasPrefix(got, clamName) {
		t.Errorf("with %s: %v, %q", program, hasScanner(), got)
	}
}
