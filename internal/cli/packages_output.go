package cli

import (
	"encoding/json"
	"fmt"
	"io"
	"slices"
	"strings"

	"github.com/ultradevx/oopsdex/internal/dashboard"
	"github.com/ultradevx/oopsdex/internal/packages"
)

// What is printed at most. Old projects have hundreds of problems, and --json has all.
const (
	maxPackages = 20
	maxProblems = 3
	maxTitle    = 75 // letters, so that it fits on one line
)

// printPackageList says what was found in the project, and what is sent.
// offline is the file with the known problems, or empty if it asks for them.
func printPackageList(w io.Writer, l packages.List, offline string) {
	dashboard.Dim(w, "Found "+plural(len(l.Files), "list")+" of packages: "+someFiles(l.Files)+". Lists in folders for tests are left out.")
	if n := len(l.Packages); n > 0 && offline != "" {
		dashboard.Dim(w, "Looking for "+plural(n, "package")+" in "+printable(offline)+". Nothing is sent.")
	} else if n > 0 {
		who, gets := "OSV.dev", "It gets"
		if slices.ContainsFunc(l.Packages, func(p packages.Package) bool { return p.Ecosystem == "Packagist" }) {
			who, gets = "OSV.dev and Packagist", "They get"
		}
		dashboard.Dim(w, fmt.Sprintf("Asking %s about %s. %s the names and versions, and nothing else.", who, plural(n, "package"), gets))
	}
	if l.Elsewhere > 0 {
		dashboard.Dim(w, "Left out, and not sent: "+plural(l.Elsewhere, "package")+" from another place, like a private registry.")
	}
	if l.Unclear > 0 {
		dashboard.Dim(w, "Left out: "+plural(l.Unclear, "package")+" without an exact version.")
	}
	if len(l.Direct) > 0 {
		dashboard.Dim(w, "Not in "+someFiles(l.Direct)+": the packages that your packages need. To check them too, run this next to it first: `go mod tidy -go=1.17`")
	}
	fmt.Fprintln(w)
}

// someFiles names up to three files.
func someFiles(files []string) string {
	text := printable(strings.Join(files[:min(3, len(files))], ", "))
	if more := len(files) - 3; more > 0 {
		text += fmt.Sprintf(" and %d more", more)
	}
	return text
}

// printPackages shows the packages with problems. all says where the ones are that don't
// fit, like "--json shows all".
func printPackages(w io.Writer, l packages.List, results []packages.Result, all string) {
	problems := 0
	for i, r := range results {
		problems += len(r.Problems)
		if i < maxPackages {
			printPackage(w, r, all)
			fmt.Fprint(w, "\n\n")
		}
	}
	if more := len(results) - maxPackages; more > 0 {
		dashboard.Note(w, fmt.Sprintf("… and %s (%s)", plural(more, "more package"), all))
		fmt.Fprintln(w)
	}
	if len(results) == 0 {
		dashboard.Title(w, dashboard.Good, "No known security problems in "+plural(len(l.Packages), "package")+".")
		dashboard.Note(w, "That doesn't prove they are secure: the lists only have the problems that somebody found and reported.")
		return
	}
	dashboard.Title(w, dashboard.Bad, fmt.Sprintf("%s in %d of %s",
		plural(problems, "known security problem"), len(results), plural(len(l.Packages), "package")))
	fmt.Fprintln(w)
	dashboard.Part(w, "Next", "- Begin with the critical and high ones. Your app may not use the part with the problem.\n"+
		"- Run your tests after an update.\n"+
		"- If a version stays the same, your project or another package asks for exactly that one. Change that first.")
}

func printPackage(w io.Writer, r packages.Result, all string) {
	dashboard.Title(w, dashboard.Bad, fmt.Sprintf("%s %s has %s", printable(r.Name), printable(r.Version), plural(len(r.Problems), "known security problem")))
	dashboard.Note(w, someFiles(r.Files))
	fmt.Fprintln(w)
	var facts []dashboard.Fact
	for i, p := range r.Problems {
		if i == maxProblems {
			facts = append(facts, dashboard.Fact{Text: fmt.Sprintf("… and %d more (%s)", len(r.Problems)-i, all)})
			break
		}
		severity := p.Severity.String()
		facts = append(facts, dashboard.Fact{Name: severity, Text: shorten(printable(p.Title), maxTitle), Dot: severityDot(severity)}, dashboard.Fact{Text: printable(p.Link)})
		if line := useLine(r.Ecosystem, p); line != "" {
			facts = append(facts, dashboard.Fact{Text: line})
		}
	}
	dashboard.Facts(w, facts)
	fmt.Fprintln(w)
	fix, part := r.Fix(), "Fix"
	for _, line := range slices.Concat(strings.Split(fix.Todo, "\n"), fix.Updates, []string{fix.Else}) {
		switch {
		case line == "":
			continue
		case slices.Contains(fix.Updates, line):
			dashboard.Copy(w, part, "", printable(line))
		default:
			dashboard.Copy(w, part, printable(line))
		}
		part = ""
	}
}

// useLine says whether the code of a Go project imports the package with a problem. "Not known" must
// never sound as if everything were fine.
func useLine(ecosystem string, p packages.Problem) string {
	if ecosystem != "Go" {
		return ""
	}
	names := printable(strings.Join(p.Imports, ", "))
	switch {
	case p.Use == packages.Imported && p.Through != "":
		return fmt.Sprintf("Your code imports it through %s: %s", printable(p.Through), printable(p.UsedAt))
	case p.Use == packages.Imported:
		return "Your code imports it: " + printable(p.UsedAt)
	case p.Use == packages.NotImported:
		return fmt.Sprintf("Your code doesn't import the package with this problem (%s)", names)
	case len(p.Imports) == 0:
		return "Not known whether your code uses it: the list doesn't name the package"
	}
	return "Not known whether your code uses it: not all of its code could be read"
}

// useName is how --json says it.
func useName(ecosystem string, u packages.Use) string {
	if ecosystem != "Go" {
		return ""
	}
	switch u {
	case packages.Imported:
		return "imported"
	case packages.NotImported:
		return "not_imported"
	}
	return "unknown"
}

// shorten cuts a text between two words.
func shorten(text string, most int) string {
	letters := []rune(text)
	if len(letters) <= most {
		return text
	}
	text = string(letters[:most])
	if i := strings.LastIndexByte(text, ' '); i > 0 {
		text = text[:i]
	}
	return strings.TrimRight(text, " ,:;-(") + " …"
}

// jsonPackageProblem is the --json format of packages. Other tools depend on it: add
// fields freely, but don't rename or remove any.
type jsonPackageProblem struct {
	Package   string   `json:"package"`
	Version   string   `json:"version"`
	Ecosystem string   `json:"ecosystem"`
	Files     []string `json:"files"`
	ID        string   `json:"id"`
	Aliases   []string `json:"aliases,omitempty"`
	Title     string   `json:"title"`
	Severity  string   `json:"severity"`
	Malicious bool     `json:"malicious,omitempty"`
	FixedIn   string   `json:"fixed_in,omitempty"`   // without this problem
	UpdateTo  string   `json:"update_to,omitempty"`  // without all problems of the package that have a fix
	NewerThan string   `json:"newer_than,omitempty"` // instead of update_to, if only the last bad version is known
	Link      string   `json:"link"`
	Use       string   `json:"use,omitempty"`     // Go: imported, not_imported or unknown
	UsedAt    string   `json:"used_at,omitempty"` // the line of the project that leads to it
}

func printPackagesJSON(w io.Writer, results []packages.Result) error {
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	return enc.Encode(packageProblems(results))
}

// packageProblems lists every problem with its package, as --json and the AI tools get it.
func packageProblems(results []packages.Result) []jsonPackageProblem {
	list := []jsonPackageProblem{} // so that nothing found prints [], not null
	for _, r := range results {
		if r.Above != "" {
			r.UpdateTo = ""
		}
		for _, p := range r.Problems {
			list = append(list, jsonPackageProblem{
				Package: r.Name, Version: r.Version, Ecosystem: r.Ecosystem, Files: r.Files,
				ID: p.ID, Aliases: p.Aliases, Title: p.Title, Severity: p.Severity.String(),
				Malicious: p.Malicious, FixedIn: p.Fixed, UpdateTo: r.UpdateTo, NewerThan: r.Above, Link: p.Link,
				Use: useName(r.Ecosystem, p.Use), UsedAt: p.UsedAt,
			})
		}
	}
	return list
}
