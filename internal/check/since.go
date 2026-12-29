package check

import (
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/ultradevx/oopsdex/internal/project"
)

// Changes are the lines of a folder that are new or changed since a branch left another.
type Changes struct {
	whole map[string]bool     // files of which every line counts
	lines map[string][][2]int // the first and the last line of each changed part
}

// hunk is a line of "git diff" like "@@ -3,0 +4,2 @@", with where the new lines are.
var hunk = regexp.MustCompile(`^@@ -\S+ \+(\d+)(?:,(\d+))? @@`)

// Since asks Git which lines of the folder changed since HEAD left ref. Changes that aren't
// committed count too, and so do new files that Git doesn't know yet.
func Since(root, ref string) (Changes, error) {
	c := Changes{whole: map[string]bool{}, lines: map[string][][2]int{}}
	diff, untracked, err := project.ChangedSince(root, ref)
	if err != nil {
		return c, err
	}
	c.read(string(diff))
	for _, name := range strings.Split(string(untracked), "\x00") {
		if name != "" {
			c.whole[name] = true
		}
	}
	return c, nil
}

// read takes the changed lines from the output of "git diff --unified=0".
func (c *Changes) read(diff string) {
	file, inHeader := "", false
	for _, line := range strings.Split(diff, "\n") {
		switch {
		case strings.HasPrefix(line, "diff --git "):
			file, inHeader = "", true
		case inHeader && strings.HasPrefix(line, "+++ "):
			file = diffName(line[len("+++ "):])
		case inHeader && strings.HasPrefix(line, "Binary files "):
			// Git shows no lines, for example for UTF-16, so every line counts.
			if _, after, ok := strings.Cut(line, " and "); ok {
				c.whole[diffName(strings.TrimSuffix(after, " differ"))] = true
			}
		case strings.HasPrefix(line, "@@ "):
			inHeader = false // from here, a line that starts with "+++" is code
			m := hunk.FindStringSubmatch(line)
			if m == nil || file == "" {
				continue
			}
			first, _ := strconv.Atoi(m[1])
			count := 1
			if m[2] != "" {
				count, _ = strconv.Atoi(m[2])
			}
			if count > 0 {
				c.lines[file] = append(c.lines[file], [2]int{first, first + count - 1})
			}
		}
	}
}

// diffName is the name of a file as "git diff" writes it, like "b/src/app.py". Git puts
// names with unusual signs in quotes, and a tab after names with spaces.
func diffName(name string) string {
	name = strings.TrimRight(name, "\t\r")
	if strings.HasPrefix(name, `"`) {
		if plain, err := strconv.Unquote(name); err == nil {
			name = plain
		}
	}
	name, ok := strings.CutPrefix(name, "b/")
	if !ok {
		return "" // /dev/null: the file was deleted
	}
	return name
}

// Has says if this line of a file is new or changed.
func (c Changes) Has(file string, line int) bool {
	file = filepath.ToSlash(file)
	return c.whole[file] || slices.ContainsFunc(c.lines[file], func(part [2]int) bool {
		return line >= part[0] && line <= part[1]
	})
}

// Only leaves in the report the places on changed lines.
func (r Report) Only(c Changes) Report {
	var findings []Finding
	for _, f := range r.Findings {
		var places []Place
		for _, p := range f.Places {
			if c.Has(p.File, p.Line) {
				places = append(places, p)
			}
		}
		if len(places) > 0 {
			findings = append(findings, Finding{Check: f.Check, Places: places})
		}
	}
	r.Findings = findings
	return r
}
