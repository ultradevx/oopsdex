package dashboard

import (
	"fmt"
	"io"
	"slices"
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

// Painted says whether a person reads w in a terminal. Another program gets plain text.
func Painted(w io.Writer) bool {
	_, ok := w.(*painter)
	return ok
}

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

// Part prints a part of a result: its name, and its text from the handbook. Without a name, it goes on with the part before.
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
	start := strings.Repeat(" ", partText)
	if name != "" {
		start = fmt.Sprintf("%-*s", partText, margin+name+":")
	}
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
		case "Cause", "Why":
			look = strongYellow
		case "Risk":
			look = strongRed
		case "Fix", "Do", "Next":
			look = strongGreen
		}
	}
	if p.columns < narrow || width(name) > partName-2 {
		if name != "" {
			p.rows(margin, []line{{{name, look}}})
		}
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

// OnTerminal says whether w is a terminal, where somebody reads. Everything else can be a program or a file.
func OnTerminal(w io.Writer) bool {
	_, ok := w.(*painter)
	return ok
}

// State is what the sign before a row says.
type State int

const (
	Yes State = iota
	No
	Look // somebody should look at it
	Unknown
	Skipped
)

func (s State) sign() span {
	return []span{{"✓", green}, {"✗", red}, {"!", yellow}, {"?", strong}, {"–", faint}}[s]
}

// Row says how one thing is.
type Row struct {
	State   State
	Name    string
	Text    string
	Notes   []string // more about it, in fainter color
	Command string   // what helps, or shows more
}

// Rows prints one row after the other, and all texts start at the same column:
//
//	✓ Firewall   on
//	! Updates    the last one is 40 days old
//	             → oopsdex guard --protection updates
func Rows(w io.Writer, rows []Row) {
	names := 0
	for _, r := range rows {
		names = max(names, width(clean(r.Name)))
	}
	p, ok := w.(*painter)
	if !ok {
		start := strings.Repeat(" ", names+4)
		for _, r := range rows {
			line := r.State.sign().text + " " + r.Name + strings.Repeat(" ", names-width(clean(r.Name))) + "  " + r.Text
			io.WriteString(w, strings.TrimRight(line, " ")+"\n")
			for _, n := range r.Notes {
				io.WriteString(w, start+n+"\n")
			}
			if r.Command != "" {
				io.WriteString(w, start+"→ "+r.Command+"\n")
			}
		}
		return
	}
	indent := 2 + names + 2
	if p.columns < indent+30 {
		indent = 2
	}
	notes := slices.ContainsFunc(rows, func(r Row) bool { return len(r.Notes) > 0 })
	for i, r := range rows {
		if notes && i > 0 { // long rows need some air between them
			p.rows("", []line{nil})
		}
		name, text := strong, plain
		if r.State == Skipped {
			name, text = faint, faint
		}
		start := line{r.State.sign(), {" ", plain}, {r.Name, name}}
		lines := (line{{r.Text, text}}).wrap(p.room(indent))
		if indent == 2 || width(clean(r.Name)) > names {
			p.rows("", (start).wrap(p.room(0)))
		} else {
			start = append(start, span{strings.Repeat(" ", names-width(clean(r.Name))+2), plain})
			p.rows("", []line{append(start, lines[0]...)})
			lines = lines[1:]
		}
		for _, n := range r.Notes {
			lines = append(lines, (line{{n, faint}}).wrap(p.room(indent))...)
		}
		if r.Command != "" {
			lines = append(lines, line{{"→ ", faint}, {r.Command, code}})
		}
		p.rows(strings.Repeat(" ", indent), lines)
	}
}

// Column is a row of two texts.
type Column struct{ Left, Right string }

// Columns prints something to type on the left, like the name of a command, and what it is on the right. left is how
// many columns the left side has. In a pipe, each row stays one line.
func Columns(w io.Writer, left int, rows []Column) {
	p, ok := w.(*painter)
	if !ok {
		for _, r := range rows {
			fmt.Fprintf(w, "%-*s %s\n", left, r.Left, strings.ReplaceAll(r.Right, "\n", " "))
		}
		return
	}
	indent := len(margin) + left + 2
	if p.columns < indent+30 { // then the right side is below the left one
		indent = 2 * len(margin)
	}
	for _, r := range rows {
		var lines []line
		for t := range strings.SplitSeq(r.Right, "\n") {
			if t != "" {
				lines = append(lines, (line{{t, plain}}).wrap(p.room(indent))...)
			}
		}
		start := line{{margin, plain}, {r.Left, code}}
		if free := indent - start.width(); free >= 2 && len(lines) > 0 {
			start = append(append(start, span{strings.Repeat(" ", free), plain}), lines[0]...)
			lines = lines[1:]
		}
		p.rows("", []line{start})
		p.rows(strings.Repeat(" ", indent), lines)
	}
}

// Fact is something about a result, like who made a file. Without a name, it goes on with the one before.
type Fact struct {
	Name string
	Text string
	Dot  Dot // the color of the name
}

// Facts prints facts below a title. An address stays whole, so that a terminal can open it.
func Facts(w io.Writer, facts []Fact) {
	names := 0
	for _, f := range facts {
		names = max(names, width(clean(f.Name)))
	}
	p, ok := w.(*painter)
	if !ok {
		for _, f := range facts {
			io.WriteString(w, strings.TrimRight(margin+f.Name+strings.Repeat(" ", names-width(clean(f.Name))+2)+f.Text, " ")+"\n")
		}
		return
	}
	indent := len(margin) + names + 2
	below := p.columns < indent+30
	if below {
		indent = 2 * len(margin)
	}
	for _, f := range facts {
		lines := (line{{f.Text, plain}}).wrap(p.room(indent))
		if strings.HasPrefix(f.Text, "https://") {
			lines = []line{{{f.Text, code}}}
		}
		if below {
			if f.Name != "" {
				p.rows(margin, []line{{{f.Name, f.Dot.style()}}})
			}
			p.rows(strings.Repeat(" ", indent), lines)
			continue
		}
		start := line{{margin, plain}, {f.Name, f.Dot.style()}, {strings.Repeat(" ", names-width(clean(f.Name))+2), plain}}
		p.rows("", []line{append(start, lines[0]...)})
		p.rows(strings.Repeat(" ", indent), lines[1:])
	}
}

// Copy is a part with commands to copy, or with addresses. Each one stays exactly as it is, in its own line. The text
// before them can have names of files in it, so it is no Markdown. Without a name, it goes on with the part before.
func Copy(w io.Writer, name, text string, commands ...string) {
	p, ok := w.(*painter)
	if !ok {
		var lines []string
		if text != "" {
			lines = strings.Split(text, "\n")
		}
		plainPart(w, name, append(lines, commands...))
		return
	}
	p.part(name, func(room int) []line {
		var lines []line
		if text != "" {
			for _, t := range strings.Split(text, "\n") {
				lines = append(lines, (line{{t, plain}}).wrap(room)...)
			}
		}
		for _, c := range commands {
			lines = append(lines, line{{c, code}})
		}
		return lines
	})
}

// Step is something that somebody can do next, and the command for it.
type Step struct{ Does, Command string }

// Next prints what somebody can do now.
func Next(w io.Writer, steps ...Step) {
	p, ok := w.(*painter)
	if !ok {
		var lines []string
		for _, s := range steps {
			lines = append(lines, s.Does+": "+s.Command)
		}
		plainPart(w, "Next", lines)
		return
	}
	p.part("Next", func(room int) []line {
		var lines []line
		for _, s := range steps {
			if whole := (line{{s.Does + ": ", plain}, {s.Command, code}}); whole.width() <= room {
				lines = append(lines, whole)
				continue
			}
			lines = append(append(lines, (line{{s.Does + ":", plain}}).wrap(room)...), line{{s.Command, code}}) // it stays in one line
		}
		return lines
	})
}

// Problem prints why a command stopped.
func Problem(w io.Writer, text string) {
	p, ok := w.(*painter)
	if !ok {
		io.WriteString(w, "Error: "+text+"\n")
		return
	}
	for i, t := range strings.Split(text, "\n") {
		sign := margin
		l, room := line{{t, plain}}, p.room(len(margin))
		example := ""
		// An example comes last, like in "…, like: oopsdex check --since main".
		if at := strings.LastIndex(t, ": oopsdex "); at >= 0 {
			if l, example = (line{{t[:at+1], plain}}), t[at+2:]; len("Error: ")+width(t) <= room {
				l, example = append(l, span{" ", plain}, span{example, code}), ""
			}
		}
		if i == 0 {
			l, sign = append(line{{"Error: ", strong}}, l...), "● "
		}
		lines := l.wrap(room)
		if example != "" { // it stays in one line, so that somebody can copy it
			lines = append(lines, line{{example, code}})
		}
		for _, part := range lines {
			p.rows("", []line{append(line{{sign, red}}, part...)})
			sign = margin
		}
	}
}
