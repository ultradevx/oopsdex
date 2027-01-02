// Package reveal makes the text readable that a script hides, like 'ie' + 'x', [char]105 or Base64.
//
// It never runs any part of a script. It only calculates texts that are in the script already, from top to
// bottom: it puts pieces together, and decodes them. What it doesn't know stays unknown. So it can't read
// everything, and a text that it gives is no proof of anything: pictures, fonts and certificates are hidden
// like this too. Package guard looks for its signs in the result.
//
// scan.go finds Base64 in every kind of script. For PowerShell, JavaScript and Python, tokens.go splits the
// code, walk.go goes through it, and calls.go knows what functions like atob do. shell.go and batch.go are for
// the shell and for Windows batch.
package reveal

import (
	"bytes"
	"context"
	"hash/maphash"
	"slices"
	"sort"
	"strings"
	"unicode/utf8"
)

// A small text can become a very big one, and a text can be hidden in another one a thousand times. So
// there are limits. They count what is read and made, and not the seconds: then a slow computer finds the same.
const (
	maxLayers = 12       // texts that are hidden in each other
	maxText   = 8 << 20  // one text
	maxAll    = 32 << 20 // all texts together
	maxDepth  = 1000     // brackets in each other, where one can count up to three times
	maxShell  = 100      // the same in the shell, where the code in $(...) can be read again
	maxScopes = 480      // functions in each other
	maxInside = 20       // functions of the script that call each other
	maxShown  = 4 << 10  // a text that is put back into its line
	textCosts = 256      // what one text counts at least, because each one needs some time
	minText   = 6        // a shorter text has no sign
)

// Text is a part of a script that somebody can read now.
type Text struct {
	Code   string
	Plain  string // what everybody could read already, in lines. A sign that is in there too was never hidden. See seam
	Of     string // the language, if it is a whole script of its own
	Line   int    // where it is hidden
	How    How
	Layers int // how many texts are around it that were hidden too
}

// Result is what a script hides.
type Result struct {
	Texts  []Text // by their line
	Cut    bool   // it stopped at a limit, so there can be more
	Closed int    // the first line that runs something hidden that nobody can read without starting it. 0 if there is none
}

// How says what hides a text. It can be more than one thing.
type How uint8

const (
	Base64  How = 1 << iota
	Hex         // the same idea as Base64, with only 16 signs
	Gzip        // also deflate, zlib and bzip2
	Key         // each letter was changed with a number that is in the script
	Letters     // [char]105, \x69 and the like
	Turned      // backwards
	Pieces      // 'ie' + 'x', c^url and the like
)

func (h How) String() string {
	var all []string
	for i, name := range []string{"in Base64", "in hexadecimal numbers", "packed", "changed with a key", "as numbers of letters", "backwards", "in pieces"} {
		if h&(1<<i) != 0 {
			all = append(all, name)
		}
	}
	if len(all) > 1 {
		return strings.Join(all[:len(all)-1], ", ") + " and " + all[len(all)-1]
	}
	return strings.Join(all, "")
}

// Script reads what a script hides. of is its language, like "PowerShell". For one that it doesn't know,
// it only finds Base64.
func Script(ctx context.Context, code []byte, of string) Result {
	r := &reader{ctx: ctx, seen: map[uint64]bool{}, given: map[uint64]bool{}, seed: maphash.MakeSeed()}
	r.add(job{code: code, of: of})
	for len(r.jobs) > 0 && !r.stopped() {
		j := r.jobs[0]
		r.jobs = r.jobs[1:]
		r.read(j)
	}
	slices.SortStableFunc(r.texts, func(a, b Text) int { return a.Line - b.Line })
	return Result{Texts: r.texts, Cut: r.cut, Closed: r.closed}
}

// job is a text in which something can be hidden: first the script, and then each text that was hidden in it.
type job struct {
	code   []byte
	of     string
	line   int // where the text is hidden in the script. 0 for the script itself
	how    How
	layers int
}

type reader struct {
	ctx    context.Context
	jobs   []job
	seen   map[uint64]bool // the texts that were a job already
	given  map[uint64]bool // the texts that are in the result already
	seed   maphash.Seed
	all    int // how much was read and made
	calls  int // how much of that is for functions of the script
	inside []*block
	useful bool // a function of the script made something readable
	texts  []Text
	cut    bool
	closed int
}

func (r *reader) stopped() bool { return r.all > maxAll || r.ctx.Err() != nil }

// spend says whether there is room for n more bytes.
func (r *reader) spend(n int) bool {
	if r.all += n; r.all > maxAll {
		r.cut = true
		return false
	}
	return true
}

func (r *reader) add(j job) {
	if j.layers > maxLayers {
		r.cut = true
		return
	}
	hash := maphash.Bytes(r.seed, j.code) ^ maphash.String(r.seed, j.of)
	if r.seen[hash] || j.layers > 0 && !r.spend(len(j.code)+textCosts) {
		return
	}
	r.seen[hash] = true
	r.jobs = append(r.jobs, j)
}

func (r *reader) read(j job) {
	p := &page{r: r, job: j}
	p.findEncoded()
	p.findPowerShell()
	switch j.of {
	case "PowerShell", "JavaScript", "Python":
		newWalker(p).file()
	case "Shell":
		(&shell{page: p}).file()
	case "Windows batch":
		p.batch()
	}
}

// page is one job, with what was calculated in its current statement.
type page struct {
	r *reader
	job
	folds []fold
	lines []int // where each line starts
	quiet int   // above 0, it only calculates a value and gives nothing
	runs  bool  // the current statement runs a text
}

// seam is between the parts of a text that everybody can read. Much normal code is in parts too, like a long
// message in several lines. So a sign only counts as hidden if it isn't there when the parts are next to each
// other. Only inside of a word, like in 'ie' + 'x', they stay apart. If the script runs the text, a cut at any other
// place counts too: eval('curl https://... ' + '| sh').
const seam = '\x1f'

// plainOf gives the parts of a text in lines, and if it isn't for something that runs, all of them together too.
func plainOf(parts []byte, runs bool) string {
	if bytes.IndexByte(parts, seam) < 0 {
		return string(parts)
	}
	apart := string(bytes.ReplaceAll(parts, []byte{seam}, []byte{'\n'}))
	if runs {
		return apart
	}
	return apart + "\n" + together(parts)
}

func together(parts []byte) string {
	var out strings.Builder
	last := byte(0)
	for part := range bytes.SplitSeq(parts, []byte{seam}) {
		if len(part) == 0 {
			continue
		}
		if inWord(last) && inWord(part[0]) {
			out.WriteByte(' ')
		}
		out.Write(part)
		last = part[len(part)-1]
	}
	return out.String()
}

// inWord says whether a word goes on with this sign, like in Invoke-Expression or .ssh.
func inWord(c byte) bool { return isLetter(c) || isDigit(c) || c == '-' || c == '.' }

// fold is a part of the code whose text is known now.
type fold struct {
	start, end int
	before     string // what comes before the text when it is put back, like "." for ['exec']
	value      value
}

// lineAt gives the line in the script for a place in the code.
func (p *page) lineAt(at int) int {
	if p.layers > 0 {
		return p.line
	}
	if p.lines == nil {
		p.lines = append(make([]int, 0, 1+len(p.code)/40), 0)
		for i := 0; ; {
			n := bytes.IndexByte(p.code[i:], '\n')
			if n < 0 {
				break
			}
			i += n + 1
			p.lines = append(p.lines, i)
		}
	}
	return sort.SearchInts(p.lines, at+1)
}

// fold remembers that the code between start and end has this text. It takes the place of the texts inside of it.
func (p *page) fold(start, end int, before string, v value) {
	n := len(p.folds)
	for n > 0 && p.folds[n-1].start >= start {
		n--
	}
	p.folds = append(p.folds[:n], fold{start, end, before, v})
}

// finish ends a statement: it gives each hidden text in it, and the statement with these texts put back.
func (p *page) finish(mark, start, end int) {
	folds := p.folds[mark:]
	p.folds = p.folds[:mark]
	if p.quiet > 0 {
		return
	}
	hidden := false
	for i := range folds {
		f := &folds[i]
		if p.runs && f.value.how == 0 {
			f.value.how = Pieces // like curl $u | sh, where nobody sees here what it loads
			hidden = true
			continue
		}
		if f.value.how != 0 {
			hidden = true
			p.look(&f.value)
		}
	}
	if !hidden {
		return
	}
	// In a very long statement, only what is around the texts.
	start, end = max(start, folds[0].start-maxShown), min(end, folds[len(folds)-1].end+maxShown)
	if end-start > maxText || !p.r.spend(end-start) {
		return
	}
	var now, plain, near strings.Builder
	var how How
	at := start
	for i := range folds {
		f := &folds[i]
		now.Write(p.code[at:f.start])
		plain.Write(p.code[at:f.start])
		near.Write(p.code[at:f.start])
		text := f.value.shown()
		now.WriteString(f.before)
		now.WriteString(text)
		if f.value.how == 0 {
			plain.WriteString(f.before)
			plain.WriteString(text)
			near.WriteString(text)
		} else {
			plain.Write(p.code[f.start:f.end])
			if parts := f.value.plain; len(parts) > 0 && len(parts) <= maxShown {
				near.WriteString(together(parts))
			} else {
				near.Write(p.code[f.start:f.end])
			}
		}
		how |= f.value.how
		at = f.end
	}
	now.Write(p.code[at:end])
	plain.Write(p.code[at:end])
	for i := range folds {
		if folds[i].value.how != 0 && len(folds[i].value.plain) > 0 {
			plain.WriteByte('\n')
			plain.WriteString(plainOf(folds[i].value.plain, p.runs))
		}
	}
	if !p.runs {
		if near.Write(p.code[at:end]); how == Pieces && near.String() == now.String() {
			return
		}
		plain.WriteByte('\n')
		plain.WriteString(near.String())
	}
	line := p.lineAt(start)
	p.give(Text{Code: now.String(), Plain: plain.String(), Line: line, How: p.how | how, Layers: p.layers})
	// Something can be hidden in there again, like in powershell -enc with a text in pieces. The language is
	// unknown, because the quotes of the texts are gone.
	p.r.add(job{code: []byte(now.String()), line: line, how: p.how | how, layers: p.layers + 1})
}

// look gives a hidden text, and looks what is hidden in it again.
func (p *page) look(v *value) {
	if p.quiet > 0 || v.kind != isText || len(v.text) < minText || !readable(v.text) {
		return
	}
	plain := plainOf(v.plain, false)
	if v.how == Pieces && bytes.IndexByte(v.plain, seam) >= 0 && strings.HasSuffix(plain, string(v.text)) {
		return // only cut between words
	}
	p.show(v.text, plain, p.lineAt(v.at), v.how)
}

func (p *page) show(text []byte, plain string, line int, how How) {
	how |= p.how
	languages := languagesOf(text, p.of)
	t := Text{Code: string(text), Plain: plain, Line: line, How: how, Layers: p.layers}
	if how&^(Pieces|Letters) != 0 {
		t.Of = languages[0]
	}
	p.give(t)
	for _, of := range languages {
		p.r.add(job{code: text, of: of, line: line, how: how, layers: p.layers + 1})
	}
}

// plainly reads a text that isn't hidden itself, but that something runs, like in sh -c "...".
func (p *page) plainly(v *value, of string) {
	if p.quiet == 0 && v.kind == isText && len(v.text) >= minText && len(v.text) <= maxText {
		p.r.add(job{code: v.text, of: of, line: p.lineAt(v.at), how: p.how | v.how, layers: p.layers + 1})
	}
}

// run gives a text in pieces that the script runs, before look does it, and reads it.
func (p *page) run(v *value, of string) {
	if p.runs = true; p.quiet == 0 && v.kind == isText && v.how != 0 && len(v.text) >= minText && readable(v.text) {
		p.give(Text{Code: string(v.text), Plain: plainOf(v.plain, true), Line: p.lineAt(v.at), How: p.how | v.how, Layers: p.layers})
	}
	p.plainly(v, of)
}

// shut remembers that something hidden runs here that nobody can read.
func (p *page) shut(at int) {
	if line := p.lineAt(at); p.quiet == 0 && (p.r.closed == 0 || line < p.r.closed) {
		p.r.closed = line
	}
}

func (p *page) give(t Text) {
	hash := maphash.String(p.r.seed, t.Code) + uint64(t.Line)
	if !p.r.given[hash] && p.r.spend(len(t.Code)+len(t.Plain)+textCosts) {
		p.r.given[hash] = true
		p.r.texts = append(p.r.texts, t)
	}
}

// signs of a language in a hidden text, in small letters.
var languageSigns = []struct {
	of    string
	words []string
}{
	{"PowerShell", []string{"$env:", "iex", "invoke-", "new-object", "[convert]", "[char]", "[char[]]", "-join", "powershell", "[system.", "[text.", "irm ", "iwr ", "start-process", "$_"}},
	{"Python", []string{"import ", "exec(", "__import__", "def ", "lambda", "b64decode", "print("}},
	{"JavaScript", []string{"require(", "function", "=>", "var ", "const ", "let ", "eval(", "fromcharcode", "atob("}},
	{"Shell", []string{"#!/bin/", "#!/usr/bin/env ", "| sh", "|sh", "| bash", "|bash", "base64 -", "curl ", "wget ", "$(", "chmod ", "/dev/tcp"}},
}

// languagesOf guesses in which languages a hidden text can be. The one of the text around it is always possible.
func languagesOf(text []byte, around string) []string {
	start := strings.ToLower(string(text[:min(len(text), 16<<10)]))
	all := []string{around}
	for _, l := range languageSigns {
		if l.of != around && len(all) < 3 && slices.ContainsFunc(l.words, func(w string) bool { return strings.Contains(start, w) }) {
			all = append(all, l.of)
		}
	}
	if around == "" && len(all) > 1 {
		return all[1:]
	}
	return all
}

// readable says whether somebody can read a text, so it isn't a picture or a program.
func readable(text []byte) bool {
	strange := 0
	for i := 0; i < len(text); {
		c := text[i]
		if c >= ' ' && c < 0x7f || c == '\n' || c == '\t' || c == '\r' {
			i++
			continue
		}
		r, size := rune(c), 1
		if c >= utf8.RuneSelf {
			r, size = utf8.DecodeRune(text[i:])
		}
		if strange++; r == utf8.RuneError && size == 1 || strange > 8+len(text)/8 {
			// The end of a text can be cut in the middle of a letter.
			return r == utf8.RuneError && len(text)-i < utf8.UTFMax && !utf8.FullRune(text[i:]) && i > 0
		}
		i += size
	}
	return true
}

// Command reads what one command hides, like the one of a program that starts by itself.
func Command(command string) Result {
	of := "Shell"
	if strings.ContainsAny(command, "^%") || strings.Contains(command, `:\`) {
		of = "Windows batch"
	}
	return Script(context.Background(), []byte(command), of)
}
