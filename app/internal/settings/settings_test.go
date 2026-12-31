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

// The files of the first version have none of the new keys. Somebody could also have written nonsense
// into a file.
func TestOtherFiles(t *testing.T) {
	file := filepath.Join(t.TempDir(), "app.json")
	for _, test := range []struct {
		content, look string
		asked         bool
	}{
		{`{"asked": true, "startup": "/usr/bin/oopsdex-app", "told": true, "extensions": ["Cursor: a.b 1"], "zoom": 1.25}`, "", true},
		{`{"asked": true, "look": "dark", "onlyWarnings": true}`, Dark, true},
		{`{"asked": true, "look": "\"><script>", "later": {}}`, "", true},
		{`{"asked": true, "look": 7}`, "", false},
		{`[]`, "", false},
		{``, "", false},
	} {
		if err := os.WriteFile(file, []byte(test.content), 0o600); err != nil {
			t.Fatal(err)
		}
		s := Open(file)
		if s.Look != test.look || s.Asked != test.asked {
			t.Errorf("%s: got %+v", test.content, s)
		}
		if s.Look = Light; s.Save() != nil || Open(file).Look != Light {
			t.Errorf("%s: it can't save after that", test.content)
		}
	}
}
