package cli

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"slices"
	"strings"

	"github.com/ultradevx/oopsdex/internal/dashboard"
	"github.com/ultradevx/oopsdex/internal/guard"
	"github.com/ultradevx/oopsdex/internal/handbook"
)

var stateIcons = map[guard.State]string{guard.StateOn: "✓", guard.StateOff: "!", guard.StateOld: "!", guard.StateUnknown: "?"}

// runGuardProtection says what this computer does to protect itself, and how to turn on what is missing. With
// the name of one thing, like "firewall", it only shows this one, and always its steps.
func runGuardProtection(args []string, c *Computer, book fs.FS, stdout io.Writer) (int, error) {
	var asked, asJSON bool
	only := ""
	for _, a := range takeFlags(args, map[string]*bool{"--protection": &asked, "--json": &asJSON}) {
		switch {
		case strings.HasPrefix(a, "-"):
			return 0, fmt.Errorf("--protection and %s don't work together", a)
		case only != "" || !slices.Contains(handbook.GuideThings, a):
			return 0, fmt.Errorf("--protection doesn't know %q. It knows %s", a, strings.Join(handbook.GuideThings, ", "))
		}
		only = a
	}
	guides, err := handbook.LoadGuides(book)
	if err != nil {
		return 0, err
	}
	if c == nil {
		if c, err = thisComputer(); err != nil {
			return 0, err
		}
	}
	checks := c.Protection(context.Background(), guides)
	if only != "" {
		checks = slices.DeleteFunc(checks, func(c guard.Check) bool { return c.ID != only })
		if len(checks) == 0 {
			return 0, fmt.Errorf("this system has no %q that Oopsdex can look at", only)
		}
	}
	code := exitOK
	if slices.ContainsFunc(checks, func(c guard.Check) bool { return c.State != guard.StateOn }) {
		code = exitProblem
	}
	if asJSON {
		return code, protectionJSON(stdout, checks)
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
	}
	fmt.Fprintln(stdout, "\nOopsdex only looked. It changed nothing, and sent nothing.")
	return code, nil
}

// takeOpened takes --opened with its kind out of the arguments of guard. Without a kind, it is "".
func takeOpened(args []string) (kind string, rest []string, ok bool, err error) {
	for i := 0; i < len(args); i++ {
		value, has := strings.CutPrefix(args[i], "--opened=")
		if args[i] == "--opened" {
			value, has = "", true
			if i+1 < len(args) && !strings.HasPrefix(args[i+1], "--") {
				i++
				value = args[i]
			}
		}
		switch {
		case !has:
			rest = append(rest, args[i])
			continue
		case ok:
			return "", nil, false, errors.New("--opened takes one kind of malware at a time")
		}
		kind, ok = value, true
	}
	return kind, rest, ok, nil
}

// runGuardOpened says what to do after malware ran. kind is one of the kinds in the handbook, or the name that
// an antivirus program gave. Somebody who needs this has no time for a mistake in the name, so it always
// gives steps.
func runGuardOpened(kind string, args []string, book fs.FS, stdout io.Writer) (int, error) {
	asJSON := false
	for _, a := range takeFlags(args, map[string]*bool{"--json": &asJSON}) {
		if strings.HasPrefix(a, "-") {
			return 0, fmt.Errorf("--opened and %s don't work together", a)
		}
		return 0, fmt.Errorf(`--opened takes one kind of malware at a time, and %q is a second one. Does the name have a space? Then write it in "quotes"`, a)
	}
	guides, err := handbook.LoadGuides(book)
	if err != nil {
		return 0, err
	}
	name := kind
	known := slices.ContainsFunc(handbook.FamilyKinds, func(k struct{ ID, Title string }) bool { return k.ID == kind })
	if !known && kind != "" && kind != handbook.GuideOther {
		families, err := handbook.LoadFamilies(book)
		if err != nil {
			return 0, err
		}
		kind = handbook.ThreatKind(families, name)
		known = kind != ""
	}
	if !known {
		kind = handbook.GuideOther
	}
	guide := handbook.OpenedGuide(guides, kind)
	if guide == nil {
		return 0, errors.New("the handbook has no steps for this")
	}
	if asJSON {
		return exitOK, writeJSON(stdout, struct {
			Kind  string     `json:"kind"`
			Guide *jsonGuide `json:"guide"`
		}{guide.About(), guideJSON(guide)})
	}
	if !known {
		if name != "" && name != handbook.GuideOther {
			fmt.Fprintf(stdout, "Oopsdex doesn't know what %s does, so these steps are for every kind of malware.\n", printable(name))
		}
		fmt.Fprintln(stdout, "If you know what it was, there are better steps, like: oopsdex guard --opened stealer")
		for _, k := range handbook.FamilyKinds {
			fmt.Fprintf(stdout, "   %-11s %s\n", k.ID, k.Title)
		}
	}
	printGuide(stdout, guide)
	return exitOK, nil
}

// printGuide shows a guide with all its steps.
func printGuide(w io.Writer, g *handbook.Guide) {
	fmt.Fprintln(w)
	dashboard.Rule(w)
	title := g.Title
	if g.Version != "" {
		title += " (" + g.Version + ")"
	}
	dashboard.Heading(w, title)
	printText(w, g.Why)
	for i, s := range g.Steps {
		fmt.Fprintln(w)
		name := s.Title
		if !strings.HasSuffix(name, "?") {
			name += "."
		}
		if !dashboard.Markdown(w, fmt.Sprintf("%d. **%s** %s", i+1, name, s.Text)) {
			fmt.Fprintf(w, "     %d. %s %s\n", i+1, name, s.Text)
		}
		for command := range strings.SplitSeq(s.Commands, "\n") {
			if command != "" {
				dashboard.Command(w, "   "+command)
			}
		}
		if s.Link != "" {
			dashboard.Links(w, []string{"   " + s.Link})
		}
	}
}

// The --json formats of guard --protection and --opened. Other tools depend on them: add fields freely, but
// don't rename or remove any.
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
}

type jsonGuide struct {
	ID      string     `json:"id"`
	Title   string     `json:"title"`
	Version string     `json:"version,omitempty"` // the system whose buttons are in the steps
	Opens   string     `json:"opens,omitempty"`   // a page of the settings
	Why     string     `json:"why"`
	Steps   []jsonStep `json:"steps"`
	Links   []string   `json:"links"`
}

type jsonStep struct {
	Title    string `json:"title"`
	Text     string `json:"text"`
	Commands string `json:"commands,omitempty"`
	Link     string `json:"link,omitempty"`
	LinkName string `json:"link_name,omitempty"`
}

func guideJSON(g *handbook.Guide) *jsonGuide {
	if g == nil {
		return nil
	}
	out := &jsonGuide{ID: g.ID, Title: g.Title, Version: g.Version, Opens: g.Opens, Why: g.Why, Links: g.Links}
	for _, s := range g.Steps {
		out.Steps = append(out.Steps, jsonStep(s))
	}
	return out
}

func protectionJSON(w io.Writer, checks []guard.Check) error {
	out := jsonProtection{About: guard.ProtectionAbout(checks), Checks: []jsonComputerCheck{}}
	for _, c := range checks {
		out.Checks = append(out.Checks, jsonComputerCheck{c.ID, c.Name, c.State, c.Text, c.Reason, guideJSON(c.Guide)})
	}
	return writeJSON(w, out)
}

func writeJSON(w io.Writer, value any) error {
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	return enc.Encode(value)
}
