package startup

import (
	"slices"
	"testing"

	"golang.org/x/sys/windows/registry"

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

	// Somebody turns it off in the Task Manager.
	key, _, err := registry.CreateKey(registry.CURRENT_USER, approvedKey, registry.SET_VALUE)
	if err != nil {
		t.Fatal(err)
	}
	defer key.Close()
	t.Cleanup(func() { place.turnOn() })
	if err := key.SetBinaryValue(place.name, []byte{3, 0, 0, 0, 0x10, 0x5a, 0x31, 0x9c, 0x2e, 0x7b, 0xdc, 1}); err != nil {
		t.Fatal(err)
	}
	starts, _ = guard.Starts()
	if !slices.ContainsFunc(starts, func(start guard.Start) bool { return start.Name == place.name && start.Off }) {
		t.Error("package guard doesn't see that it is off")
	}
	if s.On() || !s.Has() {
		t.Error("it must be off, and still be there")
	}
	if err := s.Set(true); err != nil || !s.On() {
		t.Errorf("it isn't on again: %v", err)
	}
	starts, _ = guard.Starts()
	if slices.ContainsFunc(starts, func(start guard.Start) bool { return start.Name == place.name && start.Off }) {
		t.Error("package guard still says that it is off")
	}
}
