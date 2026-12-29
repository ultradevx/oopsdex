package clipboard

import (
	"os"
	"os/exec"
	"testing"
)

// TestRead needs the real clipboard, and replaces what is in it. So it only runs in CI.
func TestRead(t *testing.T) {
	if os.Getenv("CI") == "" {
		t.Skip("it would replace what you copied")
	}
	const want = "Fehler: \"größer\"\r\n  at 1"
	set := exec.Command("powershell", "-NoProfile", "-Command", "Set-Clipboard -Value $env:OOPSDEX_TEXT")
	set.Env = append(os.Environ(), "OOPSDEX_TEXT="+want)
	if out, err := set.CombinedOutput(); err != nil {
		t.Skipf("this computer has no clipboard: %v\n%s", err, out)
	}
	if got, err := Read(); err != nil || got != want {
		t.Errorf("got %q, %v, want %q", got, err, want)
	}
}
