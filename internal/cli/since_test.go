package cli

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"testing"

	"github.com/ultradevx/oopsdex/internal/check"
)

func TestSince(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("Git isn't installed")
	}
	root := t.TempDir()
	git := func(args ...string) {
		t.Helper()
		all := append([]string{"-C", root, "-c", "user.name=t", "-c", "user.email=t@example.com", "-c", "commit.gpgsign=false"}, args...)
		if out, err := exec.Command("git", all...).CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	write := func(name, text string) {
		t.Helper()
		path := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	git("init", "--initial-branch=main")
	write("app/old.py", "a = 1\neval(x)\n")
	write("app/moved.py", "eval(y)\nb = 2\nc = 3\nd = 4\n")
	write("app/gone.py", "eval(z)\n")
	write("other.py", "eval(o)\n")
	git("add", ".")
	git("commit", "-m", "start")
	git("switch", "-c", "feature")

	write("app/old.py", "a = 1\neval(x)\neval(new)\n") // a line added
	git("mv", "app/moved.py", "app/with space.py")
	git("rm", "-q", "app/gone.py")
	git("commit", "-am", "change")
	write("app/with space.py", "eval(y)\nb = 2\nc = 3\nd = 4\neval(uncommitted)\n")
	write("app/sub/unknown.py", "eval(u)\n")

	// The branch main goes on: that is no change of the feature branch.
	git("stash", "-u")
	git("switch", "main")
	write("other.py", "eval(o)\neval(onmain)\n")
	git("commit", "-am", "main goes on")
	git("switch", "feature")
	git("stash", "pop")

	// A filter in the settings of a project from the internet must not start a program.
	write(".gitattributes", "*.py filter=evil\n")
	git("config", "filter.evil.clean", "echo ran > filter-ran.txt")
	if _, err := check.Since(root, "main"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(root, "filter-ran.txt")); err == nil {
		t.Error("the filter of the project ran")
	}
	git("config", "--unset", "filter.evil.clean")

	places := func(folder string) []string {
		t.Helper()
		changes, err := check.Since(folder, "main")
		if err != nil {
			t.Fatal(err)
		}
		var found []string
		for _, p := range []struct {
			file string
			last int
		}{{"old.py", 3}, {"with space.py", 5}, {"sub/unknown.py", 1}} {
			name := p.file
			if folder == root {
				name = "app/" + name
			}
			for line := 1; line <= p.last; line++ {
				if changes.Has(name, line) {
					found = append(found, p.file+":"+string(rune('0'+line)))
				}
			}
		}
		if folder == root && changes.Has("other.py", 1) {
			found = append(found, "other.py")
		}
		return found
	}
	want := []string{"old.py:3", "with space.py:5", "sub/unknown.py:1"}
	for _, folder := range []string{root, filepath.Join(root, "app")} {
		if got := places(folder); !slices.Equal(got, want) {
			t.Errorf("Since(%s) = %v, want %v", folder, got, want)
		}
	}

	for name, folder := range map[string]string{"--output=x": root, "nothing": root, "main": t.TempDir()} {
		if _, err := check.Since(folder, name); err == nil {
			t.Errorf("Since(%q) gave no error", name)
		}
	}
}
