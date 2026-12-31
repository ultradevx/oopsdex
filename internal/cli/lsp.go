package cli

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/ultradevx/oopsdex/internal/check"
	"github.com/ultradevx/oopsdex/internal/handbook"
	"github.com/ultradevx/oopsdex/internal/lsp"
	"github.com/ultradevx/oopsdex/internal/project"
)

// runLSP is a language server, so that every editor can show the security checks.
func runLSP(args []string, version string, checks []handbook.Check, stdin io.Reader, stdout, stderr io.Writer) (int, error) {
	args, exclude, err := takeExclude(args)
	if err != nil {
		return 0, err
	}
	for _, arg := range args {
		// Some editors add it. There is no other way to talk to this server.
		if arg != "--stdio" {
			return 0, fmt.Errorf("lsp only knows --exclude, but got %q", arg)
		}
	}
	if f, ok := stdin.(*os.File); ok && isTerminal(f) {
		fmt.Fprintln(stderr, "This is for editors like Neovim, Helix, Zed or Emacs. Add it to their settings, docs/editors.md says how. Ctrl+C ends it.")
	}
	l := language{checks: checks, exclude: exclude, ignored: map[string]*project.Ignored{}}
	if version == "" {
		version = "dev"
	}
	server := lsp.Server{Name: "Oopsdex", Version: version, Check: l.problems, Actions: l.actions, Wait: lsp.Wait}
	if err := server.Serve(stdin, stdout); err != nil {
		if errors.Is(err, lsp.ErrNoShutdown) {
			return exitProblem, nil // the editor closed or crashed, so nobody reads a message
		}
		return 0, err
	}
	return exitOK, nil
}

// language gives the language server what it shows.
type language struct {
	checks  []handbook.Check
	exclude project.Exclude
	ignored map[string]*project.Ignored // by the folder of the project
}

// marks checks a text like "oopsdex check" checks a file.
func (l language) marks(file string, folders []string, text []byte) (name string, marks []check.Mark) {
	root := ""
	name = path.Base(file) // it is outside of the open folders
	for _, folder := range folders {
		folder = strings.TrimSuffix(folder, "/")
		if rest, ok := strings.CutPrefix(file, folder+"/"); ok && len(folder) >= len(root) {
			root, name = folder, rest
		}
	}
	if !project.IsOwn(name, l.exclude) {
		return name, nil
	}
	for _, m := range check.Text(name, text, l.checks) {
		if m.Check.IsSecret() && root != "" {
			// A password in a file that Git ignores stays on this computer.
			ignored := l.ignored[root]
			if ignored == nil {
				ignored = project.NewIgnored(filepath.FromSlash(root))
				l.ignored[root] = ignored
			}
			if ignored.Has(name) {
				continue
			}
		}
		marks = append(marks, m)
	}
	return name, marks
}

func (l language) problems(file string, folders []string, text []byte) []lsp.Problem {
	var problems []lsp.Problem
	_, marks := l.marks(file, folders, text)
	for _, m := range marks {
		problems = append(problems, toProblem(m))
	}
	return problems
}

func toProblem(m check.Mark) lsp.Problem {
	page := website + m.Check.ID + "/"
	risk, _, _ := strings.Cut(strings.TrimSpace(m.Check.Risk), "\n\n")
	return lsp.Problem{
		Line: m.Line - 1, Start: m.Start, End: m.End, ID: m.Check.ID, Page: page,
		Message: m.Check.Title + "\n" + strings.Join(strings.Fields(risk), " "),
		Details: "**" + m.Check.Title + "**\n\n" + strings.TrimSpace(m.Check.Risk) + "\n\n**Fix**\n\n" +
			handbook.WithLabels(m.Check.Fix, m.Check.Tests) + "\n\n[More about it](" + page + ")",
	}
}

func (l language) actions(file string, folders []string, text []byte, first, last int) []lsp.Action {
	name, marks := l.marks(file, folders, text)
	var actions []lsp.Action
	for len(marks) > 0 {
		line := marks[0].Line
		n := 1 // the problems of one line are next to each other
		for n < len(marks) && marks[n].Line == line {
			n++
		}
		if line > first && line <= last+1 {
			actions = append(actions, inOneLine(name, text, marks[:n])...)
		}
		marks = marks[n:]
	}
	return actions
}

// inOneLine returns what can solve the problems of one line.
func inOneLine(name string, text []byte, marks []check.Mark) []lsp.Action {
	line := marks[0].Line - 1
	var actions []lsp.Action
	for _, m := range marks {
		if m.Fix != nil {
			actions = append(actions, lsp.Action{Title: m.Fix.Title, Problem: toProblem(m), Preferred: true,
				Edit: lsp.Edit{Line: line, End: len(m.Fix.Old), Text: m.Fix.New}})
		}
	}
	// One comment is for all problems of the line.
	if insert, ok := project.AddIgnore(name, text, line+1); ok {
		actions = append(actions, lsp.Action{Title: "This is fine: add oopsdex:ignore", Problem: toProblem(marks[0]),
			Edit: lsp.Edit{Line: insert.Line - 1, Start: insert.Column, End: insert.Column, Text: insert.Text}})
	}
	return actions
}
