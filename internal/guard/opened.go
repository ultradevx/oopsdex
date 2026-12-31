package guard

import "github.com/ultradevx/oopsdex/internal/handbook"

// OpenedGuide gives the steps for somebody who already started this program. It gives nil if the antivirus
// program doesn't warn about it: then nobody knows that it is malware, and these steps would only scare people.
func (p Program) OpenedGuide(families []handbook.Family, guides []handbook.Guide) *handbook.Guide {
	if p.Result() != Malware {
		return nil
	}
	var kinds []string
	for _, t := range p.Scan.Threats {
		kinds = append(kinds, handbook.ThreatKind(families, t.Name))
	}
	return handbook.OpenedGuide(guides, handbook.MostUrgent(kinds...))
}
