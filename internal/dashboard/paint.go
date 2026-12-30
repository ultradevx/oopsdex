package dashboard

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"regexp"
	"strings"

	"golang.org/x/term"
)

// Colors returns a writer that lays out what Oopsdex prints for the width of the window, and
// adds colors, if out is a terminal. With NO_COLOR, it leaves out only the colors. Everywhere
// else, for example in a pipe or a file, it is out itself, and Heading and Markdown leave the
// text as it is. Call done at the end.
func Colors(out io.Writer) (colored io.Writer, done func()) {
	screen, ok := out.(*os.File)
	if !ok || !term.IsTerminal(int(screen.Fd())) || os.Getenv("TERM") == "dumb" {
		return out, func() {}
	}
	restore, err := prepareOutput(screen)
	if err != nil {
		return out, func() {}
	}
	columns, _, err := term.GetSize(int(screen.Fd()))
	if err != nil || columns <= 0 {
		columns = 80
	}
	p := &painter{out: out, columns: columns, color: useColor()}
	return p, func() {
		p.flush()
		restore()
	}
}

// Heading prints the name of a part, like "Cause". In a terminal the color shows that it is
// one, and elsewhere the colon does.
func Heading(w io.Writer, name string) {
	p, ok := w.(*painter)
	if !ok {
		io.WriteString(w, "   "+name+":\n")
		return
	}
	codes := "1"
	switch {
	case !p.color:
	case name == "Cause":
		codes = "1;33"
	case name == "Risk":
		codes = "1;31"
	case name == "Fix":
		codes = "1;32"
	}
	p.write("   \x1b[" + codes + "m" + name + "\x1b[0m\n")
}

// Markdown prints a text of the handbook. In a terminal it is laid out for the width of the
// window. It returns false if w isn't one: then the text is still to be printed.
func Markdown(w io.Writer, text string) bool {
	p, ok := w.(*painter)
	if !ok {
		return false
	}
	lines := markdown(text, max(20, min(maxText, p.columns)-len(partMargin)-1), p.color)
	steps := 0
	for _, l := range lines {
		if len(l) > 0 && stepMark.MatchString(l[0].text) {
			steps++
		}
	}
	var b strings.Builder
	seen := 0
	for i, l := range lines {
		if len(l) == 0 {
			b.WriteString("\n")
			continue
		}
		if stepMark.MatchString(l[0].text) {
			// Space between the steps, if they aren't one line each.
			if seen++; seen > 1 && len(lines) > steps && len(lines[i-1]) > 0 {
				b.WriteString("\n")
			}
			l[0].style = strong
		}
		b.WriteString(partMargin + l.encode(p.color) + "\n")
	}
	p.write(b.String())
	return true
}

// Rule draws a line between two results. Without a terminal, the empty line before is enough.
func Rule(w io.Writer) {
	if p, ok := w.(*painter); ok {
		p.write(line{{strings.Repeat("─", max(10, min(maxStart, p.columns-1))), faint}}.encode(p.color) + "\n\n")
	}
}

// Command prints a command to copy.
func Command(w io.Writer, command string) {
	if p, ok := w.(*painter); ok {
		p.write("     " + line{{command, code}}.encode(p.color) + "\n")
		return
	}
	io.WriteString(w, "     "+command+"\n")
}

// Links prints one address in each line.
func Links(w io.Writer, links []string) {
	p, ok := w.(*painter)
	for _, l := range links {
		if ok {
			p.write(partMargin + line{{l, code}}.encode(p.color) + "\n")
		} else {
			io.WriteString(w, "     "+l+"\n")
		}
	}
}

// Quote prints a line of somebody's code or log exactly as it is. In a terminal, a long one
// continues below its start.
func Quote(w io.Writer, indent, text string) {
	if p, ok := w.(*painter); ok {
		for _, l := range (line{{text, plain}}).wrap(max(20, p.columns-len(indent)-1)) {
			p.write(indent + l.encode(p.color) + "\n")
		}
		return
	}
	io.WriteString(w, indent+text+"\n")
}

// Numbered prints a line of a log after its number, like Quote. The main one gets an arrow.
func Numbered(w io.Writer, number, width int, text string, isMain bool) {
	start, look := fmt.Sprintf("     %*d   ", width, number), plain
	if isMain {
		start, look = fmt.Sprintf("   > %*d   ", width, number), strong
	}
	p, ok := w.(*painter)
	if !ok {
		io.WriteString(w, start+text+"\n")
		return
	}
	for _, l := range (line{{text, look}}).wrap(max(20, p.columns-len(start)-1)) {
		p.write(start + l.encode(p.color) + "\n")
		start = strings.Repeat(" ", len(start))
	}
}

const partMargin = "   " // of the text below a heading

var stepMark = regexp.MustCompile(`^[0-9]+\. $`)

// painter colors one line after the other. It never changes the text.
type painter struct {
	out     io.Writer
	columns int
	color   bool   // false with NO_COLOR: then it only uses bold and faint text
	rest    []byte // a line that isn't complete yet
}

func (p *painter) Write(b []byte) (int, error) {
	p.rest = append(p.rest, b...)
	end := bytes.LastIndexByte(p.rest, '\n') + 1
	var out strings.Builder
	for _, l := range strings.SplitAfter(string(p.rest[:end]), "\n") {
		if text, ok := strings.CutSuffix(l, "\n"); ok {
			out.WriteString(p.paint(text) + "\n")
		}
	}
	p.rest = append(p.rest[:0], p.rest[end:]...)
	if _, err := io.WriteString(p.out, out.String()); err != nil {
		return 0, err
	}
	return len(b), nil
}

// write prints text that has its colors already.
func (p *painter) write(text string) {
	p.flush()
	io.WriteString(p.out, text)
}

func (p *painter) flush() {
	if len(p.rest) > 0 {
		io.WriteString(p.out, p.paint(string(p.rest)))
		p.rest = p.rest[:0]
	}
}

// looks are the kinds of lines that get a color. Each group in a pattern gets one style.
var looks = []struct {
	pattern *regexp.Regexp
	styles  []style
}{
	{regexp.MustCompile(`^(\s{0,3}(?:❌|⚠️|✅).*)$`), []style{strong}},            // the title of a result
	{regexp.MustCompile(`^(\s{0,3}[A-Z][A-Za-z, ]{1,40}:?)$`), []style{strong}}, // a heading
	{regexp.MustCompile(`^(–.*|(?:Found:|Read|Looked for) .*|\s*(?:… and |\(line ).*)$`), []style{faint}},
	{regexp.MustCompile(`^(✓)( .*)$`), []style{green, plain}},
	{regexp.MustCompile(`^(✗)( .*)$`), []style{red, plain}},
	{regexp.MustCompile(`^(!)( .*)$`), []style{yellow, plain}},
	{regexp.MustCompile(`^(\s+→ )(oopsdex .*)$`), []style{faint, code}},
	{regexp.MustCompile(`^(  )(oopsdex .*?|<command> .*?)(\s{2,}.*)?$`), []style{plain, code, plain}}, // in the help
	{regexp.MustCompile(`^(.*[a-z]: )(oopsdex:ignore|oopsdex .*)(.*)$`), []style{plain, code, plain}},
	{regexp.MustCompile(`^(\s+)([^\s:]+\.[^\s:]+:\d+|https?://\S+)$`), []style{plain, code}},
	{regexp.MustCompile(`^([\d,]+ (?:possible|known) .* in .*[:.]|\d+ (?:problem|warning)s?.*)$`), []style{strong}}, // the sum
	{regexp.MustCompile(`^((?:[a-z0-9-]+/)+[a-z0-9-]+)(\s{2,}.*)$`), []style{code, plain}},                          // in the list of entries
	{regexp.MustCompile(`^(\s+\d+)(  .*)$`), []style{strong, plain}},                                                // how often
	{regexp.MustCompile(`^(\s+)(critical|high)(  .*)$`), []style{plain, red, plain}},
	{regexp.MustCompile(`^(\s+)(medium)(  .*)$`), []style{plain, yellow, plain}},
}

func (p *painter) paint(text string) string {
	for _, look := range looks {
		m := look.pattern.FindStringSubmatch(text)
		if m == nil {
			continue
		}
		var out strings.Builder
		for i, part := range m[1:] {
			if codes := look.styles[i].codes(p.color); codes != "" && part != "" {
				part = "\x1b[" + codes + "m" + part + "\x1b[0m"
			}
			out.WriteString(part)
		}
		return out.String()
	}
	return text
}
