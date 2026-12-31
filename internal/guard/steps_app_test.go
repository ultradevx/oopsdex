package guard

import (
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"
)

// An app puts a button next to some of the steps, so it must know what each one is about.
func TestSteps(t *testing.T) {
	abouts := func(steps []Step) (out []StepAbout) {
		for _, s := range steps {
			out = append(out, s.About)
		}
		return out
	}
	file := "/home/sara/Downloads/a.exe"
	if runtime.GOOS == "windows" {
		file = `C:\Users\Sara\Downloads\a.exe`
	}
	p := Program{File: file, Name: "a.exe", SHA256: strings.Repeat("ab", 32), Scan: Scan{By: clamName, Looked: true, Found: true, Threats: []Threat{{Name: "Win.Malware.Lumma-10012345-0"}}}}
	if err := p.CanMove(); err != nil {
		t.Fatal(err)
	}
	if got := abouts(Found{Parts: []PartID{PartDownloads}, Program: &p}.Steps(nil)); !slices.Equal(got, []StepAbout{StepMove, StepOpened, StepScanAll, StepOther}) {
		t.Errorf("malware: %q", got)
	}
	if got := abouts(Found{Parts: []PartID{PartRunning}, Program: &p}.Steps(nil)); !slices.Equal(got, []StepAbout{StepOther, StepFollow, StepMove, StepScanAll, StepOther}) {
		t.Errorf("malware that runs: %q", got)
	}
	if got := abouts(p.StepsRan(nil)); len(got) != strings.Count(p.DoRan(nil), "\n")+1-strings.Count(p.DoRan(nil), "\n   ") {
		t.Errorf("Do has other steps: %q\n%s", got, p.DoRan(nil))
	}
	gone := p
	gone.Gone = true
	if got := abouts(gone.Steps()); got[0] != StepOther {
		t.Errorf("a file that is gone can't move: %q", got)
	}
	kept := Kept{ID: "x", File: file, Result: Malware}
	if got := abouts(kept.Steps()); !slices.Equal(got, []StepAbout{StepOpened, StepScanAll, StepOther}) {
		t.Errorf("in the quarantine: %q", got)
	}
	kept.Running = true
	if got := abouts(kept.Steps()); !slices.Equal(got, []StepAbout{StepOther, StepFollow, StepScanAll, StepOther}) {
		t.Errorf("in the quarantine, and it still runs: %q", got)
	}
}

func TestJoin(t *testing.T) {
	at := time.Now()
	one := Report{Place: "/a", Started: at, Ended: at.Add(time.Second), NoAntivirus: true, Parts: []Part{{ID: PartChosen, Total: 1, Done: 1, Ready: true, Missed: []Missed{{Reason: ReasonAntivirus, Count: 1}}}}}
	bad := Found{Parts: []PartID{PartChosen}, Program: &Program{Name: "b", Scan: Scan{Looked: true, Found: true, By: clamName, Threats: []Threat{{Name: "Win.Malware.Lumma-1-0"}}}}}
	sign := Found{Parts: []PartID{PartChosen}, Program: &Program{Name: "a", Warnings: []Warning{{Title: "Two endings"}}, Scan: Scan{Looked: true}}}
	two := Report{Place: "/b", Started: at.Add(time.Second), Ended: at.Add(2 * time.Second), Antivirus: clamName, Known: 2, Findings: []Found{sign}, Parts: []Part{{ID: PartChosen, Total: 2, Done: 2, Scanned: 2, Look: 1, Ready: true}}}
	three := Report{Place: "/c", Ended: at.Add(3 * time.Second), Antivirus: clamName, Findings: []Found{bad}, Parts: []Part{{ID: PartChosen, Total: 1, Done: 1, Scanned: 1, Malware: 1, Ready: true}}}

	if r := Join(one); r.Result() != one.Result() || !r.NoAntivirus || r.About() != one.About() {
		t.Errorf("one alone is another one: %+v", r)
	}
	r := Join(one, two, three)
	total, open := r.Count()
	if total != 4 || open != 1 || r.NoAntivirus || r.Known != 2 || r.Result() != Malware || r.Findings[0].Program.Name != "b" || !r.Ended.Equal(three.Ended) || !r.Started.Equal(at) {
		t.Errorf("got %+v", r)
	}
	// One of them that nobody looked at keeps the whole result open.
	if r := Join(Report{Antivirus: clamName, Parts: []Part{{ID: PartChosen, Total: 1, Scanned: 1, Ready: true}}}, one); r.Result() != NotScanned {
		t.Errorf("got %q", r.Result())
	}
}
