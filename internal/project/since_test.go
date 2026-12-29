package project

import (
	"path/filepath"
	"testing"
)

func TestSinceOddFiles(t *testing.T) {
	folder, run := repository(t)
	utf16 := "\xff\xfea\x00\n\x00"
	put(t, folder, "x and y.py", utf16)
	put(t, folder, "old and.py", utf16+"b\x00\n\x00c\x00\n\x00d\x00\n\x00")
	put(t, folder, "windows.py", "print(1)\r\nprint(2)\r\n")
	put(t, folder, "parts.py", "1\n2\n3\n4\n5\n")
	run("config", "core.autocrlf", "true")
	run("add", ".")
	run("commit", "-q", "-m", "second")
	put(t, folder, "x and y.py", utf16+"b\x00\n\x00")
	put(t, folder, "new and b.py", utf16)
	run("add", "new and b.py")
	run("mv", "old and.py", "größe and b.py")
	put(t, folder, "größe and b.py", utf16+"b\x00\n\x00c\x00\n\x00e\x00\n\x00")
	put(t, folder, "windows.py", "print(1)\r\nprint(3)\r\n")
	put(t, folder, "parts.py", "1\nnew\n3\nnew\n5\n")
	run("config", "diff.interHunkContext", "9")
	run("config", "diff.noprefix", "true")

	check := func(root string) {
		t.Helper()
		c, err := Since(root, "HEAD")
		if err != nil {
			t.Fatal(err)
		}
		for _, want := range []struct {
			file string
			line int
			has  bool
		}{
			{"x and y.py", 1, true}, {"new and b.py", 1, true}, {"größe and b.py", 1, true}, {"app/a.py", 1, false},
			{"windows.py", 1, false}, {"windows.py", 2, true},
			{"parts.py", 2, true}, {"parts.py", 3, false}, {"parts.py", 4, true},
		} {
			if got := c.Has(want.file, want.line); got != want.has {
				t.Errorf("Has(%q, %d) = %v", want.file, want.line, got)
			}
		}
	}
	check(folder)
	// In a hook, Git says where the repository of the commit is.
	other, _ := repository(t)
	t.Setenv("GIT_DIR", filepath.Join(other, ".git"))
	check(folder)
}
