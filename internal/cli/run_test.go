package cli

import (
	"encoding/json"
	"fmt"
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"
)

// TestRunHelper is the command that the tests of run start. It is this test program again,
// so it works the same on every system.
func TestRunHelper(t *testing.T) {
	if os.Getenv("OOPSDEX_RUN_HELPER") != "1" {
		t.Skip("only started by the tests of run")
	}
	args := os.Args[slices.Index(os.Args, "--")+1:]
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
