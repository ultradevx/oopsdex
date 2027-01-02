// Package check looks for possible security problems in a project's code.
package check

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"sync"
	"sync/atomic"

	"github.com/ultradevx/oopsdex/internal/handbook"
	"github.com/ultradevx/oopsdex/internal/logs"
	"github.com/ultradevx/oopsdex/internal/project"
	"github.com/ultradevx/oopsdex/internal/redact"
	"github.com/ultradevx/oopsdex/internal/yaml"
)

// Languages names what the checks can read, like "Go, JavaScript and PHP". It goes by their
// folders, so a check for a new language is enough to add it.
func Languages(checks []handbook.Check) string {
	var names []string
	add := func(name string) {
		if !slices.Contains(names, name) {
			names = append(names, name)
		}
	}
	for i := range checks {
		if checks[i].IsSecret() {
			continue // they are for every language
		}
		add(handbook.FolderName(strings.Split(checks[i].ID, "/")[1])) // after "security/"
		if checks[i].Reads("app.ts") {
			add("TypeScript") // it has no folder, because the checks for JavaScript read it too
		}
	}
	if len(names) < 2 {
		return strings.Join(names, "")
	}
	last := len(names) - 1
	return strings.Join(names[:last], ", ") + " and " + names[last]
}

// Finding is one possible problem, with every place where it was found.
type Finding struct {
	Check  *handbook.Check
	Places []Place
}

// Place is a line of code.
type Place struct {
	File string // relative to the project, with "/"
	Line int
	Text string   // shortened, and without passwords and keys
	From int      // the line where the value comes from a visitor, if it is another one, or 0
	Fix  *LineFix // nil if Oopsdex can't fix it by itself
	Near Near     // what somebody needs to find the line, for the terminal

	// Only from History: the commit that brought it in, and its day, like 2025-03-04. With OrOlder, it
	// can also be one before that, which is missing here.
	Commit, Date string
	OrOlder      bool
}

// Near is how a line looks in its file: the lines around it, and which part of it a check found.
type Near struct {
	Before, After string // the lines around it, shortened and without secrets, or "" if they say nothing
	Indent        string // the spaces before the line itself, because Text has none
	Start, End    int    // the part of Text that a check found, in bytes. Both are 0 if that isn't certain
}

// LineFix is a certain fix for a line: the whole line before and after it, and what it does,
// like "Check the certificate again".
type LineFix struct{ Old, New, Title string }

// Report is the result of checking a project.
type Report struct {
	project.Code           // Files has only the code, not the Others
	Others       int       // files that were only read to look for passwords and keys
	Staged       int       // files in the next commit, also those that weren't read. Only from Staged
	Findings     []Finding // in the order of the handbook
	Unclear      []Unclear // YAML files whose settings couldn't be checked
	Broken       []Broken  // plugins with an error

	// Only from History
	Commits  int
	Versions int  // of all files together. Others are the files
	Shallow  bool // older commits are missing, so they weren't checked

	// The program for the terminal doesn't show these.
	Left    []LeftOut // what isn't read on purpose
	Private []string  // files with a password that Git ignores, so nobody else gets them
	Stopped bool
	Rest    int // files that were still waiting when somebody stopped it
}

// LeftOut is what isn't read for one reason.
type LeftOut struct {
	Why   project.Why
	Count int
	Names []string // the first ones, relative to the project
}

// More reasons than the ones of package project.
const (
	WhyNotText  project.Why = "not text"  // it has the name of a file with code, but it is something else
	WhyBigOther project.Why = "big other" // larger than project.MaxFile, and no code
)

const mostLeftOut = 20 // names for each reason

// leaveOut adds a file or folder that isn't read. A photo is no gap, but a large file with code is one.
func (r *Report) leaveOut(name string, why project.Why, checks []handbook.Check) {
	if why == project.WhyBig || why == WhyNotText {
		if !slices.ContainsFunc(checks, func(c handbook.Check) bool { return !c.IsSecret() && c.Reads(name) }) {
			why = map[project.Why]project.Why{project.WhyBig: WhyBigOther, WhyNotText: project.WhyOther}[why]
		}
	}
	at := slices.IndexFunc(r.Left, func(o LeftOut) bool { return o.Why == why })
	if at < 0 {
		at = len(r.Left)
		r.Left = append(r.Left, LeftOut{Why: why})
	}
	o := &r.Left[at]
	if o.Count++; len(o.Names) < mostLeftOut {
		o.Names = append(o.Names, name)
	}
}

// Unclear is a YAML file that Oopsdex can't read.
type Unclear struct {
	File   string // relative to the project, with "/"
	Reason string // like "line 3: it is a template with {{, and not YAML yet"
}

// Project checks all code in a folder.
func Project(root string, checks []handbook.Check) (Report, error) {
	return ProjectExcept(root, nil, checks)
}

// ProjectExcept is like Project, but leaves out what is excluded.
func ProjectExcept(root string, exclude project.Exclude, checks []handbook.Check) (Report, error) {
	return ProjectCached(root, exclude, checks, "")
}

// ProjectCached is like ProjectExcept, but keeps what it finds in each file in the folder
// cacheDir. A file with the same name and content isn't checked again. "" is no cache.
func ProjectCached(root string, exclude project.Exclude, checks []handbook.Check, cacheDir string) (Report, error) {
	return checkProject(context.Background(), root, exclude, checks, cacheDir, func(Progress) {})
}

// Files is like ProjectCached, but only for these files and folders in root. A file that somebody names is always
// read, also a test. names are relative to root, with "/".
func Files(root string, names []string, exclude project.Exclude, checks []handbook.Check, cacheDir string) (Report, error) {
	return checkThese(context.Background(), root, names, exclude, checks, cacheDir, func(Progress) {})
}

// Progress says how far a check is.
type Progress struct {
	Done, Total int
	File        string // the last one that it began with
}

// ProjectWatched is like Project, for somebody who waits for it. If ctx ends, the report has what was
// found until then. progress can be called at the same time by several files.
func ProjectWatched(ctx context.Context, root string, checks []handbook.Check, progress func(Progress)) (Report, error) {
	return checkProject(ctx, root, nil, checks, "", progress)
}

func checkProject(ctx context.Context, root string, exclude project.Exclude, checks []handbook.Check, cacheDir string, progress func(Progress)) (Report, error) {
	return checkThese(ctx, root, nil, exclude, checks, cacheDir, progress)
}

// checkThese checks everything in root, or only some files and folders in it.
func checkThese(ctx context.Context, root string, only []string, exclude project.Exclude, checks []handbook.Check, cacheDir string, progress func(Progress)) (Report, error) {
	var report Report
	names, unread, err := project.ListOnly(ctx, root, only, exclude, func(name string) bool {
		return slices.ContainsFunc(checks, func(c handbook.Check) bool { return c.Reads(name) })
	}, func(name string, why project.Why) { report.leaveOut(name, why, checks) })
	if ctx.Err() != nil {
		return Report{Stopped: true}, nil // nobody knows how many files there are
	}
	if err != nil {
		return Report{}, err
	}
	cache := openCache(cacheDir, root, checks)

	// Each worker takes the next file. The results keep the order of the files.
	results := make([]fileResult, len(names))
	var next, done atomic.Int64
	var workers sync.WaitGroup
	for range min(runtime.GOMAXPROCS(0), len(names)) {
		workers.Add(1)
		go func() {
			defer workers.Done()
			for {
				i := int(next.Add(1)) - 1
				if i >= len(names) || ctx.Err() != nil {
					return
				}
				progress(Progress{Done: int(done.Load()), Total: len(names), File: names[i]})
				results[i] = checkFile(root, names[i], checks, cache)
				results[i].done = true
				done.Add(1)
			}
		}()
	}
	workers.Wait()
	ignored := project.NewIgnored(root)
	var mine []string // files with a password that .gitignore leaves out
	for i, r := range results {
		if slices.ContainsFunc(r.Hits, func(h hit) bool { return checks[h.Check].IsSecret() }) && ignored.Has(names[i]) {
			mine = append(mine, names[i])
		}
	}
	shared := project.Tracked(root, mine) // that line does nothing if the file is in Git already
	private := func(i int, h hit) bool {
		return checks[h.Check].IsSecret() && !shared[names[i]] && ignored.Has(names[i])
	}
	cache.save(results, private)

	report.Rest = len(names) - int(done.Load())
	report.Stopped = report.Rest > 0
	report.Unread = unread
	places := make([][]Place, len(checks))
	for i, r := range results {
		name := names[i]
		if r.unread {
			report.Unread = append(report.Unread, name)
		}
		if r.notText {
			report.leaveOut(name, WhyNotText, checks)
		}
		if r.HasLines {
			if r.IsCode {
				report.Files++
			} else {
				report.Others++
			}
		}
		if r.Unclear != "" {
			report.Unclear = append(report.Unclear, Unclear{name, r.Unclear})
		}
		for _, h := range r.Hits {
			if private(i, h) {
				if n := len(report.Private); n == 0 || report.Private[n-1] != name {
					report.Private = append(report.Private, name)
				}
				continue
			}
			places[h.Check] = append(places[h.Check], Place{File: name, Line: h.Line, Text: h.Text, From: h.From, Fix: h.fix, Near: h.Near})
		}
	}
	for i := range checks {
		if len(places[i]) > 0 {
			report.Findings = append(report.Findings, Finding{Check: &checks[i], Places: places[i]})
		}
	}
	return report, nil
}

// checkFile reads one file and checks its lines, or takes the result from the cache.
func checkFile(root, name string, checks []handbook.Check, cache *resultCache) fileResult {
	content, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(name)))
	if err != nil {
		return fileResult{unread: true}
	}
	key, known, ok := cache.get(name, content)
	if ok {
		return known
	}
	var use []int // the checks that are about this file
	for i := range checks {
		if checks[i].Reads(name) {
			use = append(use, i)
		}
	}
	r := fileResult{key: key}
	var s whole
	text, err := project.Lines(name, content, func(line project.Line) {
		if !r.HasLines {
			r.HasLines = true
			s = readWhole(line.Whole, use, checks)
			s.near = true
			r.IsCode, r.Unclear = s.isCode, s.unclear
		}
		r.Hits = append(r.Hits, checkLine(line, use, checks, &s)...)
	})
	r.unread, r.notText = err != nil, !text
	return r
}

// whole is what some checks find in a whole file: the ones for YAML, and the ones that follow a
// value. The others only need a line.
type whole struct {
	lines   map[int][]hit // by the number of the line. Their Text is empty
	fine    map[int][]int // the number of a check → the lines about which its patterns are wrong
	isCode  bool          // whether a check reads the file for more than passwords and keys
	unclear string        // why the file can't be read

	near bool     // somebody needs the lines around a problem
	safe []string // the lines without secrets, until the last problem
	rest []string // the lines after them, as they are
	hide *redact.Redactor
}

// lineOf returns a function that gives the line with a number.
func lineOf(text []byte) func(number int) []byte {
	lines := bytes.Split(text, []byte("\n"))
	return func(number int) []byte { return lines[number-1] }
}

// follow runs check number i, which follows values.
func (w *whole) follow(i int, c *handbook.Check, text []byte) {
	found, fine := c.FollowIn(text, lineOf(text))
	for _, f := range found {
		h := hit{Check: i, Line: f.Line, From: f.From}
		if h.From == h.Line {
			h.From = 0
		}
		w.add(h)
	}
	if w.fine == nil {
		w.fine = map[int][]int{}
	}
	w.fine[i] = fine
}

// isFine reports whether the patterns of check number i are wrong about a line. A file without a
// call that the check knows is only read now, when a pattern has found something in it.
func (w *whole) isFine(i int, c *handbook.Check, line project.Line) bool {
	if c.Follow == nil {
		return false
	}
	if _, ok := w.fine[i]; !ok {
		w.follow(i, c, line.Whole)
	}
	return slices.Contains(w.fine[i], line.Number)
}

func (w *whole) add(h hit) {
	if w.lines == nil {
		w.lines = map[int][]hit{}
	}
	w.lines[h.Line] = append(w.lines[h.Line], h)
}

func readWhole(text []byte, use []int, checks []handbook.Check) whole {
	s := whole{}
	var ours []int
	for _, i := range use {
		switch c := &checks[i]; {
		case c.YAML == nil:
			s.isCode = s.isCode || !c.IsSecret()
			if c.Follow != nil && c.MayFollowIn(text) {
				s.follow(i, c, text)
			}
		case c.MayFindIn(text):
			s.isCode = true
			ours = append(ours, i)
		}
	}
	if ours == nil {
		return s
	}
	documents, err := yaml.Parse(text)
	if err != nil {
		s.unclear = err.Error()
		return s
	}
	line := lineOf(text)
	for _, i := range ours {
		for _, number := range checks[i].FindsIn(documents, line) {
			s.add(hit{Check: i, Line: number})
		}
	}
	return s
}

// checkLine gives what the checks in use find in a line. s is from the file of the line.
func checkLine(line project.Line, use []int, checks []handbook.Check, s *whole) []hit {
	var hits []hit
	if !line.Comment {
		for _, h := range s.lines[line.Number] {
			h.Text = logs.Excerpt([]byte(hideSecrets(string(bytes.TrimSpace(line.Text)), checks)))
			h.Near = s.around(line, checks)
			hits = append(hits, h)
		}
		delete(s.lines, line.Number) // a very long line comes in parts
	}
	for _, i := range use {
		secret := checks[i].IsSecret()
		code := line.Code
		if secret {
			code = line.Text // a password in a comment is still in the file
		}
		if line.Comment && !secret || !checks[i].Finds(code) || s.isFine(i, &checks[i], line) {
			continue
		}
		h := hit{Check: i, Line: line.Number, Text: logs.Excerpt([]byte(hideSecrets(string(bytes.TrimSpace(line.Text)), checks)))}
		if fixed, title, ok := fixLine(string(line.Text), i, use, checks); ok {
			h.fix = &LineFix{Old: string(line.Text), New: fixed, Title: title}
		}
		h.Near = s.around(line, checks)
		if s.near && !secret {
			h.Near.Start, h.Near.End = found(line, h.Text, &checks[i])
		}
		hits = append(hits, h)
	}
	return hits
}

// Staged checks only the files in a folder that are staged for the next commit, as they are
// staged. A file that Git ignores can only be staged by force. Then other people will get it,
// so a password in it counts too.
func Staged(root string, exclude project.Exclude, checks []handbook.Check) (Report, error) {
	files, err := project.StagedFiles(root)
	if err != nil {
		return Report{}, err
	}
	report, err := run(checks, func(string) bool { return false }, func(reads func(string) bool, line func(project.Line)) (project.Code, error) {
		return files.ReadCode(exclude, reads, line)
	})
	report.Staged = len(files.List)
	return report, err
}

// run checks what read gives it. ignored are files that stay on this computer.
func run(checks []handbook.Check, ignored func(name string) bool,
	read func(reads func(name string) bool, line func(project.Line)) (project.Code, error)) (Report, error) {
	places := make([][]Place, len(checks))
	var use []int // the checks that are about the current file
	var s whole
	reads := func(name string) bool {
		use = use[:0]
		for i := range checks {
			if checks[i].Reads(name) {
				use = append(use, i)
			}
		}
		return len(use) > 0
	}
	var report Report
	last := ""
	code, err := read(reads, func(line project.Line) {
		if line.File != last {
			last = line.File
			s = readWhole(line.Whole, use, checks)
			s.near = true
			if s.unclear != "" {
				report.Unclear = append(report.Unclear, Unclear{line.File, s.unclear})
			}
			if s.isCode {
				report.Files++
			} else {
				report.Others++
			}
		}
		for _, h := range checkLine(line, use, checks, &s) {
			if checks[h.Check].IsSecret() && ignored(line.File) {
				continue
			}
			places[h.Check] = append(places[h.Check], Place{File: line.File, Line: h.Line, Text: h.Text, From: h.From, Fix: h.fix, Near: h.Near})
		}
	})
	if err != nil {
		return Report{}, err
	}

	report.Unread = code.Unread
	for i := range checks {
		if len(places[i]) > 0 {
			report.Findings = append(report.Findings, Finding{Check: &checks[i], Places: places[i]})
		}
	}
	return report, nil
}

// fixLine fixes what checks[i] finds in a line, if that is certain. use are the checks that
// read the file. A line with a password or key is never fixed, because the fix would show it.
// Nor is a line in which another check would find a new problem after the fix.
func fixLine(line string, i int, use []int, checks []handbook.Check) (fixed, title string, ok bool) {
	fixed, title, ok = checks[i].FixLine(line)
	if !ok {
		return "", "", false
	}
	for _, j := range use {
		if checks[j].IsSecret() && checks[j].Finds([]byte(line)) ||
			checks[j].Finds([]byte(fixed)) && !checks[j].Finds([]byte(line)) {
			return "", "", false
		}
	}
	return fixed, title, true
}

// named is a text in quotes that belongs to a name like "secretAccessKey". It leaves out a
// text with [ ], because the handbook has already hidden what is in there.
var named = regexp.MustCompile(`(?i)((?:secret|passw|token|key)\w*["']?\]?\s*(?:=>|:=|[:=])\s*["'])[^"'\[\]]{4,}(["'])`)

// hideSecrets makes a line safe to show, whichever check has found it.
func hideSecrets(line string, checks []handbook.Check) string {
	safe := line
	for i := range checks {
		if checks[i].IsSecret() && checks[i].Finds([]byte(line)) {
			safe = checks[i].Hide(safe)
		}
	}
	if safe == line {
		return line
	}
	// A second secret is often on the same line, like the ID and the key of AWS.
	return named.ReplaceAllString(safe, "${1}"+handbook.Hidden+"${2}")
}
