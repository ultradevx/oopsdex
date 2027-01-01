package scan

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/ultradevx/oopsdex/app/internal/clean"
	"github.com/ultradevx/oopsdex/app/internal/notice"
	"github.com/ultradevx/oopsdex/app/internal/watch"
	files "github.com/ultradevx/oopsdex/handbook"
	"github.com/ultradevx/oopsdex/internal/guard"
	"github.com/ultradevx/oopsdex/internal/handbook"
)

// computer is a small one with a scan that says what the test wants.
type computer struct {
	*Scan
	folder   string
	notices  []string
	problems []string
	learned  []string // names of files
	knows    []string // hashes
	visible  bool

	off, paused atomic.Bool // the look at new downloads
	unprotected bool        // there is no antivirus program
}

func newComputer(t *testing.T, engine Engine) *computer {
	t.Helper()
	families, err := handbook.LoadFamilies(files.Files)
	if err != nil {
		t.Fatal(err)
	}
	guides, err := handbook.LoadGuides(files.Files)
	if err != nil {
		t.Fatal(err)
	}
	folder, err := filepath.EvalSymlinks(t.TempDir()) // macOS has its temporary files behind a link
	if err != nil {
		t.Fatal(err)
	}
	c := &computer{folder: folder, visible: true}
	c.Scan = New(Options{
		Engine: engine, Families: families, Guides: guides, Clean: clean.New(nil), System: "windows",
		Home: c.folder, Data: filepath.Join(c.folder, "data"), Known: filepath.Join(c.folder, "guard.json"),
		Skips: func(sha256 string) bool { return slices.Contains(c.knows, sha256) },
		Learn: func(name, sha256 string, _ []guard.Finding) error {
			c.learned, c.knows = append(c.learned, name), append(c.knows, sha256)
			return nil
		},
		Say: func(p *watch.Problem) { c.problems = append(c.problems, p.Error()) },
		Notify: func(list ...notice.Notice) {
			for _, n := range list {
				c.notices = append(c.notices, n.Title+": "+n.Text)
			}
		},
		Changed: func() {}, Visible: func() bool { return c.visible },
		Downloads: func() bool { return !c.off.Load() }, Paused: c.paused.Load, Antivirus: func() (bool, bool) { return !c.unprotected, true },
	})
	return c
}

// View gives the tab of the last scan.
func (c *computer) View() View {
	c.mu.Lock()
	tab := TabComputer
	if c.latest != nil {
		tab = c.latest.kind.tab()
	}
	c.mu.Unlock()
	return c.Scan.View(tab)
}

// wait waits for the end of the scan.
func (c *computer) wait(t *testing.T) View {
	t.Helper()
	c.mu.Lock()
	r := c.latest
	c.mu.Unlock()
	if r != nil {
		select {
		case <-r.done:
		case <-time.After(20 * time.Second):
			t.Fatal("the scan doesn't end")
		}
	}
	return c.View()
}

func quickly(r guard.Report) Engine {
	r.Started, r.Ended = time.Now(), time.Now()
	return Engine{
		Quick: func(context.Context, guard.ScanOptions) guard.Report { return copyOf(r) },
		Place: func(_ context.Context, place string, _ guard.ScanOptions) (guard.Report, error) {
			r := copyOf(r)
			r.Place = place
			return r, nil
		},
	}
}

func copyOf(r guard.Report) guard.Report {
	r.Parts, r.Findings = slices.Clone(r.Parts), slices.Clone(r.Findings)
	return r
}

const defender = "Microsoft Defender"

// homeFile gives a usual path on this system. Without its drive, it is no whole path on Windows.
func homeFile(name string) string {
	if runtime.GOOS == "windows" {
		return `C:\Users\sara\` + name
	}
	return "/home/sara/" + name
}

// file makes what the engine says about a file.
func file(name string, warnings int, threats ...string) guard.Found {
	p := &guard.Program{File: homeFile(name), Name: name, SHA256: strings.Repeat("ab", 32), Kind: guard.KindWindowsProgram, Scan: guard.Scan{By: defender, Looked: true, Found: len(threats) > 0}}
	for _, one := range threats {
		p.Scan.Threats = append(p.Scan.Threats, guard.Threat{Name: one})
	}
	for range warnings {
		p.Warnings = append(p.Warnings, guard.Warning{ID: "double-name", Title: "Two endings", Why: "The real one is the last one."})
	}
	return guard.Found{Parts: []guard.PartID{guard.PartDownloads}, Program: p}
}

func downloads(p guard.Part) []guard.Part {
	p.ID, p.Title, p.Ready = guard.PartDownloads, "Downloads", true
	return []guard.Part{p}
}

// Each result has its own words and its own mark. Above all, "nobody looked" is never the same as "nothing found".
func TestStates(t *testing.T) {
	unsigned := file("tool.exe", 1)
	unsigned.Weak = true
	missed := []guard.Missed{{Reason: guard.ReasonAntivirus, Text: "No antivirus program is installed.", Count: 3, Files: []string{"/a", "/b", "/c"}}}
	for what, tt := range map[string]struct {
		report        guard.Report
		title, says   string
		mark          guard.Result
		part          string
		notice        string // while nobody sees the window
		last          string
		guide, stands bool // how to get an antivirus program, and whether a finding is at the top
	}{
		"malware":    {guard.Report{Antivirus: defender, Parts: downloads(guard.Part{Total: 2, Done: 2, Scanned: 2, Malware: 1}), Findings: []guard.Found{file("a.exe", 0, "Trojan:Win32/Wacatac.B!ml")}}, "", "warns about 1 file", guard.Malware, "bad", "Malware is in your downloads: Open Oopsdex", "found 1 thing to look at", false, true},
		"unwanted":   {guard.Report{Antivirus: defender, Parts: downloads(guard.Part{Total: 2, Done: 2, Scanned: 2, Mild: 1}), Findings: []guard.Found{file("a.exe", 0, "PUA:Win32/InstallCore")}}, "", "unwanted program", guard.Unwanted, "bad", "An unwanted program is in your downloads", "found 1 thing to look at", false, true},
		"a sign":     {guard.Report{Antivirus: defender, Parts: downloads(guard.Part{Total: 2, Done: 2, Scanned: 2, Look: 1}), Findings: []guard.Found{file("a.pdf.exe", 1)}}, "", "reason to be careful", guard.Look, "bad", "a.pdf.exe: two endings", "found 1 thing to look at", false, true},
		"unsigned":   {guard.Report{Antivirus: defender, Parts: downloads(guard.Part{Total: 2, Done: 2, Scanned: 2, Look: 1}), Findings: []guard.Found{unsigned}}, "Nobody signed 1 file", "reason to be careful", guard.Look, "bad", "The scan is finished", "found 1 thing", false, false},
		"nothing":    {guard.Report{Antivirus: defender, Parts: downloads(guard.Part{Total: 2, Done: 2, Scanned: 2})}, "Nothing found", "This doesn't prove", guard.NothingFound, "ok", "The scan is finished: It found nothing.", "and found nothing", false, false},
		"nobody":     {guard.Report{NoAntivirus: true, Parts: downloads(guard.Part{Total: 3, Done: 3, Missed: missed})}, "Nobody looked at your files", "nobody knows whether there is malware", guard.NotScanned, "ask", "The scan is finished: Nobody looked", "no antivirus program looked at your files", true, false},
		"some":       {guard.Report{Antivirus: defender, Parts: downloads(guard.Part{Total: 3, Done: 3, Scanned: 2, Missed: []guard.Missed{{Reason: guard.ReasonBig, Text: "Too big.", Count: 1, Files: []string{"/a"}}}})}, "Nobody looked at some of the files", "nobody knows", guard.NotScanned, "ask", "The scan is finished: Nobody looked", "nobody could look at 1 file", false, false},
		"no files":   {guard.Report{Antivirus: defender, Parts: downloads(guard.Part{})}, "There was nothing to scan", "nothing to look at", guard.NothingToScan, "wait", "The scan is finished: Open Oopsdex", "there was nothing to look at", false, false},
		"no program": {guard.Report{Antivirus: defender, Parts: downloads(guard.Part{Total: 1, Done: 1, Missed: []guard.Missed{{Reason: guard.ReasonOther, Text: "No program.", Count: 1}}})}, "There was nothing to scan", "nobody looked at anything", guard.NothingToScan, "wait", "The scan is finished", "nothing to look at", false, false},
		"stopped":    {guard.Report{Antivirus: defender, Stopped: true, Parts: downloads(guard.Part{Total: 2, Done: 2, Scanned: 2})}, "The scan was stopped", "stopped before the end", guard.NotScanned, "ok", "", "Somebody stopped the last scan", false, false},
	} {
		t.Run(what, func(t *testing.T) {
			c := newComputer(t, quickly(tt.report))
			if v := c.View(); v.State != StateReady || v.Mark != "" || len(v.Parts) > 0 {
				t.Errorf("before a scan: %+v", v)
			}
			if last := c.Summary().Last; last != "The history has no scan of this computer yet." {
				t.Errorf("before a scan: %s", last)
			}
			c.visible = false
			if err := c.Quick(); err != nil {
				t.Fatal(err)
			}
			v := c.wait(t)
			if v.State != StateDone || v.Mark != tt.mark || !strings.Contains(v.Text, tt.says) || v.Parts[0].Mark != tt.part || (v.Guide != "") != tt.guide {
				t.Errorf("got %+v", v)
			}
			if tt.guide && (len(v.Missed) != 1 || v.Missed[0].Where != "All files" || v.Missed[0].Count != "3 files" || len(v.Missed[0].Files) != 3) {
				t.Errorf("it doesn't say once why nobody looked: %+v", v.Missed)
			}
			if tt.title != "" && v.Title != tt.title {
				t.Errorf("got the title %q, want %q", v.Title, tt.title)
			}
			sum := c.Summary()
			if (sum.Count == 1) != tt.stands || (sum.First != nil) != tt.stands || !strings.Contains(sum.Last, tt.last) {
				t.Errorf("Home gets %+v", sum)
			}
			if got := strings.Join(c.notices, "|"); !strings.HasPrefix(got, tt.notice) || tt.notice == "" && got != "" || len(c.notices) > 1 {
				t.Errorf("got the notices %q", c.notices)
			}
			data, _ := json.Marshal(v)
			for _, never := range []string{"null", " safe", " clean", "oopsdex guard"} {
				if strings.Contains(string(data), never) {
					t.Errorf("the page gets %q: %s", never, data)
				}
			}
			// The next start of the app knows the last scan from the history.
			if last := New(c.o).Summary().Last; last != sum.Last {
				t.Errorf("after a restart: %q, before: %q", last, sum.Last)
			}
			if len(c.problems) > 0 {
				t.Error(c.problems)
			}
		})
	}
}

func TestQuietWhenVisible(t *testing.T) {
	c := newComputer(t, quickly(guard.Report{Antivirus: defender, Parts: downloads(guard.Part{Total: 2, Done: 2, Scanned: 2})}))
	c.Quick()
	c.wait(t)
	if len(c.notices) > 0 {
		t.Errorf("somebody sees the window, but gets %q", c.notices)
	}
}

func TestProgress(t *testing.T) {
	step, told := make(chan guard.Progress), make(chan bool)
	c := newComputer(t, Engine{Quick: func(ctx context.Context, o guard.ScanOptions) guard.Report {
		for {
			select {
			case p := <-step:
				o.Progress(p)
				told <- true
			case <-ctx.Done():
				return guard.Report{Stopped: true, Antivirus: defender, Ended: time.Now(), Parts: []guard.Part{{ID: guard.PartStarts, Title: "Starts by itself", Total: 14, Done: 14, Scanned: 14, Ready: true}, {ID: guard.PartDownloads, Title: "Downloads"}}}
			}
		}
	}})
	if err := c.Quick(); err != nil {
		t.Fatal(err)
	}
	if v := c.View(); v.State != StateRunning || v.Percent != -1 || v.Title == "" {
		t.Errorf("at the start: %+v", v)
	}
	parts := []guard.Part{{ID: guard.PartStarts, Title: "Starts by itself", Total: 14, Done: 14, Scanned: 14, Ready: true}, {ID: guard.PartDownloads, Title: "Downloads", Total: 86, Done: 36}, {ID: guard.PartExtensions, Title: "Editor extensions"}}
	step <- guard.Progress{Parts: parts, Now: 1, File: "/home/sara/Downloads/setup\u202efdp.exe"}
	<-told
	v := c.View()
	var marks []string
	for _, p := range v.Parts {
		marks = append(marks, p.Mark+" "+p.Text)
	}
	if want := []string{"ok 14 programs, nothing found", "now 36 of 86 files", "wait "}; !slices.Equal(marks, want) {
		t.Errorf("got the parts %q", marks)
	}
	if v.Title != "Looking at your downloads" || v.File != "setup?fdp.exe" || v.Percent != 50 {
		t.Errorf("got %+v", v)
	}
	if sum := c.Summary(); !sum.Running || sum.Now != v.Title {
		t.Errorf("Home gets %+v", sum)
	}
	step <- guard.Progress{Parts: parts, Now: 1, Waiting: defender}
	<-told
	if v := c.View(); v.File != "" || !strings.HasPrefix(v.Text, "Waiting for Microsoft Defender.") {
		t.Errorf("while it waits: %+v", v)
	}
	if err := c.Quick(); err == nil {
		t.Error("two scans run at the same time")
	}
	c.Stop()
	v = c.wait(t)
	if v.Title != "The scan was stopped" || v.Parts[1].Text != "stopped before" || v.Parts[1].Mark != "ask" || v.Mark != guard.NotScanned {
		t.Errorf("after Stop: %+v", v)
	}
	c.End()
	if err := c.Quick(); err == nil {
		t.Error("a scan starts while the app ends")
	}
}

// End waits until the antivirus program has ended.
func TestEnd(t *testing.T) {
	c := newComputer(t, Engine{Quick: func(ctx context.Context, _ guard.ScanOptions) guard.Report {
		<-ctx.Done()
		return guard.Report{Stopped: true, Ended: time.Now()}
	}})
	c.Quick()
	c.End()
	if c.running != nil {
		t.Error("it still runs")
	}
	if len(c.notices) > 0 {
		t.Errorf("got %q", c.notices)
	}
}

// If somebody chooses several places, one result has all of them, also the one that nobody could read.
func TestPlaces(t *testing.T) {
	good := quickly(guard.Report{Antivirus: defender, Parts: []guard.Part{{ID: guard.PartChosen, Title: "What you chose", Total: 1, Done: 1, Scanned: 1, Ready: true}}})
	c := newComputer(t, Engine{Place: func(ctx context.Context, place string, o guard.ScanOptions) (guard.Report, error) {
		if strings.Contains(place, "gone") {
			return guard.Report{}, fmt.Errorf("there is no file here: %w", fs.ErrNotExist)
		}
		return good.Place(ctx, place, o)
	}})
	if err := c.Look("/a/one.exe", "/a/gone.exe"); err != nil {
		t.Fatal(err)
	}
	v := c.wait(t)
	if len(v.Parts) != 2 || v.Parts[0].Title != "one.exe" || v.Parts[0].Mark != "ok" || v.Parts[1].Title != "gone.exe" || v.Parts[1].Mark != "ask" || v.Mark != guard.NotScanned {
		t.Errorf("got %+v", v)
	}
	if len(v.Missed) != 1 || !strings.HasPrefix(v.Missed[0].Why, "There is no file here") {
		t.Errorf("got %+v", v.Missed)
	}
	if list, err := guard.OpenHistory(c.o.Data).List(); err != nil || len(list) != 2 || list[1].Place != "/a/one.exe" {
		t.Errorf("the history has %+v, %v", list, err)
	}
	if c.Summary().Last != "The history has no scan of this computer yet." {
		t.Error("a file isn't the computer")
	}
	if err := c.Look("/a/gone.exe"); err != nil {
		t.Fatal(err)
	}
	if v := c.wait(t); v.Title != "Nobody looked at what you chose" {
		t.Errorf("got %+v", v)
	}
	if err := c.Look(make([]string, mostPlaces+1)...); err == nil {
		t.Error("too many")
	}
	if err := c.Look(); err != nil || c.running != nil {
		t.Error("somebody closed the window without a file, and a scan runs")
	}
}

// An entry of Winlogon with a script: the page shows the script, and nobody may delete the entry.
func TestWinlogon(t *testing.T) {
	start := guard.Start{Name: "node.exe", Command: `node.exe C:\Tools\a.js`, Program: "node.exe", Script: `C:\Tools\a.js`, From: `HKLM\Winlogon\Userinit`, Way: guard.WayLogin, Usual: `C:\Windows\system32\userinit.exe,`}
	found := guard.Found{Parts: []guard.PartID{guard.PartStarts}, Starts: []guard.Start{start}, Reasons: start.Judge(nil)}
	c := newComputer(t, quickly(guard.Report{Antivirus: defender, Parts: downloads(guard.Part{Total: 1, Done: 1, Scanned: 1, Look: 1}), Findings: []guard.Found{found}}))
	c.Quick()
	f := c.wait(t).Findings[0]
	if len(f.Reasons) != 1 || f.Reasons[0].Script != `C:\Tools\a.js` || f.Reasons[0].Title != "It starts when somebody logs in" {
		t.Errorf("got %+v", f.Reasons)
	}
	last := f.Steps[len(f.Steps)-1]
	if last.Title != "Never delete the entry `Userinit` itself." || !strings.Contains(last.Text, "`C:\\Windows\\system32\\userinit.exe,` with the comma at the end") {
		t.Errorf("got %+v", f.Steps)
	}
}

func TestWarning(t *testing.T) {
	name := "<b>x</b>\u202efdp.exe"
	one := file(name, 1)
	one.Program.Warnings[0].Code = "evil\u202ecode"
	c := newComputer(t, quickly(guard.Report{Antivirus: defender, Parts: downloads(guard.Part{Total: 1, Done: 1, Scanned: 1, Look: 1}), Findings: []guard.Found{one}}))
	c.Quick()
	f := c.wait(t).Findings[0]
	if !f.Know || !f.Current || f.Weak || f.Moved || f.Again || f.Name != "<b>x</b>?fdp.exe" || f.Title != "<b>x</b>?fdp.exe: two endings" || f.Reasons[0].Code != "evil?code" {
		t.Errorf("got %+v", f)
	}
	for _, s := range f.Steps {
		if s.Does != "" {
			t.Errorf("a warning sign has the button %q in its steps", s.Does)
		}
	}
	if err := c.Know(f.ID); err != nil {
		t.Fatal(err)
	}
	if v := c.View(); len(v.Findings) > 0 || v.Title != "You looked at everything that it found" || !slices.Equal(c.learned, []string{name}) {
		t.Errorf("after I know it: %+v, %q", v, c.learned)
	}
	if err := c.Know(f.ID); err == nil {
		t.Error("it knows it twice")
	}
	c.Quick()
	if v := c.wait(t); len(v.Findings) > 0 || v.Known != "It left out 1 finding that you know." || v.Title != "Nothing found" || v.Parts[0].Mark != "ok" {
		t.Errorf("the next scan: %+v", v)
	}
	list, _ := guard.OpenHistory(c.o.Data).List()
	if len(list) != 3 || list[1].What != guard.WhatKnown || list[1].File != name || list[0].Result != guard.NothingFound {
		t.Errorf("the history has %+v", list)
	}
}

// The button Copy gets the SHA-256 that the page shows, and only of a finding in the list.
func TestSum(t *testing.T) {
	unread := file("b.pdf.exe", 1)
	unread.Program.SHA256 = ""
	c := newComputer(t, quickly(guard.Report{Antivirus: defender, Parts: downloads(guard.Part{Total: 2, Done: 2, Scanned: 2, Look: 2}), Findings: []guard.Found{file("a.pdf.exe", 1), unread}}))
	c.Quick()
	v := c.wait(t)
	if len(v.Findings) != 2 {
		t.Fatalf("got %+v", v.Findings)
	}
	for _, f := range v.Findings {
		shown := ""
		for _, fact := range f.Facts {
			if fact.Name == "SHA-256" {
				shown = fact.Text
			}
		}
		sum, err := c.Sum(f.ID)
		switch {
		case f.Name == "a.pdf.exe" && (shown != strings.Repeat("ab", 32) || sum != shown || err != nil):
			t.Errorf("the page shows %q, and it copies %q, %v", shown, sum, err)
		case f.Name == "b.pdf.exe" && (shown != "" || err == nil):
			t.Errorf("a file without a SHA-256 copies %q, %v", sum, err)
		}
		if f.Name == "a.pdf.exe" {
			if err := c.Know(f.ID); err != nil {
				t.Fatal(err)
			}
			if sum, err := c.Sum(f.ID); err == nil {
				t.Errorf("a finding that isn't in the list any more copies %q", sum)
			}
		}
	}
	if sum, err := c.Sum(0); err == nil {
		t.Errorf("the number 0 copies %q", sum)
	}
}

// Nobody can say that they know something that the antivirus program warns about.
func TestMalwareStays(t *testing.T) {
	bad := file("a.exe", 1, "Trojan:Win32/LummaStealer.CCJB!MTB")
	c := newComputer(t, quickly(guard.Report{Antivirus: defender, Parts: downloads(guard.Part{Total: 1, Done: 1, Scanned: 1, Malware: 1}), Findings: []guard.Found{bad}}))
	c.knows = []string{bad.Program.SHA256}
	c.Quick()
	f := c.wait(t).Findings[0]
	if f.Know || f.Hide || c.Know(f.ID) == nil || c.Hide(f.ID) == nil {
		t.Errorf("got %+v", f)
	}
	var does []string
	for _, s := range f.Steps {
		does = append(does, s.Does)
		if strings.Contains(s.Title+s.Text, "`") {
			t.Errorf("a command is in %+v", s)
		}
	}
	if want := []string{DoesMove, DoesOpened, DoesPanel, ""}; !slices.Equal(does, want) {
		t.Errorf("got the buttons %q, want %q", does, want)
	}
	if err := c.Answer(f.ID, true); err != nil {
		t.Fatal(err)
	}
	if s := c.View().Findings[0].Steps[1]; s.Does != DoesGuide || !strings.HasPrefix(s.Guide, "guides/opened/") {
		t.Errorf("after yes: %+v", s)
	}
	c.Answer(f.ID, false)
	if s := c.View().Findings[0].Steps[1]; s.Does != DoesOpened || !s.Done {
		t.Errorf("after no: %+v", s)
	}
	for _, wrong := range []int{0, -1, 99} {
		if !errors.Is(c.Move(wrong), errGone) || !errors.Is(c.Answer(wrong, true), errGone) || !errors.Is(c.Hide(wrong), errGone) || !errors.Is(c.Undo(wrong), errGone) {
			t.Errorf("there is a finding %d", wrong)
		}
	}
	if !errors.Is(c.Undo(f.ID), errGone) {
		t.Error("it brings back what isn't in the quarantine")
	}
}

// A scan of one file says nothing about malware somewhere else.
func TestOldFindings(t *testing.T) {
	folder := t.TempDir()
	at := func(name string) string { return filepath.Join(folder, name) }
	bad := file("a.exe", 0, "Trojan:Win32/Wacatac.B!ml")
	bad.Program.File = at("a.exe")
	if err := os.WriteFile(at("a.exe"), []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	nothing := guard.Report{Antivirus: defender, Parts: downloads(guard.Part{Total: 1, Done: 1, Scanned: 1})}
	report := guard.Report{Antivirus: defender, Parts: downloads(guard.Part{Total: 1, Done: 1, Scanned: 1, Malware: 1}), Findings: []guard.Found{bad}}
	c := newComputer(t, Engine{
		Quick: func(context.Context, guard.ScanOptions) guard.Report { return report },
		Place: quickly(nothing).Place,
	})
	c.Quick()
	id := c.wait(t).Findings[0].ID
	c.Look(at("b.exe"))
	if v := c.wait(t); len(v.Findings) != 0 || v.Title != "Nothing found" || v.Tabs[TabComputer] != 1 || c.Summary().Count != 1 {
		t.Errorf("after another file: %+v", v)
	}
	if v := c.Scan.View(TabComputer); len(v.Findings) != 1 || v.Findings[0].ID != id || !v.Findings[0].Current || v.Title != "1 thing to look at" {
		t.Errorf("the other tab lost its finding: %+v", v)
	}
	c.Look(folder)
	if c.wait(t); len(c.Scan.View(TabComputer).Findings) != 0 {
		t.Error("after its folder")
	}
	c.Quick()
	c.wait(t)
	os.Remove(at("a.exe"))
	c.Look(at("b.exe"))
	if c.wait(t); len(c.Scan.View(TabComputer).Findings) != 0 {
		t.Error("its file is gone")
	}
}

func TestWhen(t *testing.T) {
	c := newComputer(t, Engine{})
	now := time.Date(2026, 1, 1, 9, 0, 0, 0, time.Local)
	c.now = func() time.Time { return now }
	for want, at := range map[string]time.Time{
		"today at 08:05":      now.Add(-55 * time.Minute),
		"yesterday at 23:00":  now.Add(-10 * time.Hour),
		"on 30 December 2025": now.Add(-48 * time.Hour),
	} {
		if got := c.when(at); got != want {
			t.Errorf("got %q, want %q", got, want)
		}
	}
}

func TestSplit(t *testing.T) {
	for text, want := range map[string]string{
		"Don't open it. Move it.":              "Don't open it.|Move it.",
		"Did you open it already? Then more.":  "Did you open it already?|Then more.",
		"Take it offline now: pull the cable.": "Take it offline now.|Pull the cable.",
		"Only one.":                            "Only one.|",
	} {
		if title, rest := split(text); title+"|"+rest != want {
			t.Errorf("got %q and %q", title, rest)
		}
	}
}
