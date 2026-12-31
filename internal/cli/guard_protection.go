package cli

import (
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"

	"github.com/ultradevx/oopsdex/internal/dashboard"
	"github.com/ultradevx/oopsdex/internal/guard"
	"github.com/ultradevx/oopsdex/internal/handbook"
)

var stateIcons = map[guard.State]string{guard.StateOn: "✓", guard.StateOff: "!", guard.StateOld: "!", guard.StateUnknown: "?"}

// protection says what this computer does to protect itself, and how to turn on what is missing. With the name of
// one thing, like "firewall", it only shows this one, and always its steps.
func (t guardTask) protection() (int, error) {
	only, stdout := t.name, t.stdout
	if only != "" && !slices.Contains(handbook.GuideThings, only) {
		return 0, fmt.Errorf("--protection doesn't know %q. It knows %s", only, strings.Join(handbook.GuideThings, ", "))
	}
	checks := t.c.Protection(t.ctx, t.guides)
	if only != "" {
		checks = slices.DeleteFunc(checks, func(c guard.Check) bool { return c.ID != only })
		if len(checks) == 0 {
			return 0, fmt.Errorf("this system has no %q that Oopsdex can look at", only)
		}
	}
	code := exitOK
	if len(checks) == 0 || slices.ContainsFunc(checks, func(c guard.Check) bool { return c.State != guard.StateOn }) {
		code = exitProblem
	}
	if t.asJSON {
		return code, protectionJSON(stdout, checks, t.guides)
	}
	fmt.Fprintf(stdout, "Protection of this computer\n\n")
	for _, c := range checks {
		fmt.Fprintf(stdout, "%s %s: %s\n", stateIcons[c.State], c.Name, c.Text)
		if c.Reason != "" {
			printText(stdout, c.Reason)
		}
		if c.State == guard.StateUnknown && c.Guide != nil && only == "" {
			dashboard.Command(stdout, "oopsdex guard --protection "+c.ID)
		}
	}
	if only == "" {
		fmt.Fprintf(stdout, "\n%s\n", guard.ProtectionAbout(checks))
	}
	for _, c := range checks {
		if c.Guide != nil && (c.NeedsYou() || only != "") {
			printGuide(stdout, c.Guide)
		}
		if g := c.ScannerGuide(t.guides); g != nil && only != "" {
			printGuide(stdout, g)
		}
	}
	fmt.Fprintln(stdout, "\nOopsdex only looked. It changed nothing, and sent nothing.")
	return code, nil
}

// opened says what to do after malware ran. The name is one of the kinds in the handbook, or the name that an
// antivirus program gave. Somebody who needs this has no time for a mistake in the name, so it always gives
// steps.
func (t guardTask) opened() (int, error) {
	stdout, kind := t.stdout, kindOf(t.families, t.name)
	guide := handbook.OpenedGuide(t.guides, kind)
	if guide == nil {
		return 0, errors.New("the handbook has no steps for this")
	}
	if t.asJSON {
		return exitOK, writeJSON(stdout, struct {
			Kind  string     `json:"kind"`
			Guide *jsonGuide `json:"guide"`
		}{guide.About(), guideJSON(guide)})
	}
	if kind == "" {
		if t.name != "" && t.name != handbook.GuideOther {
			fmt.Fprintf(stdout, "Oopsdex doesn't know what %s does, so these steps are for every kind of malware.\n", printable(t.name))
		}
		fmt.Fprintln(stdout, "If you know what it was, there are better steps, like: oopsdex guard --opened stealer")
		for _, k := range handbook.FamilyKinds {
			fmt.Fprintf(stdout, "   %-11s %s\n", k.ID, k.Title)
		}
	}
	printGuide(stdout, guide)
	return exitOK, nil
}

// jsonProtection is the --json format of guard --protection. Other tools depend on it: add fields freely, but don't
// rename or remove any.
type jsonProtection struct {
	About  string              `json:"about"`
	Checks []jsonComputerCheck `json:"checks"`
}

type jsonComputerCheck struct {
	ID     string      `json:"id"`
	Name   string      `json:"name"`
	State  guard.State `json:"state"` // "on", "off", "old" or "unknown", which is never the same as off
	Text   string      `json:"text"`
	Reason string      `json:"reason,omitempty"`
	Guide  *jsonGuide  `json:"guide,omitempty"`
	// ScannerGuide is only there if the antivirus program can't be asked about a file, like on macOS.
	ScannerGuide *jsonGuide `json:"scanner_guide,omitempty"`
}

func protectionJSON(w io.Writer, checks []guard.Check, guides []handbook.Guide) error {
	out := jsonProtection{About: guard.ProtectionAbout(checks), Checks: []jsonComputerCheck{}}
	for _, c := range checks {
		out.Checks = append(out.Checks, jsonComputerCheck{c.ID, c.Name, c.State, c.Text, c.Reason, guideJSON(c.Guide), guideJSON(c.ScannerGuide(guides))})
	}
	return writeJSON(w, out)
}
