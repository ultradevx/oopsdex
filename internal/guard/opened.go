package guard

import (
	"slices"

	"github.com/ultradevx/oopsdex/internal/handbook"
)

// OpenedGuide gives the steps for somebody who already started this program. It gives nil if the antivirus
// program doesn't warn about it: then nobody knows that it is malware, and these steps would only scare people.
func (p Program) OpenedGuide(families []handbook.Family, guides []handbook.Guide) *handbook.Guide {
	if p.Result() != Malware {
		return nil
	}
	return handbook.OpenedGuide(guides, p.kind(families))
}

// OpenedGuide is the same for a file in the quarantine.
func (k Kept) OpenedGuide(families []handbook.Family, guides []handbook.Guide) *handbook.Guide {
	if k.Result != Malware {
		return nil
	}
	return handbook.OpenedGuide(guides, worstKind(families, k.Threats))
}

// kind is what this malware does, like "stealer". "" if nobody knows.
func (p Program) kind(families []handbook.Family) string {
	var names []string
	for _, t := range p.Scan.Threats {
		names = append(names, t.Name)
	}
	return worstKind(families, names)
}

func worstKind(families []handbook.Family, names []string) string {
	var kinds []string
	for _, name := range names {
		kinds = append(kinds, handbook.ThreatKind(families, name))
	}
	return handbook.MostUrgent(kinds...)
}

// Ran says whether somebody opened it already: it runs now, or it starts by itself.
func (f Found) Ran() bool {
	return slices.Contains(f.Parts, PartStarts) || slices.Contains(f.Parts, PartRunning)
}

// Opened is what to do if somebody opened malware that a scan found.
type Opened struct {
	Guide *handbook.Guide
	Names []string // the files that it is about, like "invoice.pdf.exe"
	Ran   bool     // they run or start by themselves, so nobody has to ask whether somebody opened them
}

// Opened gives the steps for all malware of a scan. First comes what ran already, and then the kind where every minute
// counts. If the same steps are right for what ran and for another file, both are in the list.
func (r Report) Opened(families []handbook.Family, guides []handbook.Guide) (out []Opened) {
	for _, ran := range []bool{true, false} {
		names := map[string][]string{} // for each kind
		var kinds []string
		for _, f := range r.Findings {
			if f.Result() == Malware && f.Ran() == ran {
				kind := f.Program.kind(families)
				kinds = append(kinds, kind)
				names[kind] = append(names[kind], f.Name())
			}
		}
		for len(kinds) > 0 {
			worst := handbook.MostUrgent(kinds...)
			kinds = slices.DeleteFunc(kinds, func(k string) bool { return k == worst })
			if g := handbook.OpenedGuide(guides, worst); g != nil {
				out = append(out, Opened{Guide: g, Names: names[worst], Ran: ran})
			}
		}
	}
	return out
}
