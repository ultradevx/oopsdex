package check

import "github.com/ultradevx/oopsdex/internal/project"

// Only leaves in the report the places on changed lines.
func (r Report) Only(c project.Changes) Report {
	var findings []Finding
	for _, f := range r.Findings {
		var places []Place
		for _, p := range f.Places {
			if c.Has(p.File, p.Line) {
				places = append(places, p)
			}
		}
		if len(places) > 0 {
			findings = append(findings, Finding{Check: f.Check, Places: places})
		}
	}
	r.Findings = findings
	return r
}
