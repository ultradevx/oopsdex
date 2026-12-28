package dashboard

import (
	"bytes"
	"io"
	"os"
	"regexp"
	"strings"

	"golang.org/x/term"
)

// Colors returns a writer that adds colors to what Oopsdex prints, if out is a terminal
// that shows them. It only adds colors: the text stays the same. Call done at the end.
func Colors(out io.Writer) (colored io.Writer, done func()) {
	screen, ok := out.(*os.File)
	if !ok || !term.IsTerminal(int(screen.Fd())) || os.Getenv("TERM") == "dumb" || !useColor() {
		return out, func() {}
	}
	restore, err := prepareOutput(screen)
	if err != nil {
		return out, func() {}
	}
	p := &painter{out: out}
	return p, func() {
		p.flush()
		restore()
	}
}

// painter colors one line after the other.
type painter struct {
	out     io.Writer
	rest    []byte // a line that isn't complete yet
	quoting bool   // a `piece of code` continues on the next line
}

func (p *painter) Write(b []byte) (int, error) {
	p.rest = append(p.rest, b...)
	end := bytes.LastIndexByte(p.rest, '\n') + 1
	if end == 0 {
		return len(b), nil
	}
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

func (p *painter) flush() {
	io.WriteString(p.out, p.paint(string(p.rest)))
	p.rest = nil
}

var (
	titleLine   = regexp.MustCompile(`^\s{0,3}(❌|⚠️|✅)`)
	labelLine   = regexp.MustCompile(`^\s{0,5}[A-Z][A-Za-z ]{1,40}:$`)
	statusLine  = regexp.MustCompile(`^([✓✗!–]) (\S.*)$`)
	commandLine = regexp.MustCompile(`^(\s+→ )(oopsdex .*)$`)
	usageLine   = regexp.MustCompile(`^(  )(oopsdex .*?)(\s{2,}.*)?$`)
	placeLine   = regexp.MustCompile(`^(\s+)([^\s:]+\.[^\s:]+:\d+|https?://\S+)$`)
	moreLine    = regexp.MustCompile(`^\s+(… and |\(line)`)
	numbered    = regexp.MustCompile(`^\s+(\d+\.|-) `)
)

var statusStyles = map[string]style{"✓": green, "✗": red, "!": yellow}

func (p *painter) paint(l string) string {
	if strings.TrimSpace(l) == "" || numbered.MatchString(l) {
		p.quoting = false
	}
	paint := func(st style, text string) string {
		if text == "" {
			return ""
		}
		return "\x1b[" + st.codes(true) + "m" + text + "\x1b[0m"
	}
	switch {
	case titleLine.MatchString(l), labelLine.MatchString(l):
		p.quoting = false
		return paint(strong, l)
	case moreLine.MatchString(l):
		return paint(faint, l)
	}
	if m := statusLine.FindStringSubmatch(l); m != nil {
		if m[1] == "–" {
			return paint(faint, l)
		}
		return paint(statusStyles[m[1]], m[1]) + " " + m[2]
	}
	if m := commandLine.FindStringSubmatch(l); m != nil {
		return paint(faint, m[1]) + paint(code, m[2])
	}
	if m := usageLine.FindStringSubmatch(l); m != nil {
		return m[1] + paint(code, m[2]) + m[3]
	}
	if m := placeLine.FindStringSubmatch(l); m != nil {
		return m[1] + paint(code, m[2])
	}
	return p.quotes(l, paint)
}

// quotes colors the `pieces of code` in a line.
func (p *painter) quotes(l string, paint func(style, string) string) string {
	var out strings.Builder
	for l != "" {
		i := strings.IndexByte(l, '`')
		if p.quoting {
			if i < 0 {
				p.quoting = out.Len() > 0 // only one line, so a single ` can't color the rest
				out.WriteString(paint(code, l))
				return out.String()
			}
			out.WriteString(paint(code, l[:i+1]))
			l, p.quoting = l[i+1:], false
			continue
		}
		if i < 0 {
			out.WriteString(l)
			break
		}
		out.WriteString(l[:i])
		if end := strings.IndexByte(l[i+1:], '`'); end >= 0 {
			out.WriteString(paint(code, l[i:i+end+2]))
			l = l[i+end+2:]
			continue
		}
		p.quoting = true
		out.WriteString(paint(code, l[i:]))
		break
	}
	return out.String()
}
