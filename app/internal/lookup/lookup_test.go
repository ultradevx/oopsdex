package lookup

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/ultradevx/oopsdex/app/internal/blocks"
	"github.com/ultradevx/oopsdex/app/internal/clean"
	files "github.com/ultradevx/oopsdex/handbook"
	"github.com/ultradevx/oopsdex/internal/handbook"
)

func newLookup(t *testing.T) *Lookup {
	t.Helper()
	checks, err := handbook.LoadChecks(files.Files)
	if err != nil {
		t.Fatal(err)
	}
	return New(Options{Load: func() ([]handbook.Entry, error) { return handbook.LoadErrors(files.Files) }, Clean: clean.New(checks), Changed: func() {}})
}

// wait waits for the end of a log.
func wait(t *testing.T, l *Lookup) View {
	t.Helper()
	for end := time.Now().Add(20 * time.Second); time.Now().Before(end); time.Sleep(5 * time.Millisecond) {
		if v := l.View(); v.State == StateDone {
			return v
		}
	}
	t.Fatal("it doesn't end")
	return View{}
}

// docker is an error with links in the handbook.
const docker = `exec: "python": executable file not found in $PATH: unknown`

const conflict = "npm error code ERESOLVE\nnpm error ERESOLVE could not resolve\n"

func TestLook(t *testing.T) {
	l := newLookup(t)
	if v := l.View(); v.State != StateReady {
		t.Errorf("before the first question: %+v", v)
	}
	v, err := l.Look(docker)
	if err != nil || len(v.Findings) != 1 || v.Title != "Oopsdex knows this error" {
		t.Fatalf("got %+v, %v", v, err)
	}
	f := v.Findings[0]
	if f.Title != "The container can't find the program it should start" || f.Line != 0 || len(f.Cause) == 0 || len(f.Fix) == 0 || len(f.Links) == 0 || f.Links[0] != "docs.docker.com" {
		t.Errorf("got %+v", f)
	}
	if link, err := l.Link(f.ID, 0); err != nil || !strings.HasPrefix(link, "https://") {
		t.Errorf("got %s, %v", link, err)
	}
	old := f.ID
	if v, _ = l.Look(conflict + "TypeError: flux is broken\n"); v.Findings[0].Line != 1 || v.Findings[0].ID == old {
		t.Errorf("got %+v", v.Findings)
	}
	for _, n := range []int{-1, 99} {
		if _, err := l.Link(v.Findings[0].ID, n); err == nil {
			t.Errorf("it has a link %d", n)
		}
	}
	if _, err := l.Link(old, 0); err == nil {
		t.Error("an old page opens a link")
	}
	if data, _ := json.Marshal(l.View()); strings.Contains(string(data), "null") {
		t.Errorf("the page gets null: %s", data)
	}
	for text, title := range map[string]string{"Everything went well": "Oopsdex found no error", "Error: the flux capacitor of sara is broken": "Oopsdex doesn't know this error"} {
		if v, err := l.Look(text); err != nil || v.Title != title || len(v.Findings) > 0 {
			t.Errorf("%s: got %+v, %v", text, v, err)
		}
	}
	if _, err := l.Look(" \n"); err == nil {
		t.Error("nothing is no error")
	}
}

func TestSecrets(t *testing.T) {
	l := newLookup(t)
	v, err := l.Look("Error: cannot open postgres://sara:geheim123@db.example.com/shop\x1b[31m now")
	if err != nil {
		t.Fatal(err)
	}
	if data, _ := json.Marshal(v); strings.Contains(string(data), "geheim123") || strings.Contains(string(data), `\u001b`) {
		t.Errorf("got %s", data)
	}
}

func TestRead(t *testing.T) {
	l := newLookup(t)
	file := filepath.Join(t.TempDir(), "npm.log")
	if err := os.WriteFile(file, []byte("start\n"+strings.Repeat("fine\n", 1000)+conflict), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := l.Read(file); err != nil {
		t.Fatal(err)
	}
	if v := wait(t, l); v.Title != "Oopsdex knows one error in npm.log" || v.Findings[0].Line != 1002 {
		t.Errorf("got %+v", v)
	}
	if err := l.Read(filepath.Dir(file)); err == nil {
		t.Error("a folder is no log")
	}
	if err := l.Read(file + "x"); err == nil {
		t.Error("this file isn't there")
	}
	// A new question ends the old one, and its answer never comes back.
	if err := l.Read(file); err != nil {
		t.Fatal(err)
	}
	if _, err := l.Look("npm error code ERESOLVE"); err != nil {
		t.Fatal(err)
	}
	time.Sleep(50 * time.Millisecond)
	if v := l.View(); v.Title != "Oopsdex knows this error" {
		t.Errorf("got %+v", v)
	}
	big := filepath.Join(filepath.Dir(file), "big.log")
	if err := os.WriteFile(big, []byte(strings.Repeat("a fine line of a long log\n", 2_000_000)), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := l.Read(big); err != nil {
		t.Fatal(err)
	}
	l.Stop()
	if v := wait(t, l); v.Title != "Stopped" {
		t.Errorf("got %+v", v)
	}
}

// Every error of the handbook becomes parts that the page can draw.
func TestEveryError(t *testing.T) {
	entries, err := handbook.LoadErrors(files.Files)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		steps := 0
		for _, b := range blocks.Of(e.Fix) {
			if strings.TrimSpace(b.Text) == "" || strings.Contains(b.Text, "```") {
				t.Errorf("%s: got %+v", e.ID, b)
			}
			if b.Kind == blocks.Step {
				steps++
			}
		}
		if want := len(handbook.Steps(e.Fix)); steps != want {
			t.Errorf("%s has %d steps, want %d", e.ID, steps, want)
		}
	}
}
