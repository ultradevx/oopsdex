package cli

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unicode/utf8"
)

const ciLog = `##[group]Run npm ci
##[endgroup]
npm warn deprecated glob@7.2.3
ERROR: the cache is too old, building a new one
##[group]Run npm test
shell: /usr/bin/bash -e {0}
##[endgroup]
> jest

FAIL src/cart.test.js
  ● adds a product

    TypeError: Cannot read properties of undefined (reading 'price')

      at total (src/cart.js:14:22)

npm error Lifecycle script ` + "`test`" + ` failed with error:
npm error code 1
##[error]Process completed with exit code 1.
Post job cleanup.
`

const ciCause = `GitHub Actions, 20 lines. It failed in the step "Run npm test".

❌ The first real error is in line 13:

     10   FAIL src/cart.test.js
     11     ● adds a product
   > 13       TypeError: Cannot read properties of undefined (reading 'price')
     15         at total (src/cart.js:14:22)

   In your code: src/cart.js:14
`

func TestCause(t *testing.T) {
	folder := t.TempDir()
	writeFile(t, folder, "ci.log", ciLog)
	code, out, errOut := oopsdex("", "cause", filepath.Join(folder, "ci.log"))
	if code != exitOK || errOut != "" || !strings.HasPrefix(out, ciCause) {
		t.Fatalf("exit code %d\n%s%s\nwant\n%s", code, out, errOut, ciCause)
	}
	for _, want := range []string{"   Cause:\n", "   Fix:\n", "What came after it, and is only a result of it:\n\n     17   npm error",
		"Before it there is 1 line that looks like an error but didn't stop anything (line 4).\n"} {
		if !strings.Contains(out, want) {
			t.Errorf("it doesn't say %q:\n%s", want, out)
		}
	}
	for _, args := range [][]string{{"cause"}, {"cause", "-"}} {
		if code, piped, _ := oopsdex(ciLog, args...); code != exitOK || piped != out {
			t.Errorf("%v prints something else for a pipe: exit code %d\n%s", args, code, piped)
		}
	}
}

func TestCauseNotSure(t *testing.T) {
	code, out, _ := oopsdex("building\nit failed somehow\nmake: *** [Makefile:3: all] Error 1\n", "cause")
	if code != exitOK || !strings.HasPrefix(out, "Read 3 lines.\n\n❌ This is probably the first real error, in line 2:\n") ||
		!strings.Contains(out, "\nThe handbook doesn't know this error yet.") {
		t.Errorf("exit code %d\n%s", code, out)
	}

	code, out, _ = oopsdex("all is well\n", "cause")
	if code != exitNothing || out != "Read 1 line.\n\n✅ This log has no error that stopped anything.\n" {
		t.Errorf("nothing failed: exit code %d\n%s", code, out)
	}
	code, out, _ = oopsdex("Error: one\nError: two\nJob succeeded\n", "cause")
	if code != exitNothing || !strings.HasSuffix(out, "\n\nThere are 2 lines that look like errors but didn't stop anything (first: line 1).\n") {
		t.Errorf("everything went well after all: exit code %d\n%s", code, out)
	}
}

func TestCauseJSON(t *testing.T) {
	code, out, _ := oopsdex(ciLog, "cause", "--json")
	var got jsonCause
	if err := json.Unmarshal([]byte(out), &got); code != exitOK || err != nil {
		t.Fatalf("exit code %d, %v\n%s", code, err, out)
	}
	if got.Kind != "github-actions" || got.Lines != 20 || got.Step != "Run npm test" || !got.Sure || got.ExitCode == nil || *got.ExitCode != 1 {
		t.Errorf("got %+v", got)
	}
	if c := got.Cause; c == nil || c.Line != 13 || c.Count != 1 || c.File != "src/cart.js" || c.FileLine != 14 || len(c.Around) != 4 {
		t.Errorf("cause: %+v", c)
	} else if k := c.Known; k == nil || k.Title == "" || k.Cause == "" || k.Fix == "" || k.Page != website+"errors/"+k.ID+"/" {
		t.Errorf("known: %+v", k)
	}
	if len(got.After) != 3 || got.After[2].Line != 19 || got.Before != (jsonBefore{Count: 1, First: 4}) {
		t.Errorf("after: %+v, before: %+v", got.After, got.Before)
	}

	// Other programs read this, so what is missing is null or [], and not left out.
	code, out, _ = oopsdex("all is well\n", "cause", "--json")
	for _, want := range []string{`"cause": null`, `"exitCode": null`, `"after": []`, `"job": ""`, `"step": ""`, `"commands": []`, `"sure": false`,
		"\"names\": [],\n    \"more\": 0", "\"errors\": [],\n    \"more\": 0"} {
		if code != exitNothing || !strings.Contains(out, want) {
			t.Errorf("exit code %d, want %s:\n%s", code, want, out)
		}
	}
}

func TestCauseInput(t *testing.T) {
	folder := t.TempDir()
	writeFile(t, folder, "broken.gz", "\x1f\x8bnot a zip")
	for _, tt := range []struct {
		args []string
		want string
	}{
		{[]string{"nope.log"}, `there is no file called "nope.log"`},
		{[]string{folder}, "is a folder"},
		{[]string{"a.log", "b.log"}, "cause reads one log at a time"},
		{[]string{"--jsn"}, "unknown option --jsn"},
		{[]string{"--clipboard", "a.log"}, "--clipboard reads the text you copied"},
		{[]string{filepath.Join(folder, "broken.gz")}, "broken.gz"},
	} {
		if code, out, errOut := oopsdex("", append([]string{"cause"}, tt.args...)...); code != exitFailure || out != "" || !strings.Contains(errOut, tt.want) {
			t.Errorf("%v: exit code %d, output %q, error %q", tt.args, code, out, errOut)
		}
	}

	var out bytes.Buffer
	app := App{Handbook: os.DirFS("../.."), Stdin: strings.NewReader("Error: no config\n"), Stdout: &out, Stderr: &out,
		Copied: func() (string, error) { return ciLog, nil }}
	if code := app.Run([]string{"cause", "--clipboard"}); code != exitOK || !strings.Contains(out.String(), "line 13") {
		t.Errorf("--clipboard: exit code %d\n%s", code, out.String())
	}
}

func TestMCPCause(t *testing.T) {
	dir := t.TempDir()
	text, data, failed := callTool(t, dir, "find_cause", map[string]string{"text": ciLog})
	cause, _ := data["cause"].(map[string]any)
	if failed || !strings.HasPrefix(text, "GitHub Actions, 20 lines.") || data["step"] != "Run npm test" || cause["line"] != 13.0 || cause["known"] == nil {
		t.Fatalf("find_cause:\n%s\n%v", text, data)
	}

	for _, want := range []string{
		"The exit code is 1.\n\nThe first real error is in line 13:\n10: FAIL src/cart.test.js\n11:   ● adds a product\n> 13:     TypeError: ",
		"\nIn the code of the project: src/cart.js:14\n",
		"\nWhat came after it, and is only a result of it:\n17: npm error",
		"\n19: Process completed with exit code 1.\n",
		"\nBefore it there is 1 line that looks like an error but didn't stop anything (line 4).\n",
		"\nThe handbook knows this error: ", "\nCause: ", "\nFix: ",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("find_cause doesn't say %q:\n%s", want, text)
		}
	}

	// A log in the project. What it returns has no secrets.
	os.WriteFile(filepath.Join(dir, "ci.log"), []byte("deploy\nError: refused with password=Winter2024\nmake: *** [Makefile:3: all] Error 1\n"), 0o644)
	text, data, failed = callTool(t, dir, "find_cause", map[string]string{"file": "ci.log"})
	cause, _ = data["cause"].(map[string]any)
	if failed || cause["line"] != 2.0 || cause["known"] != nil {
		t.Errorf("find_cause didn't read the log, or knows too much: failed %v, line %v", failed, cause["line"])
	}
	if all, _ := json.Marshal(data); strings.Contains(text+string(all), "Winter2024") {
		t.Error("find_cause returns a password")
	}

	text, data, failed = callTool(t, dir, "find_cause", map[string]string{"text": "all is well"})
	if failed || data["cause"] != nil || !strings.Contains(text, "no error that stopped anything") {
		t.Errorf("a healthy log:\n%s\n%v", text, data)
	}
	outside := filepath.Join(t.TempDir(), "secret.log")
	os.WriteFile(outside, []byte(ciLog), 0o644)
	if text, _, failed = callTool(t, dir, "find_cause", map[string]string{"file": outside}); !failed || !strings.Contains(text, "only reads files in") {
		t.Errorf("a file outside of the project: %s", text)
	}
	if text, _, failed = callTool(t, dir, "find_cause", map[string]string{}); !failed || !strings.Contains(text, "Give either text") {
		t.Errorf("without anything: %s", text)
	}
}

// maxAIText is what an AI should have to read at most, also if a log has many megabytes.
const maxAIText = 6000

// TestMCPCauseSize has a log with too much of everything.
func TestMCPCauseSize(t *testing.T) {
	long := strings.Repeat("a long line ", 100)
	var log strings.Builder
	fmt.Fprintf(&log, "Complete job name: %s\n##[group]Run %s\n%s%s\nshell: /usr/bin/bash -e {0}\n##[endgroup]\n", long, long, strings.Repeat("make "+long+"\n", 30), long)
	for i := range 300 {
		fmt.Fprintf(&log, "--- FAIL: TestCart%d/%s (0.00s)\n    cart_test.go:%d: TypeError: Cannot read properties of undefined (reading 'price') %d %s\n%s", i, strings.Repeat("x", 90), i+1, i, long, strings.Repeat("        "+long+"\n", 50))
	}
	for i := range 26 {
		fmt.Fprintf(&log, "cart_%c.go:7:2: undefined: %s\n", 'a'+i, long)
	}
	log.WriteString(strings.Repeat("make: *** ["+long+"] Error 1\n", 50) + "##[error]Process completed with exit code 2.\n")

	dir := t.TempDir()
	writeFile(t, dir, "ci.log", log.String())
	text, data, failed := callTool(t, dir, "find_cause", map[string]string{"file": "ci.log"})
	if cause, _ := data["cause"].(map[string]any); failed || cause["known"] == nil {
		t.Fatalf("find_cause:\n%s", text)
	}
	if n := utf8.RuneCountInString(text); n > maxAIText || n < maxAIText/2 {
		t.Errorf("find_cause returns %d letters, want at most %d and not much less", n, maxAIText)
	}
	for _, want := range []string{"What failed (300):\n- TestCart0/", "\nand 2", "\nOther errors in the same step:\n", "Process completed with exit code 2.", "The commands of this step:"} {
		if !strings.Contains(text, want) {
			t.Errorf("find_cause doesn't say %q:\n%s", want, text)
		}
	}
	for l := range strings.Lines(text) {
		if strings.Contains(l, "a long line") && !strings.HasSuffix(l, "…\n") && !strings.Contains(l, "The job is") {
			t.Errorf("this line is cut, but it doesn't say so: %q", l)
		}
	}

	// People see only a few lines, and they are shorter.
	_, out, _ := oopsdex(log.String(), "cause")
	if n := strings.Count(out, "\n"); n > 60 {
		t.Errorf("people see %d lines:\n%s", n, out)
	}
}

// TestCauseNoReason has a step that says nothing about why it failed. Then its commands help.
func TestCauseNoReason(t *testing.T) {
	_, out, _ := oopsdex("##[group]Run ./check.sh\n./check.sh\nshell: /usr/bin/bash -e {0}\n##[endgroup]\n##[error]Process completed with exit code 1.\n", "cause")
	if !strings.Contains(out, "   The log doesn't say why. These are the commands of the step:\n\n     ./check.sh\n") {
		t.Errorf("it doesn't show the commands:\n%s", out)
	}
}
