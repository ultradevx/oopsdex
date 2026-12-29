package explain

import (
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/ultradevx/oopsdex/internal/handbook"
)

func TestOthers(t *testing.T) {
	entries := []handbook.Entry{entry(t, "a", "first problem"), entry(t, "b", "second problem")}
	trace := strings.Repeat("\tat com.shop.ErrorHandler.run(ErrorHandler.java:5)\n", 2*near)
	for name, tt := range map[string]struct {
		log  string
		want []int // the numbers of the lines
	}{
		"nothing else":    {"ok\nfirst problem\nfine\n", nil},
		"another message": {"first problem\n\nError: new\n", []int{3}},
		"before it":       {"Error: new\n\nfirst problem\n", []int{1}},
		"with a time": {"[2026-12-23 11:54:41] ERROR: first problem\n[2026-12-23 11:55:02] ERROR: new\n" +
			"[2026-12-23 11:56:10] ERROR: second problem\n", []int{2}},
		"with a time, before it": {"[2026-12-23 11:54:41] ERROR: new\n[2026-12-23 11:55:02] ERROR: first problem\n", []int{1}},
		"nginx":                  {"2026/12/23 11:54:41 [error] 7#7: first problem\n2026/12/23 11:54:59 [error] 7#7: new\n", []int{2}},
		"Apache":                 {"[Tue Dec 23 11:54:41.1 2026] [php:error] first problem\n[Tue Dec 23 11:55:41.1 2026] [php:error] new\n", []int{2}},
		"Docker Compose":         {"web-1  | 11:54:41 first problem\nweb-1  | 11:54:59 Error: new\n", []int{2}},
		"JSON":                   {`{"msg":"first problem"}` + "\n" + `{"msg":"Error: new"}` + "\n", []int{2}},
		"a compiler":             {"a.ts(1,7): error: first problem\nb.ts(3,1): error: new\nc/d.go:3:1: error: new too\n", []int{2, 3}},
		"in the same second": {"11:54:41 Error: it failed\n11:54:41 first problem\n11:54:41 fatal: giving up\n" +
			"11:54:42 Error: new\n", []int{4}},
		"above it":             {"Traceback, an Error\n  File \"app.py\"\nfirst problem\n", nil},
		"below a long trace":   {"Exception in main\n" + trace + "Caused by: first problem\n" + trace + "Caused by: OtherException\n", nil},
		"previous exception":   {"first problem\n#0 {main}\n\n[previous exception] [object] (PDOException)\n", nil},
		"far below it":         {"first problem\n" + strings.Repeat("fine\n", near) + "Error: new\n", []int{near + 2}},
		"far above it":         {"Error: new\n" + strings.Repeat("fine\n", near) + "first problem\n", []int{1}},
		"the newest":           {"first problem\n\nError: new\n\nError: b\n\nError: c\n\nError: d\n", []int{5, 7, 9}},
		"a repeat":             {"first problem\n11:54:42 Error: new 7\n11:54:43 Error: b\n11:54:44 Error: new 8\n", []int{3, 4}},
		"nothing known":        {"Error: new\n", nil}, // it is in Unknown
		"a very long message":  {"first problem\n\n" + strings.Repeat("Error: x\nfine\n", 5*maxWaiting), []int{10*maxWaiting + 1}},
		"a very busy second":   {"first problem\n" + strings.Repeat("11:54:42 Error: x\n", 5*maxWaiting), []int{5*maxWaiting + 1}},
		"empty log":            {"", nil},
		"known at the end too": {"11:54:42 Error: new\n11:54:50 first problem\n11:54:50 Error: it failed", []int{1}},
	} {
		report, err := Log(strings.NewReader(tt.log), entries)
		if err != nil {
			t.Fatal(err)
		}
		var got []int
		for _, o := range report.Others {
			got = append(got, o.Line)
		}
		if !reflect.DeepEqual(got, tt.want) {
			t.Errorf("%s: got lines %v, want %v: %+v", name, got, tt.want, report.Others)
		}
		if report.OtherCount < len(report.Others) || report.OtherCount > 0 && len(report.Others) == 0 {
			t.Errorf("%s: %d in all, but %d are shown", name, report.OtherCount, len(report.Others))
		}
	}
}

func TestOthersAreCountedAndHidden(t *testing.T) {
	entries := []handbook.Entry{entry(t, "a", "first problem")}
	var log strings.Builder
	log.WriteString("first problem\n")
	for i := range 1500 {
		fmt.Fprintf(&log, "%02d:%02d:00 Error: job %d, password=supersecretvalue99\n", i/60, i%60, i)
	}
	report, err := Log(strings.NewReader(log.String()), entries)
	if err != nil {
		t.Fatal(err)
	}
	if report.OtherCount != 1500 || len(report.Others) != 1 || report.Others[0].Line != 1501 {
		t.Errorf("got %d and %+v", report.OtherCount, report.Others)
	}
	if text := report.Others[0].Text; strings.Contains(text, "supersecret") || !strings.Contains(text, "[hidden]") {
		t.Errorf("the password should be hidden: %q", text)
	}
	if !slices.ContainsFunc(report.Findings, func(f Finding) bool { return f.Entry.ID == "a" }) {
		t.Error("the known error is missing")
	}
}

// TestOthersHideSecrets checks that a password stays hidden in a line without its name, if a
// known error before it had the name.
func TestOthersHideSecrets(t *testing.T) {
	entries := []handbook.Entry{entry(t, "a", "first problem")}
	report, err := Log(strings.NewReader("first problem password=hunter2x99\n\nError: login failed with hunter2x99\n"), entries)
	if err != nil || len(report.Others) != 1 {
		t.Fatalf("%v: %+v", err, report)
	}
	if text := report.Findings[0].Text + report.Others[0].Text; strings.Contains(text, "hunter2x99") {
		t.Errorf("the password is shown: %s", text)
	}
}
