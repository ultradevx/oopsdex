package settings

import (
	"os"
	"path/filepath"
	"testing"
)

func TestSettings(t *testing.T) {
	file := filepath.Join(t.TempDir(), "oopsdex", "app.json")
	s := Open(file)
	if s.Asked || s.Told || s.Startup != "" {
		t.Errorf("the first start knows something already: %+v", s)
	}
	s.Asked, s.Startup = true, "/usr/bin/oopsdex-app"
	if err := s.Save(); err != nil {
		t.Fatal(err)
	}
	if again := Open(file); !again.Asked || again.Told || again.Startup != s.Startup {
		t.Errorf("got %+v, want %+v", again, s)
	}
	os.WriteFile(file, []byte(`{"asked": true, "told`), 0o600)
	if broken := Open(file); broken.Asked || broken.file != file {
		t.Errorf("a broken file isn't the first start: %+v", broken)
	}
}
