package handbook

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"path"
	"regexp"
	"slices"
	"strings"

	"github.com/ultradevx/oopsdex/internal/yaml"
)

// Check finds one kind of possible security problem in code. It is one file in
// handbook/security/, described in CONTRIBUTING.md.
type Check struct {
	ID       string // e.g. "security/php/laravel/sql-injection"
	Title    string
	Files    []string         // names it reads, like "*.php" or "config/app.php"
	Patterns Patterns         // for one line at a time. Empty if it has YAML
	YAML     []yaml.Rule      // for settings in YAML files, by their place in the file
	When     []yaml.Rule      // with YAML: one of these must be in the file too
	Except   []*regexp.Regexp // lines that match one of these are fine
	Unsafe   []string         // lines the check must find, or whole files for YAML
	Safe     []string         // lines the check must not find, or whole files
	Links    []string
	Risk     string
	Fix      string    // how to fix it by hand
	AutoFix  []AutoFix // the fixes that are always right, for the different forms of the problem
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
	keys:     []string{"files", "match", "yaml", "when", "except", "unsafe", "safe", "fix"},
	quoted:   []string{"files", "match", "yaml", "when", "except", "unsafe", "safe"},
	blocks:   []string{"fix"},
	texts:    []string{"unsafe", "safe"},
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
	var patterns Patterns
	var rules, when []yaml.Rule
	if d.header["yaml"] != nil {
		if rules, when, err = parseYAMLRules(d.header, secret); err != nil {
			return Check{}, err
		}
	} else {
		if d.header["when"] != nil {
			return Check{}, errors.New("when only works together with yaml")
		}
		if patterns, err = newPatterns(d.header["match"], least); err != nil {
			return Check{}, err
		}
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
	var fixes []AutoFix
	if lines, ok := d.header["fix"]; ok {
		if secret {
			return Check{}, errors.New("fix: a check for passwords and keys can't have one, because it would show them")
		}
		if fixes, err = parseFixes(lines); err != nil {
			return Check{}, fmt.Errorf("fix: %w", err)
		}
		for _, fix := range fixes {
			for _, ex := range fix.Fixed {
				if !slices.Contains(d.header["unsafe"], ex.Unsafe) {
					return Check{}, fmt.Errorf("fix: %q is not one of the unsafe examples; use the same text", ex.Unsafe)
				}
			}
		}
	}
	return Check{
		ID:       "security/" + id,
		Title:    d.header["title"][0],
		Files:    d.header["files"],
		Patterns: patterns,
		YAML:     rules,
		When:     when,
		Except:   except,
		Unsafe:   d.header["unsafe"],
		Safe:     d.header["safe"],
		Links:    d.header["links"],
		Risk:     d.sections["Risk"],
		Fix:      d.sections["Fix"],
		AutoFix:  fixes,
	}, nil
}

// parseYAMLRules reads the keys of a check for YAML files.
func parseYAMLRules(header map[string][]string, secret bool) (rules, when []yaml.Rule, err error) {
	switch {
	case header["match"] != nil:
		return nil, nil, errors.New("use match or yaml, and not both")
	case header["fix"] != nil:
		return nil, nil, errors.New("fix: a check with yaml can't have one yet")
	case secret:
		return nil, nil, errors.New("yaml: a check for passwords and keys needs match, because it also reads broken files")
	}
	for _, f := range header["files"] {
		if ext := path.Ext(f); ext != ".yml" && ext != ".yaml" {
			return nil, nil, fmt.Errorf("files: yaml only reads files that end with .yml or .yaml, not %q", f)
		}
	}
	read := func(key string) (list []yaml.Rule) {
		for _, text := range header[key] {
			rule, wrong := yaml.ParseRule(text)
			if wrong != nil && err == nil {
				err = fmt.Errorf("%s: %w", key, wrong)
			}
			list = append(list, rule)
		}
		return list
	}
	rules, when = read("yaml"), read("when")
	return rules, when, err
}

// FindsIn returns the lines of a YAML file that have the problem. The lines in Except are fine.
func (c *Check) FindsIn(documents []*yaml.Node, line func(number int) []byte) []int {
	has := func(r yaml.Rule) bool { return len(r.Find(documents)) > 0 }
	if len(c.When) > 0 && !slices.ContainsFunc(c.When, has) {
		return nil
	}
	var found []int
	for _, r := range c.YAML {
		found = append(found, r.Find(documents)...)
	}
	slices.Sort(found)
	return slices.DeleteFunc(slices.Compact(found), func(number int) bool {
		return slices.ContainsFunc(c.Except, func(re *regexp.Regexp) bool { return re.Match(line(number)) })
	})
}

// MayFindIn reports whether a YAML file can have the problem at all. It only looks for words,
// which is much faster than reading the file.
func (c *Check) MayFindIn(text []byte) bool {
	return slices.ContainsFunc(c.YAML, func(r yaml.Rule) bool { return bytes.Contains(text, []byte(r.Word())) })
}

// parseFixes reads the lines below "fix:". They are one fix, or a list of them, in which each
// one starts with "- title:".
func parseFixes(lines []string) ([]AutoFix, error) {
	isStart := func(line string) bool { return strings.HasPrefix(strings.TrimSpace(line), "- title:") }
	if len(lines) == 0 || !isStart(lines[0]) {
		if i := slices.IndexFunc(lines, isStart); i >= 0 {
			return nil, errors.New(`with several fixes, the first one starts with "- title:" too`)
		}
		fix, err := parseFix(lines)
		if err != nil {
			return nil, err
		}
		return []AutoFix{*fix}, nil
	}
	var fixes []AutoFix
	for len(lines) > 0 {
		end := slices.IndexFunc(lines[1:], isStart) + 1
		if end == 0 {
			end = len(lines)
		}
		one := slices.Clone(lines[:end])
		one[0] = strings.Replace(one[0], "- ", "  ", 1)
		fix, err := parseFix(one)
		if err != nil {
			return nil, fmt.Errorf("number %d: %w", len(fixes)+1, err)
		}
		if slices.ContainsFunc(fixes, func(f AutoFix) bool { return f.Title == fix.Title }) {
			return nil, fmt.Errorf("two fixes have the title %q; say what is different", fix.Title)
		}
		fixes = append(fixes, *fix)
		lines = lines[end:]
	}
	return fixes, nil
}

// parseFix reads the lines of one fix:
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

// FixLine returns the line with the problem fixed, and the title of the fix that did it, if
// this check has a fix for it: the check finds the line, the fix changes it, and then the check
// doesn't find it anymore. The first such fix is used. Everything else in the line stays as it
// is.
func (c *Check) FixLine(line string) (fixed, title string, ok bool) {
	if len(c.AutoFix) == 0 || !c.Finds([]byte(line)) {
		return "", "", false
	}
	for _, fix := range c.AutoFix {
		fixed := fix.Replace.ReplaceAllString(line, fix.With)
		if fixed != line && !c.Finds([]byte(fixed)) {
			return fixed, fix.Title, true
		}
	}
	return "", "", false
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
