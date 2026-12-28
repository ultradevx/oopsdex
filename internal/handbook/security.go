package handbook

import (
	"errors"
	"fmt"
	"io/fs"
	"path"
	"regexp"
	"slices"
	"strings"
)

// Check finds one kind of possible security problem in code. It is one file in
// handbook/security/, described in CONTRIBUTING.md.
type Check struct {
	ID       string // e.g. "security/php/laravel/sql-injection"
	Title    string
	Files    []string // names it reads, like "*.php" or "config/app.php"
	Patterns Patterns
	Except   []*regexp.Regexp // lines that match one of these are fine
	Unsafe   []string         // lines the check must find
	Safe     []string         // lines the check must not find
	Links    []string
	Risk     string
	Fix      string   // how to fix it by hand
	AutoFix  *AutoFix // nil if there is no fix that is always right
}

// AutoFix changes a line that a check finds into safe code. A check only has one if the
// change is right in every project, whatever it uses. A wrong change in somebody's code is
// worse than none.
type AutoFix struct {
	Title   string         // what it does, in a few words, like "Check the certificate again"
	Replace *regexp.Regexp // what to change in the line
	With    string         // what to write instead; $1 is the first group ( )
	Fixed   []FixedExample // unsafe examples of the check, and how they look after the fix
}

// FixedExample is an unsafe example of a check, before and after its fix.
type FixedExample struct{ Unsafe, Fixed string }

var securityFormat = format{
	keys:     []string{"files", "match", "except", "unsafe", "safe", "fix"},
	quoted:   []string{"files", "match", "except", "unsafe", "safe"},
	blocks:   []string{"fix"},
	sections: []string{"Risk", "Fix"},
}

// SecretsFolder has the checks for passwords and keys. They differ from the others: they may
// read every file, they also read comments, files that Git ignores are fine, and what they
// find is never shown.
const SecretsFolder = "security/secrets/"

// IsSecret reports whether the check looks for passwords and keys.
func (c *Check) IsSecret() bool { return strings.HasPrefix(c.ID, SecretsFolder) }

// LoadChecks reads every check in handbook/security/.
func LoadChecks(files fs.FS) ([]Check, error) {
	return load(files, "handbook/security", ParseCheck)
}

// ParseCheck reads one security check.
func ParseCheck(id, text string) (Check, error) {
	d, err := securityFormat.parse(text)
	if err != nil {
		return Check{}, err
	}
	// Code has short but telling text, like "{!!", so less is enough here than
	// in a log. Keys often start with only two fixed letters, like "ghp_" and "gho_".
	secret := strings.HasPrefix("security/"+id, SecretsFolder)
	least := 3
	if secret {
		least = 2
	}
	patterns, err := newPatterns(d.header["match"], least)
	if err != nil {
		return Check{}, err
	}
	for _, key := range []string{"files", "unsafe", "safe"} {
		if len(d.header[key]) == 0 {
			return Check{}, fmt.Errorf("%s is missing", key)
		}
	}
	for _, f := range d.header["files"] {
		if _, err := path.Match(f, ""); err != nil {
			return Check{}, fmt.Errorf("files: can't read %q", f)
		}
		if strings.Trim(path.Base(f), "*.") == "" && !(secret && f == "*") {
			return Check{}, errors.New(`files must say which files to read, like '*.php'`)
		}
	}
	var except []*regexp.Regexp
	for _, expr := range d.header["except"] {
		re, err := regexp.Compile(expr)
		if err != nil {
			return Check{}, fmt.Errorf("except '%s' is not a valid regular expression: %w", expr, err)
		}
		except = append(except, re)
	}
	var fix *AutoFix
	if lines, ok := d.header["fix"]; ok {
		if secret {
			return Check{}, errors.New("fix: a check for passwords and keys can't have one, because it would show them")
		}
		if fix, err = parseFix(lines); err != nil {
			return Check{}, fmt.Errorf("fix: %w", err)
		}
		for _, ex := range fix.Fixed {
			if !slices.Contains(d.header["unsafe"], ex.Unsafe) {
				return Check{}, fmt.Errorf("fix: %q is not one of the unsafe examples; use the same text", ex.Unsafe)
			}
		}
	}
	return Check{
		ID:       "security/" + id,
		Title:    d.header["title"][0],
		Files:    d.header["files"],
		Patterns: patterns,
		Except:   except,
		Unsafe:   d.header["unsafe"],
		Safe:     d.header["safe"],
		Links:    d.header["links"],
		Risk:     d.sections["Risk"],
		Fix:      d.sections["Fix"],
		AutoFix:  fix,
	}, nil
}

// parseFix reads the lines below "fix:":
//
//	title: Check the certificate again
//	replace: 'pattern'
//	with: 'new text'
//	fixed:
//	  - unsafe: 'an unsafe example'
//	    fixed: 'the same line after the fix'
func parseFix(lines []string) (*AutoFix, error) {
	fix := &AutoFix{}
	var replace string
	seen := map[string]bool{}
	for _, line := range lines {
		text := strings.TrimSpace(line)
		item, isItem := strings.CutPrefix(text, "- ")
		key, value, ok := strings.Cut(item, ":")
		value = strings.TrimSpace(value)
		last := len(fix.Fixed) - 1
		switch {
		case !ok && !isItem:
			return nil, fmt.Errorf("can't read %q", text)
		case isItem && seen["fixed"] && key == "unsafe":
			unsafe, err := singleQuoted(value)
			if err != nil {
				return nil, fmt.Errorf("unsafe: %w", err)
			}
			fix.Fixed = append(fix.Fixed, FixedExample{Unsafe: unsafe})
			continue
		case isItem:
			return nil, fmt.Errorf(`each example below "fixed:" starts with "- unsafe:", not %q`, text)
		case key == "fixed" && value != "" && last >= 0 && fix.Fixed[last].Fixed == "":
			fixed, err := singleQuoted(value)
			if err != nil {
				return nil, fmt.Errorf("fixed: %w", err)
			}
			fix.Fixed[last].Fixed = fixed
			continue
		}
		if seen[key] {
			return nil, fmt.Errorf("%q is there twice", key)
		}
		seen[key] = true
		var err error
		switch key {
		case "title":
			fix.Title = value
			if strings.Contains(value, ": ") {
				err = errors.New(`title can't contain ": "`)
			}
		case "replace":
			replace, err = singleQuoted(value)
		case "with":
			fix.With, err = singleQuoted(value)
		case "fixed":
			if value != "" {
				err = errors.New(`write the examples on the lines below "fixed:", each with "- unsafe:" and "fixed:"`)
			}
		default:
			err = fmt.Errorf("unknown key %q (use title, replace, with and fixed)", key)
		}
		if err != nil {
			return nil, fmt.Errorf("%s: %w", key, err)
		}
	}
	for _, key := range []string{"title", "replace", "with", "fixed"} {
		if !seen[key] {
			return nil, fmt.Errorf("%s is missing", key)
		}
	}
	if len([]rune(fix.Title)) > 50 {
		return nil, errors.New("title is longer than 50 characters")
	}
	if len(fix.Fixed) == 0 {
		return nil, errors.New(`add the unsafe examples that it changes below "fixed:"`)
	}
	for _, ex := range fix.Fixed {
		if ex.Fixed == "" {
			return nil, fmt.Errorf(`the example %q has no "fixed:" line`, ex.Unsafe)
		}
	}
	re, err := regexp.Compile(replace)
	if err != nil {
		return nil, fmt.Errorf("replace '%s' is not a valid regular expression: %w", replace, err)
	}
	fix.Replace = re
	return fix, nil
}

// FixLine returns the line with the problem fixed, if this check has a fix for it: the check
// finds the line, the fix changes it, and then the check doesn't find it anymore. Everything
// else in the line stays as it is.
func (c *Check) FixLine(line string) (string, bool) {
	if c.AutoFix == nil || !c.Finds([]byte(line)) {
		return "", false
	}
	fixed := c.AutoFix.Replace.ReplaceAllString(line, c.AutoFix.With)
	if fixed == line || c.Finds([]byte(fixed)) {
		return "", false
	}
	return fixed, true
}

// Reads reports whether the check is about this file. The name is relative to
// the project and uses "/". A pattern without "/" matches in every folder; one
// with "/" matches the end of the path, so "config/app.php" is also found when
// the app is in a subfolder.
func (c *Check) Reads(name string) bool {
	parts := strings.Split(name, "/")
	for _, f := range c.Files {
		n := strings.Count(f, "/") + 1
		if n > len(parts) {
			continue
		}
		if ok, _ := path.Match(f, strings.Join(parts[len(parts)-n:], "/")); ok {
			return true
		}
	}
	return false
}

// Finds reports whether a line of code has the problem.
func (c *Check) Finds(line []byte) bool {
	if c.Patterns.Find(line) < 0 {
		return false
	}
	for _, re := range c.Except {
		if re.Match(line) {
			return false
		}
	}
	return true
}

// Hidden replaces a password or key in everything that Oopsdex shows.
const Hidden = "[hidden]"

// Hide replaces the secrets that this check finds in a line. If a pattern has a group ( ),
// that is the secret, and otherwise it is all that the pattern matches. The start of a
// key like "AKIA" stays, so people can see which one it is.
func (c *Check) Hide(line string) string {
	for _, p := range c.Patterns {
		var out strings.Builder
		last := 0
		for _, at := range p.re.FindAllStringSubmatchIndex(line, -1) {
			start, end := at[0], at[1]
			keep := 4
			if len(at) > 2 && at[2] >= 0 {
				start, end, keep = at[2], at[3], 0
			}
			// The pattern may stop too early, and the rest is a part of the secret too.
			for end > start && end < len(line) && !strings.ContainsRune(" \t\"'`,;()<>@\\", rune(line[end])) {
				end++
			}
			if end <= start || start < last || strings.Contains(line[start:end], Hidden) {
				continue
			}
			if end-start < 16 {
				keep = 0
			}
			out.WriteString(line[last:start+keep] + Hidden)
			last = end
		}
		line = out.String() + line[last:]
	}
	return line
}
