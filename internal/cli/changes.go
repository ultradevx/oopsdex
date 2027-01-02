package cli

import (
	"cmp"
	"encoding/json"
	"fmt"
	"io"
	"path"
	"slices"
	"strconv"
	"strings"

	"github.com/ultradevx/oopsdex/internal/check"
	"github.com/ultradevx/oopsdex/internal/dashboard"
	"github.com/ultradevx/oopsdex/internal/handbook"
	"github.com/ultradevx/oopsdex/internal/packages"
	"github.com/ultradevx/oopsdex/internal/project"
	"github.com/ultradevx/oopsdex/internal/versions"
)

// frameworks are the packages that say which version of a framework a project uses. The names are
// the ones in "old" and "new" of handbook/updates/. Languages come from internal/versions.
var frameworks = map[[2]string]string{
	{"Packagist", "laravel/framework"}: "Laravel",
	{"npm", "tailwindcss"}:             "Tailwind CSS",
	{"npm", "next"}:                    "Next.js",
}

// usedUpdate is one update that a project can still make or has made, and what it changes.
type usedUpdate struct {
	Product string       `json:"product"`
	Version string       `json:"version"` // the one of the project
	Files   []string     `json:"files"`   // that say so
	Old     string       `json:"old"`     // like "Laravel 12"
	New     string       `json:"new"`
	Done    bool         `json:"done"` // the project has the new version already
	Page    string       `json:"page"`
	Changes []jsonChange `json:"changes"`
}

type jsonChange struct {
	ID       string        `json:"id"`
	Title    string        `json:"title"`
	Hits     []string      `json:"hits"`
	Searched bool          `json:"searched"` // whether a line of code can show it
	Places   []changedLine `json:"places"`
	Fixed    *changedLine  `json:"fixed"` // a line of the project that is only there after the fix
	checks   []*handbook.Check
}

// changedLine is a line of the project that may work differently.
type changedLine struct {
	File string `json:"file"`
	Line int    `json:"line"`
	Text string `json:"text"`
}

// runChanges says what works differently after an update of the frameworks in a project, although
// there is no error. It only reads files, and sends nothing.
func runChanges(args []string, changes []handbook.Change, checks []handbook.Check, stdout io.Writer) (int, error) {
	args, exclude, err := takeExclude(args)
	if err != nil {
		return 0, err
	}
	folder, asJSON, err := folderAndJSON("changes", args)
	if err != nil {
		return 0, err
	}
	used, err := usedVersions(folder, exclude)
	if err != nil {
		return 0, err
	}
	found := updatesFor(used, changes)
	if err := findPlaces(folder, exclude, found, checks); err != nil {
		return 0, err
	}
	if asJSON {
		enc := json.NewEncoder(stdout)
		enc.SetEscapeHTML(false)
		enc.SetIndent("", "  ")
		return exitOK, enc.Encode(map[string]any{"updates": found})
	}
	if len(found) == 0 {
		dashboard.Title(stdout, dashboard.Calm, "Oopsdex knows no change without an error for the versions in this project.")
		dashboard.Note(stdout, "It knows them for the update to "+strings.Join(newVersions(changes), ", ")+".")
		if len(used) == 0 {
			dashboard.Note(stdout, "It found no versions here. It reads them from "+packages.Formats+".")
		}
		return exitOK, nil
	}
	for i, u := range found {
		if i > 0 {
			fmt.Fprint(stdout, "\n\n")
		}
		printUpdate(stdout, u)
	}
	return exitOK, nil
}

func printUpdate(w io.Writer, u usedUpdate) {
	about := fmt.Sprintf("After an update to %s, %s without an error.", u.New, works(len(u.Changes)))
	if u.Done {
		about = fmt.Sprintf("If it came from %s: %s without an error.", u.Old, works(len(u.Changes)))
	}
	dashboard.Title(w, dashboard.Careful, about)
	dashboard.Note(w, fmt.Sprintf("This project uses %s %s (%s).", u.Product, printable(u.Version), printable(strings.Join(u.Files, ", "))))
	for _, c := range u.Changes {
		dot := dashboard.Calm
		if len(c.Places) > 0 {
			dot = dashboard.Careful
		}
		fmt.Fprintln(w)
		dashboard.Title(w, dot, c.Title)
		dashboard.Note(w, "in "+strings.Join(c.Hits, ", "))
		printLines(w, c)
		dashboard.Copy(w, "More", "", "oopsdex show "+c.ID[strings.LastIndex(c.ID, "/")+1:])
	}
	fmt.Fprintln(w)
	dashboard.Copy(w, "More", "The whole page:", u.Page)
}

// mostLines is how many lines of one change are shown. The others are in --json.
const mostLines = 5

func printLines(w io.Writer, c jsonChange) {
	if !c.Searched {
		return
	}
	if c.Fixed != nil {
		dashboard.Note(w, "Your project seems to have the fix:")
		dashboard.Place(w, fmt.Sprintf("%s:%d", printable(c.Fixed.File), c.Fixed.Line))
		return
	}
	if len(c.Places) == 0 {
		dashboard.Note(w, "Oopsdex found no line that looks like it.")
		return
	}
	dashboard.Quote(w, "  ", "Look at:")
	for _, p := range c.Places[:min(len(c.Places), mostLines)] {
		dashboard.Place(w, fmt.Sprintf("%s:%d", printable(p.File), p.Line))
		dashboard.Code(w, []dashboard.CodeLine{{Number: p.Line, Text: printable(p.Text), Main: true}})
	}
	if more := len(c.Places) - mostLines; more > 0 {
		dashboard.Note(w, fmt.Sprintf("and %d more, see them with --json", more))
	}
}

// findPlaces adds the lines of the project that each change may hit. The changes with a line come
// first.
func findPlaces(folder string, exclude project.Exclude, updates []usedUpdate, checks []handbook.Check) error {
	var look []handbook.Check
	for _, u := range updates {
		for _, c := range u.Changes {
			for _, l := range c.checks {
				if l != nil && !slices.ContainsFunc(look, func(other handbook.Check) bool { return other.ID == l.ID }) {
					look = append(look, *l)
				}
			}
		}
	}
	if len(look) == 0 {
		return nil
	}
	for _, c := range checks {
		if c.IsSecret() {
			c.Files = nil // it looks in no file, but still hides a password in a line that is shown
			look = append(look, c)
		}
	}
	report, err := check.ProjectExcept(folder, exclude, look)
	if err != nil {
		return err
	}
	for _, u := range updates {
		for _, f := range report.Findings {
			id, fixed := strings.CutSuffix(f.Check.ID, "#fixed")
			i := slices.IndexFunc(u.Changes, func(c jsonChange) bool { return c.ID == id })
			if i < 0 {
				continue
			}
			for _, p := range f.Places {
				line := changedLine{File: p.File, Line: p.Line, Text: p.Text}
				switch c := &u.Changes[i]; {
				case !u.covers(p.File):
				case !fixed:
					c.Places = append(c.Places, line)
				case c.Fixed == nil:
					c.Fixed = &line
				}
			}
		}
		for i := range u.Changes {
			if u.Changes[i].Fixed != nil {
				u.Changes[i].Places = []changedLine{}
			}
		}
		slices.SortStableFunc(u.Changes, func(a, b jsonChange) int { return cmp.Compare(min(len(b.Places), 1), min(len(a.Places), 1)) })
	}
	return nil
}

// covers says whether a file is below one of the files that say the version. A folder with several
// apps can have one of them on another version.
func (u usedUpdate) covers(file string) bool {
	return slices.ContainsFunc(u.Files, func(from string) bool {
		dir := path.Dir(from)
		return dir == "." || strings.HasPrefix(file, dir+"/")
	})
}

func works(n int) string {
	if n == 1 {
		return "1 thing works differently"
	}
	return strconv.Itoa(n) + " things work differently"
}

// usedVersions are the versions of the languages and frameworks in a project.
func usedVersions(folder string, exclude project.Exclude) ([]versions.Version, error) {
	used, err := versions.Read(folder, exclude)
	if err != nil {
		return nil, err
	}
	list, err := packages.Read(folder)
	if err != nil {
		return nil, err
	}
	for _, p := range list.Packages {
		name := frameworks[[2]string{p.Ecosystem, p.Name}]
		files := slices.DeleteFunc(slices.Clone(p.Files), func(file string) bool { return leftOut(file, exclude) })
		if name != "" && len(files) > 0 {
			used = append(used, versions.Version{Product: name, Number: p.Version, Where: files})
		}
	}
	return used, nil
}

// leftOut says whether --exclude leaves out a file, or a folder that it is in.
func leftOut(file string, exclude project.Exclude) bool {
	for dir := path.Dir(file); dir != "."; dir = path.Dir(dir) {
		if exclude.Has(dir, true) {
			return true
		}
	}
	return exclude.Has(file, false)
}

func updatesFor(used []versions.Version, changes []handbook.Change) []usedUpdate {
	out := []usedUpdate{} // in JSON, nothing is []
	for _, v := range used {
		for _, c := range changes {
			product, number := splitVersion(c.New)
			order := compareNumbers(v.Number, number)
			if v.Product != product || order > 0 {
				continue
			}
			i := slices.IndexFunc(out, func(u usedUpdate) bool { return u.New == c.New && u.Version == strings.TrimPrefix(v.Number, "v") })
			if i < 0 {
				i = len(out)
				page, _, _ := strings.Cut(c.Page(), "#")
				out = append(out, usedUpdate{Product: product, Version: strings.TrimPrefix(v.Number, "v"), Files: v.Where, Old: c.Old, New: c.New, Done: order == 0, Page: website + page})
			}
			out[i].Changes = append(out[i].Changes, jsonChange{ID: c.ID, Title: c.Title, Hits: c.Hits, Searched: c.Look != nil, Places: []changedLine{}, checks: []*handbook.Check{c.Look, c.Fixed}})
		}
	}
	for _, u := range out {
		// The ones that hit the most kinds of apps come first, as on the website.
		slices.SortStableFunc(u.Changes, func(a, b jsonChange) int { return len(b.Hits) - len(a.Hits) })
	}
	return out
}

// splitVersion splits "Tailwind CSS 4" into the name and the number.
func splitVersion(text string) (product, number string) {
	i := strings.LastIndex(text, " ")
	return text[:max(i, 0)], text[i+1:]
}

// compareNumbers compares a version with the start of another one: 13.50.0 is the same as 13.
func compareNumbers(version, with string) int {
	have := strings.Split(strings.TrimPrefix(version, "v"), ".")
	for i, part := range strings.Split(with, ".") {
		a := 0
		if i < len(have) {
			a, _ = strconv.Atoi(have[i])
		}
		b, _ := strconv.Atoi(part)
		if a != b {
			return cmp.Compare(a, b)
		}
	}
	return 0
}

// newVersions are the updates that the handbook knows, like "Laravel 13".
func newVersions(changes []handbook.Change) []string {
	var out []string
	for _, c := range changes {
		if !slices.Contains(out, c.New) {
			out = append(out, c.New)
		}
	}
	return out
}
