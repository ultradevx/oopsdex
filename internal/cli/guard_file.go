package cli

import (
	"fmt"
	"io"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/ultradevx/oopsdex/internal/dashboard"
	"github.com/ultradevx/oopsdex/internal/guard"
	"github.com/ultradevx/oopsdex/internal/handbook"
	"github.com/ultradevx/oopsdex/internal/redact"
)

// file says what a program file is before somebody starts it. It never starts it.
func (t guardTask) file() (int, error) {
	if !t.asJSON {
		sayFirst(t.stderr, "Your antivirus program looks at it too, if there is one. This can take a minute.")
	}
	p, err := t.examine("stopped before the end, so nobody knows anything about this file")
	if err != nil {
		return 0, err
	}
	code := exitOK
	if p.Result() != guard.NothingFound { // also if nobody scanned it: "guard --file x && ./x" must not start it then
		code = exitProblem
	}
	if t.asJSON {
		out := jsonOfProgram(t.hide, p)
		out.Opened, out.GetAntivirus = guideJSON(p.OpenedGuide(t.families, t.guides)), guideJSON(p.AntivirusGuide(t.guides))
		return code, writeJSON(t.stdout, out)
	}
	t.printProgram(p)
	return code, nil
}

// dotOf is the color for a result.
func dotOf(r guard.Result) dashboard.Dot {
	switch {
	case r.Warned():
		return dashboard.Bad
	case r == guard.NothingFound: // that doesn't prove anything
		return dashboard.Calm
	}
	return dashboard.Careful
}

// printAbout prints what a check found. The first sentence is the title.
func printAbout(w io.Writer, dot dashboard.Dot, text string) {
	first, rest, more := strings.Cut(strings.TrimSpace(text), ". ")
	if more {
		first += "."
	}
	dashboard.Title(w, dot, first)
	if more {
		dashboard.Quote(w, "  ", rest)
	}
}

// printProgram shows what Examine found.
func (t guardTask) printProgram(p guard.Program) {
	w, hide := t.stdout, t.hide
	dashboard.Title(w, dashboard.Calm, fmt.Sprintf("%s is %s, %s.", printable(p.Name), p.What(), sizeText(p.Size)))
	var facts []dashboard.Fact
	fact := func(name, text string) { facts = append(facts, dashboard.Fact{Name: name, Text: printable(text)}) }
	if p.Link != "" {
		fact("Leads to", p.File)
	}
	fact("Made by", p.Maker())
	fact("From", hide.Line(p.From()))
	if p.Main != "" {
		fact("Starts", filepath.Base(p.Main))
	}
	for i, command := range p.Shortcut.Commands() {
		label := "Starts"
		if i > 0 {
			label = "Or"
		}
		fact(label, hide.Line(command))
	}
	switch {
	case p.SHA256 != "" && p.Main != "":
		fact("SHA-256", fmt.Sprintf("%s (of %s)", p.SHA256, filepath.Base(p.Main)))
	case p.SHA256 != "":
		fact("SHA-256", p.SHA256)
	}
	if text := p.Macros.Text(); text != "" {
		fact("Macros", text)
	}
	dashboard.Facts(w, facts)

	fmt.Fprintln(w)
	printAbout(w, dotOf(p.Result()), printable(p.About()))
	for _, t := range p.Scan.Threats {
		fmt.Fprintln(w)
		dashboard.Title(w, dashboard.Bad, printable(t.Name))
		if t.Family == nil {
			dashboard.Note(w, "Our handbook doesn't have this name, or it can mean different malware.")
			continue
		}
		dashboard.Note(w, "This is "+t.Family.Title+", which is explained in our handbook:")
		fmt.Fprintln(w)
		dashboard.Part(w, "Why", t.Family.About)
		dashboard.LinkPart(w, "More", t.Family.Links[:1])
	}
	for _, warning := range p.Warnings {
		fmt.Fprintln(w)
		dashboard.Title(w, dashboard.Careful, warning.Title)
		if warning.Code != "" {
			dashboard.Quote(w, "  ", printable(hide.Line(warning.Code)))
		}
		fmt.Fprintln(w)
		dashboard.Part(w, "Why", printableText(warning.Why))
		if warning.Family != nil {
			dashboard.Part(w, "", warning.Family.Title+": "+warning.Family.About)
		}
	}
	for _, u := range p.Unread {
		fmt.Fprintln(w)
		dashboard.Quote(w, "  ", printable(u))
	}
	if g := p.OpenedGuide(t.families, t.guides); g != nil {
		printMalwareSteps(w, p.Do(), []guard.Program{p}, []guard.Opened{{Guide: g, Names: []string{p.Name}}})
	} else if p.Scan.Found {
		printWarnedSteps(w, p.Do(), []guard.Program{p})
	} else {
		fmt.Fprintln(w)
		dashboard.Part(w, "Do", p.Do())
	}
	if p.AntivirusGuide(t.guides) != nil {
		printGetAntivirus(w)
	}
	fmt.Fprintln(w)
	dashboard.Dim(w, promise(runtime.GOOS))
}

// promise says what Oopsdex didn't do, and what others can do that it asked.
func promise(system string) string {
	text := "Oopsdex didn't start or change the file, and sent nothing."
	return text + othersAsk(system)
}

func othersAsk(system string) string {
	switch system {
	case "windows":
		return " Your antivirus program can ask its maker about the file, as you set it up."
	case "darwin":
		return " macOS can ask Apple about the file."
	}
	return ""
}

func sizeText(n int64) string {
	switch {
	case n < 1000:
		return fmt.Sprintf("%d bytes", n)
	case n < 1000*1000:
		return fmt.Sprintf("%.1f KB", float64(n)/1e3)
	case n < 1000*1000*1000:
		return fmt.Sprintf("%.1f MB", float64(n)/1e6)
	}
	return fmt.Sprintf("%.1f GB", float64(n)/1e9)
}

// jsonProgram is the --json format of guard --file. Other tools depend on it: add fields freely, but
// don't rename or remove any.
type jsonProgram struct {
	File   string `json:"file"`
	Link   string `json:"link,omitempty"` // file is what it leads to
	Name   string `json:"name"`
	Size   int64  `json:"size"`
	Main   string `json:"main_program,omitempty"` // in a macOS app. sha256 and the lines in warnings are from this file
	SHA256 string `json:"sha256"`
	Kind   string `json:"kind"`
	Type   string `json:"type,omitempty"`
	Signed string `json:"signed"` // "valid", "unsigned" or "unknown"
	Signer string `json:"signer,omitempty"`
	Origin struct {
		Internet bool   `json:"internet"`
		URL      string `json:"url,omitempty"`
		Page     string `json:"page,omitempty"`
		App      string `json:"app,omitempty"`
	} `json:"origin"`
	Gone      bool          `json:"gone,omitempty"`      // it disappeared during the check
	Deleted   bool          `json:"deleted,omitempty"`   // only in a scan: it runs, but its file was deleted
	Contained bool          `json:"contained,omitempty"` // only in a scan: it runs in a container, and file is a path in there
	Result    guard.Result  `json:"result"`              // "malware", "unwanted", "test file", "look", "not scanned" or "nothing found"
	About     string        `json:"about"`
	Do        string        `json:"what_to_do"`
	Warnings  []jsonWarning `json:"warnings"`
	Antivirus struct {
		Name    string       `json:"name,omitempty"`
		Looked  bool         `json:"looked"`           // false: nobody looked at all of it, which is not the same as nothing found
		Partly  bool         `json:"partly,omitempty"` // it found nothing, but maybe it only looked at a part
		Problem string       `json:"problem,omitempty"`
		Threats []jsonThreat `json:"threats"`
	} `json:"antivirus"`
	Macros       *jsonMacros   `json:"macros,omitempty"`   // only for a document of Office that has some
	Shortcut     *jsonShortcut `json:"shortcut,omitempty"` // only for a shortcut of Windows
	Unread       []string      `json:"unread"`
	Opened       *jsonGuide    `json:"opened,omitempty"`        // only for malware: the steps for somebody who already started it
	GetAntivirus *jsonGuide    `json:"get_antivirus,omitempty"` // only if no antivirus program can answer: the steps to get one
}

type jsonMacros struct {
	Names  []string `json:"names"`
	Starts []string `json:"start_by_themselves"`
	Sheets bool     `json:"in_cells"` // very old macros of Excel
}

type jsonShortcut struct {
	Programs  []string `json:"programs"`  // more than one if its parts name different programs
	Arguments string   `json:"arguments"` // exactly as in the file, also with many spaces
}

type jsonWarning struct {
	ID     string      `json:"id"`
	Title  string      `json:"title"`
	Why    string      `json:"why"`
	Line   int         `json:"line,omitempty"`
	Code   string      `json:"code,omitempty"`
	Family *jsonFamily `json:"family,omitempty"`
}

type jsonThreat struct {
	Name   string      `json:"name"`
	Family *jsonFamily `json:"family,omitempty"`
}

type jsonFamily struct {
	ID    string   `json:"id"`
	Title string   `json:"title"`
	About string   `json:"about"`
	Links []string `json:"links"`
}

func jsonOfProgram(hide *redact.Redactor, p guard.Program) jsonProgram {
	family := func(f *handbook.Family) *jsonFamily {
		if f == nil {
			return nil
		}
		return &jsonFamily{f.ID, f.Title, f.About, f.Links}
	}
	out := jsonProgram{File: p.File, Link: p.Link, Name: p.Name, Size: p.Size, Main: p.Main, SHA256: p.SHA256, Gone: p.Gone, Deleted: p.Deleted, Contained: p.Contained, Kind: string(p.Kind), Type: p.Type,
		Signed: map[guard.Signed]string{guard.Valid: "valid", guard.Unsigned: "unsigned", guard.Unknown: "unknown"}[p.Signed], Signer: p.Signer,
		Result: p.Result(), About: p.About(), Do: p.Do(), Warnings: []jsonWarning{}, Unread: append([]string{}, p.Unread...)}
	out.Origin.Internet, out.Origin.URL, out.Origin.Page, out.Origin.App = p.Origin.Internet, hide.Line(p.Origin.URL), hide.Line(p.Origin.Page), p.Origin.App
	out.Antivirus.Name, out.Antivirus.Looked, out.Antivirus.Partly, out.Antivirus.Problem, out.Antivirus.Threats = p.Scan.By, p.Scan.Looked, p.Scan.Partly, p.Scan.Problem, []jsonThreat{}
	for _, warning := range p.Warnings {
		out.Warnings = append(out.Warnings, jsonWarning{warning.ID, warning.Title, warning.Why, warning.Line, hide.Line(warning.Code), family(warning.Family)})
	}
	if p.Macros.Any() {
		out.Macros = &jsonMacros{append([]string{}, p.Macros.Names...), append([]string{}, p.Macros.Starts...), p.Macros.Sheets}
	}
	if p.Shortcut.Any() {
		out.Shortcut = &jsonShortcut{append([]string{}, p.Shortcut.Programs...), hide.Line(p.Shortcut.Arguments)}
	}
	for _, t := range p.Scan.Threats {
		out.Antivirus.Threats = append(out.Antivirus.Threats, jsonThreat{t.Name, family(t.Family)})
	}
	return out
}
