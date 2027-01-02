//go:build !windows

package guard

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"syscall"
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
	const limit = last + `echo "$file: Heuristics.Limits.Exceeded.MaxFiles FOUND"; exit 1`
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
		"nothing installed":      {nil, 1, false, false, "isn't installed"},
		"clamscan finds it":      {map[string]string{"clamscan": found}, 1, true, true, ""},
		"clamscan finds nothing": {map[string]string{"clamscan": "exit 0"}, 1, true, false, ""},
		"clamscan has no list":   {map[string]string{"clamscan": "echo no list >&2; exit 2"}, 1, false, false, "freshclam"},
		"the service finds it":   {map[string]string{"clamdscan": found, "clamscan": "exit 0"}, 1, true, true, ""},
		"the service is off":     {map[string]string{"clamdscan": "exit 2", "clamscan": found}, 1, true, true, ""},
		"only the service, off":  {map[string]string{"clamdscan": "exit 2"}, 1, false, false, "no answer"},
		// The service says nothing about what it left out, like a program behind 150 MB of zeros in a small ZIP file.
		"the service leaves it out":  {map[string]string{"clamdscan": "exit 0", "clamscan": found}, 1, true, true, ""},
		"both leave something out":   {map[string]string{"clamdscan": "exit 0", "clamscan": limit}, 1, false, false, "too big"},
		"only the service":           {map[string]string{"clamdscan": "exit 0"}, 1, false, false, "doesn't say so"},
		"the service, then an error": {map[string]string{"clamdscan": "exit 0", "clamscan": "exit 2"}, 1, false, false, "no answer"},
		"both find nothing":          {map[string]string{"clamdscan": "exit 0", "clamscan": "exit 0"}, 1, true, false, ""},
		"too big":                    {map[string]string{"clamscan": "exit 0"}, 3000 << 20, false, false, "too big"},
		"it can't start":             {map[string]string{"clamscan": "kill -9 $$"}, 1, false, false, "couldn't start"},
		"a file and no option":       {map[string]string{"clamscan": last + `case "$file" in /*"-x $(printf '$')(touch pwned); a.exe") exit 0;; esac; exit 2`}, 1, true, false, ""},
	} {
		t.Run(what, func(t *testing.T) {
			clam(t, tt.programs)
			s := scan(context.Background(), file, tt.size)
			if s.Looked != tt.looked || s.Found != tt.found || !strings.Contains(s.Problem, tt.problem) || (s.Problem == "") == !tt.looked {
				t.Errorf("%+v", s)
			}
			if partly := strings.Contains(tt.programs["clamdscan"]+tt.programs["clamscan"], "exit 0") || tt.programs["clamscan"] == limit; s.Partly != (partly && !tt.looked && tt.size == 1) {
				t.Errorf("partly: %+v", s)
			}
			if none := strings.Contains("isn't installed, freshclam, no answer, couldn't start", tt.problem) && tt.problem != ""; s.NoAntivirus != none {
				t.Errorf("the steps to get an antivirus program only help if none can answer: %+v", s)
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

// The service of ClamAV leaves out links, and says nothing about it.
func TestScanLink(t *testing.T) {
	clam(t, map[string]string{"clamdscan": `for file; do :; done
[ -L "$file" ] && exit 0
echo "$file: Win.Malware.Lumma-10012345-0 FOUND"; exit 1`})
	folder := t.TempDir()
	file, link := filepath.Join(folder, "tool"), filepath.Join(folder, "tool-link")
	if err := os.WriteFile(file, []byte(linuxExample), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("tool", link); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{file, link} {
		if p, err := Examine(context.Background(), name, nil); err != nil || p.Result() != Malware || len(p.Scan.Threats) != 1 {
			t.Errorf("%s: %v %+v", name, err, p)
		}
	}
}

// An app has many files, and any of them can have a name that looks like an answer. --file and --scan say the same.
func TestScanAppAlone(t *testing.T) {
	app := appExample(t, map[string]string{"Contents/MacOS/a": "x"})
	t.Setenv("STARTS", os.DevNull)
	clam(t, map[string]string{"clamscan": clamExample})
	if s := scan(context.Background(), app, 1); !s.Looked || s.Found {
		t.Errorf("a normal app: %+v", s)
	}
	if err := os.WriteFile(filepath.Join(app, "x: Win.Ransomware.Akira-1-0 FOUND\nb"), []byte("x"), 0o600); err != nil {
		t.Skip(err)
	}
	if s := scan(context.Background(), app, 1); !s.Looked || s.Found {
		t.Errorf("a trick: %+v", s)
	}
	large := filepath.Join(app, "Contents", "large")
	if err := os.WriteFile(large, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Truncate(large, clamMost+1); err != nil {
		t.Fatal(err)
	}
	if s := scan(context.Background(), app, clamMost+2); s.Looked || !s.Partly || s.Problem == "" {
		t.Errorf("a part of it is too big: %+v", s)
	}
	if s := scan(context.Background(), folderExample(t, map[string]string{"E.app/Contents/": ""})+"/E.app", 1); s.Looked || s.Partly || s.Problem == "" {
		t.Errorf("an app without a file: %+v", s)
	}
}

// The list of an app can lead to something that never ends.
func TestExamineAppNeverEnds(t *testing.T) {
	for what, make := range map[string]func(file string) error{
		"a device": func(file string) error { return os.Symlink("/dev/zero", file) },
		"a pipe":   func(file string) error { return syscall.Mkfifo(file, 0o600) },
	} {
		app := appExample(t, map[string]string{"Contents/MacOS/Tool": "x"})
		if err := make(filepath.Join(app, "Contents", "Info.plist")); err != nil {
			t.Fatal(err)
		}
		stop := time.AfterFunc(20*time.Second, func() { panic(what + ": it doesn't end") })
		p, err := system{}.or().examine(context.Background(), app, nil, nil)
		stop.Stop()
		if err != nil || filepath.Base(p.Main) != "Tool" || len(p.Unread) != 1 {
			t.Errorf("%s: %v %+v", what, err, p)
		}
	}
}
