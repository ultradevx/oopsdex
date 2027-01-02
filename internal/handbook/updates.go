package handbook

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"path"
	"regexp"
	"slices"
	"strings"
)

// Change is something that works in another way after an update, without an error message. It is
// one file in handbook/updates/, described in CONTRIBUTING.md.
type Change struct {
	ID      string // like "updates/php/laravel-13/logged-out"
	Title   string
	Old     string   // like "Laravel 12"
	New     string   // like "Laravel 13"
	Hits    []string // the kinds of apps that it happens to, some of HitNames
	Happens string
	Example string
	Fix     string
	Why     string // why the makers changed it
	Links   []string
	Proof   *Proof // what ran on real apps. nil if nothing ran, or if the fix has changed since then
	Tests   []Test // the fix in these runs, for WithLabels
	Look    *Check // finds the lines in a project that may be hit. nil if no line shows it
	Fixed   *Check // finds a line that is only there after the fix. nil if no line shows it
}

// HitNames are the kinds of apps that a change can happen to. labs/change.sh tries all of them.
var HitNames = []string{"an updated app", "an updated app with the new config files", "a new app"}

// Page is the address of the change on the website, like "updates/laravel-13/#logged-out". All
// changes of one update are on one page.
func (c Change) Page() string {
	parts := strings.Split(c.ID, "/")
	return "updates/" + parts[len(parts)-2] + "/#" + parts[len(parts)-1]
}

var changeFormat = format{
	keys:     []string{"old", "new", "hits", "files", "match", "except", "unsafe", "safe", "fixed-in", "fixed", "fixed-line"},
	quoted:   []string{"files", "match", "except", "unsafe", "safe", "fixed-in", "fixed", "fixed-line"},
	sections: []string{"What happens", "Example", "Fix", "Why it changed"},
}

// LoadChanges reads every file in handbook/updates/.
func LoadChanges(files fs.FS) ([]Change, error) {
	const dir = "handbook/updates"
	if _, err := fs.Stat(files, dir); errors.Is(err, fs.ErrNotExist) {
		return nil, nil // a handbook without them, like in the tests of other packages
	}
	proofs, err := loadProofs(files)
	if err != nil {
		return nil, err
	}
	return load(files, dir, func(id, text string) (Change, error) {
		c, err := ParseChange("updates/"+id, text)
		c.Tests = []Test{}
		if p, ok := proofs[c.ID]; ok {
			var tests []Test
			for _, r := range p.Runs {
				if len(r.Steps) > 0 {
					tests = append(tests, Test{Steps: r.Steps, Date: p.Date, With: r.With, Mark: r.Mark})
				}
			}
			if now := Current(c.Fix, tests); len(now) == len(tests) {
				c.Proof, c.Tests = &p, now
			}
		}
		return c, err
	})
}

// ParseChange reads one silent change.
func ParseChange(id, text string) (Change, error) {
	d, err := changeFormat.parse(text)
	if err != nil {
		return Change{}, err
	}
	if strings.Count(id, "/") != 3 {
		return Change{}, errors.New("the file must be in the folders of a language and an update, like php/laravel-13/")
	}
	for _, key := range []string{"old", "new", "hits"} {
		if len(d.header[key]) == 0 {
			return Change{}, fmt.Errorf("%s is missing", key)
		}
	}
	for _, key := range []string{"old", "new"} {
		if len(d.header[key]) > 1 {
			return Change{}, fmt.Errorf("%s can only have one value, like: Laravel 12", key)
		}
	}
	for i, hit := range d.header["hits"] {
		if !slices.Contains(HitNames, hit) {
			return Change{}, fmt.Errorf("hits can't be %q (use %s)", hit, strings.Join(HitNames, ", "))
		}
		if slices.Contains(d.header["hits"][:i], hit) {
			return Change{}, fmt.Errorf("hits has %q twice", hit)
		}
	}
	if len(d.header["links"]) == 0 {
		return Change{}, errors.New("links needs the official page about this change")
	}
	if StepCount(d.sections["Fix"]) == 0 {
		return Change{}, errors.New(`the fix needs numbered steps, like "1. Remove …", so that a test can name them`)
	}
	look, err := parseLook(id, d.header)
	if err != nil {
		return Change{}, err
	}
	fixed, err := parseFixed(id, d.header)
	if err != nil {
		return Change{}, err
	}
	if fixed != nil && look == nil {
		return Change{}, errors.New("fixed needs match too, which finds the lines that may be hit")
	}
	return Change{
		ID:      id,
		Look:    look,
		Fixed:   fixed,
		Title:   d.header["title"][0],
		Old:     d.header["old"][0],
		New:     d.header["new"][0],
		Hits:    d.header["hits"],
		Happens: d.sections["What happens"],
		Example: d.sections["Example"],
		Fix:     d.sections["Fix"],
		Why:     d.sections["Why it changed"],
		Links:   d.header["links"],
	}, nil
}

// parseLook reads the keys that say how to find the lines that may be hit. They mean the same as in
// a security check. Without them, it gives nil.
func parseLook(id string, header map[string][]string) (*Check, error) {
	keys := []string{"files", "match", "unsafe", "safe"}
	has := func(key string) bool { return len(header[key]) > 0 }
	if !slices.ContainsFunc(append(keys, "except"), has) {
		return nil, nil
	}
	for _, key := range keys {
		if !has(key) {
			return nil, fmt.Errorf("%s is missing: to find the lines in a project, it needs %s", key, strings.Join(keys, ", "))
		}
	}
	if err := checkFiles("files", header["files"]); err != nil {
		return nil, err
	}
	patterns, err := newPatterns(header["match"], 3)
	if err != nil {
		return nil, err
	}
	c := &Check{ID: id, Title: header["title"][0], Files: header["files"], Patterns: patterns, Unsafe: header["unsafe"], Safe: header["safe"]}
	for _, expr := range header["except"] {
		re, err := regexp.Compile(expr)
		if err != nil {
			return nil, fmt.Errorf("except '%s' is not a valid regular expression: %w", expr, err)
		}
		c.Except = append(c.Except, re)
	}
	return c, nil
}

// parseFixed reads the keys that say how to see the fix in a project. Without them, it gives nil.
func parseFixed(id string, header map[string][]string) (*Check, error) {
	files, match, lines := header["fixed-in"], header["fixed"], header["fixed-line"]
	if len(files)+len(match)+len(lines) == 0 {
		return nil, nil
	}
	if len(files) == 0 || len(match) == 0 || len(lines) == 0 {
		return nil, errors.New("to see the fix in a project, it needs fixed-in, fixed and fixed-line")
	}
	if err := checkFiles("fixed-in", files); err != nil {
		return nil, err
	}
	patterns, err := newPatterns(match, 3)
	if err != nil {
		return nil, fmt.Errorf("fixed: %w", err)
	}
	return &Check{ID: id + "#fixed", Files: files, Patterns: patterns, Unsafe: lines}, nil
}

func checkFiles(key string, files []string) error {
	for _, f := range files {
		if _, err := path.Match(f, ""); err != nil || strings.Trim(path.Base(f), "*.") == "" {
			return fmt.Errorf("%s must say which files to read, like '*.php', not %q", key, f)
		}
	}
	return nil
}

// ProofsFile says what the silent changes did on real apps. labs/index writes it from the pages in
// labs/evidence/updates/, so nobody edits it by hand.
const ProofsFile = "handbook/updates.json"

// Proof is what a case in labs/ measured for one change.
type Proof struct {
	Date string `json:"date"` // like "2026-12-30"
	Runs []Run  `json:"runs"`
}

// Run is one measurement: the old version, the new one in each kind of app, and the new one with
// the fix in each app that is hit.
type Run struct {
	App   string   `json:"app,omitempty"`   // one of HitNames. Empty for the old version
	Steps []int    `json:"steps,omitempty"` // the steps of the fix, if it was there
	With  []string `json:"with"`            // like "Laravel 13.50.0"
	Shows string   `json:"shows"`           // what the measurement printed
	Mark  string   `json:"mark,omitempty"`  // Mark of these steps when they ran
}

func loadProofs(files fs.FS) (map[string]Proof, error) {
	data, err := fs.ReadFile(files, ProofsFile)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var proofs map[string]Proof
	if err := json.Unmarshal(data, &proofs); err != nil {
		return nil, fmt.Errorf("%s: %w", ProofsFile, err)
	}
	return proofs, nil
}

// Old is the measurement of the old version, and Hit the first one of the new version where
// something is different. Fixed is the same app with the fix.
func (p Proof) Old() Run { return p.find(func(r Run) bool { return r.App == "" }) }
func (p Proof) Hit() Run {
	old := p.Old()
	return p.find(func(r Run) bool { return len(r.Steps) == 0 && r.Shows != old.Shows })
}
func (p Proof) Fixed() Run {
	hit := p.Hit()
	return p.find(func(r Run) bool { return len(r.Steps) > 0 && r.App == hit.App })
}

func (p Proof) find(fits func(Run) bool) Run {
	if i := slices.IndexFunc(p.Runs, fits); i >= 0 {
		return p.Runs[i]
	}
	return Run{}
}

// HitApps are the apps where something was different.
func (p Proof) HitApps() []string {
	var out []string
	old := p.Old()
	for _, r := range p.Runs {
		if r.App != "" && len(r.Steps) == 0 && r.Shows != old.Shows {
			out = append(out, r.App)
		}
	}
	return out
}
