package cli

import (
	"errors"
	"fmt"
	"io"

	"github.com/ultradevx/oopsdex/internal/check"
	"github.com/ultradevx/oopsdex/internal/dashboard"
	"github.com/ultradevx/oopsdex/internal/handbook"
	"github.com/ultradevx/oopsdex/internal/project"
)

// runCheckHistory looks for passwords and keys in all old commits.
func runCheckHistory(folder string, exclude project.Exclude, checks []handbook.Check, asJSON, asSARIF bool, version string, stdout, stderr io.Writer) (int, error) {
	report, err := check.History(folder, exclude, checks)
	switch {
	case err != nil:
		return 0, err
	case report.Commits == 0:
		return 0, errors.New("this Git repository has no commits yet, so there is no history to check")
	case report.Versions == 0:
		// Not "nothing found": in CI, a wrong folder must not look like success.
		var hint string
		if len(exclude) > 0 {
			hint = ". --exclude left out part of the files, so look at your patterns"
		}
		return 0, fmt.Errorf("no commit has a file in %s that Oopsdex can check. Tests and installed packages are left out%s", folder, hint)
	}
	switch {
	case asJSON:
		err = printCheckJSON(stdout, report, nil)
	case asSARIF:
		err = printCheckSARIF(stdout, report, checks, version, folder)
	default:
		printHistory(stdout, report)
	}
	if err != nil {
		return 0, err
	}

	// A copy with only the last commits is usual in CI. It must not look like a clean project, but
	// the problems that were found count more.
	var missing error
	switch {
	case report.Shallow:
		last := "the last commit"
		if report.Commits > 1 {
			last = "the last " + plural(report.Commits, "commit")
		}
		missing = fmt.Errorf("the older commits weren't checked, because this copy of the repository only has %s. "+
			"This downloads the others: git fetch --unshallow\nIn GitHub Actions, give actions/checkout the setting fetch-depth: 0", last)
	case len(report.Unread) > 0:
		missing = fmt.Errorf("Git doesn't have the content of %s in old commits, for example %s. This shows what is wrong: git fsck",
			plural(len(report.Unread), "file"), report.Unread[0])
	}
	if len(report.Findings) == 0 {
		return exitOK, missing
	}
	if missing != nil {
		fmt.Fprintf(stderr, "Error: %s\n", printableError(missing))
	}
	return exitProblem, nil
}

// addedIn says where a password or key came in, as far as Oopsdex knows it.
func addedIn(p check.Place) string {
	commit := p.Commit[:min(len(p.Commit), 10)]
	if p.OrOlder {
		return fmt.Sprintf("in %s, %s, or added before it", commit, p.Date)
	}
	return fmt.Sprintf("added in %s, %s", commit, p.Date)
}

func printHistory(w io.Writer, r check.Report) {
	fmt.Fprintf(w, "Looked for passwords and keys in %s of all branches and tags: %s of %s.\n",
		plural(r.Commits, "commit"), plural(r.Versions, "version"), plural(r.Others, "file"))
	fmt.Fprint(w, "Tests and installed packages are left out.\n\n")

	places := 0
	for _, f := range r.Findings {
		places += len(f.Places)
		dashboard.Rule(w)
		fmt.Fprintf(w, "⚠️  Possible problem in an old commit: %s\n", f.Check.Title)
		for _, p := range f.Places[:min(len(f.Places), maxPlaces)] {
			fmt.Fprintf(w, "   %s:%d   %s\n", printable(p.File), p.Line, addedIn(p))
			dashboard.Quote(w, "     ", p.Text)
		}
		if len(f.Places) > maxPlaces {
			fmt.Fprintf(w, "   … and %s (--json shows all)\n", plural(len(f.Places)-maxPlaces, "more place"))
		}
		fmt.Fprintln(w)
		printSections(w, "Risk", f.Check.Risk, f.Check.Fix, f.Check.Links)
		fmt.Fprintln(w)
	}
	if len(r.Findings) == 0 {
		fmt.Fprintln(w, "No known passwords or keys found. That doesn't prove that there are none: Oopsdex only")
		fmt.Fprintln(w, "finds the patterns in its handbook.")
		return
	}
	dashboard.Rule(w)
	fmt.Fprintf(w, "%s in %s:\n\n", plural(len(r.Findings), "possible problem"), plural(places, "place"))
	for _, f := range r.Findings {
		fmt.Fprintf(w, "%6s  %s\n", thousands(len(f.Places)), f.Check.Title)
	}
	fmt.Fprint(w, `
Everybody with a copy of the repository can read them, also if they are deleted now. So first
make each one useless: delete the key where it came from, or change the password. After that,
it can stay in the old commits. Only deleting it there doesn't help if somebody already has it.

Each one is here once, with the first commit that has it. The files as they are now: oopsdex check
Is one made up, or already useless? Leave out its file: --exclude "path/to/file"
`)
}
