package cli

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
)

const (
	unsafeJS = "const db = require('./db')\ndb.query('SELECT * FROM users WHERE id=' + req.query.id)\n"
	safeJS   = "const db = require('./db')\ndb.query('SELECT * FROM users WHERE id=$1', [req.query.id])\n"
	leaked   = "AWS_ACCESS_KEY_ID=AKIAQ3EGR7XNP2LMZK5T\n"
)

// repoFolder is found before a test goes to another folder.
var repoFolder = must(filepath.Abs("../.."))

// oopsdexHere is like oopsdex, but works in every folder.
func oopsdexHere(args ...string) (code int, stdout, stderr string) {
	var out, errOut bytes.Buffer
	app := App{Handbook: os.DirFS(repoFolder), Stdin: strings.NewReader(""), Stdout: &out, Stderr: &errOut}
	code = app.Run(args)
	return code, out.String(), errOut.String()
}

// newRepo makes a real Git repository and goes to its folder.
func newRepo(t *testing.T) (write func(name, text string), git func(args ...string) string) {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("Git isn't installed")
	}
	t.Chdir(t.TempDir())
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	write = func(name, text string) {
		t.Helper()
		file := filepath.FromSlash(name)
		if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	git = func(args ...string) string {
		t.Helper()
		cmd := exec.Command("git", append([]string{"-c", "user.name=a", "-c", "user.email=a@example.com", "-c", "core.autocrlf=false"}, args...)...)
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("git %q: %v\n%s", args, err, out)
		}
		return string(out)
	}
	git("init", "-q")
	return write, git
}

// places returns what check --json finds, like "app.js:2".
func places(t *testing.T, args ...string) []string {
	t.Helper()
	code, out, errOut := oopsdexHere(append([]string{"check", "--json"}, args...)...)
	var list []jsonProblem
	if err := json.Unmarshal([]byte(out), &list); err != nil || (code == exitProblem) != (len(list) > 0) {
		t.Fatalf("check --json %q: exit code %d, %v\n%s%s", args, code, err, out, errOut)
	}
	names := []string{}
	for _, p := range list {
		names = append(names, p.File)
	}
	slices.Sort(names)
	return slices.Compact(names) // two checks can find the same line
}

func TestCheckStaged(t *testing.T) {
	write, git := newRepo(t)
	if code, out, errOut := oopsdexHere("check", "--staged"); code != exitOK || !strings.Contains(out, "Nothing is staged") {
		t.Errorf("nothing staged: exit code %d\n%s%s", code, out, errOut)
	}
	if got := places(t, "--staged"); len(got) != 0 {
		t.Errorf("nothing staged, as JSON: %q", got)
	}

	// Before the first commit, everything is new.
	write("old.js", unsafeJS)
	write("moved.js", unsafeJS)
	git("add", "-A")
	if got := places(t, "--staged"); !slices.Equal(got, []string{"moved.js", "old.js"}) {
		t.Errorf("before the first commit: %q", got)
	}
	git("commit", "-q", "-m", "first")

	write("new.js", unsafeJS)
	write("sub folder/größe.js", unsafeJS)
	write("fixed later.js", unsafeJS)
	write("broken later.js", safeJS)
	write("tests/a.js", unsafeJS)
	write("vendor/b.js", unsafeJS)
	write("src/a.test.js", unsafeJS)
	write("gone.js", unsafeJS)
	write(".gitignore", ".env\n")
	write(".env", leaked)
	write("big.js", unsafeJS+strings.Repeat("// long\n", 1<<18))
	write("picture.js", "\x00\x01"+unsafeJS)
	write("zz.js", unsafeJS) // after the files that aren't read
	git("add", "-A")
	git("add", "-f", ".env", "vendor/b.js")
	git("mv", "moved.js", "a better name.js")
	write("fixed later.js", safeJS)
	write("broken later.js", unsafeJS)
	write("not staged.js", unsafeJS)
	if err := os.Remove("gone.js"); err != nil {
		t.Fatal(err)
	}
	want := []string{".env", "a better name.js", "fixed later.js", "gone.js", "new.js", "sub folder/größe.js", "zz.js"}
	if got := places(t, "--staged"); !slices.Equal(got, want) {
		t.Errorf("got  %q\nwant %q", got, want)
	}
	if got := places(t, "--staged", "sub folder"); !slices.Equal(got, []string{"größe.js"}) {
		t.Errorf("only one folder: %q", got)
	}
	if got := places(t, "--staged", "--exclude", "sub folder/", "--exclude", "*.js"); !slices.Equal(got, []string{".env"}) {
		t.Errorf("--exclude: %q", got)
	}
	code, out, errOut := oopsdexHere("check", "--staged")
	if code != exitProblem || !strings.Contains(out, "6 staged code files") && !strings.Contains(out, "7 staged code files") ||
		strings.Contains(out, "AKIAQ3EGR7XNP2LMZK5T") || strings.Contains(out, "check --fix") {
		t.Errorf("exit code %d\n%s%s", code, out, errOut)
	}

	git("commit", "-q", "-m", "second")
	write("README.txt", "hello")
	write("tests/c.js", unsafeJS)
	git("add", "README.txt", "tests/c.js")
	git("rm", "-q", "--cached", "old.js")
	if code, out, errOut := oopsdexHere("check", "--staged"); code != exitOK || strings.Contains(out, "● ") && !strings.Contains(out, "● No known problems") {
		t.Errorf("a commit without code: exit code %d\n%s%s", code, out, errOut)
	}
}

// TestCheckStagedInHook runs the program as Git does before a commit: with the settings for
// this commit, whose paths start at the main folder.
func TestCheckStagedInHook(t *testing.T) {
	write, git := newRepo(t)
	write("app/a.js", safeJS)
	write("b.js", safeJS)
	git("add", "-A")
	git("commit", "-q", "-m", "first")
	write("app/a.js", unsafeJS)
	write("b.js", unsafeJS)

	// "git commit -a" makes a list of files of its own, and leaves the normal one as it is.
	t.Setenv("GIT_INDEX_FILE", filepath.Join(".git", "next-index"))
	git("read-tree", "HEAD")
	git("add", "-u")
	t.Setenv("GIT_DIR", ".git")
	if got := places(t, "--staged"); !slices.Equal(got, []string{"app/a.js", "b.js"}) {
		t.Errorf("the whole project: %q", got)
	}
	if got := places(t, "--staged", "app"); !slices.Equal(got, []string{"a.js"}) {
		t.Errorf("one folder: %q", got)
	}

	// A hook can also go to a folder first. Then Git's GIT_DIR would be wrong for Git too, but
	// it normally doesn't set it.
	os.Unsetenv("GIT_DIR")
	write("app/src/c.js", unsafeJS)
	git("add", "app/src/c.js")
	t.Chdir("app")
	if got := places(t, "--staged", "src"); !slices.Equal(got, []string{"c.js"}) {
		t.Errorf("after cd, one folder: %q", got)
	}
	if got := places(t, "--staged"); !slices.Equal(got, []string{"a.js", "src/c.js"}) {
		t.Errorf("after cd: %q", got)
	}
}

func TestCheckStagedErrors(t *testing.T) {
	t.Chdir(t.TempDir())
	t.Setenv("GIT_CEILING_DIRECTORIES", filepath.Dir(must(filepath.EvalSymlinks("."))))
	for _, tt := range []struct {
		args []string
		want string
	}{
		{[]string{"--staged"}, "isn't in a Git repository"},
		{[]string{"--staged", "missing"}, "missing"},
		{[]string{"--staged", "--fix"}, "Use one of the two"},
		{[]string{"--staged", "--online"}, "Use one of the two"},
		{[]string{"--staged", "--since", "main"}, "Use one of the two"},
	} {
		if code, out, errOut := oopsdexHere(append([]string{"check"}, tt.args...)...); code != exitFailure || out != "" || !strings.Contains(errOut, tt.want) {
			t.Errorf("%q: exit code %d\n%s%s", tt.args, code, out, errOut)
		}
	}
	t.Setenv("PATH", t.TempDir())
	if code, _, errOut := oopsdexHere("check", "--staged"); code != exitFailure || !strings.Contains(errOut, "it isn't installed") {
		t.Errorf("without Git: exit code %d\n%s", code, errOut)
	}
}

// TestCheckStagedStartsNothing checks that the settings of a project can't start a program.
func TestCheckStagedStartsNothing(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the test needs a shell script")
	}
	write, git := newRepo(t)
	write("a.js", unsafeJS)
	write(".gitattributes", "*.js filter=bad diff=bad\n")
	git("add", "-A")
	id := strings.TrimSpace(git("rev-parse", ":a.js"))
	dir := must(os.Getwd())
	bad := filepath.Join(dir, "bad.sh")
	if err := os.WriteFile(bad, []byte("#!/bin/sh\ntouch '"+dir+"/started'\ncat\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"core.fsmonitor", "filter.bad.clean", "filter.bad.smudge", "filter.bad.process", "diff.bad.textconv", "diff.bad.command", "diff.external", "core.pager", "pager.diff"} {
		git("config", name, bad)
	}
	if got := places(t, "--staged"); !slices.Equal(got, []string{"a.js"}) {
		t.Errorf("got %q", got)
	}
	if _, err := os.Stat("started"); err == nil {
		t.Error("a setting of the project started a program")
	}

	// Git can fetch a missing object from a server, with a program from the settings.
	if err := os.Remove(filepath.Join(".git", "objects", id[:2], id[2:])); err != nil {
		t.Fatal(err)
	}
	for name, value := range map[string]string{"core.repositoryFormatVersion": "1", "extensions.partialClone": "origin",
		"remote.origin.promisor": "true", "remote.origin.url": "ssh://localhost/a", "core.sshCommand": "touch '" + dir + "/started'; false"} {
		git("config", name, value)
	}
	if code, out, errOut := oopsdexHere("check", "--staged"); !strings.Contains(out+errOut, "a.js") {
		t.Errorf("it doesn't say that a.js can't be read: exit code %d\n%s%s", code, out, errOut)
	}
	if _, err := os.Stat("started"); err == nil {
		t.Error("a missing object started a program")
	}
}

func must[T any](value T, err error) T {
	if err != nil {
		panic(err)
	}
	return value
}
