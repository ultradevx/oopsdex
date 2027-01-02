package checkup

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/ultradevx/oopsdex/app/internal/remove"
	"github.com/ultradevx/oopsdex/app/internal/watch"
)

type start struct{ has, on bool }

func (s *start) Has() bool         { return s.has }
func (s *start) On() bool          { return s.on }
func (s *start) Set(on bool) error { s.on = on; return nil }

func good(t *testing.T) Options {
	t.Helper()
	dir := t.TempDir()
	for _, name := range []string{"Oopsdex.exe", remove.Uninstaller} {
		if err := os.WriteFile(filepath.Join(dir, name), make([]byte, 2000), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return Options{
		Version: "1.2.3", System: "windows", Program: remove.Program{Kind: remove.Installer, Place: filepath.Join(dir, "Oopsdex.exe")}, Config: filepath.Join(dir, "config"), Data: filepath.Join(dir, "data"),
		Health: func() watch.Health { return watch.Health{} }, Start: func() {}, Startup: &start{has: true, on: true}, Changed: func() {},
		Antivirus: func(context.Context) (string, bool, bool) { return "Norton 360", true, true }, Online: func(context.Context) (bool, bool) { return true, true }, Download: func() error { return nil },
	}
}

func TestEverythingWorks(t *testing.T) {
	c := New(good(t))
	if _, _, ok := c.Report(); ok || len(c.View().Checks) != 0 {
		t.Error("it looked at something before somebody asked")
	}
	c.Look(t.Context())
	v := c.View()
	if v.Title != "Oopsdex works" || len(v.Checks) != 7 || v.Looking {
		t.Errorf("got %+v", v)
	}
	for _, k := range v.Checks {
		if k.State != Good || k.Button != "" {
			t.Errorf("got %+v", k)
		}
	}
	text, name, ok := c.Report()
	if !ok || !strings.HasSuffix(name, ".txt") || !strings.Contains(text, "Oopsdex 1.2.3 on windows") || strings.Contains(text, filepath.Dir(c.o.Config)) {
		t.Errorf("got %s: %s", name, text)
	}
	if left, _ := filepath.Glob(filepath.Join(c.o.Config, ".checkup-*")); len(left) != 0 {
		t.Errorf("it left %v", left)
	}
}

// Each problem has one line, and a sentence that says what to do.
func TestProblems(t *testing.T) {
	for id, try := range map[string]struct {
		state  State
		button string
		does   func(*Options)
	}{
		"files":     {Bad, "Get the installer", func(o *Options) { os.Remove(filepath.Join(filepath.Dir(o.Program.Place), remove.Uninstaller)) }},
		"watching":  {Look, "Watch again", func(o *Options) { o.Health = func() watch.Health { return watch.Health{Stopped: true} } }},
		"starts":    {Look, "Turn it on", func(o *Options) { o.Startup = &start{has: true} }},
		"antivirus": {Bad, "", func(o *Options) { o.Antivirus = func(context.Context) (string, bool, bool) { return "", false, true } }},
		"folders":   {Bad, "", func(o *Options) { o.Config = o.Program.Place }}, // a file, so no folder can be there
		"quarantine": {Bad, "", func(o *Options) {
			os.MkdirAll(o.Data, 0o700)
			os.WriteFile(filepath.Join(o.Data, "quarantine"), nil, 0o600)
		}},
		"online": {Look, "", func(o *Options) { o.Online = func(context.Context) (bool, bool) { return true, false } }},
	} {
		o := good(t)
		try.does(&o)
		c := New(o)
		c.Look(t.Context())
		v := c.View()
		i := slices.IndexFunc(v.Checks, func(k Check) bool { return k.ID == id })
		if i != 0 || v.Checks[i].State != try.state || v.Checks[i].Button != try.button {
			t.Errorf("%s: got %+v", id, v.Checks)
			continue
		}
		for j, k := range v.Checks {
			if j != i && k.State != Good {
				t.Errorf("%s: another check isn't good: %+v", id, k)
			}
		}
		if works := v.Title == "Oopsdex works"; works != (try.state == Look) {
			t.Errorf("%s: the title is %q", id, v.Title)
		}
	}
}

func TestRepair(t *testing.T) {
	o := good(t)
	s, again, page := &start{has: true}, 0, 0
	o.Startup, o.Start, o.Download = s, func() { again++ }, func() error { page++; return nil }
	c := New(o)
	for _, id := range []string{"starts", "watching", "files"} {
		if err := c.Repair(t.Context(), id); err != nil {
			t.Errorf("%s: %v", id, err)
		}
	}
	if !s.on || again != 1 || page != 1 {
		t.Errorf("got %v, %d, %d", s.on, again, page)
	}
	for _, id := range []string{"antivirus", "", "../starts"} {
		if c.Repair(t.Context(), id) == nil {
			t.Errorf("it repaired %q", id)
		}
	}
	c.again.Wait() // it writes into the folder of this test
	// On a system without a start with the computer, nobody hears about it.
	o.Startup = &start{}
	c = New(o)
	c.Look(t.Context())
	if slices.ContainsFunc(c.View().Checks, func(k Check) bool { return k.ID == "starts" }) {
		t.Error("it talks about something that isn't there")
	}
}
