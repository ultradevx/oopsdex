//go:build !windows

package guard

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// TestScanWithClamAV asks the real clamscan, if it is installed. It gets a list with one sign that this test
// made up, so no malware is needed. In the place of the service, there is a program that finds nothing, as the
// real service does with these files.
func TestScanWithClamAV(t *testing.T) {
	real, err := exec.LookPath("clamscan")
	if err != nil {
		t.Skip("ClamAV isn't installed")
	}
	const sign = "a harmless sign of the tests of Oopsdex"
	folder := t.TempDir()
	list := filepath.Join(folder, "test.ndb")
	if err := os.WriteFile(list, []byte("Win.Malware.Lumma-10012345-0:0:*:"+hex.EncodeToString([]byte(sign))+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("CLAMSCAN", real)
	t.Setenv("CLAMSCAN_LIST", list)
	clam(t, map[string]string{"clamdscan": "exit 0", "clamscan": `exec "$CLAMSCAN" --database="$CLAMSCAN_LIST" "$@"`})

	archive := func(files int, zeros int64, end string) string {
		var b bytes.Buffer
		z := zip.NewWriter(&b)
		for i := range files {
			if _, err := z.Create(fmt.Sprint(i)); err != nil {
				t.Fatal(err)
			}
		}
		w, err := z.Create("setup.exe")
		if err != nil {
			t.Fatal(err)
		}
		io.CopyN(w, zeroes{}, zeros)
		io.WriteString(w, end)
		z.Close()
		return b.String()
	}
	for name, tt := range map[string]struct {
		data  string
		found bool
	}{
		"nothing.exe": {"hello", false},
		"setup.exe":   {sign, true},
		"many.zip":    {archive(10050, 0, sign), true},
		"late.zip":    {archive(0, 150<<20, sign), true},
		"fine.zip":    {archive(3, 10, "hello"), false},
		"x: Win.Ransomware.Akira-1-0 FOUND\nb.exe": {sign, true},
	} {
		file := filepath.Join(folder, name)
		if err := os.WriteFile(file, []byte(tt.data), 0o600); err != nil {
			t.Fatal(err)
		}
		s := scan(context.Background(), file, int64(len(tt.data)))
		if !s.Looked || s.Found != tt.found || s.Found && !strings.HasPrefix(names(s), "Win.Malware.Lumma-10012345-0") {
			t.Errorf("%q: %+v", name, s)
		}
	}
}

type zeroes struct{}

func (zeroes) Read(b []byte) (int, error) { clear(b); return len(b), nil }
