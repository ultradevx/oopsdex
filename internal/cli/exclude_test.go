package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// excludeProject has the same problem in several places, and nothing else in them.
func excludeProject(t *testing.T) string {
	t.Helper()
	folder := t.TempDir()
	for _, name := range []string{"main.go", "examples/demo.go", "examples/deep/more.go", ".hidden/x.go"} {
		writeExcluded(t, folder, name, "c.InsecureSkipVerify = true\n")
	}
	return folder
}

func writeExcluded(t *testing.T, folder, name, text string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Join(folder, filepath.Dir(name)), 0o755); err != nil {
		t.Fatal(err)
	}
	writeFile(t, folder, name, text)
}

func TestCheckExclude(t *testing.T) {
	folder := excludeProject(t)
	for _, tt := range []struct {
		options []string
		want    string // the files with a problem
	}{
		{nil, ".hidden/x.go examples/deep/more.go examples/demo.go main.go"},
		{[]string{"--exclude", "examples/**"}, ".hidden/x.go main.go"},
		{[]string{"--exclude=examples", "--exclude", ".hidden/"}, "main.go"},
		{[]string{"--exclude", filepath.FromSlash("./examples/deep/**")}, ".hidden/x.go examples/demo.go main.go"},
	} {
		args := append([]string{"check", "--json", folder}, tt.options...)
		code, out, errOut := oopsdex("", args...)
		var list []jsonProblem
		if err := json.Unmarshal([]byte(out), &list); err != nil {
			t.Fatalf("%v: %v, %s", tt.options, err, errOut)
		}
		var files []string
		for _, p := range list {
			files = append(files, p.File)
		}
		if got := strings.Join(files, " "); code != exitProblem || got != tt.want {
			t.Errorf("%v: exit code %d, files %q, want %q", tt.options, code, got, tt.want)
		}
	}
}

// Excluded files don't count for the frameworks and the versions either.
func TestCheckExcludeFrameworksAndVersions(t *testing.T) {
	folder := t.TempDir()
	writeFile(t, folder, "main.go", "package main\n")
	writeExcluded(t, folder, "examples/composer.json", `{"require":{"laravel/framework":"^11"}}`)
	writeExcluded(t, folder, "examples/Dockerfile", "FROM php:7.4\n")

	code, out, errOut := oopsdex("", "check", folder, "--exclude", "examples")
	if code != exitOK || strings.Contains(out, "Laravel") {
		t.Errorf("exit code %d:\n%s%s", code, out, errOut)
	}
}

func TestCheckExcludeMistakes(t *testing.T) {
	folder := excludeProject(t)
	for _, tt := range []struct {
		options []string
		want    string
	}{
		{[]string{"--exclude", "**"}, "--exclude left out"},
		{[]string{"--exclude", "[a"}, `invalid --exclude pattern "[a"`},
		{[]string{"--exclude", ""}, "invalid --exclude pattern"},
		{[]string{"--exclude"}, "--exclude needs a pattern"},
		{[]string{"--exclude", "--json"}, "--exclude needs a pattern"},
	} {
		code, out, errOut := oopsdex("", append([]string{"check", folder}, tt.options...)...)
		if code != exitFailure || !strings.Contains(errOut, tt.want) || out != "" {
			t.Errorf("%v: exit code %d, output %q, error %q", tt.options, code, out, errOut)
		}
	}
	if code, _, errOut := oopsdex("", "dashboard", folder, "--exclude", "[a"); code != exitFailure || !strings.Contains(errOut, "invalid --exclude") {
		t.Errorf("dashboard: exit code %d, error %q", code, errOut)
	}
}

func TestWatchExclude(t *testing.T) {
	folder := t.TempDir()
	writeExcluded(t, folder, "app.js", "fetch('https://keep.shop.com')\n")
	writeExcluded(t, folder, "custom/skip/a.js", "fetch('https://skip.shop.com')\n")

	code, out, errOut := oopsdex("", "watch", folder, "--exclude", "custom/skip/**")
	if code != exitOK || !strings.Contains(out, "keep.shop.com") || strings.Contains(out, "skip.shop.com") {
		t.Errorf("text: exit code %d\n%s%s", code, out, errOut)
	}

	code, out, errOut = oopsdex("", "watch", "--json", folder, "--exclude", "custom/skip/**")
	if code != exitOK || !strings.Contains(out, "keep.shop.com") || strings.Contains(out, "skip.shop.com") {
		t.Errorf("json: exit code %d\n%s%s", code, out, errOut)
	}
}

// After "--" comes the user's own command, so its --exclude isn't ours.
func TestWatchKeepsExcludeOfCommand(t *testing.T) {
	code, out, errOut := oopsdex("", "watch", "--", "go", "env", "--exclude", "node_modules", "GOOS")
	if code == exitOK || !strings.Contains(out+errOut, "-exclude") {
		t.Errorf("the command didn't get its --exclude: exit code %d\n%s%s", code, out, errOut)
	}
}
