package handbook

import "strings"

// Step is one numbered step of a fix, as Markdown without its number.
type Step struct {
	Number int
	Text   string
}

// Steps are the numbered steps of a fix. What stands between them isn't in the list.
func Steps(fix string) []Step {
	lines := strings.Split(fix, "\n")
	var out []Step
	for _, s := range steps(lines) {
		indent := len(stepStart.FindString(lines[s.first]))
		text := []string{lines[s.first][indent:]}
		for _, line := range lines[s.first+1 : s.end] {
			spaces := len(line) - len(strings.TrimLeft(line, " "))
			text = append(text, line[min(indent, spaces):])
		}
		out = append(out, Step{s.number, strings.Join(text, "\n")})
	}
	return out
}
