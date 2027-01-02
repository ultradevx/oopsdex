package cli

import (
	"fmt"
	"io"
	"strings"

	"github.com/ultradevx/oopsdex/internal/check"
	"github.com/ultradevx/oopsdex/internal/explain"
	"github.com/ultradevx/oopsdex/internal/handbook"
	"github.com/ultradevx/oopsdex/internal/logs"
)

// The texts of the MCP server. An AI tool reads them, and no person in a terminal. bot/mcp.js writes the same ones, so
// they change together.

func mcpReport(w io.Writer, r explain.Report) {
	for i, f := range r.Findings {
		if i > 0 {
			fmt.Fprintln(w)
		}
		fmt.Fprintf(w, "❌ %s\n   %s\n   (%s)\n\n", f.Entry.Title, f.Text, where(f))
		mcpSections(w, "Cause", f.Entry.Cause, handbook.WithLabels(f.Entry.Fix, f.Entry.Tests), f.Entry.Links)
	}
	printRest(w, r, true)
}

func mcpCheck(w io.Writer, r check.Report, frameworks []string) {
	if len(frameworks) > 0 {
		fmt.Fprintln(w, "Found:", strings.Join(frameworks, ", "))
	}
	kind := "code file"
	if r.Staged > 0 {
		kind = "staged code file"
	}
	fmt.Fprintf(w, "Read %s. Tests and installed packages are left out.\n", plural(r.Files, kind))
	if r.Others > 0 {
		fmt.Fprintf(w, "Looked for passwords and keys in %s too.\n", plural(r.Others, "other file"))
	}
	fmt.Fprintln(w)

	places, fixes := 0, 0
	for _, f := range r.Findings {
		places += len(f.Places)
		fmt.Fprintf(w, "⚠️  Possible problem: %s\n", f.Check.Title)
		for i, p := range f.Places {
			if p.Fix != nil {
				fixes++
			}
			if i >= maxPlaces {
				continue
			}
			fmt.Fprintf(w, "   %s:%d\n", printable(p.File), p.Line)
			fmt.Fprintf(w, "     %s\n", p.Text)
			if p.From > 0 {
				fmt.Fprintf(w, "     A visitor can choose the value. It comes from line %d.\n", p.From)
			}
			if p.Fix != nil {
				fmt.Fprintf(w, "     Fix it: %s\n", logs.Excerpt([]byte(strings.TrimSpace(p.Fix.New))))
			}
		}
		if len(f.Places) > maxPlaces {
			fmt.Fprintf(w, "   … and %s (--json shows all)\n", plural(len(f.Places)-maxPlaces, "more place"))
		}
		fmt.Fprintln(w)
		mcpSections(w, "Risk", f.Check.Risk, handbook.WithLabels(f.Check.Fix, f.Check.Tests), f.Check.Links)
		fmt.Fprintln(w)
	}

	if len(r.Unread) > 0 {
		fmt.Fprintf(w, "Couldn't read %s, for example %s.\n\n", plural(len(r.Unread), "file or folder"), printable(r.Unread[0]))
	}
	if len(r.Unclear) > 0 {
		fmt.Fprintf(w, "Couldn't check the settings in %s:\n", plural(len(r.Unclear), "YAML file"))
		for _, u := range r.Unclear[:min(len(r.Unclear), maxPlaces)] {
			fmt.Fprintf(w, "   %s: %s\n", printable(u.File), printable(u.Reason))
		}
		if len(r.Unclear) > maxPlaces {
			fmt.Fprintf(w, "   … and %s\n", plural(len(r.Unclear)-maxPlaces, "more file"))
		}
		fmt.Fprintln(w)
	}
	if len(r.Findings) == 0 {
		fmt.Fprintln(w, "No known problems found. That doesn't prove the project is secure: Oopsdex only")
		fmt.Fprintln(w, "finds the patterns in its handbook.")
		return
	}
	// The end is what people see first after a long result, so it says everything once more.
	fmt.Fprintf(w, "%s in %s:\n\n", plural(len(r.Findings), "possible problem"), plural(places, "place"))
	for _, f := range r.Findings {
		fmt.Fprintf(w, "%6s  %s\n", thousands(len(f.Places)), f.Check.Title)
	}
	fmt.Fprintln(w, "\nOopsdex reads most code line by line, so some of them can be fine. Look at each one.")
	fmt.Fprintln(w, "To hide one that is fine, add this comment to its line: oopsdex:ignore and the reason")
	if fixes > 0 && r.Staged == 0 {
		fmt.Fprintf(w, "\nOopsdex can fix %s by itself: oopsdex check --fix\n", plural(fixes, "place"))
		fmt.Fprintln(w, "Only show the changes: oopsdex check --fix --dry-run")
	}
}

func mcpCheckEntry(w io.Writer, c *handbook.Check) {
	fmt.Fprintf(w, "%s\n(%s)\n\n", c.Title, c.ID)
	if strings.Contains(c.Unsafe[0]+c.Safe[0], "\n") { // a part of a file
		indent := func(text string) string { return "      " + strings.ReplaceAll(text, "\n", "\n      ") }
		fmt.Fprintf(w, "   Unsafe:\n%s\n   Safe:\n%s\n\n", indent(c.Unsafe[0]), indent(c.Safe[0]))
	} else {
		fmt.Fprintf(w, "   Unsafe: %s\n   Safe:   %s\n\n", c.Unsafe[0], c.Safe[0])
	}
	mcpSections(w, "Risk", c.Risk, handbook.WithLabels(c.Fix, c.Tests), c.Links)
}

func mcpEntry(w io.Writer, e *handbook.Entry) {
	fmt.Fprintf(w, "%s\n(%s)\n\n   Example: %s\n\n", e.Title, e.ID, e.Examples[0])
	mcpSections(w, "Cause", e.Cause, handbook.WithLabels(e.Fix, e.Tests), e.Links)
}

func mcpSections(w io.Writer, name, text, fix string, links []string) {
	part := func(name, text string) {
		fmt.Fprintf(w, "   %s:\n", name)
		for _, line := range strings.Split(text, "\n") {
			if strings.HasPrefix(strings.TrimSpace(line), "```") {
				continue // these lines only matter on GitHub
			}
			fmt.Fprintln(w, strings.TrimRight("     "+line, " "))
		}
	}
	part(name, text)
	fmt.Fprintln(w)
	part("Fix", fix)
	if len(links) > 0 {
		fmt.Fprintln(w)
		part("More", strings.Join(links, "\n"))
	}
}
