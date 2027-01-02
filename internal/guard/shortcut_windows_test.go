//go:build windows

package guard

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// TestRealShortcut makes shortcuts with Windows itself. The test never keeps them, because Windows writes the name of
// the computer and the number of its drive in them.
func TestRealShortcut(t *testing.T) {
	powershell, err := exec.LookPath("powershell.exe")
	if err != nil {
		t.Skip("PowerShell isn't there")
	}
	signs := shortcutSigns(t)
	read := func(target, args string) (Shortcut, []string, []string) {
		t.Helper()
		file := filepath.Join(t.TempDir(), "a.lnk")
		cmd := exec.Command(powershell, "-NoProfile", "-NonInteractive", "-Command",
			`$s = (New-Object -ComObject WScript.Shell).CreateShortcut($env:OOPSDEX_LNK); $s.TargetPath = $env:OOPSDEX_TARGET; $s.Arguments = $env:OOPSDEX_ARGS; $s.Save()`)
		cmd.Env = append(os.Environ(), "OOPSDEX_LNK="+file, "OOPSDEX_TARGET="+target, "OOPSDEX_ARGS="+args)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("%v: %s", err, out)
		}
		data, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		s, warnings, unread, ok := shortcutOf(bytes.NewReader(data), int64(len(data)), signs)
		if !ok {
			t.Fatalf("Windows made no shortcut for %s", target)
		}
		return s, warningIDs(warnings), unread
	}

	windows := os.Getenv("SystemRoot")
	spaces := strings.Repeat(" ", 500)
	ps := filepath.Join(windows, `System32\WindowsPowerShell\v1.0\powershell.exe`)
	s, ids, unread := read(ps, spaces+psBad)
	if len(s.Programs) != 1 || !strings.EqualFold(s.Programs[0], ps) || s.Arguments != spaces+psBad || len(unread) > 0 ||
		!slices.Contains(ids, "guard/install/downloads-and-runs") || !slices.Contains(ids, "shortcut-spaces") || slices.Contains(ids, "shortcut-programs") {
		t.Errorf("got %q, %q, %q and %q", s.Programs, s.Arguments, ids, unread)
	}
	s, ids, unread = read(`%windir%\notepad.exe`, "")
	if len(s.Programs) != 1 || !strings.EqualFold(s.Programs[0], filepath.Join(windows, "notepad.exe")) || len(ids) > 0 || len(unread) > 0 {
		t.Errorf("%%windir%%: got %q, %q and %q", s.Programs, ids, unread)
	}
}
