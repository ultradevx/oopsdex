package cause

import "slices"

// ending has the last lines of a log, and the last lines before a step failed. The reason is often
// there in other words, and a summary of what failed is there too.
type ending struct {
	lines   []Line
	letters int
}

// add takes the next line and forgets the ones that nobody would see.
func (e *ending) add(l Line) {
	e.lines = append(e.lines, l)
	e.letters += shown(l)
	for e.letters > maxText {
		e.letters -= shown(e.lines[0])
		e.lines = e.lines[1:]
	}
}

func shown(l Line) int { return min(len(l.Text), maxLetters) + perLine }

// notShown returns the lines that aren't in the other parts of the report.
func notShown(lines []Line, parts ...[]Line) []Line {
	numbers := map[int]bool{}
	for _, l := range slices.Concat(parts...) {
		numbers[l.Number] = true
	}
	return slices.DeleteFunc(slices.Clone(lines), func(l Line) bool { return numbers[l.Number] })
}

// last returns the last lines that have together at most so many letters.
func (s safe) last(lines []Line, most int) []Line {
	lines = s.lines(reversed(lines), most, &most)
	slices.Reverse(lines)
	return lines
}
