package cli

import (
	"fmt"
	"io"

	"github.com/ultradevx/oopsdex/internal/check"
	"github.com/ultradevx/oopsdex/internal/dashboard"
	"github.com/ultradevx/oopsdex/internal/handbook"
	"github.com/ultradevx/oopsdex/internal/project"
)

// runCheckStaged checks only what is in the next commit, for a hook that runs before it. A
// commit without any code is fine, so this isn't an error, unlike a folder without code.
func runCheckStaged(folder string, exclude project.Exclude, checks []handbook.Check, plugins plugins, asJSON bool, stdout, stderr io.Writer) (int, error) {
	report, err := check.Staged(folder, exclude, checks)
	if err != nil {
		return 0, err
	}
	if err := plugins.addTo(&report, folder, exclude, true, checks); err != nil {
		return 0, err
	}
	code := exitOK
	if len(report.Findings) > 0 {
		code = exitProblem
	}
	switch {
	case asJSON:
		if err := printCheckJSON(stdout, report, nil); err != nil {
			return 0, err
		}
	case report.Staged == 0:
		dashboard.Title(stdout, dashboard.Calm, "Nothing is staged for the next commit, so there is nothing to check.")
		fmt.Fprintln(stdout)
		dashboard.Next(stdout, dashboard.Step{Does: "Stage a file", Command: "git add <file>"})
	case report.Files+report.Others+len(report.Unread) == 0:
		dashboard.Title(stdout, dashboard.Calm, plural(report.Staged, "file")+" staged, but none that Oopsdex can check.")
		dashboard.Note(stdout, "Tests and installed packages are left out.")
	default:
		printCheck(stdout, report, nil)
	}
	return brokenPlugins(report, code, stderr)
}
