package clipboard

import (
	"os"
	"testing"
)

// TestWrite needs the real clipboard, and replaces what is in it. So it only runs in CI.
func TestWrite(t *testing.T) {
	if os.Getenv("CI") == "" {
		t.Skip("it would replace what you copied")
	}
	if err := Write("1. Größer:\n   `php artisan`\r\n"); err != nil {
		t.Skipf("this computer has no clipboard: %v", err)
	}
	if got, err := Read(); err != nil || got != "1. Größer:\r\n   `php artisan`\r\n" {
		t.Errorf("got %q, %v", got, err)
	}
	if Write("a\x00b") == nil {
		t.Error("a text with a zero would end there")
	}
}
