package explain

import (
	"bytes"
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/ultradevx/oopsdex/internal/handbook"
	"github.com/ultradevx/oopsdex/internal/logs"
)

// Whatever a log contains, the report is consistent: every finding is counted on lines
// that the log has, and no shown text is longer than an excerpt. It is also the same as if
// every line is compared with every entry.
func FuzzLog(f *testing.F) {
	entries, err := handbook.LoadErrors(os.DirFS("../.."))
	if err != nil {
		f.Fatal(err)
	}
	for i := range entries {
		f.Add([]byte(entries[i].Examples[0] + "\nsomething Error\n" + entries[i].Examples[0]))
		f.Add([]byte(inJSON(f, "log", entries[i].Examples[0]+"\n", "stream", "stderr")))
	}
	f.Fuzz(func(t *testing.T, data []byte) {
		if len(data) > 4000 {
			return
		}
		total := 0
		if err := logs.EachLine(bytes.NewReader(data), func(number int, _ []byte) { total = number }); err != nil {
			return
		}
		report, err := Log(bytes.NewReader(data), entries)
		if err != nil {
			t.Fatal(err)
		}
		if want := oneByOne(t, data, entries).Report; !reflect.DeepEqual(withoutSimilar(report), want) {
			t.Fatalf("got\n%+v\nwant\n%+v", report, want)
		}
		short := func(text string) {
			if n := len([]rune(text)); n > logs.MaxExcerpt+1 {
				t.Fatalf("%d characters are shown: %q", n, text)
			}
		}
		for i, found := range report.Findings {
			if found.FirstLine < 1 || found.LastLine < found.FirstLine || found.LastLine > total ||
				found.Count < 1 || found.Count > found.LastLine-found.FirstLine+1 {
				t.Fatalf("%s: lines %d to %d, count %d, in a log of %d lines", found.Entry.ID, found.FirstLine, found.LastLine, found.Count, total)
			}
			if i > 0 && found.FirstLine < report.Findings[i-1].FirstLine {
				t.Fatal("the findings aren't in the order of the log")
			}
			short(found.Text)
		}
		if len(report.Findings) == 0 && report.OtherCount > 0 || len(report.Others) > min(maxUnknown, report.OtherCount) {
			t.Fatalf("%d other lines, and %d are shown", report.OtherCount, len(report.Others))
		}
		for _, u := range slices.Concat(report.Unknown, report.Others) {
			short(u.Text)
			if u.Line < 1 || u.Line > total || strings.ContainsAny(u.Text, "\r\n") {
				t.Fatalf("unknown line %d of %d: %q", u.Line, total, u.Text)
			}
		}
		if len(report.Findings) > 0 && len(report.Unknown)+len(report.Similar) > 0 {
			t.Fatal("a guess is shown together with a known error")
		}
	})
}
