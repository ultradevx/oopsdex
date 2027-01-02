package clipboard

import (
	"context"
	"os"
	"os/exec"
	"sync/atomic"
	"testing"
	"time"
)

// TestWatch needs the real clipboard, and replaces what is in it. So it only runs in CI.
func TestWatch(t *testing.T) {
	if os.Getenv("CI") == "" {
		t.Skip("it would replace what you copied")
	}
	set := func(script, text string) {
		t.Helper()
		cmd := exec.Command("powershell", "-NoProfile", "-STA", "-Command", script)
		cmd.Env = append(os.Environ(), "OOPSDEX_TEXT="+text)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Skipf("this computer has no clipboard: %v\n%s", err, out)
		}
	}
	const normal = "Set-Clipboard -Value $env:OOPSDEX_TEXT"
	// Like a password manager does it.
	const secret = "Add-Type -AssemblyName System.Windows.Forms; $d = New-Object System.Windows.Forms.DataObject; $d.SetText($env:OOPSDEX_TEXT); " +
		"$d.SetData('ExcludeClipboardContentFromMonitorProcessing', (New-Object IO.MemoryStream(,[byte[]](0,0,0,0)))); [System.Windows.Forms.Clipboard]::SetDataObject($d, $true)"

	var wanted atomic.Bool
	wanted.Store(true)
	got, ended := make(chan string, 100), make(chan error, 1)
	ctx, stop := context.WithCancel(context.Background())
	defer stop()
	go func() { ended <- Watch(ctx, wanted.Load, func(text string) { got <- text }) }()
	time.Sleep(time.Second)
	// next gives the next text that isn't the one from before: Windows can tell one change twice.
	next := func(wait time.Duration, before string) string {
		end := time.After(wait)
		for {
			select {
			case text := <-got:
				if text != before {
					return text
				}
			case <-end:
				return ""
			}
		}
	}

	set(normal, "one ü")
	if text := next(5*time.Second, ""); text != "one ü" {
		t.Errorf("got %q", text)
	}
	set(secret, "my password")
	if text := next(2*time.Second, "one ü"); text != "" {
		t.Errorf("it read %q, which is private", text)
	}
	wanted.Store(false)
	set(normal, "two")
	if text := next(2*time.Second, "one ü"); text != "" {
		t.Errorf("nobody wants it, but it read %q", text)
	}
	wanted.Store(true)
	set(normal, "three")
	if text := next(5*time.Second, ""); text != "three" {
		t.Errorf("got %q", text)
	}
	if err := Empty("another text"); err != nil {
		t.Error(err)
	}
	if text, err := Read(); err != nil || text != "three" {
		t.Errorf("Empty took something else away: %q, %v", text, err)
	}
	if err := Empty("three"); err != nil {
		t.Error(err)
	}
	if text, err := Read(); err == nil {
		t.Errorf("the clipboard still has %q", text)
	}

	stop()
	select {
	case err := <-ended:
		if err != nil {
			t.Error(err)
		}
	case <-time.After(5 * time.Second):
		t.Error("it doesn't end")
	}
}
