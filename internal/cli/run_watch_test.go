package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// watchRun starts run --watch in a new folder with app.txt. Each time it waits, the next step
// changes some files. After the last one, it is like Ctrl+C. The steps need no real time.
func watchRun(t *testing.T, writes []string, steps ...func()) (code int, stdout, stderr string) {
	t.Helper()
	handbook, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	t.Chdir(t.TempDir())
	saveFile(t, "app.txt", "broken")
	saveFile(t, ".gitignore", "*.log\n.env\n")
	if err := os.Mkdir(".git", 0o755); err != nil {
		t.Fatal(err)
	}
	for _, name := range writes {
		saveFile(t, name, "old\n")
	}
	t.Setenv("OOPSDEX_RUN_HELPER", "1")
	var out, errOut bytes.Buffer
	app := App{Handbook: os.DirFS(handbook), Stdin: strings.NewReader(""), Stdout: &out, Stderr: &errOut, Wait: func() bool {
		if len(steps) == 0 {
			return false
		}
		steps[0]()
		steps = steps[1:]
		return true
	}}
	args := []string{"run", "--watch", "--", os.Args[0], "-test.run=^TestRunHelper$", "--", "watch"}
	code = app.Run(append(args, writes...))
	return code, out.String(), errOut.String()
}

var saved time.Time

// saveFile gives each file a new time, because some disks only count seconds.
func saveFile(t *testing.T, name, text string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(name), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(name, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
	if saved.IsZero() {
		saved = time.Now().Add(-time.Hour)
	}
	saved = saved.Add(time.Second)
	if err := os.Chtimes(name, saved, saved); err != nil {
		t.Fatal(err)
	}
}

func TestRunWatch(t *testing.T) {
	nothing := func() {}
	code, out, errOut := watchRun(t, nil,
		nothing,
		func() { saveFile(t, "app.txt", "still broken") }, // saving two files, one after the other
		func() { saveFile(t, "src/new.txt", "new") },
		nothing, // now it is quiet, so it runs
		nothing,
		func() { saveFile(t, "app.txt", "broken") },
		nothing,
		func() { os.Remove("src/new.txt") },
		nothing,
	)
	if n := strings.Count(out, "app.txt says"); code != stoppedCode || n != 4 {
		t.Errorf("exit code %d, and it ran %d times instead of 4\n%s\n%s", code, n, out, errOut)
	}
	rest := errOut
	for _, want := range []string{
		"❌ ", "oopsdex: Waiting for a change",
		"oopsdex: app.txt, src/new.txt changed. Running", "the command worked. Waiting for a change",
		"oopsdex: app.txt changed. Running", "❌ ", "oopsdex: Waiting for a change",
		"oopsdex: src/new.txt changed. Running", "❌ ", "oopsdex: Waiting for a change",
	} {
		_, after, ok := strings.Cut(rest, want)
		if !ok {
			t.Fatalf("%q is missing, or not in this place:\n%s", want, errOut)
		}
		rest = after
	}
}

func TestRunWatchLeavesOut(t *testing.T) {
	var steps []func()
	for _, name := range []string{"node_modules/a/index.js", ".git/index", "dist/app.js", "storage/app.log", ".app.txt.swp", "app.txt~"} {
		steps = append(steps, func() { saveFile(t, name, "new") })
	}
	if _, out, errOut := watchRun(t, nil, steps...); strings.Count(out, "app.txt says") != 1 {
		t.Errorf("it must not run again for these files\n%s\n%s", out, errOut)
	}
}

// TestRunWatchEnv: Git ignores .env, but a wrong setting in there is a common mistake.
func TestRunWatchEnv(t *testing.T) {
	_, out, errOut := watchRun(t, nil, func() { saveFile(t, ".env", "DB_HOST=db") }, func() {})
	if strings.Count(out, "app.txt says") != 2 || !strings.Contains(errOut, ".env changed") {
		t.Errorf("it should run again\n%s\n%s", out, errOut)
	}
}

// TestRunWatchOwnFiles has a command that writes files itself. It must not run forever, but a
// change of a person counts again.
func TestRunWatchOwnFiles(t *testing.T) {
	_, out, errOut := watchRun(t, []string{"public/app.css", "report.txt"},
		func() {}, func() {},
		func() { saveFile(t, "public/app.css", "by a person") }, func() {},
		func() {},
	)
	// Twice at the start, because the first time it could have been a person. Then the change,
	// and once more for the same reason.
	if n := strings.Count(out, "app.txt says"); n != 4 || !strings.Contains(errOut, "public/app.css, report.txt changed in each run") {
		t.Errorf("it ran %d times, want 4\n%s\n%s", n, out, errOut)
	}
}

func TestRunWatchArguments(t *testing.T) {
	for want, args := range map[string][]string{
		"--watch can't print JSON":  {"run", "--watch", "--json", "--", "npm", "test"},
		`write the command after`:   {"run", "--watch"},
		`can't start "no-such-cmd"`: {"run", "--watch", "--", "no-such-cmd"},
	} {
		if code, _, errOut := oopsdex("", args...); code != exitFailure || !strings.Contains(errOut, want) {
			t.Errorf("%q: exit code %d\n%s", args, code, errOut)
		}
	}
}
