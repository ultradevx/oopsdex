package scan

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/ultradevx/oopsdex/internal/guard"
)

// mail is a folder for downloads where the test puts files.
type mail struct {
	files  chan string
	far    atomic.Bool // on another computer
	looks  int
	opened int
}

func (m *mail) Look(context.Context) (list []string, err error) {
	m.looks++
	for {
		select {
		case file := <-m.files:
			list = append(list, file)
		default:
			if m.far.Load() {
				return list, guard.ErrFarDownloads
			}
			return list, nil
		}
	}
}

func later(d time.Duration) {
	time.Sleep(d)
	synctest.Wait()
}

// about is a scan of one file. The name says what it finds.
func about(looked *[]string) func(context.Context, string, guard.ScanOptions) (guard.Report, error) {
	return func(_ context.Context, place string, _ guard.ScanOptions) (guard.Report, error) {
		*looked = append(*looked, filepath.Base(place))
		p := guard.Part{ID: guard.PartChosen, Total: 1, Done: 1, Scanned: 1, Ready: true}
		r := guard.Report{Place: place, Started: time.Now(), Ended: time.Now(), Antivirus: defender}
		switch name := filepath.Base(place); {
		case strings.HasPrefix(name, "broken"):
			return r, errors.New("the disk is broken")
		case strings.HasPrefix(name, "bad"):
			p.Malware = 1
			r.Findings = []guard.Found{file(name, 0, "Trojan:Win32/Wacatac.B!ml")}
			r.Findings[0].Program.File, r.Findings[0].Parts = place, []guard.PartID{guard.PartChosen}
		}
		r.Parts = []guard.Part{p}
		return r, nil
	}
}

func TestDownloads(t *testing.T) {
	c := newComputer(t, Engine{})
	synctest.Test(t, func(t *testing.T) {
		var looked []string
		m := &mail{files: make(chan string, 9)}
		c.o.Engine = Engine{Place: about(&looked), Arrivals: func() Arrivals { m.opened++; return m }}
		comes := func(name string) string {
			t.Helper()
			file := filepath.Join(c.folder, name)
			if err := os.WriteFile(file, []byte("MZ"), 0o600); err != nil {
				t.Fatal(err)
			}
			m.files <- file
			later(2 * lookPause)
			return file
		}
		line := func(mark, text string) {
			t.Helper()
			if got := c.Summary().Downloads; got.Mark != mark || !strings.Contains(got.Text, text) {
				t.Errorf("Home says %+v, want %s %q", got, mark, text)
			}
		}
		go c.WatchDownloads()
		synctest.Wait()
		line("ok", "is checked")

		comes("fine.exe")
		if len(c.notices) != 0 || c.Summary().Count != 0 || c.Scan.View(TabDownloads).State != StateReady {
			t.Errorf("it isn't quiet: %q", c.notices)
		}
		bad := comes("bad.exe")
		v := c.Scan.View(TabDownloads)
		if len(v.Findings) != 1 || v.Findings[0].Result != guard.Malware || !v.Findings[0].Current || !strings.Contains(v.Findings[0].Title, "is in your downloads") {
			t.Fatalf("got %+v", v.Findings)
		}
		if len(c.notices) != 1 || !strings.Contains(c.notices[0], "is in your downloads") {
			t.Errorf("got the notices %q", c.notices)
		}
		if comes("bad.exe"); c.Summary().Count != 1 {
			t.Error("the same file is there twice")
		}
		if _, err := os.Stat(bad); err != nil {
			t.Errorf("it moved the file without a click: %v", err)
		}
		comes("broken.exe")
		var lines []string
		for _, r := range c.History(9).Days[0].Rows {
			lines = append(lines, r.Mark+" "+r.Text)
		}
		if got := strings.Join(lines, "; "); got != "ask New download broken.exe: no antivirus program looked at it; bad New download bad.exe: look at it; bad New download bad.exe: look at it; ok New download fine.exe: nothing found" {
			t.Errorf("got %s", got)
		}
		m.files <- filepath.Join(c.folder, "gone.exe")
		later(2 * lookPause)

		// A pause only makes it later. When it is off, nobody looks at what comes.
		looked = nil
		c.paused.Store(true)
		comes("bad-later.exe")
		line("ask", "until it watches again")
		if len(looked) != 0 {
			t.Errorf("it looked at %q in the pause", looked)
		}
		c.paused.Store(false)
		later(2 * lookPause)
		if len(looked) != 1 || m.opened != 1 {
			t.Errorf("after the pause it looked at %q", looked)
		}
		c.off.Store(true)
		looks := m.looks
		later(time.Hour)
		if line("wait", "Off."); m.looks != looks {
			t.Error("it looks while it is off")
		}
		c.off.Store(false)
		later(2 * lookPause)
		if m.opened != 2 {
			t.Error("what came while it was off is new")
		}
		m.far.Store(true)
		later(2 * lookPause)
		line("ask", "another computer")
		m.far.Store(false)
		later(2 * errorPause)
		line("ok", "is checked")
		c.unprotected = true
		line("ask", "no antivirus program")
		c.End()
		synctest.Wait()
		if len(c.problems) > 0 {
			t.Error(c.problems)
		}
	})
}

func TestDownloadsWithoutFolder(t *testing.T) {
	c := newComputer(t, Engine{Arrivals: func() Arrivals { return nil }})
	synctest.Test(t, func(t *testing.T) {
		go c.WatchDownloads()
		synctest.Wait()
		later(time.Second)
		if got := c.Summary().Downloads; got.Mark != "ask" || !strings.Contains(got.Text, "doesn't know where") {
			t.Errorf("got %+v", got)
		}
		c.End()
		synctest.Wait()
	})
}

// A download waits for the scan that somebody started, but not for one that takes hours. The end of the app stops both.
func TestDownloadsWait(t *testing.T) {
	c := newComputer(t, Engine{})
	synctest.Test(t, func(t *testing.T) {
		var looked []string
		m, one, goOn := &mail{files: make(chan string, 9)}, about(&looked), make(chan bool)
		c.o.Engine = Engine{
			Arrivals: func() Arrivals { return m },
			Quick: func(ctx context.Context, _ guard.ScanOptions) guard.Report {
				<-goOn
				return guard.Report{Started: time.Now(), Ended: time.Now()}
			},
			Place: func(ctx context.Context, place string, o guard.ScanOptions) (guard.Report, error) {
				if place == c.o.Home || strings.Contains(place, "slow") {
					<-ctx.Done()
					return guard.Report{}, ctx.Err()
				}
				return one(ctx, place, o)
			},
		}
		go c.WatchDownloads()
		synctest.Wait()
		comes := func(name string) {
			file := filepath.Join(c.folder, name)
			os.WriteFile(file, []byte("MZ"), 0o600)
			m.files <- file
			later(2 * lookPause)
		}
		c.Quick()
		if comes("a.exe"); len(looked) != 0 {
			t.Error("two scans at once")
		}
		goOn <- true
		synctest.Wait()
		if fmt.Sprint(looked) != "[a.exe]" {
			t.Errorf("it looked at %q", looked)
		}
		c.Everything()
		if comes("b.exe"); fmt.Sprint(looked) != "[a.exe b.exe]" {
			t.Errorf("it looked at %q", looked)
		}
		comes("slow.exe")
		if got := c.Summary().Downloads; got.Mark != "now" || got.Text != "Looking at slow.exe" {
			t.Errorf("got %+v", got)
		}
		began := time.Now()
		if c.End(); time.Since(began) != 0 {
			t.Errorf("the end needs %v", time.Since(began))
		}
		synctest.Wait()
		if n := len(c.History(9).Days[0].Rows); n != 4 { // the quick one, both downloads, and the full one that the end stopped
			t.Errorf("the history has %d lines: %+v", n, c.History(9).Days)
		}
	})
}
