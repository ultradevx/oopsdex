package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/signal"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/ultradevx/oopsdex/internal/dashboard"
	"github.com/ultradevx/oopsdex/internal/guard"
	"github.com/ultradevx/oopsdex/internal/handbook"
	"github.com/ultradevx/oopsdex/internal/redact"
)

// takeProgram takes --file with its program out of the arguments of guard.
func takeProgram(args []string) (file string, rest []string, ok bool, err error) {
	for i := 0; i < len(args); i++ {
		value, has := strings.CutPrefix(args[i], "--file=")
		if args[i] == "--file" {
			if i++; i < len(args) {
				value, has = args[i], true
			}
		} else if !has {
			rest = append(rest, args[i])
			continue
		}
		switch {
		case !has || value == "":
			return "", nil, false, errors.New("--file needs a program, like: oopsdex guard --file setup.exe")
		case ok:
			return "", nil, false, errors.New("--file takes one program at a time")
		}
		file, ok = value, true
	}
	return file, rest, ok, nil
}

// runGuardFile says what a program file is before somebody starts it. It never starts it.
func runGuardFile(file string, args []string, c *Computer, book fs.FS, signs []handbook.Sign, checks []handbook.Check, stdout, stderr io.Writer) (int, error) {
	asJSON := false
	for _, a := range takeFlags(args, map[string]*bool{"--json": &asJSON}) {
		if strings.HasPrefix(a, "-") {
			return 0, fmt.Errorf("--file and %s don't work together", a)
		}
		return 0, fmt.Errorf(`--file takes one program at a time, and %q is a second one. Does its name have a space? Then write it in "quotes"`, a)
	}
	families, err := handbook.LoadFamilies(book)
	if err != nil {
		return 0, err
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
	if !asJSON {
		fmt.Fprintln(stderr, "Your antivirus program looks at it too, if there is one. This can take a minute.")
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	p, err := c.Examine(ctx, file, families, signs...)
	switch {
	case errors.Is(err, context.Canceled):
		return 0, errors.New("stopped before the end, so nobody knows anything about this file")
	case errors.Is(err, fs.ErrNotExist):
		return 0, fmt.Errorf("there is no file %s", file)
	case err != nil:
		return 0, err
	}
	hide := redact.New(checks)
	hide.Keep = redact.Keep{IPs: true, Emails: true, Users: true} // it's their own computer
	code := exitOK
	if p.Result() != guard.NothingFound { // also if nobody scanned it: "guard --file x && ./x" must not start it then
		code = exitProblem
	}
	if asJSON {
		return code, programJSON(stdout, hide, p, p.OpenedGuide(families, guides))
	}
	printProgram(stdout, hide, p, p.OpenedGuide(families, guides))
	return code, nil
}

// printProgram shows what Examine found. opened are the steps for somebody who already started it, if it is
// malware.
func printProgram(w io.Writer, hide *redact.Redactor, p guard.Program, opened *handbook.Guide) {
	fmt.Fprintf(w, "%s is %s, %s.\n", printable(p.Name), p.What(), sizeText(p.Size))
	if p.Link != "" {
		fmt.Fprintf(w, "   Leads to: %s\n", printable(p.File))
	}
	fmt.Fprintf(w, "   Made by:  %s\n", printable(p.Maker()))
	fmt.Fprintf(w, "   From:     %s\n", printable(hide.Line(p.From())))
	if p.Main != "" {
		fmt.Fprintf(w, "   Starts:   %s\n", printable(filepath.Base(p.Main)))
	}
	switch {
	case p.SHA256 != "" && p.Main != "":
		fmt.Fprintf(w, "   SHA-256:  %s (of %s)\n", p.SHA256, printable(filepath.Base(p.Main)))
	case p.SHA256 != "":
		fmt.Fprintf(w, "   SHA-256:  %s\n", p.SHA256)
	}

	fmt.Fprintln(w)
	dashboard.Rule(w)
	fmt.Fprintln(w, p.About())
	for _, t := range p.Scan.Threats {
		fmt.Fprintf(w, "\n   %s\n", printable(t.Name))
		if t.Family == nil {
			fmt.Fprintln(w, "   Our handbook doesn't have this name, or it can mean different malware.")
			continue
		}
		fmt.Fprintf(w, "   This is %s, which is explained in our handbook:\n", t.Family.Title)
		printText(w, t.Family.About)
		dashboard.Links(w, t.Family.Links[:1])
	}
	for _, warning := range p.Warnings {
		fmt.Fprintf(w, "\n! %s\n", warning.Title)
		if warning.Code != "" {
			dashboard.Quote(w, "     ", printable(hide.Line(warning.Code)))
		}
		printText(w, printable(warning.Why))
		if warning.Family != nil {
			printText(w, warning.Family.Title+": "+warning.Family.About)
		}
	}
	for _, u := range p.Unread {
		fmt.Fprintf(w, "\n%s\n", printable(u))
	}
	fmt.Fprintln(w)
	dashboard.Heading(w, "What to do")
	printText(w, p.Do())
	if opened != nil {
		printGuide(w, opened)
	}
	fmt.Fprintln(w, "\n"+promise(runtime.GOOS))
}

// promise says what Oopsdex didn't do, and what others can do that it asked.
func promise(system string) string {
	text := "Oopsdex didn't start or change the file, and sent nothing."
	switch system {
	case "windows":
		text += " Your antivirus program can ask its maker about the file, as you set it up."
	case "darwin":
		text += " macOS can ask Apple about the file."
	}
	return text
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
	Gone      bool          `json:"gone,omitempty"` // it disappeared during the check
	Result    guard.Result  `json:"result"`         // "malware", "look", "not scanned" or "nothing found"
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
	Unread []string   `json:"unread"`
	Opened *jsonGuide `json:"opened,omitempty"` // only for malware: the steps for somebody who already started it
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

func programJSON(w io.Writer, hide *redact.Redactor, p guard.Program, opened *handbook.Guide) error {
	family := func(f *handbook.Family) *jsonFamily {
		if f == nil {
			return nil
		}
		return &jsonFamily{f.ID, f.Title, f.About, f.Links}
	}
	out := jsonProgram{File: p.File, Link: p.Link, Name: p.Name, Size: p.Size, Main: p.Main, SHA256: p.SHA256, Gone: p.Gone, Kind: string(p.Kind), Type: p.Type,
		Signed: map[guard.Signed]string{guard.Valid: "valid", guard.Unsigned: "unsigned", guard.Unknown: "unknown"}[p.Signed], Signer: p.Signer,
		Result: p.Result(), About: p.About(), Do: p.Do(), Warnings: []jsonWarning{}, Unread: append([]string{}, p.Unread...), Opened: guideJSON(opened)}
	out.Origin.Internet, out.Origin.URL, out.Origin.Page, out.Origin.App = p.Origin.Internet, hide.Line(p.Origin.URL), hide.Line(p.Origin.Page), p.Origin.App
	out.Antivirus.Name, out.Antivirus.Looked, out.Antivirus.Partly, out.Antivirus.Problem, out.Antivirus.Threats = p.Scan.By, p.Scan.Looked, p.Scan.Partly, p.Scan.Problem, []jsonThreat{}
	for _, warning := range p.Warnings {
		out.Warnings = append(out.Warnings, jsonWarning{warning.ID, warning.Title, warning.Why, warning.Line, hide.Line(warning.Code), family(warning.Family)})
	}
	for _, t := range p.Scan.Threats {
		out.Antivirus.Threats = append(out.Antivirus.Threats, jsonThreat{t.Name, family(t.Family)})
	}
	return writeJSON(w, out)
}
