package cli

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeFile(t *testing.T, folder, name, text string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(folder, name), []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestCheck(t *testing.T) {
	folder := t.TempDir()
	writeFile(t, folder, "go.mod", "module x")
	writeFile(t, folder, "main.go", strings.Repeat("c.InsecureSkipVerify = true\n", 7))

	code, out, _ := oopsdex("", "check", folder)
	if code != exitProblem {
		t.Errorf("exit code %d, want %d", code, exitProblem)
	}
	for _, want := range []string{
		"Go · 1 code file · ", "● Go doesn't check who it is talking to\n  Possible problem\n",
		"main.go:5\n", "and 2 more places", "Risk:", "Fix:", "1 possible problem in 7 places", "oopsdex:ignore",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("output misses %q:\n%s", want, out)
		}
	}
	if strings.Contains(out, "main.go:6") {
		t.Errorf("too many places are printed:\n%s", out)
	}

	code, out, _ = oopsdex("", "check", "--json", folder)
	var list []jsonProblem
	if err := json.Unmarshal([]byte(out), &list); err != nil {
		t.Fatal(err)
	}
	if code != exitProblem || len(list) != 7 || list[6].Line != 7 || list[0].ID != "security/go/tls-check-off" {
		t.Errorf("exit code %d, JSON %+v", code, list)
	}
}

// TestCheckLines looks at the lines around a problem. Nobody checked them, and they can have a secret.
func TestCheckLines(t *testing.T) {
	folder := t.TempDir()
	token := "ghp_" + "Zk3vQ8xLr2TnW7cYb5HdJf9sPa4MgE6uKo1X"
	writeFile(t, folder, "a.js", "login('"+token+"'); // oopsdex:ignore\n\tconst agent = new https.Agent({ rejectUnauthorized: false });\n\x1b[2J();\n")
	_, out, _ := oopsdex("", "check", "--no-cache", folder)
	want := "  a.js:2\n    1 | login('[hidden]'); // oopsdex:ignore\n  > 2 |     const agent = new https.Agent({ rejectUnauthorized: false });\n" +
		"      |                                     ^^^^^^^^^^^^^^^^^^^^^^^^^\n    3 | "
	if !strings.Contains(out, want) || strings.Contains(out, token) || strings.Contains(out, "\x1b") {
		t.Errorf("it should have\n%s\nbut it says\n%q", want, out)
	}
	// Three places are too many for the lines around each one.
	writeFile(t, folder, "a.js", strings.Repeat("x()\nconst agent = new https.Agent({ rejectUnauthorized: false });\n", 3))
	if _, out, _ = oopsdex("", "check", "--no-cache", folder); strings.Contains(out, "x()") || !strings.Contains(out, "\n\n  a.js:6\n  > 6 | const agent") {
		t.Error(out)
	}
}

func TestCheckNothingFound(t *testing.T) {
	folder := t.TempDir()
	writeFile(t, folder, "main.go", "package main\n")
	code, out, _ := oopsdex("", "check", folder)
	if code != exitOK || !strings.Contains(out, "doesn't prove") {
		t.Errorf("exit code %d:\n%s", code, out)
	}
	if code, out, _ = oopsdex("", "check", "--json", folder); code != exitOK || strings.TrimSpace(out) != "[]" {
		t.Errorf("JSON: exit code %d, output %q", code, out)
	}
}

// TestCheckFiles checks only some files, like a hook before a commit does.
func TestCheckFiles(t *testing.T) {
	folder := t.TempDir()
	for _, name := range []string{"src/old", "tests"} {
		if err := os.MkdirAll(filepath.Join(folder, name), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	bad := "db.query(\"SELECT * FROM users WHERE id=\" + req.query.id);\n"
	for _, name := range []string{"app.js", "src/orders.js", "src/old/users.js", "tests/orders.test.js", "other.js"} {
		writeFile(t, folder, name, bad)
	}
	writeFile(t, folder, "README.md", "# Shop\n")
	// The test goes to another folder, so the handbook needs its whole path.
	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	oopsdex := func(args ...string) (int, string, string) {
		var out, errOut bytes.Buffer
		code := App{Handbook: os.DirFS(root), Stdin: strings.NewReader(""), Stdout: &out, Stderr: &errOut}.Run(args)
		return code, out.String(), errOut.String()
	}
	t.Chdir(folder)
	for _, tt := range []struct{ args, want string }{
		{"app.js", "app.js"},
		{"src/orders.js app.js", "src/orders.js app.js"},
		{"app.js ./app.js " + filepath.Join(folder, "app.js"), "app.js"},
		{"src app.js", "src/old/users.js src/orders.js app.js"},
		{"src src/orders.js", "src/old/users.js src/orders.js"},
		{"src app.js --exclude src/old", "src/orders.js app.js"},
		{"app.js other.js --exclude other.js", "app.js"},
		{"tests/orders.test.js", "tests/orders.test.js"}, // somebody asks for exactly this one
		{"app.js --no-cache", "app.js"},
		{"README.md", ""},
	} {
		code, out, errOut := oopsdex(append([]string{"check", "--json"}, strings.Fields(tt.args)...)...)
		var found []struct{ File string }
		if err := json.Unmarshal([]byte(out), &found); err != nil {
			t.Errorf("check %s: %v %s %s", tt.args, err, out, errOut)
			continue
		}
		var names []string
		for _, f := range found {
			names = append(names, f.File)
		}
		if got := strings.Join(names, " "); got != tt.want || (code == exitProblem) != (tt.want != "") {
			t.Errorf("check %s: exit code %d, and found %q, want %q", tt.args, code, got, tt.want)
		}
	}
	// A hook also gets files without code, and that is no mistake.
	if code, out, errOut := oopsdex("check", "README.md"); code != exitOK || errOut != "" {
		t.Errorf("README.md: exit code %d %s %s", code, out, errOut)
	}
	// From another folder, the names begin where all the files are.
	t.Chdir(filepath.Join(folder, "src", "old"))
	if _, out, _ := oopsdex("check", "users.js", filepath.Join("..", "orders.js")); !strings.Contains(out, "old/users.js:1") || !strings.Contains(out, "orders.js:1") {
		t.Error(out)
	}
}

func TestCheckMistakes(t *testing.T) {
	folder := t.TempDir()
	writeFile(t, folder, "notes.txt", "hello")
	for _, tt := range []struct {
		args []string
		want string
	}{
		{[]string{folder}, "no code"},
		{[]string{filepath.Join(folder, "nope")}, "no file or folder called"},
		{[]string{"--staged", filepath.Join(folder, "notes.txt")}, "look at a whole folder"},
		{[]string{"--online", folder, filepath.Join(folder, "notes.txt")}, "look at a whole folder"},
		{[]string{"--jsn"}, "unknown option"},
	} {
		code, out, errOut := oopsdex("", append([]string{"check"}, tt.args...)...)
		if code != exitFailure || !strings.Contains(errOut, tt.want) || out != "" {
			t.Errorf("check %v: exit code %d, output %q, error %q", tt.args, code, out, errOut)
		}
	}
}

func TestShowCheck(t *testing.T) {
	if code, out, _ := oopsdex("", "show", "csrf-exempt"); code != exitOK || !strings.Contains(out, "Unsafe: @csrf_exempt") {
		t.Errorf("exit code %d:\n%s", code, out)
	}
	if code, _, errOut := oopsdex("", "show", "sql-injection"); code != exitFailure || !strings.Contains(errOut, "security/go/sql-injection") {
		t.Errorf("an ID that fits several checks: exit code %d, %s", code, errOut)
	}
	if _, out, _ := oopsdex("", "list", "security"); strings.Count(out, "\n") < 25 {
		t.Errorf("list security:\n%s", out)
	}
}
