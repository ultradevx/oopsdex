package cli

import (
	"encoding/json"
	"fmt"
	"io"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/ultradevx/oopsdex/internal/check"
	"github.com/ultradevx/oopsdex/internal/explain"
	"github.com/ultradevx/oopsdex/internal/handbook"
	"github.com/ultradevx/oopsdex/internal/news"
	"github.com/ultradevx/oopsdex/internal/outage"
	"github.com/ultradevx/oopsdex/internal/packages"
	"github.com/ultradevx/oopsdex/internal/project"
	"github.com/ultradevx/oopsdex/internal/update"
	"github.com/ultradevx/oopsdex/internal/versions"
	"github.com/ultradevx/oopsdex/internal/watch"
)

// A doctorLine is the result of one area. The command shows the details.
type doctorLine struct {
	Area    string `json:"area"`
	Status  string `json:"status"` // ok, warning, problem or skipped
	Summary string `json:"summary"`
	Command string `json:"command,omitempty"`
}

// A doctorLog is one known error in a log, for --json. A program like the VS Code extension
// can list all of them with it, and open the log at the line.
type doctorLog struct {
	File  string `json:"file"` // relative to the project, with "/"
	ID    string `json:"id"`
	Title string `json:"title"`
	Line  int    `json:"line,omitempty"` // the last one with this error, or 0 if only the end of a big log was read
	Count int    `json:"count"`
}

const (
	statusOK      = "ok"
	statusWarning = "warning"
	statusProblem = "problem"
	statusSkipped = "skipped"
)

// doctor is what "oopsdex doctor" needs from outside, so tests can give their own.
type doctor struct {
	entries    []handbook.Entry
	checks     []handbook.Check
	services   []handbook.Service
	program    update.Program
	releases   string
	advisories packages.Sources
	news       string
	status     func([]outage.Detection) []outage.Result // nil = ask the status pages
}

// runDoctor looks at a project from every side that Oopsdex knows, and says in one line per
// area whether it is fine, and which command shows more. With --offline, it skips what needs
// the internet. It never changes anything.
func runDoctor(args []string, d doctor, stdout io.Writer) (int, error) {
	args, exclude, err := takeExclude(args)
	if err != nil {
		return 0, err
	}
	var offline, markdown bool
	args = takeFlags(args, map[string]*bool{"--offline": &offline, "--markdown": &markdown})
	folder, asJSON, err := folderAndJSON("doctor", args)
	if err != nil {
		return 0, err
	}
	if markdown && asJSON {
		return 0, fmt.Errorf("--markdown and --json cannot be used together")
	}
	// The commands in the lines must work where the person is now.
	in := ""
	if folder != "." {
		in = " " + quoteArg(folder, runtime.GOOS)
	}

	frameworks, err := project.Frameworks(folder, exclude)
	if err != nil {
		return 0, err
	}
	logLine, logs := doctorLogs(folder, exclude, d.entries)
	lines := []doctorLine{
		doctorCode(folder, exclude, d.checks, in),
		logLine,
		doctorAddresses(folder, exclude, d.services, in),
	}
	online := []func() doctorLine{
		func() doctorLine { return doctorPackages(folder, d.advisories, in) },
		func() doctorLine { return doctorVersions(folder, exclude, frameworks, d.news, in) },
		func() doctorLine { return doctorServices(folder, d.status, in) },
		func() doctorLine { return doctorUpdate(d.program, d.releases) },
	}
	names := []string{"Packages", "Versions", "Services", "Oopsdex"}
	results := make([]doctorLine, len(online))
	var wg sync.WaitGroup
	for i, check := range online {
		if offline {
			results[i] = doctorLine{Area: names[i], Status: statusSkipped, Summary: "needs the internet, left out because of --offline"}
			continue
		}
		wg.Add(1)
		go func() {
			defer wg.Done()
			results[i] = check()
		}()
	}
	wg.Wait()
	lines = append(lines, results...)

	code := exitOK
	if slices.ContainsFunc(lines, func(l doctorLine) bool { return l.Status == statusProblem }) {
		code = exitProblem
	} else if foundNothing(lines) {
		code = exitFailure

	}
	abs, _ := filepath.Abs(folder)
	title := filepath.Base(abs)
	if asJSON {
		enc := json.NewEncoder(stdout)
		enc.SetEscapeHTML(false)
		enc.SetIndent("", "  ")
		return code, enc.Encode(map[string]any{"project": title, "frameworks": nonNil(frameworks), "areas": lines, "logs": logs})
	}
	if len(frameworks) > 0 {
		title += ": " + strings.Join(frameworks, ", ")
	}
	// The names of files and folders come from the project.
	title = printable(title)
	for i := range lines {
		lines[i].Summary, lines[i].Command = printable(lines[i].Summary), printable(lines[i].Command)
	}
	if markdown {
		printDoctorMarkdown(stdout, title, lines)
	} else {
		printDoctor(stdout, title, lines)
	}
	return code, nil
}

func doctorCode(folder string, exclude project.Exclude, checks []handbook.Check, in string) doctorLine {
	line := doctorLine{Area: "Code", Command: "oopsdex check" + in}
	report, err := check.ProjectExcept(folder, exclude, checks)
	switch {
	case err != nil:
		return failedLine(line, err)
	case report.Files == 0:
		line.Status, line.Summary, line.Command = statusSkipped, "found no code that Oopsdex can check", ""
	case len(report.Findings) == 0:
		line.Status, line.Summary, line.Command = statusOK, "no possible security problems in "+plural(report.Files, "file"), ""
	default:
		places := 0
		for _, f := range report.Findings {
			places += len(f.Places)
		}
		line.Status = statusProblem
		line.Summary = fmt.Sprintf("%s: %s", plural(places, "possible security problem"), report.Findings[0].Check.Title)
		if len(report.Findings) > 1 {
			line.Summary += ", and " + plural(len(report.Findings)-1, "more kind")
		}
	}
	return line
}

func doctorLogs(folder string, exclude project.Exclude, entries []handbook.Entry) (doctorLine, []doctorLog) {
	line, found := doctorLine{Area: "Logs"}, []doctorLog{}
	report, err := explain.Project(folder, exclude, entries)
	if err != nil {
		return failedLine(line, err), found
	}
	if len(report.Logs) == 0 {
		line.Status, line.Summary = statusSkipped, "found no logs in the project"
		return line, found
	}
	var withErrors []explain.ProjectLog
	known := map[string]bool{}
	for _, l := range report.Logs {
		if len(l.Report.Findings) > 0 {
			withErrors = append(withErrors, l)
			for _, f := range l.Report.Findings {
				known[f.Entry.ID] = true
				one := doctorLog{File: l.File, ID: f.Entry.ID, Title: f.Entry.Title, Line: f.LastLine, Count: f.Count}
				if l.Cut {
					one.Line = 0
				}
				found = append(found, one)
			}
		}
	}
	if len(withErrors) == 0 {
		line.Status, line.Summary = statusOK, "no known errors in "+plural(len(report.Logs), "log")
		return line, found
	}
	// Errors in a log can be old, so they are a warning: the command says when each happened.
	newest := withErrors[0] // the logs come newest first
	line.Status = statusWarning
	line.Summary = fmt.Sprintf("%s in %s", plural(len(known), "known error"), newest.File)
	if len(withErrors) > 1 {
		line.Summary = fmt.Sprintf("%s in %s, the newest is %s", plural(len(known), "known error"), plural(len(withErrors), "log"), newest.File)
	}
	line.Command = "oopsdex explain " + quoteArg(filepath.Join(folder, filepath.FromSlash(newest.File)), runtime.GOOS)
	return line, found
}

func doctorAddresses(folder string, exclude project.Exclude, services []handbook.Service, in string) doctorLine {
	line := doctorLine{Area: "Addresses", Command: "oopsdex watch" + in}
	report, err := watch.ProjectExcept(folder, exclude, services)
	switch {
	case err != nil:
		return failedLine(line, err)
	case report.Files == 0:
		line.Status, line.Summary, line.Command = statusSkipped, "found no code that Oopsdex can check", ""
	case len(report.Addresses) == 0:
		line.Status, line.Summary, line.Command = statusOK, "the code talks to no outside address", ""

	default:
		look := 0
		for _, a := range report.Addresses {
			if a.Group == watch.Suspect {
				look++
			}
		}
		if look == 0 {
			line.Status, line.Summary, line.Command = statusOK, plural(len(report.Addresses), "outside address")+", none to look at", ""
		} else {
			line.Status, line.Summary = statusWarning, fmt.Sprintf("%s, %d to look at", plural(len(report.Addresses), "outside address"), look)
		}
	}
	return line
}

func doctorPackages(folder string, sources packages.Sources, in string) doctorLine {
	line := doctorLine{Area: "Packages", Command: "oopsdex packages" + in}
	list, err := packages.Read(folder)
	switch {
	case err != nil:
		return failedLine(line, err)
	case len(list.Files) == 0:
		line.Status, line.Summary, line.Command = statusSkipped, "found no list of installed packages", ""
		return line
	case len(list.Packages) == 0:
		line.Status, line.Summary = statusSkipped, "the lists of packages have no exact versions to check"
		return line
	}
	results, err := packages.Ask(sources, list.Packages)
	if err != nil {
		line.Status, line.Summary = statusSkipped, "couldn't ask the lists of security problems: "+short(err)
		return line
	}
	if len(results) == 0 {
		line.Status, line.Summary, line.Command = statusOK, "no known security problems in "+plural(len(list.Packages), "package"), ""
		return line
	}
	line.Status = statusProblem
	worst := results[0] // the worst comes first
	line.Summary = fmt.Sprintf("%s with known security problems, like %s %s", plural(len(results), "package"), worst.Name, worst.Version)
	return line
}

func doctorVersions(folder string, exclude project.Exclude, frameworks []string, address, in string) doctorLine {
	line := doctorLine{Area: "Versions", Command: "oopsdex check --online" + in}
	used, err := versions.Read(folder, exclude)
	if err != nil {
		return failedLine(line, err)
	}
	used = versions.WithInstalled(used, frameworks)
	if len(used) == 0 {
		line.Status, line.Summary, line.Command = statusSkipped, "found no versions of languages or databases", ""
		return line
	}
	found, err := news.Load(address)
	if err != nil {
		line.Status, line.Summary = statusSkipped, "couldn't get our security news: "+short(err)
		return line
	}
	compared := compareVersions(used, found, time.Now())
	var names, bad []string
	problems := false
	for _, v := range compared {
		if !v.known {
			continue // our news don't know it, so nothing can be said about it
		}
		name := v.Product + " " + v.Number
		names = append(names, name)
		if !v.bad() {
			continue
		}
		if len(v.Problems) > 0 {
			problems = true
			bad = append(bad, name+" has known security problems")
		} else {
			bad = append(bad, name+" gets no more security fixes")
		}
	}
	switch {
	case len(names) == 0:
		line.Status, line.Summary, line.Command = statusSkipped, "our security news don't know the versions that the project uses", ""
	case len(bad) == 0:
		line.Status, line.Summary, line.Command = statusOK, strings.Join(names, ", ")+": supported, without known problems", ""
	case problems:
		line.Status, line.Summary = statusProblem, andMore(bad)
	default:
		line.Status, line.Summary = statusWarning, andMore(bad)
	}
	return line
}

func doctorServices(folder string, status func([]outage.Detection) []outage.Result, in string) doctorLine {
	line := doctorLine{Area: "Services", Command: "oopsdex scan" + in}
	found, err := outage.Scan(folder)
	if err != nil {
		return failedLine(line, err)
	}
	if len(found) == 0 {
		line.Status, line.Summary, line.Command = statusSkipped, "the project uses no service that Oopsdex knows", ""
		return line
	}
	var down, slow, up, unknown []string
	if status == nil {
		status = outage.Check
	}
	for _, r := range status(found) {
		switch r.Indicator {
		case "major", "critical":
			down = append(down, r.Name)
		case "minor":
			slow = append(slow, r.Name)
		case "none":
			up = append(up, r.Name)
		default:
			unknown = append(unknown, r.Name)
		}
	}
	switch {
	case len(down) > 0:
		line.Status, line.Summary = statusProblem, listOf(down)+" "+isAre(down)+" down"
	case len(slow) > 0:
		line.Status, line.Summary = statusWarning, listOf(slow)+" "+hasHave(slow)+" problems"
	case len(up) == 0:
		line.Status, line.Summary = statusSkipped, "couldn't reach the status pages of "+listOf(unknown)
	default:
		line.Status, line.Summary, line.Command = statusOK, listOf(up)+" "+isAre(up)+" up", ""
	}
	return line
}

func doctorUpdate(p update.Program, releases string) doctorLine {
	line := doctorLine{Area: "Oopsdex", Command: "oopsdex update"}
	newest, err := update.Newest(releases)
	if err != nil {
		line.Status, line.Summary = statusSkipped, "couldn't find out the newest version: "+short(err)
		return line
	}
	order, known := update.Compare(p.Version, newest)
	// Go gives a copy built from code between two releases a version like
	// v0.14.1-0.20261227145035-0963d35b414a, which is not an older release.
	fromCode := strings.Contains(p.Version, "-0.") || strings.HasSuffix(p.Version, "+dirty")
	switch {
	case !known || fromCode:
		line.Status, line.Summary, line.Command = statusOK, "you built this copy from the code. The newest release is "+newest, ""
	case order < 0:
		line.Status, line.Summary = statusWarning, fmt.Sprintf("you have %s, and %s is out", p.Version, newest)
	default:
		line.Status, line.Summary, line.Command = statusOK, "you have the newest version, "+p.Version, ""
	}
	return line
}

func failedLine(line doctorLine, err error) doctorLine {
	line.Status, line.Summary = statusSkipped, "couldn't look: "+short(err)
	return line
}

// short keeps the first line of an error, so a line of the report stays one line.
func short(err error) string {
	text, _, _ := strings.Cut(err.Error(), "\n")
	return text
}

func andMore(list []string) string {
	if len(list) == 1 {
		return list[0]
	}
	return fmt.Sprintf("%s, and %d more", list[0], len(list)-1)
}

func listOf(names []string) string {
	switch len(names) {
	case 1:
		return names[0]
	case 2:
		return names[0] + " and " + names[1]
	}
	return strings.Join(names[:len(names)-1], ", ") + " and " + names[len(names)-1]
}

func isAre(list []string) string {
	if len(list) == 1 {
		return "is"
	}
	return "are"
}

func hasHave(list []string) string {
	if len(list) == 1 {
		return "has"
	}
	return "have"
}

// quoteArg writes a path so that the command can be copied. A project from the internet can
// have a file called x$(whoami).log, and that must not start anything.
func quoteArg(path, system string) string {
	switch {
	case system != "windows":
		return update.Quote(path)
	case plainOnWindows.MatchString(path):
		return path
	}
	// The old command prompt doesn't know single quotes. PowerShell reads $ and curly quotes
	// even between double ones, if there is no ` in front.
	return `"` + readByPowerShell.ReplaceAllString(path, "`$0") + `"`
}

var (
	plainOnWindows   = regexp.MustCompile(`^[A-Za-z0-9/\\:._~-]+$`)
	readByPowerShell = regexp.MustCompile("[$`“”„]")
)

func nonNil(list []string) []string {
	if list == nil {
		return []string{}
	}
	return list
}

// foundNothing says whether every look at the project was left out. The line about Oopsdex itself
// doesn't count, because it isn't about the project.
func foundNothing(lines []doctorLine) bool {
	return !slices.ContainsFunc(lines, func(l doctorLine) bool { return l.Area != "Oopsdex" && l.Status != statusSkipped })
}

var doctorIcons = map[string]string{statusOK: "✓", statusWarning: "!", statusProblem: "✗", statusSkipped: "–"}

func printDoctorMarkdown(w io.Writer, title string, lines []doctorLine) {
	// A file name can contain a pipe or a line break. Keep it in one cell.
	text := strings.NewReplacer(
		"\r\n", " ", "\r", " ", "\n", " ", "|", "\\|", "\\", "&#92;",
		"&", "&amp;", "<", "&lt;", ">", "&gt;", "`", "\\`",
		"[", "\\[", "*", "\\*", "_", "\\_", "~", "\\~",
	).Replace
	fmt.Fprintf(w, "### %s\n\n", text(title))
	fmt.Fprintln(w, "| Status | Area | Finding | Command |")
	fmt.Fprintln(w, "| --- | --- | --- | --- |")
	for _, l := range lines {
		fmt.Fprintf(w, "| %s | %s | %s | %s |\n", doctorIcons[l.Status], text(l.Area), text(l.Summary), text(l.Command))
	}
}

// wrapWords splits a text into lines of at most this many letters, if its words allow it.
func wrapWords(text string, most int) []string {
	lines := []string{""}
	for _, word := range strings.Fields(text) {
		last := &lines[len(lines)-1]
		switch {
		case *last == "":
			*last = word
		case len([]rune(*last))+1+len([]rune(word)) <= most:
			*last += " " + word
		default:
			lines = append(lines, word)
		}
	}
	return lines
}

func printDoctor(w io.Writer, title string, lines []doctorLine) {
	fmt.Fprintf(w, "%s\n\n", title)
	count := map[string]int{}
	for _, l := range lines {
		count[l.Status]++
		summary := wrapWords(l.Summary, 75)
		fmt.Fprintf(w, "%s %-10s %s\n", doctorIcons[l.Status], l.Area, summary[0])
		for _, more := range summary[1:] {
			fmt.Fprintf(w, "  %-10s %s\n", "", more)
		}
		if l.Command != "" && l.Status != statusOK && l.Status != statusSkipped {
			fmt.Fprintf(w, "  %-10s → %s\n", "", l.Command)
		}
	}
	fmt.Fprintln(w)
	switch {
	case foundNothing(lines):
		fmt.Fprintln(w, "Oopsdex found nothing to look at here. Is this the folder of your project?")
	case count[statusProblem]+count[statusWarning] == 0:
		fmt.Fprintln(w, "Everything that Oopsdex can look at is fine.")
	default:
		var parts []string
		if n := count[statusProblem]; n > 0 {
			parts = append(parts, plural(n, "problem"))
		}
		if n := count[statusWarning]; n > 0 {
			parts = append(parts, plural(n, "warning"))
		}
		fmt.Fprintf(w, "%s. The command below each one shows the details.\n", strings.Join(parts, " and "))
	}
}
