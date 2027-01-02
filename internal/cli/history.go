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
		return fmt.Sprintf("It is in commit %s from %s, and perhaps in an older one.", commit, p.Date)
	}
	return fmt.Sprintf("It was added in commit %s on %s.", commit, p.Date)
}

func printHistory(w io.Writer, r check.Report) {
	dashboard.Dim(w, fmt.Sprintf("%s of all branches and tags · %s of %s · left out: tests, packages",
		plural(r.Commits, "commit"), plural(r.Versions, "version"), plural(r.Others, "file")))
	places := 0
	for i, f := range r.Findings {
		places += len(f.Places)
		if fmt.Fprintln(w); i > 0 {
			fmt.Fprintln(w)
		}
		printOldProblem(w, f, i+1, len(r.Findings))
	}
	fmt.Fprintln(w)
	if len(r.Findings) == 0 {
		dashboard.Title(w, dashboard.Good, "No known passwords or keys found.")
		dashboard.Note(w, "That doesn't prove that there are none: Oopsdex only finds the patterns in its handbook.")
		return
	}
	fmt.Fprintln(w)
	dashboard.Title(w, dashboard.Bad, plural(len(r.Findings), "possible problem")+" in "+plural(places, "place"))
	if len(r.Findings) > 1 {
		for _, f := range r.Findings {
			fmt.Fprintf(w, "%6s  %s\n", thousands(len(f.Places)), f.Check.Title)
		}
		fmt.Fprintln(w)
	}
	dashboard.Note(w, "Everybody with a copy of the repository can read them, also if they are deleted now.")
	dashboard.Note(w, "So first make each one useless: delete the key where it came from, or change the password.")
	dashboard.Note(w, "After that, it can stay in the old commits. Only deleting it there doesn't help if somebody already has it.")
	fmt.Fprintln(w)
	dashboard.Note(w, "Each one is here once, with the first commit that has it. The files as they are now: `oopsdex check`")
	dashboard.Note(w, "Is one made up, or already useless? Leave out its file: `--exclude \"path/to/file\"`")
}

// printOldProblem is like printProblem, but also says which commit brought a password or key in.
func printOldProblem(w io.Writer, f check.Finding, number, all int) {
	dashboard.Title(w, dashboard.Bad, f.Check.Title)
	note := "Possible problem in an old commit"
	if all > 1 {
		note += fmt.Sprintf(" (%d of %d)", number, all)
	}
	dashboard.Note(w, note)
	fmt.Fprintln(w)
	for i, p := range f.Places[:min(len(f.Places), maxPlaces)] {
		if i > 0 {
			fmt.Fprintln(w)
		}
		printProblemPlace(w, p, false)
		dashboard.Note(w, addedIn(p))
	}
	if len(f.Places) > maxPlaces {
		fmt.Fprintln(w)
		dashboard.Note(w, fmt.Sprintf("… and %s (--json shows all)", plural(len(f.Places)-maxPlaces, "more place")))
	}
	fmt.Fprintln(w)
	printSections(w, "Risk", f.Check.Risk, handbook.WithLabels(f.Check.Fix, f.Check.Tests), f.Check.Links)
}
