package scan

import (
	"encoding/json"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/ultradevx/oopsdex/internal/guard"
)

func TestHistory(t *testing.T) {
	c := newComputer(t, Engine{})
	now := time.Date(2026, 3, 5, 12, 0, 0, 0, time.Local)
	c.now = func() time.Time { return now }
	if v := c.History(10); v.Week != "There was no scan in the last seven days." || len(v.Days)+len(v.Kept)+len(v.Problems) != 0 {
		t.Errorf("an empty history: %+v", v)
	}
	add := func(ago time.Duration, r guard.Record) {
		t.Helper()
		r.Time = now.Add(-ago)
		if err := guard.OpenHistory(c.o.Data).Add(r); err != nil {
			t.Fatal(err)
		}
	}
	day := 24 * time.Hour
	add(400*day, guard.Record{What: guard.WhatScan, Result: guard.NothingFound, Antivirus: defender, Total: 9})
	add(9*day, guard.Record{What: guard.WhatScan, Result: guard.Malware, Antivirus: defender, Findings: 5})
	add(3*day, guard.Record{What: guard.WhatScan, Result: guard.NotScanned, Total: 3, Open: 3})
	add(2*day, guard.Record{What: guard.WhatScan, Place: `C:\Users\Sara\Desktop\odd` + "\u202e" + `.zip`, Result: guard.NothingToScan})
	add(day, guard.Record{What: guard.WhatDownload, Place: "/home/sara/Downloads/setup.exe", Result: guard.NothingFound, Antivirus: defender, Total: 1})
	add(day, guard.Record{What: guard.WhatScan, Stopped: true, Result: guard.NotScanned, Antivirus: defender})
	add(3*time.Hour, guard.Record{What: guard.WhatScan, Result: guard.Malware, Antivirus: defender, Findings: 2, Found: []guard.RecordFound{{Title: "Lumma Stealer is in your downloads", Result: guard.Malware, File: "/a\u202e.exe"}}})
	add(2*time.Hour, guard.Record{What: guard.WhatMoved, File: "/home/sara/Downloads/a.exe"})
	add(time.Hour, guard.Record{What: guard.WhatKnown, File: "shop.exe"})
	add(time.Minute, guard.Record{What: guard.WhatDeleted, File: "/home/sara/Downloads/a.exe"})

	v := c.History(100)
	var lines []string
	for _, d := range v.Days {
		lines = append(lines, "# "+d.Name)
		for _, r := range d.Rows {
			lines = append(lines, r.Time+" "+r.Mark+" "+r.Text)
		}
	}
	want := `# Today
11:59 wait a.exe was deleted for good
11:00 wait You know shop.exe now, so Oopsdex doesn't show it again
10:00 wait a.exe went into the quarantine
09:00 bad Scan of this computer: it found 2 things to look at
# Yesterday
12:00 ask Scan of this computer: stopped before the end
12:00 ok New download setup.exe: nothing found
# Tuesday, 3 March
12:00 wait Scan of odd?.zip: there was nothing to scan
# Monday, 2 March
12:00 ask Scan of this computer: no antivirus program looked at it
# Tuesday, 24 February
12:00 bad Scan of this computer: it found 5 things to look at
# Wednesday, 29 January 2025
12:00 ok Scan of this computer: nothing found`
	if got := strings.Join(lines, "\n"); got != want {
		t.Errorf("got\n%s", got)
	}
	if more := v.Days[0].Rows[3].More; len(more) != 2 || more[0] != "Lumma Stealer is in your downloads: /a?.exe" || more[1] != "and 1 more" {
		t.Errorf("got %q", more)
	}
	if want := "In the last seven days, Oopsdex looked at this computer 3 times, at 1 place that you chose and at 1 new download. It found 2 things to look at. Nobody could look at 3 files. 1 scan didn't look at everything."; v.Week != want {
		t.Errorf("got %q", v.Week)
	}
	if data, _ := json.Marshal(v); strings.Contains(string(data), "null") {
		t.Errorf("got %s", data)
	}
	if v := c.History(3); v.More != 7 || len(v.Days) != 1 || len(v.Days[0].Rows) != 3 {
		t.Errorf("the first 3 lines: %+v", v)
	}

	if err := c.ClearHistory(false); err == nil || len(c.History(9).Days) == 0 {
		t.Error("it deleted the history without a yes")
	}
	if err := c.ClearHistory(true); err != nil || len(c.History(9).Days) != 0 || c.History(9).Said == "" {
		t.Errorf("the history stays: %v", err)
	}
	if last := c.Summary().Last; !strings.HasPrefix(last, "The history has no scan") {
		t.Errorf("Home says %q", last)
	}
}

// "It found nothing" is only there without a gap.
func TestWeek(t *testing.T) {
	c := newComputer(t, Engine{})
	fine := guard.Record{What: guard.WhatScan, Time: time.Now(), Result: guard.NothingFound, Antivirus: defender}
	gap := guard.Record{What: guard.WhatScan, Time: time.Now(), Result: guard.NotScanned, Open: 4}
	if got, looked := c.week([]guard.Record{fine}, 1); !looked || got != "In the last seven days, Oopsdex looked at this computer 1 time. It found nothing. New malware is often unknown for some days. 1 file is in the quarantine." {
		t.Errorf("got %q", got)
	}
	test := guard.Record{What: guard.WhatDownload, Time: time.Now(), Result: guard.TestFile, Antivirus: defender, Findings: 1}
	if got, _ := c.week([]guard.Record{fine, test}, 0); !strings.HasSuffix(got, "at 1 new download. It only found a harmless test file.") {
		t.Errorf("got %q", got)
	}
	if got, _ := c.week([]guard.Record{fine, gap}, 0); !strings.Contains(got, "In what it could look at, it found nothing. Nobody could look at 4 files.") {
		t.Errorf("got %q", got)
	}
}

// The notice has the same words as the page History, and comes only at a good moment.
func TestWatchWeek(t *testing.T) {
	c := newComputer(t, Engine{})
	synctest.Test(t, func(t *testing.T) {
		c.o.Engine = quickly(guard.Report{Antivirus: defender, Parts: downloads(guard.Part{Total: 1, Done: 1, Scanned: 1})})
		var over, visible atomic.Bool
		over.Store(true)
		says := make(chan string, 9)
		c.o.WeekIsOver, c.o.Visible = over.Load, visible.Load
		c.o.SayWeek = func(text string) { says <- text; over.Store(false) }
		want := func(what string, want ...string) {
			t.Helper()
			later(3 * weekPause)
			var said []string
			for len(says) > 0 {
				said = append(said, <-says)
			}
			if !slices.Equal(said, want) {
				t.Errorf("%s: got %q, want %q", what, said, want)
			}
		}
		go c.WatchWeek()
		later(weekPause - time.Second)
		if len(says) > 0 {
			t.Errorf("right after the start: %q", <-says)
		}
		want("nothing happened", "") // the next one is a week later
		want("the week isn't over")

		c.Quick()
		synctest.Wait()
		over.Store(true)
		visible.Store(true)
		want("somebody looks at the window")
		visible.Store(false)
		c.mu.Lock()
		c.running = &run{}
		c.mu.Unlock()
		want("a scan runs")
		c.mu.Lock()
		c.running = nil
		c.mu.Unlock()
		week := c.History(1).Week
		if want("a good moment", week); !strings.HasPrefix(week, "In the last seven days, Oopsdex looked at this computer 1 time.") {
			t.Errorf("got %q", week)
		}
		later(8 * 24 * time.Hour)
		over.Store(true)
		want("only old scans", "")
		over.Store(true)
		c.End()
		want("after the end")
	})
}
