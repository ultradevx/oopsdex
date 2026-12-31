//go:build !windows

package guard

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// clam puts small scripts in the place of the programs of ClamAV.
func clam(t *testing.T, programs map[string]string) {
	t.Helper()
	folder := t.TempDir()
	for name, script := range programs {
		if err := os.WriteFile(filepath.Join(folder, name), []byte("#!/bin/sh\n"+script), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("PATH", folder)
	for _, name := range []string{"clamscan", "clamdscan"} {
		if program := installed(name); program != "" && programs[name] == "" {
			t.Skipf("%s is on this computer, outside of PATH", program)
		}
	}
}

func TestScan(t *testing.T) {
	// The last argument is the file.
	const last = `for file; do :; done
`
	const found = last + `echo "$file: Win.Malware.Lumma-10012345-0 FOUND"; exit 1`
	file := filepath.Join(t.TempDir(), "-x $(touch pwned); a.exe")
	if err := os.WriteFile(file, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	for what, tt := range map[string]struct {
		programs      map[string]string
		size          int64
		looked, found bool
		problem       string
	}{
		"nothing installed":       {nil, 1, false, false, "isn't installed"},
		"clamscan finds it":       {map[string]string{"clamscan": found}, 1, true, true, ""},
		"clamscan finds nothing":  {map[string]string{"clamscan": "exit 0"}, 1, true, false, ""},
		"clamscan has no list":    {map[string]string{"clamscan": "echo no list >&2; exit 2"}, 1, false, false, "freshclam"},
		"the service finds it":    {map[string]string{"clamdscan": found, "clamscan": "exit 0"}, 1, true, true, ""},
		"the service is off":      {map[string]string{"clamdscan": "exit 2", "clamscan": found}, 1, true, true, ""},
		"only the service":        {map[string]string{"clamdscan": "exit 2"}, 1, false, false, "no answer"},
		"too big for the service": {map[string]string{"clamdscan": "exit 0", "clamscan": found}, 30 << 20, true, true, ""},
		"only the service, big":   {map[string]string{"clamdscan": "exit 0"}, 30 << 20, false, false, "too big"},
		"too big":                 {map[string]string{"clamscan": "exit 0"}, 3000 << 20, false, false, "too big"},
		"it can't start":          {map[string]string{"clamscan": "kill -9 $$"}, 1, false, false, "couldn't start"},
		"a file and no option":    {map[string]string{"clamscan": last + `case "$file" in /*"-x $(printf '$')(touch pwned); a.exe") exit 0;; esac; exit 2`}, 1, true, false, ""},
	} {
		t.Run(what, func(t *testing.T) {
			clam(t, tt.programs)
			s := scan(context.Background(), file, tt.size)
			if s.Looked != tt.looked || s.Found != tt.found || !strings.Contains(s.Problem, tt.problem) || (s.Problem == "") == !tt.looked {
				t.Errorf("%+v", s)
			}
		})
	}
}

func TestScanStops(t *testing.T) {
	clam(t, map[string]string{"clamscan": "while :; do :; done"})
	ctx, stop := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer stop()
	start := time.Now()
	if s := scan(ctx, "/x", 1); s.Looked || s.Found {
		t.Errorf("%+v", s)
	}
	if took := time.Since(start); took > 10*time.Second {
		t.Errorf("it took %v", took)
	}
}
