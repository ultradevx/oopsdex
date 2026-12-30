package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestAboutTask(t *testing.T) {
	for _, tt := range []struct {
		body  string
		tasks []string
		want  string // a part of the hint, or empty for none
	}{
		{"Closes #537", []string{"537"}, ""},
		{"This fixes: #5 and more", []string{"5"}, ""},
		{"Resolves https://github.com/ultradevx/oopsdex/issues/12", []string{"12"}, ""},
		{"Adds an entry. Closes #<issue-number>", []string{"537"}, "Is this for #537?"},
		{"Adds an entry. Closes #<issue-number>", nil, "like `Closes #123`"},
		{"<!-- One or two sentences. Link the issue: \"Closes #123\" -->\nAdds an entry", []string{"537"}, "Is this for #537?"},
		{"<!-- Link the issue: \"Closes #123\" -->\nFixes a word in the README", nil, ""},
		{"Adds an entry", []string{"5", "7"}, "(#5, #7)"},
		{"", nil, ""},
	} {
		got := aboutTask(tt.body, tt.tasks)
		if tt.want == "" && got != "" || !strings.Contains(got, tt.want) {
			t.Errorf("aboutTask(%q, %v) = %q, want %q", tt.body, tt.tasks, got, tt.want)
		}
	}
}

func TestAboutFormat(t *testing.T) {
	good, bad := []byte("package a\n\nvar b = 1\n"), []byte("package a\nvar  b=1")
	for _, tt := range []struct {
		changes []change
		want    string
	}{
		{[]change{{name: "a.go", data: good}, {name: "b.go", deleted: true}, {name: "README.md", data: bad}}, ""},
		{[]change{{name: "a.go", data: good}, {name: "internal/b.go", data: bad}}, "gofmt -w internal/b.go\n"},
		{[]change{{name: "a.go", data: []byte("not Go")}}, "gofmt -w a.go\n"},
		{[]change{{name: "$(reboot).go", data: bad}}, "gofmt -w .\n"},
		{[]change{{name: "-w.go", data: bad}}, "gofmt -w .\n"},
	} {
		got := aboutFormat(tt.changes)
		if tt.want == "" && got != "" || !strings.Contains(got, tt.want) {
			t.Errorf("aboutFormat(%v) = %q, want %q", tt.changes, got, tt.want)
		}
	}
}

func TestMessages(t *testing.T) {
	list := messages("--- FAIL: TestHandbook (0.00s)\n    --- FAIL: TestHandbook/go/a (0.00s)\n        errors_test.go:49: no example matches 'x'\n" +
		"        errors_test.go:64: line 3 is long: " + strings.Repeat("x", 500) + "\nFAIL\n")
	if len(list) != 2 || list[0] != "go/a: no example matches 'x'" || len([]rune(list[1])) != 301 {
		t.Errorf("%q", list)
	}
	if list := messages(strings.Repeat("    a_test.go:1: same\n", 30)); len(list) != 1 {
		t.Errorf("%q", list)
	}
}

// TestLook looks at real pull requests, in a copy of this repo.
func TestLook(t *testing.T) {
	if testing.Short() || runtime.GOOS == "windows" {
		t.Skip("it only runs on GitHub's computers with Linux")
	}
	here, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	work := t.TempDir()
	repo := filepath.Join(work, "repo")
	run := func(args ...string) string {
		t.Helper()
		cmd := exec.Command("git", append([]string{"-c", "user.name=Ana", "-c", "user.email=ana@example.com", "-c", "commit.gpgsign=false"}, args...)...)
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("git %s: %v\n%s", args[0], err, out)
		}
		return strings.TrimSpace(string(out))
	}
	run("clone", "--quiet", "file://"+here, repo)
	t.Chdir(repo)
	start := run("rev-parse", "HEAD")

	entry := "---\ntitle: The shop is closed\nmatch: 'ShopClosedError'\nexample: 'ShopClosedError: come back later'\n---\n\n## Cause\nIt is late.\n\n## Fix\n1. Wait.\n"
	pull := func(body string, files map[string]string) string {
		t.Helper()
		run("checkout", "--quiet", "--detach", start)
		for name, text := range files {
			if err := os.MkdirAll(filepath.Dir(name), 0o755); err != nil {
				t.Fatal(err)
			}
			if target, ok := strings.CutPrefix(text, "-> "); ok {
				if err := os.Symlink(target, name); err != nil {
					t.Fatal(err)
				}
			} else if err := os.WriteFile(name, []byte(text), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		run("add", "--all", "--force")
		run("commit", "--quiet", "--message", "Change")
		data, _ := json.Marshal(map[string]any{"body": body, "user": map[string]string{"login": "ana"},
			"author_association": "FIRST_TIME_CONTRIBUTOR", "head": map[string]string{"sha": run("rev-parse", "HEAD")}})
		run("checkout", "--quiet", "--detach", start)
		file := filepath.Join(work, "pull.json")
		if err := os.WriteFile(file, data, 0o644); err != nil {
			t.Fatal(err)
		}
		comment, err := look(file, []string{"7"})
		if err != nil {
			t.Fatal(err)
		}
		return comment
	}

	got := pull("Closes #7", map[string]string{"handbook/errors/shop/closed.md": entry})
	for _, want := range []string{sign + "\n<a href", "docs/oopsie/logo.png", "Welcome, @ana", "pass the tests"} {
		if !strings.Contains(got, want) {
			t.Errorf("a good entry: want %q in\n%s", want, got)
		}
	}

	ran := filepath.Join(work, "ran")
	code := "package handbook\nimport \"os\"\nfunc init() { os.WriteFile(" + "`" + ran + "`" + ", nil, 0o644) }\n"
	got = pull("Closes #", map[string]string{
		"handbook/errors/shop/closed.md":     strings.Replace(entry, "match: 'ShopClosedError'", "match: 'ShopOpenError @ben ```'", 1),
		"handbook/errors/shop/link.md":       "-> /etc/passwd",
		"internal/handbook/evil.go":          code,
		"internal/handbook/evil_test.go":     code,
		"examples/security/go/evil/go.mod":   "module evil\n",
		"examples/security/go/evil/evil.txt": "Welcome\n",
	})
	for _, want := range []string{"3 small things", "Is this for #7?", "gofmt -w internal/handbook/evil.go internal/handbook/evil_test.go", "````text", "shop/closed: no example matches"} {
		if !strings.Contains(got, want) {
			t.Errorf("mistakes: want %q in\n%s", want, got)
		}
	}
	if strings.Contains(got, "root:") || strings.Contains(got, "shop/link") {
		t.Errorf("a link to another file was read:\n%s", got)
	}
	if _, err := os.Stat(ran); err == nil {
		t.Error("it ran code of the pull request")
	}

	got = pull("Closes #7", map[string]string{
		"handbook/errors/shop/closed.md": strings.Replace(entry, "title:", "color: red\ntitle:", 1),
		"internal/handbook/document.go":  "package handbook\n",
	})
	if !strings.Contains(got, "Nothing to change") {
		t.Errorf("our code allows something new, and the tests of main don't know it:\n%s", got)
	}

	old := pull("Closes #7", map[string]string{"README.md": "Another text\n"})
	if !strings.Contains(old, "Nothing to change") {
		t.Errorf("only the README:\n%s", old)
	}
	head := run("rev-parse", "HEAD")
	if err := os.WriteFile("README.md", []byte("Somebody was faster\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	run("commit", "--quiet", "--all", "--message", "Faster")
	if head == run("rev-parse", "HEAD") {
		t.Fatal("there is no new commit")
	}
	if comment, err := look(filepath.Join(work, "pull.json"), nil); err != nil || !strings.Contains(comment, "merge `main` into your branch") {
		t.Errorf("a conflict: %v\n%s", err, comment)
	}
}
