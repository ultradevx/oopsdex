package guard

import (
	"bufio"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

// TestWaits is the program that startExample starts. It does nothing for a minute.
func TestWaits(t *testing.T) {
	if os.Getenv("OOPSDEX_TEST_WAITS") == "" {
		t.Skip("only for startExample")
	}
	os.Stdout.WriteString("ready\n")
	time.Sleep(time.Minute)
}

// startExample starts a copy of this test program from a new file, because "sleep" is no program of its own on every Linux.
func startExample(t *testing.T, name string) (file string, pid int) {
	t.Helper()
	own, err := os.Executable()
	if err != nil {
		t.Skip(err)
	}
	data, err := os.ReadFile(own)
	if err != nil {
		t.Skip(err)
	}
	file = filepath.Join(folderExample(t, nil), name)
	if err := os.WriteFile(file, data, 0o700); err != nil {
		t.Fatal(err)
	}
	program := exec.Command(file, "-test.run=^TestWaits$")
	program.Env = append(os.Environ(), "OOPSDEX_TEST_WAITS=1")
	out, err := program.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := program.Start(); err != nil {
		t.Skip(err)
	}
	t.Cleanup(func() { program.Process.Kill(); program.Wait() })
	if line, err := bufio.NewReader(out).ReadString('\n'); line != "ready\n" {
		t.Fatalf("the example doesn't run: %q %v", line, err)
	}
	return file, program.Process.Pid
}

// Malware often deletes its own file. The program still runs, so Oopsdex shows it to the antivirus program.
func TestScanDeletedProgram(t *testing.T) {
	file, pid := startExample(t, "helper")
	os.Remove(file)
	s, o := scanExample(t)
	s.running = func() (list []process, unread []string) {
		return []process{{pid: pid, file: file, link: procFile(pid, "exe"), deleted: true}, {pid: pid, file: file, link: procFile(pid, "exe"), deleted: true}}, nil
	}
	asked := ""
	for _, bad := range []bool{true, false} {
		s.many = func(_ context.Context, q questions) {
			for _, it := range q.items {
				asked = it.path()
				if data, err := os.ReadFile(asked); err != nil || !strings.HasPrefix(string(data), "\x7fELF") {
					t.Errorf("the antivirus program can't read it: %v", err)
				}
				answer := Scan{By: "Test", Looked: true, Found: bad}
				if bad {
					answer.Threats = []Threat{{Name: "Trojan:Win32/LummaStealer.A!MTB"}}
				}
				q.answer(it, answer)
			}
		}
		r := s.quick(context.Background(), o)
		if p := r.Parts[1]; p.Total != 1 || p.Scanned != 1 || (r.Result() == Malware) != bad || strings.HasPrefix(asked, file) {
			t.Errorf("%s: %+v", r.Result(), p)
		}
		if !bad {
			continue
		}
		p := r.Findings[0].Program
		if !p.Deleted || p.File != file || p.SHA256 == "" || p.CanMove() != ErrOnlyRuns || p.Scan.Threats[0].Family == nil {
			t.Errorf("%+v", p)
		}
		if steps := r.Findings[0].Do(o.Families); !strings.Contains(steps, "Its file was deleted already") || strings.Contains(steps, "Move it into the quarantine") {
			t.Errorf("%s", steps)
		}
	}
	// It ended before Oopsdex could look at it.
	s.running = func() ([]process, []string) {
		return []process{{pid: 1, file: file, link: "/proc/nobody/exe", deleted: true}}, nil
	}
	if r := s.quick(context.Background(), o); r.Parts[1].Total != 0 || len(r.Parts[1].Missed) != 0 {
		t.Errorf("%+v", r.Parts[1])
	}
}

// A program that runs without its file gets the same warnings about its name as a file.
func TestScanRunningFakeName(t *testing.T) {
	file, pid := startExample(t, "svchost.exe")
	os.Remove(file)
	s, o := scanExample(t)
	s.running = func() ([]process, []string) {
		return []process{{pid: pid, file: file, link: procFile(pid, "exe"), deleted: true}}, nil
	}
	r := s.quick(context.Background(), o)
	if len(r.Findings) != 1 || r.Findings[0].Program == nil ||
		!slices.ContainsFunc(r.Findings[0].Program.Warnings, func(w Warning) bool { return w.ID == systemNameID }) {
		t.Errorf("%+v", r.Findings)
	}
}

func TestDeletedText(t *testing.T) {
	if text := deletedText(ReasonDeleted, "/usr/lib/firefox/firefox"); text != deletedUpdate {
		t.Errorf("a program of the system: %q", text)
	}
	if text := deletedText(ReasonDeleted, "/tmp/.x/helper"); text != "" || !ReasonDeleted.Open() {
		t.Errorf("a program from a strange place: %q", text)
	}
}
