package news

import "slices"

// Advice says what to do about a problem.
type Advice struct {
	Update []string // the newest versions, one for each line that had the problem
	Open   []string // the newest versions that still have it: there is no fix yet
}

// Advise compares the versions with a problem and the newest version of each supported line.
// ok is false if no supported line ever had the problem. An empty advice with ok means that
// the record doesn't say enough.
//
// It never repeats a version from a CVE record: some of those are only for paying customers
// or belong to another product with the same name.
func (n *News) Advise(p Problem, today string) (a Advice, ok bool) {
	lines := n.Versions[p.Product]
	if len(p.Affected) == 0 || len(lines) == 0 {
		return a, true
	}
	free := "" // the newest version of a newer line without the problem
	for _, l := range lines {
		if !l.Supported(today) {
			continue
		}
		had, open := false, false
		for _, r := range p.Affected {
			// The line starts at its name: 8.5 means 8.5.0.
			before := r.To != "" && (compare(r.To, l.Name) < 0 || !r.Last && compare(r.To, l.Name) == 0)
			if before || compare(r.From, l.Latest) > 0 {
				continue
			}
			had = true
			if r.To == "" || compare(l.Latest, r.To) < 0 || r.Last && compare(l.Latest, r.To) == 0 {
				open = true
			}
		}
		switch {
		case !open:
			free = l.Latest
			if had {
				a.Update = append(a.Update, l.Latest)
			}
		case free == "":
			a.Open = append(a.Open, l.Latest)
		case !slices.Contains(a.Update, free):
			a.Update = append(a.Update, free) // no fix in this line, but in a newer one
		}
	}
	return a, len(a.Open)+len(a.Update) > 0
}

// Join puts the advice for several problems together.
func (a *Advice) Join(b Advice) {
	for _, v := range b.Open {
		if !slices.Contains(a.Open, v) {
			a.Open = append(a.Open, v)
		}
	}
	for _, v := range b.Update {
		if !slices.Contains(a.Update, v) {
			a.Update = append(a.Update, v)
		}
	}
	newest := func(x, y string) int { return compare(y, x) }
	slices.SortFunc(a.Open, newest)
	slices.SortFunc(a.Update, newest)
}
