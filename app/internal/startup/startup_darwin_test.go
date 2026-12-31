package startup

import (
	"slices"
	"testing"

	"github.com/ultradevx/oopsdex/internal/guard"
)

// TestGuardSeesIt writes the real entry, and reads it with the real code of package guard.
func TestGuardSeesIt(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	s, err := onThisSystem("/Applications/R&D/Oopsdex.app/Contents/MacOS/Oopsdex")
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Set(true); err != nil {
		t.Fatal(err)
	}
	if starts, _ := guard.Starts(); !slices.ContainsFunc(starts, s.Mine) {
		t.Errorf("package guard doesn't see the entry: %+v", starts)
	}
}
