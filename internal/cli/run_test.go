package cli

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/ultradevx/oopsdex/internal/explain"
)

// TestRunHelper is the command that the tests of run start. It is this test program again,
// so it works the same on every system.
func TestRunHelper(t *testing.T) {
	if os.Getenv("OOPSDEX_RUN_HELPER") != "1" {
		t.Skip("only started by the tests of run")
	}
	args := os.Args[slices.Index(os.Args, "--")+1:]
	if args[0] == "linger" {
		time.Sleep(3 * time.Second)
		fmt.Println("late output")
		os.Exit(0)
	}
	if args[0] == "background" {
		child := exec.Command(os.Args[0], "-test.run=^TestRunHelper$", "--", "linger")
		child.Stdout, child.Stderr = os.Stdout, os.Stderr
		if err := child.Start(); err != nil {
			t.Fatal(err)
		}
		args = args[1:]
	}
	fmt.Println("building the app")
	switch args[0] {
	case "known":
		fmt.Fprintln(os.Stderr, "Error: listen EADDRINUSE: address already in use :::3000")
		os.Exit(3)
	case "unknown":
		fmt.Fprintln(os.Stderr, "Error: the flux capacitor is empty")
		os.Exit(1)
	case "unfinished":
		fmt.Fprint(os.Stderr, "Error: listen EADDRINUSE: address already in use :::3000")
		os.Exit(1)
	case "colors":
		fmt.Fprintln(os.Stderr, "\x1b[31mError: listen EADDRINUSE: address already in use :::3000\x1b[0m")
		os.Exit(1)
	case "env":
		fmt.Println("PYTHONUNBUFFERED=" + os.Getenv("PYTHONUNBUFFERED"))
	case "watch": // fails while app.txt says so. The other words are files that it writes
		for _, name := range args[1:] {
			writeLog(name, "add", "written by the command\n")
		}
		text, _ := os.ReadFile("app.txt")
		if fmt.Println("app.txt says", string(text)); string(text) == "broken" {
			fmt.Fprintln(os.Stderr, "Error: listen EADDRINUSE: address already in use :::3000")
			os.Exit(3)
		}
	case "log": // the other words are the log, what happens to it, the new text and the exit code
		writeLog(args[1], args[2], args[3])
		code, _ := strconv.Atoi(args[4])
		os.Exit(code)
	}
	os.Exit(0)
}

func helper(t *testing.T, what string) []string {
	t.Setenv("OOPSDEX_RUN_HELPER", "1")
	return []string{"run", "--", os.Args[0], "-test.run=^TestRunHelper$", "--", what}
}

func TestRun(t *testing.T) {
	code, out, errOut := oopsdex("", helper(t, "known")...)
	if code != 3 || !strings.Contains(out, "building the app") || !strings.Contains(errOut, "address already in use :::3000") ||
		!strings.Contains(errOut, "failed with exit code 3") || !strings.Contains(errOut, "❌ ") || strings.Contains(errOut, "(line ") {
		t.Errorf("a known error: exit code %d\n%s\n%s", code, out, errOut)
	}

	code, out, errOut = oopsdex("", helper(t, "ok")...)
	if code != exitOK || !strings.Contains(out, "building the app") || errOut != "" {
		t.Errorf("a command that works must stay silent: exit code %d\n%s\n%s", code, out, errOut)
	}

	code, _, errOut = oopsdex("", helper(t, "unknown")...)
	if code != 1 || !strings.Contains(errOut, "No known error found") || !strings.Contains(errOut, "flux capacitor") {
		t.Errorf("an unknown error: exit code %d\n%s", code, errOut)
	}

	code, _, errOut = oopsdex("", helper(t, "colors")...)
	if code != 1 || !strings.Contains(errOut, "\n❌ ") {
		t.Errorf("an error in color: exit code %d\n%s", code, errOut)
	}

	if _, out, _ := oopsdex("", helper(t, "env")...); !strings.Contains(out, "PYTHONUNBUFFERED=1") {
		t.Errorf("Python must show its output right away:\n%s", out)
	}
}

func TestRunDoesNotWaitForBackgroundOutput(t *testing.T) {
	for _, tt := range []struct {
		what string
		code int
	}{{"ok", 0}, {"known", 3}} {
		args := append(helper(t, "background"), tt.what)
		code, out, errOut := oopsdex("", args...)
		// Check which output arrived instead of timing the test process itself.
		if code != tt.code || out != "building the app\n" {
			t.Errorf("%s: exit code %d, stdout %q, stderr %q", tt.what, code, out, errOut)
		}
		if tt.code == 0 && errOut != "" {
			t.Errorf("successful command: unexpected error %q", errOut)
		}
		if tt.code != 0 && !strings.Contains(errOut, "failed with exit code 3") {
			t.Errorf("missing failure explanation: %q", errOut)
		}
	}
}

func TestRunJSON(t *testing.T) {
	const known = "Error: listen EADDRINUSE: address already in use :::3000"
	for _, tt := range []struct {
		what, stderr string // stderr is what the command itself prints there
		code, found  int
	}{
		{"known", known + "\n", 3, 1},
		{"unfinished", known, 1, 1}, // the JSON still starts on its own line
		{"unknown", "Error: the flux capacitor is empty\n", 1, 0},
	} {
		args := helper(t, tt.what)
		code, out, errOut := oopsdex("", append([]string{"run", "--json"}, args[1:]...)...)
		rest, ok := strings.CutPrefix(errOut, tt.stderr+"\n")
		var list []jsonFinding
		if err := json.Unmarshal([]byte(rest), &list); !ok || err != nil || list == nil || len(list) != tt.found {
			t.Errorf("%s: want the command's output and then JSON, got %v\n%s", tt.what, err, errOut)
			continue
		}
		if code != tt.code || out != "building the app\n" {
			t.Errorf("%s: exit code %d, output %q", tt.what, code, out)
		}
		// Without a last line break, the search can join the two outputs into one line, so
		// only the complete line has a fixed text to compare.
		if tt.what != "known" {
			continue
		}
		// The fields are those of explain --json. The line numbers depend on which of the
		// two outputs of the command arrives first.
		want := explainJSON(t, "building the app\n"+known+"\n")[0]
		got := list[0]
		got.FirstLine, got.LastLine = want.FirstLine, want.LastLine
		if !reflect.DeepEqual(got, want) {
			t.Errorf("%s: got %+v, want %+v", tt.what, got, want)
		}
	}

	args := helper(t, "ok")
	code, out, errOut := oopsdex("", append([]string{"run", "--json"}, args[1:]...)...)
	if code != exitOK || out != "building the app\n" || errOut != "" {
		t.Errorf("a command that works must stay silent: exit code %d\n%s\n%s", code, out, errOut)
	}
}

// writeLog changes a log like an app does while it runs.
func writeLog(path, how, text string) {
	switch how {
	case "both": // also in the output
		fmt.Fprint(os.Stderr, text)
	case "copy": // more text than fits on a command line
		more, err := os.ReadFile(filepath.Join(filepath.Dir(path), "more.log"))
		if err != nil {
			panic(err)
		}
		text = string(more)
	case "truncate":
		os.Truncate(path, 0)
	case "again": // like "command > app.log", at a later time than the last one
		os.Truncate(path, 0)
		defer os.Chtimes(path, time.Time{}, time.Now().Add(time.Hour))
	case "rotate":
		os.Rename(path, path+".1")
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		panic(err)
	}
	defer f.Close()
	f.WriteString(text)
}

// runWithLog runs a command that does something to the log, prints no error and fails.
func runWithLog(t *testing.T, path, how, text string, options ...string) (code int, stdout, stderr string) {
	args := append(helper(t, "log"), path, how, text, "3")
	return oopsdex("", slices.Concat([]string{"run", "--log", path}, options, args[1:])...)
}

func TestRunLog(t *testing.T) {
	const old = "npm error code EACCES\n"
	const added = "npm error code ERESOLVE\n"
	long := strings.Repeat("all is fine here\n", 20)
	for name, tt := range map[string]struct {
		old, how, text string // without old text, there is no log before the command
	}{
		"added":        {old + long, "append", added},
		"no log yet":   {"", "append", added},
		"cut short":    {old + long, "truncate", added},
		"replaced":     {old, "rotate", long + added},
		"no last line": {old, "append", strings.TrimSuffix(added, "\n")},
		"very large":   {old, "append", "" /* filled below */},
	} {
		t.Run(name, func(t *testing.T) {
			folder := t.TempDir()
			path := filepath.Join(folder, "app.log")
			if tt.old != "" {
				writeFile(t, folder, "app.log", tt.old)
			}
			if name == "very large" {
				// Too long for the command line, so it is in the log when the command ends.
				writeFile(t, folder, "more.log", strings.Repeat("all is fine here\n", 500_000)+added)
				tt.how = "copy"
			}
			code, out, errOut := runWithLog(t, path, tt.how, tt.text)
			if code != 3 || out != "building the app\n" || !strings.Contains(errOut, "failed with exit code 3") ||
				!strings.Contains(errOut, "In "+path+":\n\n❌ ") || !strings.Contains(errOut, "ERESOLVE") || strings.Contains(errOut, "EACCES") {
				t.Errorf("only the new error of the log should be explained: exit code %d\n%s\n%s", code, out, errOut)
			}
		})
	}
}

// The second run writes exactly the same log as the first one.
func TestRunLogTwice(t *testing.T) {
	path := filepath.Join(t.TempDir(), "build.log")
	for run := range 2 {
		code, _, errOut := runWithLog(t, path, "again", "npm error code ERESOLVE\n")
		if code != 3 || !strings.Contains(errOut, "In "+path+":\n\n❌ ") {
			t.Errorf("run %d: exit code %d\n%s", run+1, code, errOut)
		}
		os.Chtimes(path, time.Time{}, time.Now().Add(-time.Hour))
	}
}

func TestRunLogReports(t *testing.T) {
	const inUse = "Error: listen EADDRINUSE: address already in use :::3000"
	folder := t.TempDir()
	path := filepath.Join(folder, "app.log")
	writeFile(t, folder, "app.log", "npm error code EACCES\n")

	code, _, errOut := runWithLog(t, path, "append", "fine\n")
	if code != 3 || !strings.Contains(errOut, "No errors found.") || strings.Contains(errOut, "EACCES") {
		t.Errorf("an old error: exit code %d\n%s", code, errOut)
	}

	_, _, errOut = runWithLog(t, path, "append", "Error: the flux capacitor is empty\n")
	if !strings.Contains(errOut, "No known error found") || !strings.Contains(errOut, "flux capacitor") {
		t.Errorf("an unknown error in the log:\n%s", errOut)
	}

	args := helper(t, "known")
	_, _, errOut = oopsdex("", append([]string{"run", "--log", path}, args[1:]...)...)
	if strings.Count(errOut, "❌ ") != 1 || strings.Contains(errOut, "In "+path) {
		t.Errorf("an error in the output only:\n%s", errOut)
	}

	code, _, errOut = runWithLog(t, path, "append", "npm error code ERESOLVE\n", "--json")
	var list []jsonFinding
	if err := json.Unmarshal([]byte(strings.TrimPrefix(errOut, "\n")), &list); err != nil || code != 3 || len(list) != 1 || list[0].File != path {
		t.Errorf("JSON: exit code %d, %v\n%s", code, err, errOut)
	}

	// The same error in the output and in the log is explained once.
	args = append(helper(t, "log"), path, "both", inUse+"\n", "3")
	code, _, errOut = oopsdex("", append([]string{"run", "--log", path}, args[1:]...)...)
	if code != 3 || strings.Count(errOut, "❌ ") != 1 {
		t.Errorf("the same error twice: exit code %d\n%s", code, errOut)
	}

	args = helper(t, "log")
	code, out, errOut := oopsdex("", append([]string{"run", "--log", path}, append(args[1:], path, "append", "npm error code ERESOLVE\n", "0")...)...)
	if code != exitOK || out != "building the app\n" || errOut != "" {
		t.Errorf("a command that works must stay silent: exit code %d\n%s\n%s", code, out, errOut)
	}

	code, out, errOut = oopsdex("", "run", "--log", folder, "--", "go", "version")
	if code != exitFailure || out != "" || !strings.Contains(errOut, "isn't a normal file") {
		t.Errorf("a folder as log: exit code %d\n%s\n%s", code, out, errOut)
	}
}

// TestOnlyNew: a known error in the output and in the log must not hide an unknown one in the log.
func TestOnlyNew(t *testing.T) {
	list := entries(t)
	read := func(text string) explain.Report {
		report, err := explain.Text(text, list)
		if err != nil || len(report.Findings) != 1 {
			t.Fatalf("%v, %+v", err, report)
		}
		return report
	}
	const known = "npm error code ERESOLVE\n\nready\n\n"
	const unknown = "Error: the flux capacitor is empty\n"
	for _, tt := range []struct {
		output string
		times  int
	}{{known, 1}, {known + unknown, 1}} {
		output := read(tt.output)
		var out strings.Builder
		printRunReports(&out, []source{{report: output}, {name: "app.log", report: onlyNew(read(known+unknown), output)}})
		if got := strings.Count(out.String(), "flux capacitor"); got != tt.times || strings.Count(out.String(), "❌ ") != 1 ||
			strings.Contains(out.String(), "In app.log") != (tt.output == known) {
			t.Errorf("%d times:\n%s", got, out.String())
		}
	}
}

func TestRunArguments(t *testing.T) {
	// "go" has its own --help, which must reach it and not Oopsdex.
	code, out, errOut := oopsdex("", "run", "--", "go", "version", "--help")
	if code == exitOK || !strings.Contains(errOut, "usage: go version") || strings.Contains(out, "Usage:") {
		t.Errorf("exit code %d\n%s\n%s", code, out, errOut)
	}
	for _, tt := range []struct {
		args []string
		want string
	}{
		{nil, "write the command"},
		{[]string{"--"}, "write the command"},
		{[]string{"npm", "test"}, "write the command"},
		{[]string{"--json"}, "write the command"},
		{[]string{"--json", "go"}, "write the command"},
		{[]string{"--yaml", "--", "go"}, `no option "--yaml"`},
		{[]string{"--log", "--", "go"}, "--log needs a file"},
		{[]string{"--log", "--json", "--", "go"}, "--log needs a file"},
		{[]string{"--log", "a.log", "--log", "b.log", "--", "go"}, "one --log"},
		{[]string{"--", "oopsdex-no-such-program"}, "can't start"},
	} {
		if code, _, errOut := oopsdex("", append([]string{"run"}, tt.args...)...); code != exitFailure || !strings.Contains(errOut, tt.want) {
			t.Errorf("run %v: exit code %d, %q", tt.args, code, errOut)
		}
	}
}

func TestRunEnv(t *testing.T) {
	env := runEnv([]string{"PATH=/bin", "PYTHONUNBUFFERED=0"}, nil)
	if !slices.Contains(env, "PYTHONUNBUFFERED=0") || slices.Contains(env, "PYTHONUNBUFFERED=1") {
		t.Errorf("a setting of the person must stay: %v", env)
	}
	if slices.ContainsFunc(env, func(v string) bool { return strings.HasPrefix(v, "FORCE_COLOR=") }) {
		t.Errorf("colors only for a terminal: %v", env)
	}
}
