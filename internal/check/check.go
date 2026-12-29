// Package check looks for possible security problems in a project's code.
package check

import (
	"bytes"
	"regexp"
	"slices"
	"strings"

	"github.com/ultradevx/oopsdex/internal/handbook"
	"github.com/ultradevx/oopsdex/internal/logs"
	"github.com/ultradevx/oopsdex/internal/project"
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
	Fix  *LineFix // nil if Oopsdex can't fix it by itself
}

// LineFix is a certain fix for a line: the whole line before and after it.
type LineFix struct{ Old, New string }

// Report is the result of checking a project.
type Report struct {
	project.Code           // Files has only the code, not the Others
	Others       int       // files that were only read to look for passwords and keys
	Staged       int       // files in the next commit, also those that weren't read. Only from Staged
	Findings     []Finding // in the order of the handbook
}

// Project checks all code in a folder.
func Project(root string, checks []handbook.Check) (Report, error) {
	return ProjectExcept(root, nil, checks)
}

// ProjectExcept is like Project, but leaves out what is excluded.
func ProjectExcept(root string, exclude project.Exclude, checks []handbook.Check) (Report, error) {
	ignored := project.NewIgnored(root)
	return run(checks, ignored.Has, func(reads func(string) bool, line func(project.Line)) (project.Code, error) {
		return project.ReadCode(root, exclude, reads, line)
	})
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
	var isCode bool
	reads := func(name string) bool {
		use, isCode = use[:0], false
		for i := range checks {
			if checks[i].Reads(name) {
				use = append(use, i)
				isCode = isCode || !checks[i].IsSecret()
			}
		}
		return len(use) > 0
	}
	var report Report
	last := ""
	code, err := read(reads, func(line project.Line) {
		if line.File != last {
			last = line.File
			if isCode {
				report.Files++
			} else {
				report.Others++
			}
		}
		for _, i := range use {
			secret := checks[i].IsSecret()
			code := line.Code
			if secret {
				code = line.Text // a password in a comment is still in the file
			}
			if line.Comment && !secret || !checks[i].Finds(code) || secret && ignored(line.File) {
				continue
			}
			text := logs.Excerpt([]byte(hideSecrets(string(bytes.TrimSpace(line.Text)), checks)))
			place := Place{File: line.File, Line: line.Number, Text: text}
			if fixed, ok := fixLine(string(line.Text), i, use, checks); ok {
				place.Fix = &LineFix{Old: string(line.Text), New: fixed}
			}
			places[i] = append(places[i], place)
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
func fixLine(line string, i int, use []int, checks []handbook.Check) (string, bool) {
	fixed, ok := checks[i].FixLine(line)
	if !ok {
		return "", false
	}
	for _, j := range use {
		if checks[j].IsSecret() && checks[j].Finds([]byte(line)) ||
			checks[j].Finds([]byte(fixed)) && !checks[j].Finds([]byte(line)) {
			return "", false
		}
	}
	return fixed, true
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
