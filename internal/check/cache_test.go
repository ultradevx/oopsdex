package check

import (
	"bytes"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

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
	data, err := os.ReadFile(files[0])
	if err != nil {
		t.Fatal(err)
	}
	data[len(data)/2] ^= 1
	if err := os.WriteFile(files[0], data, 0o600); err != nil {
		t.Fatal(err)
	}
	same("one wrong bit")
}

// TestCacheInsideOfTheProject: a project from somebody else could bring its own cache.
func TestCacheInsideOfTheProject(t *testing.T) {
	root, outside := t.TempDir(), t.TempDir()
	for _, dir := range []string{".git", "app", "cache"} {
		if err := os.Mkdir(filepath.Join(root, dir), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	app := filepath.Join(root, "app")
	inside := []string{root, app, filepath.Join(root, "cache"), filepath.Join(root, "new", "oopsdex", "check")}
	link := filepath.Join(outside, "link")
	if os.Symlink(filepath.Join(root, "cache"), link) == nil { // Windows can refuse it
		inside = append(inside, link, filepath.Join(link, "new"))
	}
	for _, dir := range inside {
		if !inProject(dir, app) {
			t.Errorf("%s is in the project", dir)
		}
	}
	for _, dir := range []string{outside, filepath.Join(outside, "new", "check"), root + "-2"} {
		if inProject(dir, app) {
			t.Errorf("%s isn't in the project", dir)
		}
	}
	if _, err := ProjectCached(app, nil, nil, filepath.Join(root, "new")); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(root, "new")); err == nil {
		t.Error("it wrote a cache into the project")
	}
}

// TestCacheKeepsNoPrivateLines: Git ignores the file, so the output doesn't show its line.
func TestCacheKeepsNoPrivateLines(t *testing.T) {
	checks, err := handbook.LoadChecks(os.DirFS("../.."))
	if err != nil {
		t.Fatal(err)
	}
	root, dir := t.TempDir(), t.TempDir()
	for name, text := range map[string]string{
		".gitignore": ".env\n", "a.py": "eval(input())\n",
		".env": "OPENAI_API_KEY=sk-proj-" + "abcdefghijklmnopqrstuvwxyz0123456789 PIN_CODE=hunter2secret\n",
	} {
		if err := os.WriteFile(filepath.Join(root, name), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	old, mine := filepath.Join(dir, strings.Repeat("a", 32)+".cache"), filepath.Join(dir, "mine.cache")
	for _, file := range []string{old, mine} {
		if err := os.WriteFile(file, nil, 0o600); err != nil {
			t.Fatal(err)
		}
		if err := os.Chtimes(file, time.Unix(0, 0), time.Unix(0, 0)); err != nil {
			t.Fatal(err)
		}
	}
	if report, err := ProjectCached(root, nil, checks, dir); err != nil || len(report.Findings) != 1 {
		t.Fatalf("%+v, %v", report.Findings, err)
	}
	if _, err := os.Stat(old); err == nil {
		t.Error("the old cache of another project is still there")
	}
	if _, err := os.Stat(mine); err != nil {
		t.Error("it deleted a file that isn't its own")
	}
	files, _ := filepath.Glob(filepath.Join(dir, strings.Repeat("?", 32)+".cache"))
	if len(files) != 1 {
		t.Fatalf("cache files: %v", files)
	}
	data, err := os.ReadFile(files[0])
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(data, []byte("eval(input())")) || bytes.Contains(data, []byte("hunter2secret")) {
		t.Errorf("the cache has:\n%q", data)
	}
}
