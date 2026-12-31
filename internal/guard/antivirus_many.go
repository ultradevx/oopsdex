package guard

import (
	"cmp"
	"time"
)

// questions is what a scan wants to know from the antivirus program. It asks once for many files, because each
// start of the program takes long.
type questions struct {
	items []*item
	trees []*tree       // the folders that have the items. Only Microsoft Defender needs them
	limit time.Duration // how long one file may take

	starts func(by, what string)   // the antivirus program starts, and gives no answers for a while
	now    func(file string)       // what it looks at now
	answer func(it *item, s Scan)  // called once for each item
	extra  func(file string) *item // makes an item of a file that the scan left out, but the antivirus program names it
}

// and puts the answers about two files of the same app together.
func (s Scan) and(o Scan) Scan {
	out := Scan{By: cmp.Or(s.By, o.By), Looked: s.Looked && o.Looked, Found: s.Found || o.Found, Locked: s.Locked || o.Locked,
		Threats: s.Threats, Problem: cmp.Or(s.Problem, o.Problem), NoAntivirus: s.NoAntivirus || o.NoAntivirus}
	for _, t := range o.Threats {
		out.add(t.Name)
	}
	if out.Found {
		out.Looked = true
	}
	if len(out.Threats) > 0 {
		out.Problem = ""
	}
	out.Partly = !out.Looked && (s.Partly || o.Partly || s.Looked || o.Looked)
	return out
}

// silent says whether the antivirus program gave no answer at all.
func (s Scan) silent() bool { return !s.Looked && !s.Partly && !s.Found }
