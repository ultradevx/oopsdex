package cause

import (
	"encoding/json"
	"fmt"
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/ultradevx/oopsdex/internal/handbook"
)

// reader reads logs with the real handbook.
type reader struct {
	know    *Knowledge
	entries []handbook.Entry
	checks  []handbook.Check
}

func newReader(t testing.TB) reader {
	t.Helper()
	r := reader{know: load(t)}
	var err error
	if r.entries, err = handbook.LoadErrors(os.DirFS("../..")); err != nil {
		t.Fatal(err)
	}
	if r.checks, err = handbook.LoadChecks(os.DirFS("../..")); err != nil {
		t.Fatal(err)
	}
	return r
}

func (r reader) read(t testing.TB, log string) Report {
	t.Helper()
	report, err := Log(strings.NewReader(log), r.know, r.entries, r.checks)
	if err != nil {
		t.Fatal(err)
	}
	return report
}

// wanted is what a log should say. Often two lines say the same, and then both are right.
type wanted struct {
	Line     *int // null if nothing failed
	Also     []int
	Step     string
	File     string
	FileLine int
}

func (w wanted) check(t *testing.T, name string, got Report) {
	t.Helper()
	switch {
	case w.Line == nil && got.Error == nil:
	case w.Line == nil:
		t.Errorf("%s: line %d is called an error, but nothing failed: %s", name, got.Error.Number, got.Error.Text)
	case got.Error == nil:
		t.Errorf("%s: no error found, want line %d", name, *w.Line)
	case got.Error.Number != *w.Line && !slices.Contains(w.Also, got.Error.Number):
		t.Errorf("%s: line %d, want %d: %s", name, got.Error.Number, *w.Line, got.Error.Text)
	case w.Step != "" && got.Step != w.Step:
		t.Errorf("%s: step %q, want %q", name, got.Step, w.Step)
	case w.File != "" && (got.Error.File != w.File || got.Error.FileLine != w.FileLine):
		t.Errorf("%s: %s:%d, want %s:%d", name, got.Error.File, got.Error.FileLine, w.File, w.FileLine)
	}
}

// TestLogs reads real logs. They are shorter than they were: lines far away from the error that
// say that all is well are left out.
func TestLogs(t *testing.T) {
	data, err := os.ReadFile("testdata/answers.json")
	if err != nil {
		t.Fatal(err)
	}
	var answers map[string]wanted
	if err := json.Unmarshal(data, &answers); err != nil {
		t.Fatal(err)
	}
	r := newReader(t)
	for name, want := range answers {
		log, err := os.ReadFile("testdata/" + name + ".log")
		if err != nil {
			t.Fatal(err)
		}
		want.check(t, name, r.read(t, string(log)))
	}
}

// smallLog is one log of testdata/small.txt.
type smallLog struct {
	name  string
	lines []string
	right []int // the lines that are a right answer, or nil if nothing failed
}

func smallLogs(t testing.TB) (list []smallLog) {
	t.Helper()
	data, err := os.ReadFile("testdata/small.txt")
	if err != nil {
		t.Fatal(err)
	}
	names := regexp.MustCompile(`(?m)^=== ([a-z0-9][\w.-]*)\n`).FindAllStringSubmatchIndex(string(data), -1)
	for i, at := range names {
		end := len(data)
		if i+1 < len(names) {
			end = names[i+1][0]
		}
		name, text := string(data[at[2]:at[3]]), strings.TrimSuffix(string(data[at[1]:end]), "\n")
		log := smallLog{name: name, lines: strings.Split(text, "\n")}
		for i, l := range log.lines {
			if text, ok := strings.CutPrefix(l, "@@"); ok {
				log.lines[i] = text
				log.right = append(log.right, i+1)
			}
		}
		list = append(list, log)
	}
	return list
}

// want is the answer if the log begins after so many other lines.
func (l smallLog) want(before int) (w wanted) {
	for _, line := range l.right {
		w.Also = append(w.Also, line+before)
	}
	if len(w.Also) > 0 {
		w.Line = &w.Also[0]
	}
	return w
}

func TestSmallLogs(t *testing.T) {
	r := newReader(t)
	for _, log := range smallLogs(t) {
		log.want(0).check(t, log.name, r.read(t, strings.Join(log.lines, "\n")))
	}
}

// TestInside puts the small logs into the logs of other tools. Their error stays the same.
func TestInside(t *testing.T) {
	const at = "2026-12-30T11:16:01.0250627Z "
	r := newReader(t)
	for _, outer := range []struct {
		kind, before, front, after string
	}{
		{"github-actions", at + "##[group]Run ./ci.sh\n" + at + "shell: /usr/bin/bash -e {0}\n" + at + "##[endgroup]\n", at,
			at + "##[error]Process completed with exit code 1.\n" + at + "Post job cleanup.\n"},
		{"gitlab", "section_start:1798647333:step_script\r\x1b[0KExecuting \"step_script\" stage of the job script\n$ ./ci.sh\n", "",
			"section_end:1798647348:step_script\r\x1b[0K\nERROR: Job failed: exit code 1\n"},
		{"docker-build", "#7 [3/3] RUN ./ci.sh\n", "#7 0.123 ",
			"#7 ERROR: process \"/bin/sh -c ./ci.sh\" did not complete successfully: exit code: 1\n"},
		{"compose", "Attaching to db-1, web-1\ndb-1   | database system is ready to accept connections\n", "web-1  | ",
			"web-1 exited with code 1\n"},
	} {
		for _, log := range smallLogs(t) {
			text := strings.Join(log.lines, "\n")
			if own := r.read(t, text); own.Kind != "plain" || own.Error == nil || own.Program {
				continue // it is the log of such a tool already
			}
			all := outer.before + outer.front + strings.Join(log.lines, "\n"+outer.front) + "\n" + outer.after
			got := r.read(t, all)
			log.want(strings.Count(outer.before, "\n")).check(t, log.name+" in "+outer.kind, got)
			if got.Kind != outer.kind {
				t.Errorf("%s is %q, not %q", log.name, got.Kind, outer.kind)
			}
		}
	}
}

func TestReport(t *testing.T) {
	r := newReader(t)
	got := r.read(t, `##[group]Run npm run lint
##[endgroup]
src/index.js(4,1): error TS1005: ';' expected.
##[error]Process completed with exit code 3.
##[group]Run npm test
shell: /usr/bin/bash -e {0}
##[endgroup]
one
two
/home/runner/work/shop/shop/src/index.js:3
TypeError: Cannot read properties of undefined (reading 'price')
    at total (/home/runner/work/shop/shop/node_modules/money/index.js:7:1)
    at order (/home/runner/work/shop/shop/src/order.js:12:5)
npm error Lifecycle script failed
npm error code 1
npm error path /home/runner/work/shop/shop
##[error]Process completed with exit code 1.
Post job cleanup.
`)
	e := got.Error
	if e == nil {
		t.Fatal("no error found")
	}
	if got.Kind != "github-actions" || got.Name != "GitHub Actions" || got.Lines != 18 || got.ExitCode != 1 || got.Step != "Run npm test" || got.Program {
		t.Errorf("got %+v", got)
	}
	if e.Number != 11 || e.Count != 1 || e.File != "src/index.js" && e.File != "src/order.js" || e.Known == nil || !strings.HasPrefix(e.Known.ID, "js/") {
		t.Errorf("got %+v", e)
	}
	if first, last := e.Around[0].Number, e.Around[len(e.Around)-1].Number; first != 8 || last != 13 {
		t.Errorf("lines %d to %d are shown", first, last)
	}
	if n := len(got.After); n != 4 || got.After[0].Number != 14 || got.After[3].Number != 17 {
		t.Errorf("after: %+v", got.After)
	}
	if got.Before != 1 || got.First != 3 {
		t.Errorf("%d lines before it, the first is line %d", got.Before, got.First)
	}
	if got.Sure {
		t.Error("a step before it failed too, so it can't be sure")
	}

	const failure = "one\nError: no price\n"
	if got := r.read(t, failure+"two\n"); got.Error == nil || !got.Sure {
		t.Errorf("an error at the end isn't sure: %+v", got)
	}
	if got := r.read(t, failure+strings.Repeat("two\n", 20)); got.Error == nil || got.Sure {
		t.Errorf("it is sure about an error in the middle of a log that says nothing about a failure: %+v", got)
	}

	got = r.read(t, "all is well\nDone in 3s\n")
	if got.Kind != "plain" || got.Lines != 2 || got.Error != nil || got.ExitCode != -1 || got.After != nil {
		t.Errorf("a healthy log: %+v", got)
	}
	if got = r.read(t, ""); got.Lines != 0 || got.Error != nil {
		t.Errorf("an empty log: %+v", got)
	}
}

// TestRunningApp has logs without an end, where many errors have nothing to do with each other.
func TestRunningApp(t *testing.T) {
	var log strings.Builder
	line := 0
	write := func(text string) int {
		line++
		fmt.Fprintf(&log, "2026-12-30 10:%02d:%02d %s\n", line/60%60, line%60, text)
		return line
	}
	want := 0
	for i := range 2000 {
		write(fmt.Sprintf("INFO GET /products/%d 200", i))
		if i%50 == 7 {
			write("ERROR image has an unknown format")
		}
		if i >= 1500 && i%4 == 0 {
			if n := write(fmt.Sprintf("ERROR order %d: no space left on device", i)); want == 0 {
				want = n
			}
		}
	}
	r := newReader(t)
	got := r.read(t, log.String())
	if got.Error == nil || got.Error.Number != want || got.Error.Count != 125 || !got.Sure {
		t.Errorf("want line %d, 125 times: %+v", want, got.Error)
	}
	if got.Before != 30 {
		t.Errorf("%d lines before it look like errors, want 30", got.Before)
	}
}

// TestAppFormats has an ordinary line and an error in the way that different apps write them. The
// error comes after 100 ordinary lines, and then again and again.
func TestAppFormats(t *testing.T) {
	r := newReader(t)
	for _, tt := range []struct{ name, layout, fine, bad string }{
		{"Laravel", "[2006-01-02 15:04:05] ", "production.INFO: order saved", "production.ERROR: SQLSTATE[HY000] [2002] Connection refused"},
		{"Rails", "2006-01-02T15:04:05.000000 #812", "I, [%s]  INFO -- : Completed 200 OK", "F, [%s] FATAL -- : NoMethodError (undefined method `cents' for nil):"},
		{"nginx", "2006/01/02 15:04:05 ", "[notice] 29#29: signal received", "[error] 29#29: *1 connect() failed (111: Connection refused) while connecting to upstream"},
		{"Apache", "[Mon Jan 02 15:04:05.000000 2006] ", "[core:info] [pid 8] ready", "[proxy:error] [pid 8] (111)Connection refused: AH00957: HTTP: attempt to connect"},
		{"PHP", "[02-Jan-2006 15:04:05 UTC] ", "PHP Notice:  ready", "PHP Fatal error:  Uncaught TypeError: count(): null given in /app/src/Cart.php:22"},
		{"slog", "2006-01-02T15:04:05.000Z", "time=%s level=INFO msg=done err=<nil>", "time=%s level=ERROR msg=\"request failed\""},
		{"Kubernetes", "0102 15:04:05.000000", "I%s       1 event.go:377] \"Event occurred\"", "E%s       1 reflector.go:166] \"Unhandled Error\" err=\"pods is forbidden\""},
		{"Redis", "02 Jan 2006 15:04:05.000", "1:M %s * Background saving started", "1:C %s # Write error saving DB on disk: No space left on device"},
		{"MongoDB", "2006-01-02T15:04:05.000Z", `{"t":{"$date":"%s"},"s":"I","msg":"Connection accepted"}`, `{"t":{"$date":"%s"},"s":"E","msg":"WiredTiger error message"}`},
		{"pino", "2006-01-02T15:04:05.000Z", `{"level":30,"time":"%s","msg":"saved"}`, `{"level":50,"time":"%s","msg":"failed","err":{"message":"no price"}}`},
		{"PM2", "", "0|shop     | GET /cart 200", "0|shop     | TypeError: Cannot read properties of null (reading 'price')"},
		{"Go", "2006/01/02 15:04:05 ", "GET /cart 200", "dial tcp 10.0.0.5:5432: connect: connection refused"},
	} {
		var log strings.Builder
		at := time.Date(2026, 12, 30, 10, 0, 0, 0, time.UTC)
		for i := range 200 {
			line := tt.fine
			if i >= 100 && i%5 == 0 {
				line = tt.bad
			}
			if !strings.Contains(line, "%s") {
				line = "%s" + line
			}
			at = at.Add(2 * time.Second)
			fmt.Fprintf(&log, line+"\n", at.Format(tt.layout))
		}
		if got := r.read(t, log.String()); got.Error == nil || got.Error.Number != 101 || got.Error.Count != 20 {
			t.Errorf("%s: want line 101, 20 times: %+v", tt.name, got.Error)
		}
	}
}

// TestCrash has apps that end with an error. The errors before it come from single users.
func TestCrash(t *testing.T) {
	r := newReader(t)
	const fine = "2026-12-30 10:00:00 INFO GET /cart 200\n"
	app := strings.Repeat(strings.Repeat(fine, 9)+"2026-12-30 10:00:00 ERROR cannot send a mail\n", 10)
	for name, end := range map[string]string{
		"with a last line":     "2026-12-30 10:01:00 FATAL no space left on device\nexit status 1\n",
		"without a last line":  "\npanic: runtime error: index out of range [3] with length 3\n\ngoroutine 1 [running]:\nmain.main()\n\t/app/main.go:12\n",
		"the reason is before": "2026-12-30 10:01:00 ERROR cannot save: no space left on device\n" + strings.Repeat(fine, 40) + "2026-12-30 10:02:00 PANIC cannot write: no space left on device\nexit status 1\n",
	} {
		want := 101
		if end[0] == '\n' {
			want++
		}
		if got := r.read(t, app+end); got.Error == nil || got.Error.Number != want {
			t.Errorf("%s: want line %d: %+v", name, want, got.Error)
		}
	}
}

// TestSecrets puts a password into each place that comes out. It never prints one.
func TestSecrets(t *testing.T) {
	r := newReader(t)
	const secret = "Zx9qLm2vTr7wKp"
	token := "gh" + "p_" + secret + "8sNd4fZx9qLm2vTr7wKp8s"
	key := "-----BEGIN RSA " + "PRIVATE KEY-----"
	for name, log := range map[string]string{
		"cause":       "building\nError: can't log in with password=" + secret + "\nmake: *** [Makefile:3: all] Error 1\n",
		"around":      "DB_PASSWORD=" + secret + "\nError: connect ECONNREFUSED 127.0.0.1:5432\ntoken: " + secret + "\nmake: *** [Makefile:3: all] Error 1\n",
		"after":       "Error: no config\nmake: *** [Makefile:3: password=" + secret + "] Error 1\n",
		"named later": "Error: user " + secret + " was refused\nDB_PASSWORD=" + secret + "\nmake: *** [Makefile:3: all] Error 1\n",
		"job":         "Complete job name: deploy password=" + secret + "\nError: no config\n##[error]Process completed with exit code 1.\n",
		"commands":    "##[group]Run ./deploy.sh\n./deploy.sh\ncurl -H 'Authorization: Bearer " + token + "' example.com\nmysql --password=" + secret + "\nshell: /usr/bin/bash -e {0}\n##[endgroup]\nError: no config\n##[error]Process completed with exit code 1.\n",
		"command key": "##[group]Run cat > key.pem\ncat > key.pem <<END\n" + key + "\n" + secret + "\n" + secret + "\n-----END RSA " + "PRIVATE KEY-----\nEND\nshell: /usr/bin/bash -e {0}\n##[endgroup]\nError: no config\n##[error]Process completed with exit code 1.\n",
		"tests":       "--- FAIL: TestLogin/password=" + secret + " (0.00s)\n    login_test.go:12: got 401, want 200\nFAIL\nFAIL\texample.com/shop\t0.1s\n",
		"others":      "src/a.c:3:1: error: no total\nError: refused with password=" + secret + "\nmake: *** [Makefile:3: all] Error 1\n",
		"others key":  "src/a.c:3:1: error: no total\nError: " + key + "\n" + secret + "\nmake: *** [Makefile:3: all] Error 1\n",
		"end":         "DB_PASSWORD=" + secret + "\n" + strings.Repeat("the next line\n", 30) + "Error: no config\nmake: *** [Makefile:3: all] Error 1\n",
		"end key":     key + "\n" + secret + "\n-----END RSA " + "PRIVATE KEY-----\n" + strings.Repeat("the next line\n", 30) + "Error: no config\nmake: *** [Makefile:3: all] Error 1\n",
		"far around":  "Error: no config\n" + strings.Repeat("  the next line\n", 20) + "  DB_PASSWORD=" + secret + "\nmake: *** [Makefile:3: all] Error 1\n",
		"no reason":   "using password=" + secret + "\nall is well\nmake: *** [Makefile:3: all] Error 1\n",
		"step":        "##[group]Run deploy --password " + secret + "\n##[endgroup]\nError: no config\n##[error]Process completed with exit code 1.\n",
		"file":        "Error: no config\n    at start (/app/" + token + "/start.js:3:1)\nnpm error code 1\n",
		"JSON":        `{"level":"error","msg":"login failed for ` + secret + `","password":"` + secret + `"}` + "\n",
		"key":         "Error: this key is wrong:\n" + key + "\n" + secret + "\n" + secret + "\n-----END RSA " + "PRIVATE KEY-----\nmake: *** [Makefile:3: all] Error 1\n",
		"far key":     key + "\n" + strings.Repeat(secret+"\n", 5) + "Error: no config\nmake: *** [Makefile:3: all] Error 1\n",
		"JSON key":    `{"level":"error","msg":"` + key + `\n` + secret + `\n-----END RSA ` + `PRIVATE KEY-----"}` + "\n",
		"long key":    "Error: this key is wrong: " + key + strings.Repeat(secret, 100) + "-----END RSA " + "PRIVATE KEY-----\nmake: *** [Makefile:3: all] Error 1\n",
	} {
		got := r.read(t, log)
		if got.Error == nil && name != "far key" {
			t.Errorf("%s: no error found", name)
		}
		got.Error.hideEntry()
		out, err := json.Marshal(got)
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(string(out), secret[:8]) {
			t.Errorf("%s: the secret comes out", name)
		}
	}
}

// hideEntry leaves out the entry of the handbook, which is long and has no text of the log.
func (e *Error) hideEntry() {
	if e != nil {
		e.Known = nil
	}
}

// TestMoreThanTheError has a log with all that an AI can use: the commands, the names of all failed
// tests, other errors and the lines that count what failed.
func TestMoreThanTheError(t *testing.T) {
	var log strings.Builder
	log.WriteString("Complete job name: Tests (ubuntu)\n##[group]Run make test\nmake test\n\nmake lint\nshell: /usr/bin/bash -e {0}\nenv:\n  CI: true\n##[endgroup]\n")
	for i := range 60 { // the letters make each error a different one
		fmt.Fprintf(&log, "--- FAIL: TestCart%d (0.00s)\n    cart_test.go:%d: no price for %s\n", i, i+1, strings.Repeat("x", i+1))
	}
	log.WriteString("FAIL\nFAIL\texample.com/shop/cart\t0.012s\n# example.com/shop/mail\nmail/mail.go:7:2: undefined: send\nmake: *** [Makefile:3: test] Error 1\n##[error]Process completed with exit code 2.\n")
	got := newReader(t).read(t, log.String())
	if got.Error == nil || got.Error.Number != 11 || !got.Sure || got.Job != "Tests (ubuntu)" || got.ExitCode != 2 {
		t.Fatalf("got %+v", got)
	}
	if around := got.Error.Around; len(around) != 2 || around[0].Text != "--- FAIL: TestCart0 (0.00s)" {
		t.Errorf("the block of the first failed test: %+v", around)
	}
	if c := got.Commands; len(c) != 2 || c[0] != (Line{Number: 3, Text: "make test"}) || c[1].Text != "make lint" {
		t.Errorf("commands: %+v", c)
	}
	if n := len(got.Tests); n < 20 || got.Tests[0] != "TestCart0" || n+got.MoreTests != 60 {
		t.Errorf("%d tests and %d more, want 60: %v", n, got.MoreTests, got.Tests)
	}
	if n := len(got.Others); n == 0 || n > maxOthers || n+got.MoreOthers != 60 {
		t.Errorf("%d other errors and %d more, want 60: %+v", n, got.MoreOthers, got.Others)
	}
	if n := len(got.After); n == 0 || got.After[n-1].Text != "Process completed with exit code 2." {
		t.Errorf("after: %+v", got.After)
	}
}

// TestSure has logs with a line that looks like the error, but the script went on after it.
// The end of a log often says in other words why it failed. What comes after that only cleans up.
func TestEnd(t *testing.T) {
	r := newReader(t)
	var log strings.Builder
	log.WriteString("##[group]Run make\nmake\nshell: /usr/bin/bash -e {0}\n##[endgroup]\n")
	for i := range 500 {
		fmt.Fprintf(&log, "building part %d\n", i)
	}
	log.WriteString("Error: no config\n")
	for i := range 30 {
		fmt.Fprintf(&log, "stopping worker %d\n", i)
	}
	log.WriteString("##[error]Process completed with exit code 1.\nPost job cleanup.\nremoving the folder\n")
	report := r.read(t, log.String())

	seen := map[int]int{}
	for _, l := range slices.Concat(report.End, report.Error.Around, report.After, report.Commands) {
		seen[l.Number]++
		if seen[l.Number] > 1 {
			t.Errorf("line %d is there twice: %q", l.Number, l.Text)
		}
		if strings.Contains(l.Text, "removing") {
			t.Error("it has a line from after the failure")
		}
	}
	first, last := 505, 535 // the error and the last worker
	for n := first; n <= last; n++ {
		if seen[n] == 0 {
			t.Errorf("line %d is missing", n)
		}
	}
	if seen[6] > 0 {
		t.Error("it has the beginning of the log, so it is too long")
	}
	if !slices.IsSortedFunc(report.End, func(a, b Line) int { return a.Number - b.Number }) {
		t.Error("the lines aren't in the order of the log")
	}
}

func TestSure(t *testing.T) {
	r := newReader(t)
	const failed = "make: *** [Makefile:3: all] Error 1\n"
	for name, tt := range map[string]struct {
		log  string
		line int
		sure bool
	}{
		"only one error":        {"cat: .env: No such file or directory\n" + failed, 1, true},
		"the same kind again":   {"a.c:3:1: error: no total\nb.c:4:1: error: no price\n" + failed, 1, true},
		"another kind after it": {"cat: .env: No such file or directory\na.c:3:1: error: no total\n" + failed, 2, false},
		"another program":       {"gpg: can't connect to the agent\ndh: can't load python3\n" + failed, 1, false},
		"a lot of text after":   {"cat: .env: No such file or directory\n" + strings.Repeat("cc -c a.c\n", 20) + failed, 1, false},
		"an app wrote one":      {"level=error msg=\"no mail server\"\ncc -c a.c\na.c:3:1: error: no total\n" + failed, 3, false},
		"it only says failed":   {"Error: the build failed\n" + failed, 1, false},
		"no known error":        {"the price is missing\n" + failed, 1, false},
	} {
		if got := r.read(t, tt.log); got.Error == nil || got.Error.Number != tt.line || got.Sure != tt.sure {
			t.Errorf("%s: want line %d, sure %v: %+v", name, tt.line, tt.sure, got)
		}
	}
	if got := r.read(t, "rm: cannot remove 'dist': No such file or directory\ncc -c a.c\nBuild finished\n"); got.Error != nil || got.Before != 1 {
		t.Errorf("a script that went on after an error of rm: %+v", got)
	}
}

func TestLongLines(t *testing.T) {
	r := newReader(t)
	long := strings.Repeat("x", 200_000)
	got := r.read(t, "one\nError: "+long+"\n"+long+"\nmake: *** [Makefile:3: all] Error 1\n")
	if got.Error == nil || got.Error.Number != 2 || got.Lines != 4 {
		t.Fatalf("got %d lines", got.Lines)
	}
	for _, l := range got.Error.Around {
		if n := len([]rune(l.Text)); n > maxLetters+1 {
			t.Errorf("line %d is shown with %d characters", l.Number, n)
		} else if n > maxLetters && !strings.HasSuffix(l.Text, "…") {
			t.Errorf("line %d is cut, but it doesn't say so", l.Number)
		}
	}
}

// BenchmarkLog shows how many MB of ordinary log lines are read per second.
func BenchmarkLog(b *testing.B) {
	r := newReader(b)
	line := "2026-12-30T11:16:01.0250627Z [INFO] GET /api/orders/1234 200 in 12ms (user 42, no errors)\n"
	log := strings.Repeat(line, 10_000) + "Error: no config\n"
	b.SetBytes(int64(len(log)))
	for b.Loop() {
		r.read(b, log)
	}
}
