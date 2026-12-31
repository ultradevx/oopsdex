// Browser is the part of Oopsdex that the pages of the website run, mostly check/. It is a normal
// program that prints JSON, compiled to WebAssembly (see ../check.go), so the page and the
// terminal use the same checks. static/check/files.js gives it the chosen files.
//
//	go run ./website/browser check . ../my-shop   finds risky code, and lists the packages
//	go run ./website/browser ask . ../list        asks which packages have known problems
//	go run ./website/browser redact . ../a-log    hides the secrets of the file "log" in it
//	go run ./website/browser cause . ../a-log     finds the first real error of the file "log" in it
//
// The first folder is the one with the handbook. "ask" doesn't read a project. It needs a folder
// with the file packages.json, which has the "list" that "check" printed.
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/ultradevx/oopsdex/internal/cause"
	"github.com/ultradevx/oopsdex/internal/check"
	"github.com/ultradevx/oopsdex/internal/handbook"
	"github.com/ultradevx/oopsdex/internal/packages"
	"github.com/ultradevx/oopsdex/internal/project"
	"github.com/ultradevx/oopsdex/internal/redact"
)

func main() {
	if len(os.Args) != 4 {
		fmt.Fprintln(os.Stderr, "Error: use it like this: browser check <folder with the handbook> <project>")
		os.Exit(2)
	}
	run := map[string]func(string, string) (any, error){"check": checkProject, "ask": askAbout, "redact": redactLog, "cause": findCause}[os.Args[1]]
	if run == nil {
		run = func(string, string) (any, error) { return nil, fmt.Errorf("unknown command %q", os.Args[1]) }
	}
	out, err := run(os.Args[2], os.Args[3])
	if err != nil {
		out = map[string]string{"error": err.Error()}
	}
	if err := json.NewEncoder(os.Stdout).Encode(out); err != nil {
		os.Exit(2)
	}
}

type report struct {
	Frameworks []string  `json:"frameworks"`
	Files      int       `json:"files"`
	Others     int       `json:"others"` // only read to look for passwords and keys
	Unread     []string  `json:"unread"`
	Unclear    []string  `json:"unclear"` // YAML files with settings that couldn't be checked, and why
	Findings   []finding `json:"findings"`
	Packages   list      `json:"packages"`
}

type finding struct {
	ID     string  `json:"id"`
	Places []place `json:"places"`
}

type place struct {
	File string `json:"file"`
	Line int    `json:"line"`
	Text string `json:"text"`
}

type list struct {
	Files     []string `json:"files"`
	Packages  []pack   `json:"list"`
	Direct    []string `json:"direct"`
	Unclear   int      `json:"unclear"`
	Elsewhere int      `json:"elsewhere"`
}

type pack struct {
	Ecosystem string   `json:"ecosystem"`
	Name      string   `json:"name"`
	Version   string   `json:"version"`
	Files     []string `json:"files"`
}

func checkProject(book, root string) (any, error) {
	checks, err := handbook.LoadChecks(os.DirFS(book))
	if err != nil {
		return nil, err
	}
	found, err := check.Project(root, checks)
	if err != nil {
		return nil, err
	}
	frameworks, err := project.Frameworks(root, nil)
	if err != nil {
		return nil, err
	}
	installed, err := packages.Read(root)
	if err != nil {
		return nil, err
	}

	out := report{Frameworks: frameworks, Files: found.Files, Others: found.Others, Unread: append(found.Unread, installed.Unread...),
		Packages: list{Files: installed.Files, Direct: installed.Direct, Unclear: installed.Unclear, Elsewhere: installed.Elsewhere}}
	slices.Sort(out.Unread)
	out.Unread = slices.Compact(out.Unread)
	for _, u := range found.Unclear {
		out.Unclear = append(out.Unclear, u.File+": "+u.Reason)
	}
	for _, f := range found.Findings {
		places := make([]place, len(f.Places))
		for i, p := range f.Places {
			places[i] = place{File: p.File, Line: p.Line, Text: p.Text}
		}
		out.Findings = append(out.Findings, finding{f.Check.ID, places})
	}
	for _, p := range installed.Packages {
		out.Packages.Packages = append(out.Packages.Packages, pack(p))
	}
	return out, nil
}

type result struct {
	Name     string    `json:"name"`
	Version  string    `json:"version"`
	Files    []string  `json:"files"`
	Problems []problem `json:"problems"`
	Todo     string    `json:"todo"`
	Updates  []string  `json:"updates"`
	Else     string    `json:"else"`
}

type problem struct {
	ID       string `json:"id"`
	Title    string `json:"title"`
	Severity string `json:"severity"`
	Link     string `json:"link"`
}

// askAbout gets the list from the page and never reads the project again. So the page sends
// exactly what it has shown, also if somebody changed a file since then.
func askAbout(_, folder string) (any, error) {
	data, err := os.ReadFile(filepath.Join(folder, "packages.json"))
	if err != nil {
		return nil, err
	}
	var shown []pack
	if err := json.Unmarshal(data, &shown); err != nil {
		return nil, err
	}
	list := make([]packages.Package, len(shown))
	for i, p := range shown {
		list[i] = packages.Package(p)
	}
	bad, err := packages.Ask(packages.Public, list)
	if err != nil {
		return nil, err
	}
	out := []result{}
	for _, r := range bad {
		fix := r.Fix()
		one := result{Name: r.Name, Version: r.Version, Files: r.Files, Todo: fix.Todo, Updates: fix.Updates, Else: fix.Else}
		for _, p := range r.Problems {
			one.Problems = append(one.Problems, problem{p.ID, p.Title, p.Severity.String(), p.Link})
		}
		out = append(out, one)
	}
	return map[string]any{"results": out}, nil
}

// redactLog hides the secrets of a log for the page share/, with the same code as
// "oopsdex redact". The page gives it the log as the file "log".
func redactLog(book, folder string) (any, error) {
	checks, err := handbook.LoadChecks(os.DirFS(book))
	if err != nil {
		return nil, err
	}
	f, err := os.Open(filepath.Join(folder, "log"))
	if err != nil {
		return nil, err
	}
	defer f.Close()
	r := redact.New(checks)
	var safe strings.Builder
	if err := redact.Copy(f, &safe, r); err != nil {
		return nil, err
	}
	return map[string]any{"text": safe.String(), "summary": r.Summary(), "counts": r.Counts}, nil
}

type firstError struct {
	Lines    int    `json:"lines"`
	Step     string `json:"step"`
	Line     int    `json:"line"` // 0 if nothing in the log failed
	Sure     bool   `json:"sure"`
	NoReason bool   `json:"noReason"` // the log only says that it failed, not why
	Text     string `json:"text"`
	Near     []near `json:"near"`  // the lines around it, with the line itself
	Known    string `json:"known"` // the entry of the handbook, like "errors/js/npm/eresolve", or ""
}

type near struct {
	Number int    `json:"number"`
	Text   string `json:"text"`
}

// findCause finds the first real error in a long log for the start page, with the same code as
// "oopsdex cause". The page gives it the log as the file "log". The lines have no secrets.
func findCause(book, folder string) (any, error) {
	files := os.DirFS(book)
	know, err := cause.Load(files)
	if err != nil {
		return nil, err
	}
	entries, err := handbook.LoadErrors(files)
	if err != nil {
		return nil, err
	}
	checks, err := handbook.LoadChecks(files)
	if err != nil {
		return nil, err
	}
	f, err := os.Open(filepath.Join(folder, "log"))
	if err != nil {
		return nil, err
	}
	defer f.Close()
	r, err := cause.Log(f, know, entries, checks)
	if err != nil {
		return nil, err
	}
	out := firstError{Lines: r.Lines, Step: r.Step, Near: []near{}}
	if e := r.Error; e != nil {
		out.Line, out.Text, out.Sure, out.NoReason = e.Number, e.Text, r.Sure, e.NoReason
		for _, l := range e.Close() {
			out.Near = append(out.Near, near{l.Number, l.Text})
		}
		if e.Known != nil {
			out.Known = "errors/" + e.Known.ID
		}
	}
	return out, nil
}
