package cli

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

const (
	unsafeAgent = "const agent = new https.Agent({ rejectUnauthorized: false });"
	safeAgent   = "const agent = new https.Agent({ rejectUnauthorized: true });"
	unsafeEnv   = `const options = local ? { rejectUnauthorized: false } : {};` // has no fix
)

// fixProject writes a project with fixes, and things around it that must stay as they are.
func fixProject(t *testing.T) (folder string, keep map[string]string) {
	t.Helper()
	folder = t.TempDir()
	keep = map[string]string{
		"ignored.js": "// oopsdex:ignore only for the test server\n" + unsafeAgent + "\n" +
			unsafeAgent + " // oopsdex:ignore the same\n",
		"comment.js":    "// " + unsafeAgent + "\n",
		"examples/x.js": unsafeAgent + "\n",
		"app.test.js":   unsafeAgent + "\n",
	}
	for name, text := range keep {
		if err := os.MkdirAll(filepath.Dir(filepath.Join(folder, name)), 0o755); err != nil {
			t.Fatal(err)
		}
		writeFile(t, folder, name, text)
	}
	writeFile(t, folder, "app.js", "const https = require(\"https\");\r\n"+unsafeAgent+"\r\n"+unsafeEnv+"\r\n")
	if err := os.Chmod(filepath.Join(folder, "app.js"), 0o600); err != nil {
		t.Fatal(err)
	}
	// Links to a file and a folder outside of the project, which must never change.
	outside := t.TempDir()
	writeFile(t, outside, "outside.js", unsafeAgent+"\n")
	keep["../outside.js"] = unsafeAgent + "\n"
	if os.Symlink(filepath.Join(outside, "outside.js"), filepath.Join(folder, "link.js")) == nil {
		os.Symlink(outside, filepath.Join(folder, "linked"))
	}
	return folder, keep
}

func readFile(t *testing.T, name string) string {
	t.Helper()
	data, err := os.ReadFile(name)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func TestCheckFix(t *testing.T) {
	folder, keep := fixProject(t)
	app := filepath.Join(folder, "app.js")
	before := readFile(t, app)
	unchanged := func() {
		t.Helper()
		for name, text := range keep {
			file := filepath.Join(folder, name)
			if name == "../outside.js" {
				file = filepath.Join(folder, "link.js")
				if _, err := os.Lstat(file); err != nil {
					continue // this system has no links
				}
			}
			if got := readFile(t, file); got != text {
				t.Errorf("%s has changed:\n%s", name, got)
			}
		}
	}

	code, out, errOut := oopsdex("", "check", "--fix", "--dry-run", "--force", "--exclude", "examples/**", folder)
	want := "--- a/app.js\n+++ b/app.js\n@@ -2 +2 @@ Check the certificate again\n-" + unsafeAgent + "\n+" + safeAgent + "\n\n" +
		"● --fix would change 1 line in 1 file.\n  Nothing was changed.\n"
	if code != exitProblem || out != want || errOut != "" {
		t.Errorf("--dry-run: exit code %d, error %q, output:\n%s\nwant:\n%s", code, errOut, out, want)
	}
	if readFile(t, app) != before {
		t.Error("--dry-run has changed app.js")
	}
	unchanged()

	code, out, errOut = oopsdex("", "check", "--fix", "--force", "--exclude", "examples/**", folder)
	if code != exitProblem || errOut != "" {
		t.Errorf("exit code %d, error %q", code, errOut)
	}
	for _, text := range []string{"● Fixed 1 line in 1 file:\n  app.js:2\n  Check the certificate again\n", "1 possible problem in "} {
		if !strings.Contains(out, text) {
			t.Errorf("output misses %q:\n%s", text, out)
		}
	}
	if strings.Count(out, "app.js:2\n") > 1 {
		t.Errorf("what is left still has the fixed line:\n%s", out)
	}
	if got, want := readFile(t, app), "const https = require(\"https\");\r\n"+safeAgent+"\r\n"+unsafeEnv+"\r\n"; got != want {
		t.Errorf("app.js is now:\n%q\nwant\n%q", got, want)
	}
	if info, err := os.Stat(app); err != nil || runtime.GOOS != "windows" && info.Mode().Perm() != 0o600 {
		t.Errorf("app.js has other permissions now: %v %v", info.Mode(), err)
	}
	unchanged()
	if entries, _ := os.ReadDir(folder); len(entries) != 7 && len(entries) != 5 {
		t.Errorf("there are other files now: %v", entries)
	}

	// Nothing is left to fix.
	code, out, _ = oopsdex("", "check", "--fix", "--force", "--exclude", "examples/**", folder)
	if code != exitProblem || !strings.HasPrefix(out, "● Found nothing that Oopsdex can fix by itself.\n") {
		t.Errorf("exit code %d:\n%s", code, out)
	}
}

func TestCheckFixLeavesNoProblem(t *testing.T) {
	folder := t.TempDir()
	writeFile(t, folder, "app.py", "import requests\nrequests.get(url, verify=False)\n")
	code, out, _ := oopsdex("", "check", "--fix", "--force", folder)
	if code != exitOK || !strings.Contains(out, "app.py:2\n  Check the certificate again") || !strings.Contains(out, "No known problems found") {
		t.Errorf("exit code %d:\n%s", code, out)
	}
	if got := readFile(t, filepath.Join(folder, "app.py")); got != "import requests\nrequests.get(url, verify=True)\n" {
		t.Errorf("app.py is now %q", got)
	}
}

func TestCheckFixOnlyWhatIsCommitted(t *testing.T) {
	folder := t.TempDir()
	writeFile(t, folder, "a.js", unsafeAgent+"\n")
	// Without Git, nothing can be undone, so nothing changes without --force.
	code, out, _ := oopsdex("", "check", "--fix", folder)
	if code != exitProblem || !strings.Contains(out, "Left a.js as it is: Git doesn't have it as it is now.") ||
		!strings.Contains(out, "--force") || readFile(t, filepath.Join(folder, "a.js")) != unsafeAgent+"\n" {
		t.Errorf("without Git: exit code %d:\n%s", code, out)
	}

	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("Git isn't installed")
	}
	git := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", append([]string{"-C", folder, "-c", "user.name=Test", "-c", "user.email=test@example.com",
			"-c", "core.autocrlf=false", "-c", "commit.gpgsign=false"}, args...)...)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	git("init", "-q")
	git("add", "a.js")
	git("commit", "-q", "-m", "first")
	writeFile(t, folder, "b.js", unsafeAgent+"\n")
	code, out, _ = oopsdex("", "check", "--fix", folder)
	if code != exitProblem || !strings.Contains(out, "a.js:1\n  Check the certificate again") ||
		!strings.Contains(out, "Left b.js as it is: Git doesn't have it as it is now.") {
		t.Errorf("exit code %d:\n%s", code, out)
	}
	if readFile(t, filepath.Join(folder, "a.js")) != safeAgent+"\n" || readFile(t, filepath.Join(folder, "b.js")) != unsafeAgent+"\n" {
		t.Error("only a.js should have changed")
	}
}

func TestCheckFixJSON(t *testing.T) {
	folder := t.TempDir()
	writeFile(t, folder, "app.js", "\t"+unsafeAgent+"\r\n"+unsafeEnv+"\n")
	code, out, _ := oopsdex("", "check", "--json", folder)
	var list []map[string]any
	if err := json.Unmarshal([]byte(out), &list); err != nil || code != exitProblem || len(list) != 2 {
		t.Fatalf("exit code %d, %v:\n%s", code, err, out)
	}
	want := map[string]any{"title": "Check the certificate again", "line": 1.0, "old": "\t" + unsafeAgent, "new": "\t" + safeAgent}
	got, _ := list[0]["autofix"].(map[string]any)
	if len(got) != len(want) {
		t.Errorf("autofix is %v, want %v", list[0]["autofix"], want)
	}
	for key, value := range want {
		if got[key] != value {
			t.Errorf("autofix.%s is %v, want %v", key, got[key], value)
		}
	}
	if _, ok := list[0]["fix"].(string); !ok {
		t.Errorf("fix must stay the text of the handbook: %v", list[0]["fix"])
	}
	if _, ok := list[1]["autofix"]; ok {
		t.Errorf("a problem without a certain fix has an autofix: %v", list[1])
	}

	_, out, _ = oopsdex("", "check", folder)
	for _, text := range []string{"  Fix it: " + safeAgent + "\n", "Oopsdex can fix 1 place by itself: oopsdex check --fix\n"} {
		if !strings.Contains(out, text) {
			t.Errorf("output misses %q:\n%s", text, out)
		}
	}
}

func TestCheckFixMistakes(t *testing.T) {
	folder := t.TempDir()
	writeFile(t, folder, "app.js", unsafeAgent+"\n")
	for _, tt := range []struct {
		args []string
		want string
	}{
		{[]string{"--dry-run"}, "only work with --fix"},
		{[]string{"--force"}, "only work with --fix"},
		{[]string{"--fix", "--json"}, "don't work together"},
	} {
		code, out, errOut := oopsdex("", append(append([]string{"check"}, tt.args...), folder)...)
		if code != exitFailure || !strings.Contains(errOut, tt.want) || out != "" {
			t.Errorf("check %v: exit code %d, output %q, error %q", tt.args, code, out, errOut)
		}
	}
	if readFile(t, filepath.Join(folder, "app.js")) != unsafeAgent+"\n" {
		t.Error("app.js has changed")
	}
}
