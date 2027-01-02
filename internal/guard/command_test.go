//go:build !windows

package guard

import (
	"strings"
	"testing"
	"time"
)

func TestSlowCommand(t *testing.T) {
	if out, err := output(nil, "echo", "yes"); err != nil || strings.TrimSpace(string(out)) != "yes" {
		t.Errorf("got %q, %v", out, err)
	}
	if _, err := output(nil, "false"); err == nil || err == errSlow {
		t.Errorf("a command that fails: got %v", err)
	}
	before := longest
	longest = 100 * time.Millisecond
	defer func() { longest = before }()
	began := time.Now()
	// The second sleep goes on after the first one is ended, and still has the output open.
	if _, err := output(nil, "sh", "-c", "sleep 20 & sleep 20"); err != errSlow {
		t.Errorf("got %v", err)
	}
	if took := time.Since(began); took > 10*time.Second {
		t.Errorf("it waited %v", took)
	}
}
