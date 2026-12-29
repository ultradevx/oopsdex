package check

import (
	"bytes"

	"github.com/ultradevx/oopsdex/internal/handbook"
	"github.com/ultradevx/oopsdex/internal/project"
)

// Mark is a possible problem in the text of one file, with its exact place, for an editor.
type Mark struct {
	Check      *handbook.Check
	Line       int      // from 1
	Start, End int      // the part of the line that the check found, in bytes from 0
	Fix        *LineFix // nil if Oopsdex can't fix it by itself
}

// Text checks the text of one file, which can be different from the file on the disk. name is
// relative to the project, with "/".
func Text(name string, content []byte, checks []handbook.Check) []Mark {
	var use []int
	for i := range checks {
		if checks[i].Reads(name) {
			use = append(use, i)
		}
	}
	if len(use) == 0 || len(content) > project.MaxFile {
		return nil
	}
	lines := bytes.Split(content, []byte("\n"))
	var marks []Mark
	var s settings
	first := true
	project.Lines(name, content, func(line project.Line) {
		if first {
			first = false
			s = readSettings(line.Whole, use, checks)
		}
		for _, h := range checkLine(line, use, checks, s) {
			c := &checks[h.Check]
			full := bytes.TrimRight(lines[line.Number-1], "\r")
			// Without the spaces around it, if the exact place isn't clear: a very long line
			// comes in parts, and signs that nobody can see are left out.
			start, end := len(full)-len(bytes.TrimLeft(full, " \t")), len(bytes.TrimRight(full, " \t"))
			fix := h.fix
			if bytes.Equal(full, line.Text) {
				code := line.Code
				if c.IsSecret() {
					code = line.Text
				}
				if from, to := wholeWords(code, c); from >= 0 { // not for YAML, where the whole line counts
					start, end = from, to
				}
			} else {
				fix = nil // it is for the whole line
			}
			marks = append(marks, Mark{Check: c, Line: line.Number, Start: start, End: end, Fix: fix})
		}
	})
	return marks
}

// wholeWords returns the place that a check found. A pattern can start in the middle of a name,
// like ".query(" in "db.query(", but an editor should underline all of it.
func wholeWords(code []byte, c *handbook.Check) (start, end int) {
	start, end = c.Patterns.Place(code)
	word := func(i int) bool {
		b := code[i]
		return b == '_' || b == '$' || b >= '0' && b <= '9' || b|0x20 >= 'a' && b|0x20 <= 'z' || b >= 0x80
	}
	for start > 0 && start < len(code) && (word(start) || code[start] == '.') && (word(start-1) || code[start-1] == '.') {
		start--
	}
	for end > 0 && end < len(code) && word(end-1) && word(end) {
		end++
	}
	return start, end
}
