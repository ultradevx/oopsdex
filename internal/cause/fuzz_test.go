package cause

import (
	"bytes"
	"slices"
	"strings"
	"testing"

	"github.com/ultradevx/oopsdex/internal/logs"
)

// Whatever a log contains, the report is consistent: each line that it names is in the log, in
// the right order, and no shown text is longer than an excerpt.
func FuzzLog(f *testing.F) {
	r := newReader(f)
	for _, log := range smallLogs(f) {
		f.Add([]byte(strings.Join(log.lines, "\n")))
	}
	f.Add([]byte("{\"log\":\"\\u001b[0m\"}\n{\"log\":\"\\u001b[31mError: no\\u001b[0m\\n\",\"time\":\"2026-12-30T10:00:00Z\"}"))
	f.Fuzz(func(t *testing.T, data []byte) {
		if len(data) > 4000 {
			return
		}
		total := 0
		if err := logs.EachLine(bytes.NewReader(data), func(number int, _ []byte) { total = number }); err != nil {
			return
		}
		report, err := Log(bytes.NewReader(data), r.know, r.entries, r.checks)
		if err != nil {
			t.Fatal(err)
		}
		if report.Lines != total || report.First > total || report.Before > total || (report.Before == 0) != (report.First == 0) {
			t.Fatalf("%d lines, %d before it from line %d, in a log of %d lines", report.Lines, report.Before, report.First, total)
		}
		inOrder := func(lines []Line, after int) {
			for _, l := range lines {
				if l.Number <= after || l.Number > total {
					t.Fatalf("line %d after line %d, in a log of %d lines", l.Number, after, total)
				}
				if n := len([]rune(l.Text)); n > maxLetters+1 || strings.ContainsAny(l.Text, "\r\n") {
					t.Fatalf("%d characters are shown: %q", n, l.Text)
				}
				after = l.Number
			}
		}
		e := report.Error
		if e == nil {
			return
		}
		inOrder(e.Around, 0)
		inOrder(report.After, e.Number)
		inOrder(report.Commands, 0)
		letters := 0
		for _, l := range slices.Concat(e.Around, report.After, report.Commands) {
			letters += len(l.Text)
		}
		for i, o := range report.Others {
			inOrder([]Line{o.Line}, 0)
			letters += len(o.Text)
			if i > 0 && o.Number <= report.Others[i-1].Number || o.Number == e.Number {
				t.Fatalf("the other errors aren't in the order of the log: %+v", report.Others)
			}
		}
		for _, name := range report.Tests {
			letters += len(name)
		}
		if letters > maxText+maxLetters {
			t.Fatalf("the report has %d letters", letters)
		}
		found := false
		for _, l := range e.Around {
			found = found || l.Number == e.Number && l.Text == e.Text
		}
		if !found || e.Count < 1 || e.Count > total || report.Before > 0 && report.First >= e.Number {
			t.Fatalf("line %d, %d times, %d before it from line %d", e.Number, e.Count, report.Before, report.First)
		}
	})
}
