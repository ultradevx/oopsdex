package explain

import (
	"strings"
	"testing"

	"github.com/ultradevx/oopsdex/internal/handbook"
)

func entry(t *testing.T, id, match string) handbook.Entry {
	t.Helper()
	e, err := handbook.Parse(id, "---\ntitle: "+id+"\nmatch: '"+match+"'\nexample: '"+match+"'\n---\n## Cause\nx\n## Fix\nx\n")
	if err != nil {
		t.Fatal(err)
	}
	return e
}

func TestFirst(t *testing.T) {
	entries := []handbook.Entry{entry(t, "a", "alpha failed"), entry(t, "b", "beta failed")}
	if e := First([]string{"all is well", "beta failed", "alpha failed"}, entries); e == nil || e.ID != "b" {
		t.Errorf("got %v, want b, which comes first", e)
	}
	if e := First([]string{"gamma failed"}, entries); e != nil {
		t.Errorf("nobody knows this error, but it returns %s", e.ID)
	}
}

func TestLog(t *testing.T) {
	entries := []handbook.Entry{entry(t, "a", "first problem"), entry(t, "b", "second problem")}
	log := "ok\nsecond problem\nfirst problem, first problem\nsecond problem\n"

	report, err := Log(strings.NewReader(log), entries)
	if err != nil {
		t.Fatal(err)
	}
	if len(report.Findings) != 2 || len(report.Unknown) != 0 {
		t.Fatalf("got %+v", report)
	}
	b, a := report.Findings[0], report.Findings[1] // in the order of the log
	if b.Entry.ID != "b" || b.FirstLine != 2 || b.LastLine != 4 || b.Count != 2 {
		t.Errorf("second problem: got %+v", b)
	}
	if a.Entry.ID != "a" || a.FirstLine != 3 || a.Count != 1 {
		t.Errorf("an error that is twice on one line counts once, got %+v", a)
	}
}

func TestLogUnknownErrors(t *testing.T) {
	log := "error 1\nerror 1\nerror 2\nfine\nerror 3\nerror 4\n"
	report, err := Log(strings.NewReader(log), nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(report.Unknown) != maxUnknown || report.Unknown[1].Text != "error 2" || report.Unknown[1].Line != 3 {
		t.Errorf("got %+v", report.Unknown)
	}
}

// Frameworks add a word like "ERROR" in front of these messages, but it is missing
// when somebody pastes only the message. bot/bot.test.js has the same lines.
func TestLogUnknownErrorsWithoutErrorWord(t *testing.T) {
	for line, want := range map[string]bool{
		`SQLSTATE[42S02]: Base table or view not found: 1146 Table 'app.posts' doesn't exist`: true,
		`Class "App\Models\Post" not found`:                                                   true,
		`Class 'App\Post' not found`:                                                          true, // PHP 7
		`Class AppModelsPost not found`:                                                       true, // a shell removes the quotes and backslashes
		`GET /missing 404 Not Found`:                                                          false,
		`cache key "posts" not found`:                                                         false,
		`Class "App\Models\Post" loaded`:                                                      false,
	} {
		report, err := Log(strings.NewReader(line), nil)
		if err != nil {
			t.Fatal(err)
		}
		if got := len(report.Unknown) == 1; got != want {
			t.Errorf("%s: looks like an error: got %v, want %v", line, got, want)
		}
	}
}

func TestLogHidesSecretsInFindingsAndUnknown(t *testing.T) {
	entries := []handbook.Entry{entry(t, "db", `SQLSTATE\[HY000\] \[2002\] Connection refused`)}
	secret := "9c1d7e3b4a5f6c8d9e0f1a2b"
	log := "SQLSTATE[HY000] [2002] Connection refused (SQL: select * from users where api_token = " + secret + ")\n"

	report, err := Log(strings.NewReader(log), entries)
	if err != nil {
		t.Fatal(err)
	}
	if len(report.Findings) != 1 {
		t.Fatalf("got %+v", report)
	}
	got := report.Findings[0].Text
	if strings.Contains(got, secret) {
		t.Errorf("finding leaked secret: %q", got)
	}
	if !strings.Contains(got, "Connection refused") || !strings.Contains(got, "[hidden]") {
		t.Errorf("expected error message and [hidden], got %q", got)
	}

	unknownLog := "ERROR: upstream failed with password=supersecretvalue99\n"
	unknownReport, err := Log(strings.NewReader(unknownLog), nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(unknownReport.Unknown) != 1 {
		t.Fatalf("got %+v", unknownReport)
	}
	gotUnknown := unknownReport.Unknown[0].Text
	if strings.Contains(gotUnknown, "supersecretvalue99") || !strings.Contains(gotUnknown, "[hidden]") {
		t.Errorf("unknown line should hide password: %q", gotUnknown)
	}
}

// A line that says there are no errors, or only names a log like error_log, is healthy.
// bot/bot.test.js has the same lines.
func TestLogHealthyErrorMentions(t *testing.T) {
	for line, want := range map[string]bool{
		`Tests: 0 failed, 12 passed, 0 errors`:        false,
		`no errors found`:                             false,
		`No error: all checks passed`:                 false,
		`writing to /var/log/nginx/error.log`:         false,
		`error_log is set to /var/log/php_errors.log`: false,
		`2 errors found`:                              true,
		`10 errors, 0 warnings`:                       true,
		`0 errors, but one Error: connection refused`: true,
		`fatal_error: the worker died`:                true,
		`error_log: PHP Fatal error: out of memory`:   true,
		`code: INTERNAL_SERVER_ERROR`:                 true,
		`CURLE_SSL_CONNECT_ERROR`:                     true,
		`0:0  error  Parsing error: Unexpected token`: true,
	} {
		report, err := Log(strings.NewReader(line), nil)
		if err != nil {
			t.Fatal(err)
		}
		if got := len(report.Unknown) == 1; got != want {
			t.Errorf("%s: looks like an error: got %v, want %v", line, got, want)
		}
		if !want && len(report.Similar) != 0 {
			t.Errorf("%s: healthy, but similar entries were guessed: %v", line, report.Similar)
		}
	}
}

// "git fetch origin main:main" prints almost the same as "git push", but with two spaces before
// the "(". Nobody pushed anything there.
func TestRejectedFetchIsNoPush(t *testing.T) {
	entries := realEntries(t)
	for line, want := range map[string]bool{
		" ! [rejected]        main -> main (fetch first)":             true,
		" ! [rejected]        main -> main (non-fast-forward)":        true,
		" ! [rejected]        HEAD -> main (non-fast-forward)":        true,
		" ! [rejected]        main       -> main  (non-fast-forward)": false,
	} {
		e := First([]string{line}, entries)
		if got := e != nil && e.ID == "git/push-rejected-fetch-first"; got != want {
			t.Errorf("%s: explained as a push: got %v, want %v", line, got, want)
		}
	}
}
