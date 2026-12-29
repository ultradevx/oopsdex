package explain

import (
	"github.com/ultradevx/oopsdex/internal/handbook"
	"github.com/ultradevx/oopsdex/internal/logs"
)

// quiet is how many times Follow waits before it reports the same error again. Otherwise
// an error in every request would push the explanation off the screen.
const quiet = 10

// Added remembers where a log ends now. The function that it returns reads what was added
// since then, until wait returns false, and reports on it like Log does. If a program wrote
// the log again, all of it is new, also with the same text. See logs.Follow.
func Added(path string, entries []handbook.Entry) (func(wait func() bool) (Report, error), error) {
	tail, err := logs.NewTail(path)
	if err != nil {
		return nil, err
	}
	tail.SameAgain = true
	return func(wait func() bool) (Report, error) {
		c := newCollector(entries)
		err := tail.Follow(wait, c.line)
		report, lines := c.report()
		if len(report.Findings) == 0 {
			report.Similar = similar(lines, entries)
		}
		return report, err
	}, nil
}

// Follow looks for handbook entries in the lines that a program adds to a log. It calls
// show at once for a new error, and later again when the same error came again. Then Count
// is higher than 1. It ends when wait returns false, see logs.Follow.
func Follow(path string, entries []handbook.Entry, wait func() bool, show func(Finding)) error {
	return FollowLines(func(wait func() bool, fn func(int, []byte)) error { return logs.Follow(path, wait, fn) }, entries, wait, show)
}

// FollowLines is like Follow, but the lines can come from somewhere else, like a container.
// follow gives them to fn, and calls wait when there is nothing new.
func FollowLines(follow func(wait func() bool, fn func(number int, line []byte)) error, entries []handbook.Entry, wait func() bool, show func(Finding)) error {
	type state struct {
		shown  int  // the Count that show got
		waited int  // since then
		first  bool // since then, Follow didn't wait yet
	}
	f := finder{entries: entries, found: map[*handbook.Entry]*Finding{}}
	states := map[*handbook.Entry]*state{}

	repeats := func(waited int) {
		for _, finding := range f.findings() {
			s := states[finding.Entry]
			if finding.Count > s.shown && s.waited >= waited {
				show(finding)
				*s = state{shown: finding.Count}
			}
		}
	}
	err := follow(func() bool {
		for entry, s := range states {
			if s.first {
				// Apps often write the message of one error on several lines. They came
				// together, so this isn't the same error again.
				s.shown, s.first = f.found[entry].Count, false
			}
			s.waited++
		}
		repeats(quiet)
		return wait()
	}, func(number int, line []byte) {
		if !f.line(number, line) || len(f.found) == len(states) {
			return
		}
		for _, finding := range f.findings() {
			if states[finding.Entry] == nil {
				show(finding)
				states[finding.Entry] = &state{shown: finding.Count, first: true}
			}
		}
	})
	repeats(0)
	return err
}
