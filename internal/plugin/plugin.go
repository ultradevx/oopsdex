// Package plugin runs security checks that somebody wrote as a program, in Go, Rust or another
// language. A plugin is a .wasm file with one check. It runs in a sandbox (see the package wasm):
// it gets the text of a file, gives back the numbers of the lines with the problem, and can't do
// anything else.
//
// A plugin exports its memory with the name "memory", and three functions:
//
//	about() → text            what it looks for, as JSON (see about)
//	alloc(size) → address     a place in its memory for the input
//	check(address, a, b) → text  the lines with a problem, as JSON, like [3, 17]. The input has the
//	                             name of the file with a bytes, and then its text with b bytes
//
// Numbers and addresses are of the type i32. A text is one number of the type i64: its address in
// the upper 32 bits, and its size in the lower ones.
package plugin

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"unicode"

	"github.com/ultradevx/oopsdex/internal/handbook"
	"github.com/ultradevx/oopsdex/internal/wasm"
)

// These are the limits of a plugin. They count steps and not seconds, so a plugin does the same on
// each computer. Most computers need about two seconds for a billion.
const (
	maxMemory = 64 << 20
	maxSteps  = 1_000_000_000  // for one file
	maxTotal  = 20_000_000_000 // for all files together
	maxText   = 1 << 20        // that it gives back
)

// Plugin is a security check in a .wasm file.
type Plugin struct {
	File  string         // as somebody typed it
	Check handbook.Check // its ID is "plugin/" and the name of the file

	program *wasm.Instance
	system  *system
	steps   int // of all calls
	failed  error
}

// about is what the function "about" of a plugin says about its check.
type about struct {
	Title string   `json:"title"` // what is wrong, like "An error is caught and thrown away"
	Files []string `json:"files"` // the names of the files that it reads, like "*.js"
	Risk  string   `json:"risk"`
	Fix   string   `json:"fix"`
	Links []string `json:"links"`
}

// Open starts a plugin and asks it what it looks for.
func Open(file string) (*Plugin, error) {
	info, err := os.Stat(file)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, errors.New("this isn't a file")
	}
	if info.Size() > wasm.MaxModule {
		return nil, wasm.ErrLarge
	}
	data, err := os.ReadFile(file)
	if err != nil {
		return nil, err
	}
	return load(file, data)
}

func load(file string, data []byte) (*Plugin, error) {
	module, err := wasm.Read(data)
	if err != nil {
		return nil, err
	}
	for name, want := range map[string][2]int{"about": {0, 1}, "alloc": {1, 1}, "check": {3, 1}} {
		if !module.Has(name, want[0], want[1]) {
			return nil, fmt.Errorf("it isn't a plugin for Oopsdex: it must export the function %q with %d parameters and one result", name, want[0])
		}
	}
	if !module.HasMemory("memory") {
		return nil, errors.New(`it isn't a plugin for Oopsdex: it must export its memory with the name "memory"`)
	}
	p := &Plugin{File: file, system: &system{}}
	if p.program, err = module.Start(wasm.Limits{Memory: maxMemory, Steps: maxSteps, Import: p.system.imports}); err != nil {
		return nil, err
	}
	if module.Has("_initialize", 0, 0) { // Go and others prepare themselves in it
		if _, err := p.call("_initialize"); err != nil {
			return nil, err
		}
	}
	text, err := p.text("about")
	if err != nil {
		return nil, err
	}
	var a about
	if err := json.Unmarshal(text, &a); err != nil {
		return nil, fmt.Errorf(`its function "about" gives wrong JSON: %w`, err)
	}
	p.Check, err = a.check(file)
	return p, err
}

var notInID = regexp.MustCompile(`[^a-z0-9]+`)

func (a about) check(file string) (handbook.Check, error) {
	name := strings.ToLower(strings.TrimSuffix(filepath.Base(file), filepath.Ext(file)))
	c := handbook.Check{ID: "plugin/" + strings.Trim(notInID.ReplaceAllString(name, "-"), "-"), Files: a.Files}
	for _, t := range []struct {
		name, from string
		to         *string
		most       int
	}{{"title", a.Title, &c.Title, 90}, {"risk", a.Risk, &c.Risk, 4000}, {"fix", a.Fix, &c.Fix, 4000}} {
		*t.to = strings.TrimSpace(clean(t.from, t.name != "title"))
		if *t.to == "" {
			return c, fmt.Errorf(`its function "about" gives no %q`, t.name)
		}
		*t.to = wrap(*t.to)
		if n := len([]rune(*t.to)); n > t.most {
			return c, fmt.Errorf(`the %q from its function "about" has %d letters, and %d are the most`, t.name, n, t.most)
		}
	}
	if len(a.Files) == 0 {
		return c, errors.New(`its function "about" gives no "files", like ["*.js"]`)
	}
	for _, f := range a.Files {
		if _, err := path.Match(f, ""); err != nil || f == "" {
			return c, fmt.Errorf(`"files" has the pattern %q, which is wrong. A right one is "*.js" or "config/app.php"`, clean(f, false))
		}
	}
	for _, link := range a.Links {
		if !strings.HasPrefix(link, "https://") || strings.ContainsFunc(link, func(r rune) bool { return r <= ' ' || r > '~' }) {
			return c, fmt.Errorf(`"links" has %q, but a link must start with https://`, clean(link, false))
		}
		c.Links = append(c.Links, link)
	}
	return c, nil
}

// wrap breaks long lines, like the texts in the handbook.
func wrap(text string) string {
	const width = 90
	var out []string
	for _, line := range strings.Split(text, "\n") {
		for len(line) > width {
			at := strings.LastIndexByte(line[:width+1], ' ')
			if at <= 0 {
				break
			}
			out = append(out, line[:at])
			line = line[at+1:]
		}
		out = append(out, line)
	}
	return strings.Join(out, "\n")
}

// clean takes everything out of a text that could change what a terminal shows.
func clean(text string, lines bool) string {
	return strings.Map(func(r rune) rune {
		if r == '\n' && lines {
			return r
		}
		if unicode.IsControl(r) || unicode.Is(unicode.Bidi_Control, r) || r == unicode.ReplacementChar {
			return -1
		}
		return r
	}, text)
}

// Lines gives the numbers of the lines of a file in which the plugin found its problem. After an
// error, the plugin doesn't run again, and every call gives the same error.
func (p *Plugin) Lines(name string, text []byte) ([]int, error) {
	if p.failed == nil {
		var lines []int
		if lines, p.failed = p.lines(name, text); p.failed == nil {
			return lines, nil
		}
		p.failed = fmt.Errorf("%w. That was in %s", p.failed, name)
	}
	return nil, p.failed
}

func (p *Plugin) lines(name string, text []byte) ([]int, error) {
	at, err := p.call("alloc", uint64(len(name)+len(text)))
	if err != nil {
		return nil, err
	}
	place, ok := p.program.Read(uint32(at), uint32(len(name)+len(text)))
	if !ok {
		return nil, errors.New(`its function "alloc" gives an address outside of its memory`)
	}
	copy(place[copy(place, name):], text)
	out, err := p.text("check", at, uint64(len(name)), uint64(len(text)))
	if err != nil {
		return nil, err
	}
	var lines []int
	if err := json.Unmarshal(out, &lines); err != nil {
		return nil, fmt.Errorf(`its function "check" must give the numbers of lines, like [3, 17], but gave %q`, short(clean(string(out), false)))
	}
	slices.Sort(lines)
	lines = slices.Compact(lines)
	last := strings.Count(string(text), "\n")
	if len(text) > 0 && text[len(text)-1] != '\n' {
		last++
	}
	for _, n := range lines {
		if n < 1 || n > last {
			return nil, fmt.Errorf("it found a problem in line %d, but the file has %d lines", n, last)
		}
	}
	return lines, nil
}

// text calls a function that gives back a text.
func (p *Plugin) text(name string, params ...uint64) ([]byte, error) {
	v, err := p.call(name, params...)
	if err != nil {
		return nil, err
	}
	at, size := uint32(v>>32), uint32(v)
	if size > maxText {
		return nil, fmt.Errorf("its function %q gives a text with more than 1 MB", name)
	}
	b, ok := p.program.Read(at, size)
	if !ok {
		return nil, fmt.Errorf("its function %q gives a text outside of its memory", name)
	}
	return b, nil
}

func (p *Plugin) call(name string, params ...uint64) (uint64, error) {
	p.system.printed = nil
	v, err := p.program.Call(name, params...)
	if p.steps += p.program.Used(); err == nil && p.steps > maxTotal {
		err = errors.New("it needs too long for all files together. Give it fewer files, with --exclude or \"files\" in the plugin")
	}
	if said := p.system.first(); err != nil && said != "" {
		err = fmt.Errorf("%w. It said: %s", err, said)
	}
	return v, err
}

func short(text string) string {
	if r := []rune(text); len(r) > 200 {
		return string(r[:200]) + "…"
	}
	return text
}
