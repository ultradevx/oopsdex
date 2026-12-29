package check

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/ultradevx/oopsdex/internal/handbook"
)

func TestCacheGivesTheSameResults(t *testing.T) {
	checks, err := handbook.LoadChecks(os.DirFS("../.."))
	if err != nil {
		t.Fatal(err)
	}
	root, dir := t.TempDir(), t.TempDir()
	write := func(name, text string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(root, name), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	same := func(step string) Report {
		t.Helper()
		want, err := Project(root, checks)
		if err != nil {
			t.Fatal(err)
		}
		for run := 1; run <= 2; run++ {
			got, err := ProjectCached(root, nil, checks, dir)
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("%s, run %d with the cache:\n%+v\nwithout:\n%+v", step, run, got, want)
			}
		}
		return want
	}
	places := func(r Report) (n int) {
		for _, f := range r.Findings {
			n += len(f.Places)
		}
		return n
	}

	write("a.py", "eval(input())\n")
	write("b.py", "x = 1\n")
	write("fix.py", "requests.get(url, verify=False)\n")
	write(".env.local", "OPENAI_API_KEY=sk-proj-"+"abcdefghijklmnopqrstuvwxyz0123456789\n")
	first := places(same("first"))
	if first < 2 {
		t.Fatalf("found %d places, want some", first)
	}
	files, _ := filepath.Glob(filepath.Join(dir, "*.cache"))
	if len(files) != 1 {
		t.Fatalf("cache files: %v", files)
	}

	write("b.py", "eval(input())\n")
	if got := places(same("changed file")); got != first+1 {
		t.Errorf("after a change: %d places, want %d", got, first+1)
	}
	write("a.py", "x = 1\n")
	if got := places(same("fixed file")); got != first {
		t.Errorf("after a fix: %d places, want %d", got, first)
	}
	write(".gitignore", ".env.local\n")
	same("new .gitignore")
	if err := os.WriteFile(files[0], []byte("broken"), 0o600); err != nil {
		t.Fatal(err)
	}
	same("broken cache")
}
