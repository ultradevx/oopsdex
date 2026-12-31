package guard

import (
	"archive/zip"
	"bytes"
	"context"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestScanWithDefender asks the real Microsoft Defender. The file is no malware: it's the EICAR test file, which
// all makers of antivirus programs agreed on. On your own computer, Defender would warn you about it, so
// this test only runs on GitHub, or if you ask for it:
//
//	$env:OOPSDEX_TEST_DEFENDER = "1"; go test -v -run TestScanWithDefender ./internal/guard
func TestScanWithDefender(t *testing.T) {
	if os.Getenv("OOPSDEX_TEST_DEFENDER") == "" {
		t.Skip("OOPSDEX_TEST_DEFENDER isn't set")
	}
	// In parts, so no antivirus program stops at this file or at the program of the tests.
	eicar := strings.Join([]string{`X5O!P%@AP[4\PZX54(P^)`, `7CC)7}$EICAR-STANDARD`, `-ANTIVIRUS-TEST`, `-FILE!$H+H*`}, "")
	var archive bytes.Buffer
	z := zip.NewWriter(&archive)
	w, err := z.Create("inside.com")
	if err != nil {
		t.Fatal(err)
	}
	io.WriteString(w, eicar)
	z.Close()

	folder := t.TempDir()
	for name, tt := range map[string]struct {
		data  string
		found bool
	}{
		"hello.txt":       {"hello", false},
		"test.com":        {eicar, true},
		"a b (1) & c.com": {eicar, true},
		"测试.com":          {eicar, true},
		"archive.zip":     {archive.String(), true},
	} {
		file := filepath.Join(folder, name)
		if err := os.WriteFile(file, []byte(tt.data), 0o600); err != nil {
			t.Fatal(err)
		}
		out, code, err := ask(context.Background(), defender(), "-Scan", "-ScanType", "3", "-File", file, "-DisableRemediation")
		t.Logf("%s: exit code %d, %v\n%q", name, code, err, out)
		s := scan(context.Background(), file, int64(len(tt.data)))
		t.Logf("%+v", s)
		if !s.Looked || s.Found != tt.found {
			t.Errorf("%s: %+v", name, s)
		}
		if _, err := os.Stat(file); err != nil {
			t.Errorf("%s: Defender took the file away: %v", name, err)
		}
	}
}
