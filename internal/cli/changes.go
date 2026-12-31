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
	ID    string   `json:"id"`
	Title string   `json:"title"`
	Hits  []string `json:"hits"`
}

// runChanges says what works differently after an update of the frameworks in a project, although
// there is no error. It only reads files, and sends nothing.
func runChanges(args []string, changes []handbook.Change, stdout io.Writer) (int, error) {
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
	if asJSON {
		enc := json.NewEncoder(stdout)
		enc.SetEscapeHTML(false)
		enc.SetIndent("", "  ")
		return exitOK, enc.Encode(map[string]any{"updates": found})
	}
	if len(found) == 0 {
		fmt.Fprintf(stdout, "Oopsdex knows no change without an error for the versions in this project.\nIt knows them for the update to %s.\n",
			strings.Join(newVersions(changes), ", "))
		if len(used) == 0 {
			fmt.Fprintf(stdout, "\nIt found no versions here. It reads them from %s.\n", packages.Formats)
		}
		return exitOK, nil
	}
	for i, u := range found {
		if i > 0 {
			fmt.Fprintln(stdout)
			dashboard.Rule(stdout)
		}
		printUpdate(stdout, u)
	}
	return exitOK, nil
}

func printUpdate(w io.Writer, u usedUpdate) {
	fmt.Fprintf(w, "This project uses %s %s (%s).\n", u.Product, printable(u.Version), printable(strings.Join(u.Files, ", ")))
	if u.Done {
		fmt.Fprintf(w, "If it came from %s: %s without an error.\n", u.Old, works(len(u.Changes)))
	} else {
		fmt.Fprintf(w, "After an update to %s, %s without an error.\n", u.New, works(len(u.Changes)))
	}
	for _, c := range u.Changes {
		fmt.Fprintf(w, "\n   %s\n     in %s\n", c.Title, strings.Join(c.Hits, ", "))
		dashboard.Command(w, "oopsdex show "+c.ID[strings.LastIndex(c.ID, "/")+1:])
	}
	fmt.Fprintln(w)
	dashboard.Heading(w, "The whole page")
	dashboard.Links(w, []string{u.Page})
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
			out[i].Changes = append(out[i].Changes, jsonChange{ID: c.ID, Title: c.Title, Hits: c.Hits})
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
