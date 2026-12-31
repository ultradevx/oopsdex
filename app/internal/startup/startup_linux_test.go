package startup

import (
	"testing"

	"github.com/ultradevx/oopsdex/internal/guard"
)

// TestGuardSeesIt writes the real entry, and reads it with the real code of package guard.
func TestGuardSeesIt(t *testing.T) {
	config := t.TempDir()
	t.Setenv("HOME", t.TempDir())
	t.Setenv("XDG_CONFIG_HOME", config)
	for _, program := range []string{"/usr/bin/oopsdex-app", "/home/sara/My Apps/100% $new/Oopsdex.AppImage"} {
		s, err := onThisSystem(program)
		if err != nil {
			t.Fatal(err)
		}
		if err := s.Set(true); err != nil {
			t.Fatal(err)
		}
		starts, _ := guard.Starts()
		found := 0
		for _, start := range starts {
			if s.Mine(start) {
				found++
			}
		}
		if found != 1 {
			t.Errorf("%s: package guard sees the entry %d times: %+v", program, found, starts)
		}
	}
}
