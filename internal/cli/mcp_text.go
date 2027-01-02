package cli

import (
	"fmt"
	"io"
	"slices"
	"strings"

	"github.com/ultradevx/oopsdex/internal/check"
	"github.com/ultradevx/oopsdex/internal/explain"
	"github.com/ultradevx/oopsdex/internal/handbook"
	"github.com/ultradevx/oopsdex/internal/logs"
	"github.com/ultradevx/oopsdex/internal/packages"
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

func mcpService(w io.Writer, s *handbook.Service) {
	fmt.Fprintf(w, "%s\n(%s)\n\n", s.Title, s.ID)
	fmt.Fprintf(w, "   For:       %s\n   Addresses: %s\n", s.About, strings.Join(s.Hosts, ", "))
	if s.Warning != "" {
		fmt.Fprintf(w, "\n   ⚠️  %s\n", s.Warning)
	}
	if s.Shared {
		fmt.Fprintln(w, "\n   Anybody can get an address or an account there.")
	}
	fmt.Fprintln(w)
	mcpPart(w, "More", strings.Join(s.Links, "\n"))
}

func mcpChange(w io.Writer, c *handbook.Change) {
	fmt.Fprintf(w, "%s\n(%s)\n\n", c.Title, c.ID)
	fmt.Fprintf(w, "   From %s to %s, without an error. It can happen in %s.\n\n", c.Old, c.New, strings.Join(c.Hits, ", "))
	for _, part := range [][2]string{{"What happens", c.Happens}, {"Example", c.Example}, {"Why it changed", c.Why}, {"Fix", handbook.WithLabels(c.Fix, c.Tests)}} {
		mcpPart(w, part[0], part[1])
		fmt.Fprintln(w)
	}
	mcpPart(w, "More", strings.Join(c.Links, "\n"))
}

func mcpSections(w io.Writer, name, text, fix string, links []string) {
	mcpPart(w, name, text)
	fmt.Fprintln(w)
	mcpPart(w, "Fix", fix)
	if len(links) > 0 {
		fmt.Fprintln(w)
		mcpPart(w, "More", strings.Join(links, "\n"))
	}
}

func mcpPart(w io.Writer, name, text string) {
	fmt.Fprintf(w, "   %s:\n", name)
	for _, line := range strings.Split(text, "\n") {
		if strings.HasPrefix(strings.TrimSpace(line), "```") {
			continue // these lines only matter on GitHub
		}
		fmt.Fprintln(w, strings.TrimRight("     "+line, " "))
	}
}

// mcpPackageList says what was found in the project, and what is sent.
func mcpPackageList(w io.Writer, l packages.List) {
	fmt.Fprintf(w, "Found %s of packages: %s\n", plural(len(l.Files), "list"), someFiles(l.Files))
	fmt.Fprintln(w, "Lists in folders for tests are left out.")
	if n := len(l.Packages); n > 0 {
		who, gets := "OSV.dev", "It gets"
		if slices.ContainsFunc(l.Packages, func(p packages.Package) bool { return p.Ecosystem == "Packagist" }) {
			who, gets = "OSV.dev and Packagist", "They get"
		}
		fmt.Fprintf(w, "Asking %s about %s. %s the names and versions, and nothing else.\n", who, plural(n, "package"), gets)
	}
	if l.Elsewhere > 0 {
		fmt.Fprintf(w, "Left out, and not sent: %s from another place, like a private registry.\n", plural(l.Elsewhere, "package"))
	}
	if l.Unclear > 0 {
		fmt.Fprintf(w, "Left out: %s without an exact version.\n", plural(l.Unclear, "package"))
	}
	if len(l.Direct) > 0 {
		fmt.Fprintf(w, "Not in %s: the packages that your packages need.\n", someFiles(l.Direct))
		fmt.Fprintln(w, "To check them too, run this next to it first: go mod tidy -go=1.17")
	}
	fmt.Fprintln(w)
}

// mcpPackages shows the packages with problems. all says where the ones are that don't
// fit, like "--json shows all".
func mcpPackages(w io.Writer, l packages.List, results []packages.Result, all string) {
	problems := 0
	for i, r := range results {
		problems += len(r.Problems)
		if i < maxPackages {
			mcpPackage(w, r, all)
		}
	}
	if more := len(results) - maxPackages; more > 0 {
		fmt.Fprintf(w, "… and %s (%s)\n\n", plural(more, "more package"), all)
	}
	if len(results) == 0 {
		fmt.Fprintf(w, "No known security problems in %s. That doesn't prove they are secure:\n", plural(len(l.Packages), "package"))
		fmt.Fprintln(w, "the lists only have the problems that somebody found and reported.")
		return
	}
	fmt.Fprintf(w, "%s in %d of %s.\n\n",
		plural(problems, "known security problem"), len(results), plural(len(l.Packages), "package"))
	fmt.Fprintln(w, "- Begin with the critical and high ones. Your app may not use the part with the problem.")
	fmt.Fprintln(w, "- Run your tests after an update.")
	fmt.Fprintln(w, "- If a version stays the same, your project or another package asks for exactly that one.")
	fmt.Fprintln(w, "  Change that first.")
}

func mcpPackage(w io.Writer, r packages.Result, all string) {
	fmt.Fprintf(w, "⚠️  %s %s: %s\n", printable(r.Name), printable(r.Version), plural(len(r.Problems), "known security problem"))
	fmt.Fprintf(w, "   %s\n\n", someFiles(r.Files))
	for i, p := range r.Problems {
		if i == maxProblems {
			fmt.Fprintf(w, "     … and %d more (%s)\n", len(r.Problems)-i, all)
			break
		}
		fmt.Fprintf(w, "     %-8s  %s\n               %s\n", p.Severity, shorten(printable(p.Title), maxTitle), printable(p.Link))
		if line := useLine(r.Ecosystem, p); line != "" {
			fmt.Fprintf(w, "               %s\n", line)
		}
	}
	fmt.Fprintln(w)
	fmt.Fprintln(w, "   Fix:")
	fix := r.Fix()
	for _, line := range slices.Concat(strings.Split(fix.Todo, "\n"), fix.Updates, []string{fix.Else}) {
		if line != "" {
			fmt.Fprintf(w, "     %s\n", printable(line))
		}
	}
	fmt.Fprintln(w)
}
