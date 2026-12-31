package startup

import (
	"slices"
	"testing"

	"github.com/ultradevx/oopsdex/internal/guard"
)

// TestGuardSeesIt writes a real value with a name of its own, and reads it with the real code of
// package guard.
func TestGuardSeesIt(t *testing.T) {
	place := value{runKey, "Oopsdex test"}
	s := onWindows(`C:\Program Files\Oopsdex test\Oopsdex.exe`, place)
	t.Cleanup(func() {
		if err := s.Set(false); err != nil || s.On() {
			t.Errorf("the value is still there: %v", err)
		}
	})
	if err := s.Set(true); err != nil || !s.On() {
		t.Fatalf("the value isn't there: %v", err)
	}
	starts, _ := guard.Starts()
	if !slices.ContainsFunc(starts, func(start guard.Start) bool {
		if start.Name != place.name {
			return false
		}
		start.Name = name
		return s.Mine(start)
	}) {
		t.Error("package guard doesn't see the entry")
	}
}
