package cli

import (
	"bytes"
	"io"
	"os"
	"os/exec"
	"strings"
	"testing"

	"github.com/ultradevx/oopsdex/internal/check"
	"github.com/ultradevx/oopsdex/internal/handbook"
)

// A script, a hook, CI or a task of an editor must never wait for a key.
func TestWhoIsAsked(t *testing.T) {
	typed := func() (bool, bool) { return true, false }
	for name, tt := range map[string]struct {
		env         map[string]string
		startScreen bool
		direct      func() (bool, bool)
		want        bool
		limit       bool
	}{
		"typed":                         {nil, false, typed, true, false},
		"in a script":                   {nil, false, func() (bool, bool) { return false, true }, false, false},
		"nobody can say":                {nil, false, func() (bool, bool) { return false, false }, true, true},
		"on the start screen":           {nil, true, func() (bool, bool) { return false, true }, true, false},
		"CI":                            {map[string]string{"CI": "true"}, false, typed, false, false},
		"CI, on the start screen":       {map[string]string{"CI": "1"}, true, typed, false, false},
		"a hook of Git":                 {map[string]string{"GIT_INDEX_FILE": ".git/index"}, false, typed, false, false},
		"a script of npm":               {map[string]string{"npm_lifecycle_event": "lint"}, false, typed, false, false},
		"make":                          {map[string]string{"MAKELEVEL": "1"}, false, typed, false, false},
		"a variable that says nothing":  {map[string]string{"TERM": "xterm"}, false, typed, true, false},
		"Azure, which doesn't set CI":   {map[string]string{"TF_BUILD": "True"}, false, typed, false, false},
		"Jenkins, which doesn't either": {map[string]string{"BUILD_NUMBER": "7"}, false, typed, false, false},
	} {
		p := person{typed: tt.startScreen, direct: tt.direct, env: func(name string) string { return tt.env[name] }}
		if ok, limit := p.mayAsk(); ok != tt.want || (limit > 0) != tt.limit {
			t.Errorf("%s: got %v, %v", name, ok, limit)
		}
	}
	p := person{in: strings.NewReader("\r"), out: io.Discard, typed: true, env: func(string) string { return "" }, direct: typed}
	if ok, _ := p.asks(); ok {
		t.Error("nobody can press a key in a pipe")
	}
}

// The tests run like a script. On Windows, nobody can say.
func TestStartedDirectly(t *testing.T) {
	if os.Getenv("OOPSDEX_TEST_DIRECT") == "" {
		cmd := exec.Command(os.Args[0], "-test.run=^TestStartedDirectly$")
		cmd.Env = append(os.Environ(), "OOPSDEX_TEST_DIRECT=1")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Errorf("%v\n%s", err, out)
		}
		return
	}
	if sure, _ := startedDirectly(); sure {
		t.Error("another program started this one, and it says that a person did")
	}
}

func TestCheckLook(t *testing.T) {
	folder := t.TempDir()
	writeFile(t, folder, "main.go", "c.InsecureSkipVerify = true\n")
	for _, args := range [][]string{{"--json"}, {"--sarif"}, {"--staged"}, {"--fix"}} {
		if code, out, errOut := oopsdex("", append([]string{"check", "--look", folder}, args...)...); code != exitFailure || out != "" || !strings.Contains(errOut, "--look is for a person") {
			t.Errorf("%v: %d, %q, %q", args, code, out, errOut)
		}
	}
	if code, out, errOut := oopsdex("\r", "check", "--look", folder); code != exitFailure || out != "" || !strings.Contains(errOut, "--look needs a terminal window") {
		t.Errorf("%d, %q, %q", code, out, errOut)
	}
	// Without a terminal, the question never comes, and the result is the same.
	if code, out, errOut := oopsdex("\r", "check", folder); code != exitProblem || strings.Contains(out, "Press Enter") || errOut != "" {
		t.Errorf("%d, %q, %q", code, out, errOut)
	}
}

func TestPrintLook(t *testing.T) {
	c := &handbook.Check{Title: "It isn't checked", Risk: "Anyone can read it.", Fix: "1. Check it.", Links: []string{"https://example.com"}}
	f := check.Finding{Check: c, Places: []check.Place{{File: "a.go", Line: 3, Text: "one()", Near: check.Near{Before: "before()", After: "after()"}}, {File: "b\x1b[2J.go", Line: 7, Text: "two()"}}}
	var out bytes.Buffer
	printLook(&out, f, 0)
	for _, want := range []string{"● It isn't checked\n  Possible problem, place 1 of 2\n", "  a.go:3\n", "2 | before()", "> 3 | one()", "4 | after()", "Risk:  Anyone", "Fix:   1. Check it.", "More:  https://example.com",
		"oopsdex:ignore", "● All 2 places\n  a.go:3\n  b?[2J.go:7\n"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("%q is missing:\n%s", want, out.String())
		}
	}
	if strings.Contains(out.String(), "two()") {
		t.Error("only the place that somebody looks at shows its lines")
	}

	list := problemsToLook(check.Report{Findings: []check.Finding{f}})
	if len(list) != 1 || list[0].Title != c.Title || list[0].Fix != c.Fix || len(list[0].Places) != 2 || list[0].Places[1].File != "b\x1b[2J.go" {
		t.Errorf("got %+v", list) // an editor needs the name as it is
	}
	out.Reset()
	f.Places = f.Places[:1]
	printLook(&out, f, 0)
	if strings.Contains(out.String(), "All 1") || !strings.Contains(out.String(), "  Possible problem\n") {
		t.Errorf("got %s", out.String())
	}
}
