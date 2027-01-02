package guard

import (
	"fmt"
	"strings"

	"github.com/ultradevx/oopsdex/internal/handbook"
	"github.com/ultradevx/oopsdex/internal/logs"
	"github.com/ultradevx/oopsdex/internal/reveal"
)

// unreadHidden is for a text that gets too big, or that is hidden in too many others.
const unreadHidden = "Something is hidden in so many layers here, or gets so big, that Oopsdex stopped. So it didn't read all of it."

// closedHidden is for a line that nobody can read without starting it.
const closedHidden = "runs something hidden that Oopsdex can't read without starting it"

// eachHidden gives each line that somebody can only read now, and that has a sign. A sign that everybody can see in
// the code already is left out.
func eachHidden(r reveal.Result, signs []handbook.Sign, found func(t reveal.Text, line string, sign *handbook.Sign)) {
	for _, t := range r.Texts {
		plain := lines(t.Plain)
		for _, line := range lines(t.Code) {
			if t.Of != "" && isComment(t.Of, line) {
				continue
			}
			for i := range signs {
				if signs[i].Finds(line) && !anyFinds(&signs[i], plain) {
					found(t, line, &signs[i])
					break // the clearest reason is enough
				}
			}
		}
	}
}

func anyFinds(sign *handbook.Sign, lines []string) bool {
	for _, line := range lines {
		if sign.Finds(line) {
			return true
		}
	}
	return false
}

// lines are the lines of a text that was hidden. It can have codes for the terminal in it, like every other text.
func lines(text string) []string {
	var out []string
	for line := range strings.FieldsFuncSeq(text, func(r rune) bool { return r == '\n' || r == '\r' || r == '\u2028' || r == '\u2029' }) {
		for len(line) > logs.MaxPiece {
			out = append(out, string(logs.Clean([]byte(line[:logs.MaxPiece]))))
			line = line[logs.MaxPiece:]
		}
		out = append(out, string(logs.Clean([]byte(line))))
	}
	return out
}

// hiddenHow says how a text was hidden, like "in Base64".
func hiddenHow(t reveal.Text) string {
	how := t.How.String()
	if t.Layers > 0 {
		how += fmt.Sprintf(", and in %d other texts that were hidden too", t.Layers)
		if t.Layers == 1 {
			how = t.How.String() + ", and in another text that was hidden too"
		}
	}
	return how
}

// hiddenWarnings adds the signs in what a script hides to those in its lines. whose is "" or " of its main program".
func hiddenWarnings(r reveal.Result, whose string, signs []handbook.Sign, warnings []Warning) ([]Warning, []string) {
	at := map[string]int{}
	for i, w := range warnings {
		at[w.Title] = i
	}
	eachHidden(r, signs, func(t reveal.Text, line string, sign *handbook.Sign) {
		w := Warning{ID: sign.ID, Title: sign.Title, Line: t.Line, Code: logs.Shorten([]byte(strings.TrimSpace(line)), maxCode), Sign: sign, Hidden: hiddenHow(t),
			Why: fmt.Sprintf("This was hidden in line %d%s, %s. Good programs rarely hide what they do.", t.Line, whose, hiddenHow(t))}
		if t.How == reveal.Pieces {
			w.Why = fmt.Sprintf("This is in pieces in line %d%s, and Oopsdex put them together. Malware often does that, and good programs only sometimes.", t.Line, whose)
		}
		if i, ok := at[sign.Title]; !ok {
			at[sign.Title] = len(warnings)
			warnings = append(warnings, w)
		} else if i < len(warnings) && warnings[i].Line == t.Line && warnings[i].Hidden == "" {
			warnings[i] = w // the line has the sign too, but nobody can read there what it does
		}
	})
	var unread []string
	if r.Cut {
		unread = append(unread, unreadHidden)
	}
	if r.Closed > 0 {
		unread = append(unread, fmt.Sprintf("Line %d%s "+closedHidden+". Maybe a part of it comes from the internet.", r.Closed, whose))
	}
	return warnings, unread
}

// Hidden is what the command of a finding hides, and that somebody can read now.
type Hidden struct {
	Text string // the line with the sign, or the first one
	How  string // like "in Base64"
}

// Says is for the line before the text.
func (h *Hidden) Says() string { return "This is hidden in it, " + h.How + ":" }

// findHidden looks for the signs in what a command hides. It gives the ones that aren't in the command itself, and
// what the command hides, also if that has no sign.
func findHidden(command, about string, signs []handbook.Sign) (found []*handbook.Sign, hidden *Hidden) {
	r := reveal.Command(command)
	if len(r.Texts) == 0 {
		return nil, nil
	}
	var mine []handbook.Sign
	for _, s := range signs {
		if s.About == about {
			mine = append(mine, s)
		}
	}
	eachHidden(r, mine, func(t reveal.Text, line string, sign *handbook.Sign) {
		if hidden == nil {
			hidden = &Hidden{logs.Shorten([]byte(strings.TrimSpace(line)), maxCode), hiddenHow(t)}
		}
		for _, s := range found {
			if s.ID == sign.ID {
				return
			}
		}
		found = append(found, sign)
	})
	for i := range found { // mine is only a copy
		for j := range signs {
			if signs[j].ID == found[i].ID {
				found[i] = &signs[j]
			}
		}
	}
	for _, t := range r.Texts {
		if hidden == nil && t.How&^reveal.Pieces != 0 {
			if all := lines(strings.TrimSpace(t.Code)); len(all) > 0 {
				hidden = &Hidden{logs.Shorten([]byte(all[0]), maxCode), hiddenHow(t)}
			}
		}
	}
	return found, hidden
}
