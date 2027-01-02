package dashboard

import (
	"fmt"
	"io"
	"strings"
)

// The pieces of what a command prints. Together they look like this:
//
//	● The title
//	  A note, in a fainter color
//
//	    4 │ the line before
//	  ► 5 │ the line that it is about
//	    6 │ the line after
//
//	  Risk   The text of a part, next to its name.
//
//	  Fix    1. The first step
//
// Each one takes the writer from Colors. In a terminal it uses the width of the window, and in a narrow one the name of
// a part is above its text. Without colors, signs say the same. In a pipe or a file there are no codes of a terminal,
// every line keeps its length, and a colon follows the name of a part, so that other programs can find it.

// Dot is the color of the dot before a title.
type Dot int

const (
	Calm Dot = iota // it only says what comes
	Bad
	Careful
	Good
)

func (d Dot) style() style { return []style{faint, red, yellow, green}[d] }

const (
	margin   = "  "
	partName = 7                      // columns for the name of a part, like "Cause" and two spaces
	partText = len(margin) + partName // where its text starts
	narrow   = partText + 46          // below this, the name of a part is above its text
	textEnd  = maxText                // longer lines are hard to read
)

// rows prints lines that have their style already, each one after the same spaces.
func (p *painter) rows(indent string, lines []line) {
	if p.keep != nil {
		p.flush()
		for _, l := range lines {
			if len(l) > 0 && indent != "" {
				l = append(line{{indent, plain}}, l...)
			}
			*p.keep = append(*p.keep, l)
		}
		return
	}
	var b strings.Builder
	for _, l := range lines {
		if len(l) > 0 {
			b.WriteString(indent + l.encode(p.color))
		}
		b.WriteString("\n")
	}
	p.write(b.String())
}

// room is how many columns a text has after the spaces before it.
func (p *painter) room(indent int) int { return max(20, min(textEnd, p.columns-1)-indent) }

// Title prints the title of a result.
func Title(w io.Writer, dot Dot, text string) {
	p, ok := w.(*painter)
	if !ok {
		io.WriteString(w, "● "+text+"\n")
		return
	}
	sign := line{{"● ", dot.style()}}
	for _, l := range (line{{text, strong}}).wrap(p.room(len(margin))) {
		p.rows("", []line{append(sign, l...)})
		sign = line{{margin, plain}}
	}
}

// Note prints a text that is less important, below a title.
func Note(w io.Writer, text string) { dim(w, margin, text) }

// Dim is like Note, at the left edge. It is for what stands above and below all results.
func Dim(w io.Writer, text string) { dim(w, "", text) }

func dim(w io.Writer, indent, text string) {
	if p, ok := w.(*painter); ok {
		p.rows(indent, inFaint(inline(text, p.color)).wrap(p.room(len(indent))))
		return
	}
	io.WriteString(w, indent+strings.ReplaceAll(text, "`", "")+"\n")
}

// inFaint keeps the `code` in a text as it is.
func inFaint(l line) line {
	for i := range l {
		if l[i].style == plain {
			l[i].style = faint
		}
		l[i].text = strings.Trim(l[i].text, "`") // without colors, inline keeps these
	}
	return l
}

// Part prints a part of a result: its name, and its text from the handbook.
func Part(w io.Writer, name, text string) {
	p, ok := w.(*painter)
	if !ok {
		var lines []string
		for _, l := range strings.Split(text, "\n") {
			if !strings.HasPrefix(strings.TrimSpace(l), "```") { // these lines only matter on GitHub
				lines = append(lines, strings.TrimRight(l, " ")) // in Markdown, two spaces at the end start a new line
			}
		}
		plainPart(w, name, lines)
		return
	}
	p.part(name, func(room int) []line { return layout(text, room, p.color) })
}

// LinkPart prints a part with addresses. Each one stays whole, so that a terminal can open it.
func LinkPart(w io.Writer, name string, links []string) {
	p, ok := w.(*painter)
	if !ok {
		plainPart(w, name, links)
		return
	}
	p.part(name, func(int) []line {
		var lines []line
		for _, l := range links {
			lines = append(lines, line{{l, code}})
		}
		return lines
	})
}

func plainPart(w io.Writer, name string, lines []string) {
	start := fmt.Sprintf("%-*s", partText, margin+name+":")
	if len(name)+1 >= partName {
		io.WriteString(w, margin+name+":\n")
		start = strings.Repeat(" ", partText)
	}
	for _, l := range lines {
		io.WriteString(w, strings.TrimRight(start+l, " ")+"\n")
		start = strings.Repeat(" ", partText)
	}
}

func (p *painter) part(name string, text func(room int) []line) {
	look := strong
	if p.color {
		switch name {
		case "Cause":
			look = strongYellow
		case "Risk":
			look = strongRed
		case "Fix":
			look = strongGreen
		}
	}
	if p.columns < narrow || width(name) > partName-2 {
		p.rows(margin, []line{{{name, look}}})
		p.rows(margin+margin, text(p.room(2*len(margin))))
		return
	}
	start := line{{margin, plain}, {name, look}, {strings.Repeat(" ", partName-width(name)), plain}}
	for _, l := range text(p.room(partText)) {
		switch {
		case start != nil:
			p.rows("", []line{append(start, l...)})
		default:
			p.rows(strings.Repeat(" ", partText), []line{l})
		}
		start = nil
	}
}

// Place prints where something is, like "src/orders.js:5".
func Place(w io.Writer, text string) {
	if p, ok := w.(*painter); ok {
		p.rows(margin, line{{text, code}}.wrap(max(20, p.columns-len(margin)-1)))
		return
	}
	io.WriteString(w, margin+text+"\n")
}

// CodeLine is a line of a file or a log.
type CodeLine struct {
	Number     int
	Text       string
	Main       bool // the line that it is about
	Start, End int  // the part of Text to look at, in bytes. Without one, both are 0
}

// Code prints lines with their numbers. The main one gets an arrow, and the part to look at a mark below it.
func Code(w io.Writer, lines []CodeLine) {
	p, ok := w.(*painter)
	if !ok {
		p = &painter{out: w}
	}
	digits := 0
	for _, l := range lines {
		digits = max(digits, len(fmt.Sprint(l.Number)))
	}
	for _, l := range lines {
		p.codeLine(l, digits, ok)
	}
}

func (p *painter) codeLine(l CodeLine, digits int, terminal bool) {
	before, marked, after := "", "", l.Text
	if 0 <= l.Start && l.Start < l.End && l.End <= len(l.Text) {
		before, marked, after = l.Text[:l.Start], l.Text[l.Start:l.End], l.Text[l.End:]
	}
	arrow, edge, number, look := " ", "│", fmt.Sprintf(" %*d ", digits, l.Number), faint
	if l.Main {
		arrow, look = "►", red
	}
	if !terminal {
		edge = "|"
		if l.Main {
			arrow = ">"
		}
		start := margin + arrow + number + edge
		io.WriteString(p.out, strings.TrimRight(start+" "+spaced(l.Text), " ")+"\n")
		if marked != "" {
			io.WriteString(p.out, strings.Repeat(" ", width(start)-1)+edge+" "+strings.Repeat(" ", width(clean(spaced(before))))+
				strings.Repeat("^", width(clean(spaced(marked))))+"\n")
		}
		return
	}

	start := line{{arrow + number + edge + " ", look}}
	next := line{{strings.Repeat(" ", width(arrow+number)) + edge + " ", look}}
	text := line{{spaced(before), plain}, {spaced(marked), red}, {spaced(after), plain}}
	room := max(20, p.columns-len(margin)-start.width()-1)
	if !l.Main {
		text = line{{spaced(l.Text), faint}}.cut(room)
	}
	parts := text.wrap(room)
	for _, part := range parts {
		p.rows(margin, []line{append(start, part...)})
		start = next
	}
	if marked != "" && len(parts) == 1 { // in a longer line, only the color shows it
		sign := "‾"
		if !p.color {
			sign = "^"
		}
		p.rows(margin, []line{append(next, span{strings.Repeat(" ", width(clean(spaced(before)))), plain}, span{strings.Repeat(sign, width(clean(spaced(marked)))), red})})
	}
}

// spaced has spaces in place of tabs, because nobody knows how wide a terminal makes them: four at the start of a line,
// and one everywhere else.
func spaced(text string) string {
	rest := strings.TrimLeft(text, "\t")
	return strings.Repeat("    ", len(text)-len(rest)) + strings.ReplaceAll(rest, "\t", " ")
}

// Hint is a key that somebody can press now, and what it does.
type Hint struct{ Key, Does string }

// Hints prints keys. Nobody presses a key in a pipe, so there it prints nothing.
func Hints(w io.Writer, hints ...Hint) {
	p, ok := w.(*painter)
	if !ok {
		return
	}
	var all line
	for i, h := range hints {
		if i > 0 {
			all = append(all, span{"   ", plain})
		}
		all = append(all, span{h.Key, accent}, span{" " + h.Does, faint})
	}
	p.rows(margin, all.wrap(p.room(len(margin))))
}
