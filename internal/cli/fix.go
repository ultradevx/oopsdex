package cli

import (
	"fmt"
	"io"
	"strings"

	"github.com/ultradevx/oopsdex/internal/check"
	"github.com/ultradevx/oopsdex/internal/dashboard"
	"github.com/ultradevx/oopsdex/internal/handbook"
	"github.com/ultradevx/oopsdex/internal/project"
)

// runFix makes the certain fixes of check --fix and prints them. With dryRun, it only prints
// them as a diff. Without force, it only changes files that Git has as they are, so that each
// change can be seen and undone. It reports whether it has changed a file.
func runFix(w io.Writer, folder string, r check.Report, checks []handbook.Check, dryRun, force bool) (bool, error) {
	if len(r.Findings) == 0 {
		return false, nil // the report says so
	}
	all, unfixed, err := check.Fixes(folder, r, checks)
	if err != nil {
		return false, err
	}
	var fixes []check.FileFix
	notInGit := 0
	for _, f := range all {
		if !force && !project.Committed(folder, f.File) {
			unfixed = append(unfixed, check.Unfixed{File: f.File, Reason: "Git doesn't have it as it is now"})
			notInGit++
			continue
		}
		fixes = append(fixes, f)
	}

	lines := 0
	for _, f := range fixes {
		lines += len(f.Lines)
	}
	switch {
	case len(all) == 0 && len(unfixed) == 0:
		dashboard.Title(w, dashboard.Calm, "Found nothing that Oopsdex can fix by itself.")
	case dryRun:
		for _, f := range fixes {
			printDiff(w, f)
		}
		if len(fixes) > 0 {
			fmt.Fprintln(w)
		}
		dashboard.Title(w, dashboard.Calm, "--fix would change "+plural(lines, "line")+" in "+plural(len(fixes), "file")+".")
		dashboard.Note(w, "Nothing was changed.")
	default:
		var done []check.FileFix
		for _, f := range fixes {
			if err := f.Write(); err != nil {
				unfixed = append(unfixed, check.Unfixed{File: f.File, Reason: "it can't be written: " + err.Error()})
				continue
			}
			done = append(done, f)
		}
		printFixed(w, done)
		fixes = done
	}
	for _, u := range unfixed {
		dashboard.Quote(w, "  ", "Left "+printable(u.File)+" as it is: "+printable(u.Reason)+".")
	}
	if notInGit > 0 {
		it := "it"
		if notInGit > 1 {
			it = "them"
		}
		dashboard.Note(w, "Commit "+it+" first, so that you can see each change with Git and undo it. Or add `--force`.")
	}
	if !dryRun {
		fmt.Fprintln(w)
	}
	return !dryRun && len(fixes) > 0, nil
}

func printFixed(w io.Writer, fixes []check.FileFix) {
	lines := 0
	for _, f := range fixes {
		lines += len(f.Lines)
	}
	if lines == 0 {
		return
	}
	dashboard.Title(w, dashboard.Good, "Fixed "+plural(lines, "line")+" in "+plural(len(fixes), "file")+":")
	for _, f := range fixes {
		for _, l := range f.Lines {
			dashboard.Place(w, fmt.Sprintf("%s:%d", printable(f.File), l.Line))
			dashboard.Note(w, strings.Join(l.Titles, ", "))
		}
	}
}

// printDiff shows the changes in a file like "git diff", but without the lines around them.
func printDiff(w io.Writer, f check.FileFix) {
	name := printable(f.File)
	fmt.Fprintf(w, "--- a/%s\n+++ b/%s\n", name, name)
	for _, l := range f.Lines {
		fmt.Fprintf(w, "@@ -%d +%d @@ %s\n-%s\n+%s\n", l.Line, l.Line, strings.Join(l.Titles, ", "), l.Old, l.New)
	}
}
