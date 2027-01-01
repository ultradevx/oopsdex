package cli

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/ultradevx/oopsdex/internal/explain"
	"github.com/ultradevx/oopsdex/internal/handbook"
	"github.com/ultradevx/oopsdex/internal/logs"
)

func entries(t testing.TB) []handbook.Entry {
	t.Helper()
	list, err := handbook.LoadErrors(os.DirFS("../.."))
	if err != nil {
		t.Fatal(err)
	}
	return list
}

// oopsdex runs the program like a user would.
func oopsdex(stdin string, args ...string) (code int, stdout, stderr string) {
	var out, errOut bytes.Buffer
	app := App{Handbook: os.DirFS("../.."), Stdin: strings.NewReader(stdin), Stdout: &out, Stderr: &errOut}
	code = app.Run(args)
	return code, out.String(), errOut.String()
}

func explainJSON(t *testing.T, stdin string, args ...string) []jsonFinding {
	t.Helper()
	_, out, errOut := oopsdex(stdin, append([]string{"explain", "--json"}, args...)...)
	var list []jsonFinding
	if err := json.Unmarshal([]byte(out), &list); err != nil {
		t.Fatalf("output isn't JSON: %v\n%s%s", err, out, errOut)
	}
	return list
}

// The logs in testdata/ come from real failures; only paths were changed.
func TestExplainRealLogs(t *testing.T) {
	got := explainJSON(t, "", "testdata/laravel.log")
	want := []struct {
		id    string
		count int
	}{
		{"php/laravel/vite-manifest-not-found", 0}, // Laravel repeats this one in the trace
		{"php/laravel/route-not-defined", 3},
		{"php/laravel/target-class-does-not-exist", 1},
		{"php/call-on-null", 1},
	}
	if len(got) != len(want) {
		t.Fatalf("got %d findings, want %d: %+v", len(got), len(want), got)
	}
	for i, w := range want {
		if got[i].ID != w.id {
			t.Errorf("finding %d is %s, want %s", i, got[i].ID, w.id)
		}
		// Laravel writes the message twice on one line. That counts once.
		if w.count > 0 && got[i].Count != w.count {
			t.Errorf("%s: counted %d times, want %d", w.id, got[i].Count, w.count)
		}
	}
	if got[1].Text[:len("Route [nope] not defined")] != "Route [nope] not defined" {
		t.Errorf("text should start at the error, got %q", got[1].Text)
	}

	got = explainJSON(t, "", "testdata/npm-eresolve.log")
	if len(got) != 1 || got[0].ID != "js/npm/eresolve" || got[0].FirstLine != 1 {
		t.Errorf("npm log: got %+v", got)
	}
}

func TestExplainInputs(t *testing.T) {
	const msg = "npm error code ERESOLVE"
	file := filepath.Join(t.TempDir(), "my build.log")
	if err := os.WriteFile(file, []byte("ok\n"+msg+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	for name, tt := range map[string]struct {
		stdin string
		args  []string
		line  int
	}{
		"pasted text":       {"", []string{msg}, 1},
		"pipe":              {"a\nb\n" + msg, nil, 3},
		"dash":              {msg, []string{"-"}, 1},
		"file with a space": {"", []string{file}, 2},
	} {
		got := explainJSON(t, tt.stdin, tt.args...)
		if len(got) != 1 || got[0].FirstLine != tt.line {
			t.Errorf("%s: got %+v", name, got)
		}
	}
}

func TestExplainCompressedLog(t *testing.T) {
	var data bytes.Buffer
	w := gzip.NewWriter(&data)
	fmt.Fprintln(w, "ok\nnpm error code ERESOLVE")
	w.Close()
	folder := t.TempDir()
	writeFile(t, folder, "build.log.2.gz", data.String())
	writeFile(t, folder, "broken.gz", data.String()[:data.Len()/2])

	for name, got := range map[string][]jsonFinding{
		"file": explainJSON(t, "", filepath.Join(folder, "build.log.2.gz")),
		"pipe": explainJSON(t, data.String()),
	} {
		if len(got) != 1 || got[0].ID != "js/npm/eresolve" || got[0].FirstLine != 2 {
			t.Errorf("%s: got %+v", name, got)
		}
	}

	code, out, errOut := oopsdex("", "explain", filepath.Join(folder, "broken.gz"))
	if code != exitFailure || !strings.Contains(errOut, "broken.gz: this compressed log (.gz) is damaged") || out != "" {
		t.Errorf("broken file: exit code %d, output %q, error %q", code, out, errOut)
	}
}

func TestExplainOutput(t *testing.T) {
	log := "start\n" + strings.Repeat("Error: Cannot find module 'x'\n", 1500)
	code, out, _ := oopsdex(log, "explain")
	if code != exitOK {
		t.Errorf("exit code %d, want %d", code, exitOK)
	}
	for _, want := range []string{"Cannot find module 'x'", "line 2, seen on 1,500 lines, last on line 1,501", "Cause:", "Fix:"} {
		if !strings.Contains(out, want) {
			t.Errorf("output misses %q:\n%s", want, out)
		}
	}
	if strings.Contains(out, "```") {
		t.Error("code block marks should not be printed")
	}

	_, out, _ = oopsdex("", "explain", "testdata/laravel.log", "testdata/npm-eresolve.log")
	if !strings.Contains(out, "=== testdata/laravel.log ===") || !strings.Contains(out, "=== testdata/npm-eresolve.log ===") {
		t.Errorf("with several files, each needs a heading:\n%s", out)
	}
}

func TestExplainNothingKnown(t *testing.T) {
	code, out, _ := oopsdex("fine\nFATAL: flux capacitor\nFATAL: flux capacitor\n", "explain")
	if code != exitNothing {
		t.Errorf("exit code %d, want %d", code, exitNothing)
	}
	if strings.Count(out, "flux capacitor") != 1 || !strings.Contains(out, "line 2") || !strings.Contains(out, handbook.NewEntryURL) {
		t.Errorf("the unknown error should be shown once, with a link:\n%s", out)
	}

	code, out, _ = oopsdex("all good\n", "explain")
	if code != exitNothing || !strings.Contains(out, "No errors found") {
		t.Errorf("clean log: exit code %d\n%s", code, out)
	}
	if _, out, _ = oopsdex("all good\n", "explain", "--json"); strings.TrimSpace(out) != "[]" {
		t.Errorf("clean log as JSON: got %s, want []", out)
	}
}

// The known errors aren't everything, and the answer says so.
func TestExplainOthers(t *testing.T) {
	const log = "npm error code ERESOLVE\n\nFATAL: flux capacitor\n"
	code, out, _ := oopsdex(log, "explain")
	if code != exitOK || !strings.HasSuffix(out, "\n\n1 more line looks like an error, but it isn't in the handbook yet:\n\n   line 3: FATAL: flux capacitor\n") {
		t.Errorf("one more: exit code %d\n%s", code, out)
	}
	_, out, _ = oopsdex(log+"\nError: b\n\nError: c\n\nError: d\n", "explain")
	if !strings.Contains(out, "\n4 more lines look like errors, but they aren't in the handbook yet. The newest:\n\n   line 5: Error: b\n") {
		t.Errorf("four more:\n%s", out)
	}
	_, out, _ = oopsdex(log, "explain", "--json")
	var found []struct {
		ID     string
		Others []struct {
			Line int
			Text string
		} `json:"other_errors"`
	}
	if err := json.Unmarshal([]byte(out), &found); err != nil || len(found) != 1 || len(found[0].Others) != 1 || found[0].Others[0].Line != 3 {
		t.Errorf("as JSON: %v\n%s", err, out)
	}
	if _, out, _ = oopsdex("npm error code ERESOLVE\n", "explain", "--json"); strings.Contains(out, "other_errors") {
		t.Errorf("without another error, there is no field:\n%s", out)
	}
}

func TestExplainSimilar(t *testing.T) {
	code, out, _ := oopsdex("", "explain", "circular import")
	if code != exitNothing || !strings.Contains(out, "looks similar") || !strings.Contains(out, "oopsdex show python/circular-import") {
		t.Errorf("a few words: exit code %d, want %d\n%s", code, exitNothing, out)
	}
	code, out, _ = oopsdex("ok\nError: listen EADDRINUSE :::3000\n", "explain")
	if code != exitNothing || !strings.Contains(out, "line 2") || !strings.Contains(out, "oopsdex show js/node/address-already-in-use") {
		t.Errorf("a line in a log: exit code %d, want %d\n%s", code, exitNothing, out)
	}
	// Scripts and CI must be able to trust the JSON, so it has no guesses.
	if _, out, _ = oopsdex("", "explain", "--json", "circular import"); strings.TrimSpace(out) != "[]" {
		t.Errorf("as JSON: got %s, want []", out)
	}
}

func TestExplainVeryLongLine(t *testing.T) {
	msg := "Error: Cannot find module 'x' "
	line := msg + strings.Repeat("y", 2*logs.MaxPiece) + msg
	got := explainJSON(t, line)
	if len(got) != 1 || got[0].Count != 1 || len([]rune(got[0].Text)) != logs.MaxExcerpt+1 {
		t.Errorf("one line should count once and be shortened, got %+v", got)
	}
}

func TestListAndShow(t *testing.T) {
	_, out, _ := oopsdex("", "list")
	if n := strings.Count(out, "\n"); n <= len(entries(t)) {
		t.Errorf("list printed %d lines, want errors and security checks", n)
	}
	for _, stack := range []string{"laravel", "php/laravel", "php"} {
		if _, out, _ = oopsdex("", "list", stack); !strings.Contains(out, "missing-app-key") || strings.Contains(out, "eresolve") {
			t.Errorf("list %s:\n%s", stack, out)
		}
	}
	// Capital letters and second names find the same stack.
	for stack, want := range map[string]string{
		"Laravel":    "missing-app-key",
		"PostgreSQL": "postgres/",
		"golang":     "go/",
		"JavaScript": "js/",
		"Node.js":    "node/",
		"nodejs":     "node/",
		"k8s":        "kubernetes/",
	} {
		if code, out, errOut := oopsdex("", "list", stack); code != exitOK || !strings.Contains(out, want) {
			t.Errorf("list %s: %d %s %s", stack, code, out, errOut)
		}
	}
	// An unknown stack keeps the spelling the person wrote.
	if code, _, errOut := oopsdex("", "list", "Cobol"); code != exitFailure || !strings.Contains(errOut, "Cobol") {
		t.Errorf("list of an unknown stack: %d %s", code, errOut)
	}
	for _, id := range []string{"php/laravel/missing-app-key", "missing-app-key",
		website + "errors/php/laravel/missing-app-key/", "https://oopsdex.ultradevx.dev/errors/php/laravel/missing-app-key/",
		"handbook/errors/php/laravel/missing-app-key.md", `handbook\errors\php\laravel\missing-app-key.md`} {
		if code, out, _ := oopsdex("", "show", id); code != exitOK || !strings.Contains(out, "key:generate") {
			t.Errorf("show %s: %d\n%s", id, code, out)
		}
	}
}

func TestShowJSON(t *testing.T) {
	show := func(args ...string) jsonShow {
		t.Helper()
		code, out, errOut := oopsdex("", append([]string{"show", "--json"}, args...)...)
		var entry jsonShow
		if code != exitOK || json.Unmarshal([]byte(out), &entry) != nil {
			t.Fatalf("show --json %v: exit code %d, output %q, error %q", args, code, out, errOut)
		}
		if entry.ID == "" || entry.Title == "" || len(entry.Links) == 0 {
			t.Errorf("show --json %v misses id, title or links: %+v", args, entry)
		}
		return entry
	}

	// An error entry, by its whole ID, its last part, and with --json last.
	for _, args := range [][]string{
		{"php/laravel/missing-app-key"}, {"missing-app-key"},
	} {
		if e := show(args...); e.ID != "php/laravel/missing-app-key" || e.Kind != "error" ||
			!strings.Contains(e.Cause, "APP_KEY") || !strings.Contains(e.Fix, "key:generate") ||
			e.Risk != "" || e.About != "" {
			t.Errorf("error entry %v: %+v", args, e)
		}
	}
	if code, out, _ := oopsdex("", "show", "missing-app-key", "--json"); code != exitOK ||
		!strings.Contains(out, `"id": "php/laravel/missing-app-key"`) {
		t.Errorf("--json after the ID: exit code %d, output %q", code, out)
	}

	// A security check has a risk instead of a cause.
	if e := show("csrf-exempt"); e.ID != "security/python/django/csrf-exempt" || e.Kind != "security" ||
		!strings.Contains(e.Risk, "Another website") || !strings.Contains(e.Fix, "csrf_token") || e.Cause != "" {
		t.Errorf("security entry: %+v", e)
	}

	// A service has neither cause nor fix, but what it is for and its hosts.
	if e := show("ngrok"); e.ID != "services/ngrok" || e.Kind != "service" ||
		!strings.Contains(e.About, "internet") || !slices.Contains(e.Hosts, "*.ngrok.io") ||
		e.Warning == "" || e.Cause != "" || e.Risk != "" || e.Fix != "" {
		t.Errorf("service entry: %+v", e)
	}

	// A change that gives no error after an update.
	if e := show("logged-out"); e.ID != "updates/php/laravel-13/logged-out" || e.Kind != "update" || e.Old != "Laravel 12" || e.New != "Laravel 13" ||
		len(e.Hits) == 0 || e.Happens == "" || e.Fix == "" || e.Why == "" || len(e.Tests) == 0 {
		t.Errorf("update entry: %+v", e)
	}
	if code, out, _ := oopsdex("", "show", "logged-out"); code != exitOK || !strings.Contains(out, "From Laravel 12 to Laravel 13, without an error") {
		t.Errorf("show logged-out: %d\n%s", code, out)
	}

	// An unknown or ambiguous ID fails exactly like without --json, with no JSON.
	for _, id := range []string{"nope", "sql-injection"} {
		code, out, errOut := oopsdex("", "show", "--json", id)
		plainCode, plainOut, plainErr := oopsdex("", "show", id)
		if code != exitFailure || code != plainCode || out != "" || plainOut != "" || errOut != plainErr {
			t.Errorf("show --json %s: exit code %d, output %q, error %q; plain: %d, %q, %q",
				id, code, out, errOut, plainCode, plainOut, plainErr)
		}
	}
}

func TestMistakes(t *testing.T) {
	for _, tt := range []struct {
		args []string
		want string
	}{
		{[]string{"explian"}, "Unknown command"},
		{[]string{"explian"}, `Did you mean "explain"?`},
		{[]string{"explain", "nope.log"}, "no file called"},
		{[]string{"explain", "a b", "c d"}, "no file called"},
		{[]string{"explain", "testdata"}, "is a folder"},
		{[]string{"explain", "--jsn"}, "unknown option"},
		{[]string{"show"}, "give one ID"},
		{[]string{"show", "--json"}, "give one ID"},
		{[]string{"show", "--jsn", "missing-app-key"}, "unknown option"},
		{[]string{"show", "nope"}, "no entry"},
		{[]string{"scan", "no-such-folder"}, "no-such-folder"},
		{[]string{"dashboard", "no-such-folder"}, "no folder called"},
		{[]string{"dashboard", ".", "."}, "dashboard reads one folder"},
		{[]string{"dashboard", "--json"}, "unknown option"},
		{[]string{"dashboard", "--app"}, "the port of your app"},
		{[]string{"dashboard", "--app", "https://shop.com"}, "the port of your app"},
		{[]string{"dashboard", "--app=70000"}, "the port of your app"},
		{[]string{"dashboard", "--app", "http://localhost:8000/"}, "needs a terminal window"},
		{[]string{"dashboard"}, `needs a terminal window, and this isn't one. For files, pipes and CI, use "oopsdex explain <file>" and "oopsdex check [folder]"`},
	} {
		code, out, errOut := oopsdex("", tt.args...)
		if code != exitFailure || !strings.Contains(errOut, tt.want) || out != "" {
			t.Errorf("%v: exit code %d, output %q, error %q", tt.args, code, out, errOut)
		}
	}
}

func TestHelpAndVersion(t *testing.T) {
	for _, args := range [][]string{nil, {"help"}, {"--help"}, {"check", "--help"}, {"explain", "-h"}} {
		if code, out, _ := oopsdex("", args...); code != exitOK || !strings.Contains(out, "oopsdex explain") && !strings.Contains(out, "Usage:\n  oopsdex check") {
			t.Errorf("%v: exit code %d", args, code)
		}
	}
	if _, out, _ := oopsdex("", "help", "--all"); out != usage {
		t.Error("help --all doesn't print everything")
	}
	_, out, _ := oopsdex("", "run", "--help")
	for _, want := range []string{"  oopsdex run [--json]", "--log also explains", "  run       the exit code of the command\n"} {
		if !strings.Contains(out, want) {
			t.Errorf("the help about run doesn't have %q", want)
		}
	}
	if strings.Contains(out, "redact") || strings.Contains(out, "doctor") {
		t.Errorf("the help about run has other commands too: %s", out)
	}
	// Both ways show the same, and every command has its own help.
	for name := range commands {
		if name == "help" || name == "version" {
			continue
		}
		_, one, _ := oopsdex("", "help", name)
		_, two, _ := oopsdex("", name, "--help")
		if one != two || !strings.HasPrefix(one, "Usage:\n") {
			t.Errorf("the help about %s is %q and %q", name, one, two)
		}
	}
	if code, out, errOut := oopsdex("", "help", "redakt"); code != exitFailure || out != "" || !strings.Contains(errOut, `no command called "redakt"`) || !strings.Contains(errOut, "redact, run") {
		t.Errorf("an unknown command: %d %q %q", code, out, errOut)
	}
	// Most terminals start with 80 columns.
	for _, line := range strings.Split(usage+shortHelp, "\n") {
		if utf8.RuneCountInString(line) > 79 {
			t.Errorf("this line of the help is longer than 79 letters: %s", line)
		}
	}
	// Every command is in the short help, and nothing else.
	for _, m := range regexp.MustCompile(`(?m)^  oopsdex ([a-z]+)`).FindAllStringSubmatch(shortHelp, -1) {
		if _, ok := commands[m[1]]; !ok {
			t.Errorf("there is no command %q", m[1])
		}
		if commandHelp(m[1]) == "" {
			t.Errorf("there is no help about %q", m[1])
		}
	}
	if code, out, _ := oopsdex("", "--version"); code != exitOK || !strings.HasPrefix(out, "oopsdex ") {
		t.Errorf("version: %d %q", code, out)
	}
}

// BenchmarkExplain shows how many MB of ordinary log lines are read per second.
func BenchmarkExplain(b *testing.B) {
	list := entries(b)
	line := "[2026-12-23 11:54:41] production.INFO: Request handled {\"path\":\"/orders/42\",\"status\":200,\"ms\":37,\"user\":1289}\n"
	log := strings.Repeat(line, 100_000)
	b.SetBytes(int64(len(log)))
	for b.Loop() {
		if _, err := explain.Log(strings.NewReader(log), list); err != nil {
			b.Fatal(err)
		}
	}
}

func TestListJSON(t *testing.T) {
	for _, args := range [][]string{{"list", "--json"}, {"list", "php", "--json"}, {"list", "--json", "php"}} {
		code, out, stderr := oopsdex("", args...)
		var rows []struct{ ID, Title, Kind string }
		if err := json.Unmarshal([]byte(out), &rows); err != nil || code != exitOK || len(rows) == 0 {
			t.Fatalf("%v: %d %s %v", args, code, stderr, err)
		}
		_, text, _ := oopsdex("", slices.DeleteFunc(slices.Clone(args), func(s string) bool { return s == "--json" })...)
		lines := strings.Split(strings.TrimSuffix(text, "\n"), "\n")
		if len(rows) != len(lines) {
			t.Fatalf("%v: got %d entries, want %d", args, len(rows), len(lines))
		}
		kinds := map[string]bool{}
		for i, row := range rows {
			if row.ID == "" || row.Title == "" || !strings.HasPrefix(lines[i], row.ID+" ") || !strings.Contains(lines[i], row.Title) {
				t.Fatalf("unexpected row %d: %+v", i, row)
			}
			kinds[row.Kind] = true
		}
		if len(args) == 2 && (!kinds["error"] || !kinds["security"] || !kinds["service"]) {
			t.Errorf("missing kinds: %v", kinds)
		}
	}
}

func TestExplainHidesSecretsTextAndJSON(t *testing.T) {
	secret := "9c1d7e3b4a5f6c8d9e0f1a2b"
	input := "SQLSTATE[HY000] [2002] Connection refused (SQL: select * from users where email = ana@shop.io and api_token = " + secret + ")\n"

	code, out, errOut := oopsdex(input, "explain")
	if code != exitOK || errOut != "" {
		t.Fatalf("explain text: exit=%d err=%q out=%q", code, errOut, out)
	}
	if strings.Contains(out, secret) {
		t.Errorf("explain text leaked secret: %s", out)
	}
	if !strings.Contains(out, "[hidden]") || !strings.Contains(out, "Connection refused") {
		t.Errorf("explain text should keep error message and hide secret: %s", out)
	}

	code, jsonOut, errOut := oopsdex(input, "explain", "--json")
	if code != exitOK || errOut != "" {
		t.Fatalf("explain --json: exit=%d err=%q out=%q", code, errOut, jsonOut)
	}
	if strings.Contains(jsonOut, secret) {
		t.Errorf("explain --json leaked secret: %s", jsonOut)
	}
	var findings []jsonFinding
	if err := json.Unmarshal([]byte(jsonOut), &findings); err != nil || len(findings) == 0 {
		t.Fatalf("invalid json findings: %v %s", err, jsonOut)
	}
	if !strings.Contains(findings[0].Text, "[hidden]") || !strings.Contains(findings[0].Text, "Connection refused") {
		t.Errorf("explain --json text should keep error message and hide secret: %q", findings[0].Text)
	}
}
