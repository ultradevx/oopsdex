package cli

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/ultradevx/oopsdex/internal/dashboard"
	"github.com/ultradevx/oopsdex/internal/explain"
	"github.com/ultradevx/oopsdex/internal/handbook"
	"github.com/ultradevx/oopsdex/internal/project"
)

var startMenu = []dashboard.MenuItem{
	{Title: "Check my code", Args: []string{"check"}, About: "Finds possible security problems and passwords in this folder, offline"},
	{Title: "Look at the whole project", Args: []string{"doctor"}, About: "Code, logs, packages, versions and services in a few lines. Uses the internet"},
	{Title: "Check my packages", Args: []string{"packages"}, About: "Asks OSV.dev about known problems. Sends only names and versions of packages"},
	{Title: "Look for signs of malware", Args: []string{"guard"}, About: "Looks at programs that start by themselves and at npm packages. Sends nothing"},
	{Title: "Open the dashboard", Args: []string{"dashboard"}, About: "Security problems and errors of this folder in one screen"},
	{Title: "See all commands", Args: []string{"help"}, About: "Everything that Oopsdex can do, with examples"},
}

// start shows the start screen again and again, until the user leaves it. Without a
// terminal, for example in a pipe, it prints the help.
func (a App) start() int {
	a.startScreen = true
	folder, err := os.Getwd()
	if err != nil {
		folder = "."
	}
	screen := &dashboard.Start{Version: a.Program.Version, Folder: filepath.Base(folder), Menu: startMenu}
	if _, err := os.Stat(filepath.Join(folder, ".git")); err == nil {
		// Only in a project: somebody's home folder can have a million files.
		screen.Uses = func() string {
			found, _ := project.Frameworks(folder, nil)
			return strings.Join(found, ", ")
		}
	}
	for {
		choice, err := screen.Ask(a.Stdin, a.Stdout)
		if errors.Is(err, dashboard.ErrNoTerminal) {
			return a.Run([]string{"help"})
		}
		if err != nil {
			fmt.Fprintln(a.Stderr, "Error:", printableError(err))
			return exitFailure
		}
		args, text := choice.Args, choice.Text
		if len(args) == 0 && text == "" {
			return exitOK
		}
		if len(args) == 0 {
			if args = typedCommand(text); len(args) == 1 && args[0] == "exit" {
				return exitOK
			}
		}
		if len(args) > 0 {
			a.Run(args)
		} else if err := a.explainText(text); err != nil {
			fmt.Fprintln(a.Stderr, "Error:", printableError(err))
		}
	}
}

// typedCommand returns the command that somebody typed instead of an error, like "check"
// or "oopsdex list laravel".
func typedCommand(text string) []string {
	if strings.Contains(text, "\n") {
		return nil
	}
	words := strings.Fields(text)
	switch first := strings.TrimPrefix(words[0], "/"); {
	case words[0] == "oopsdex":
		words = splitWords(text)
		if len(words) > 1 {
			return words[1:]
		}
		return []string{"help"}
	case len(words) > 1:
		return nil
	case first == "exit", first == "quit":
		return []string{"exit"}
	case slices.Contains(startCommands, first):
		return []string{first}
	}
	return nil
}

// splitWords splits a command like a shell does: words between single or double quotes stay
// together, and the quotes go. A quote without a second one is a normal letter.
func splitWords(text string) []string {
	var words []string
	var word strings.Builder
	open := false // a word was started, also an empty one like ""
	end := func() {
		if open {
			words = append(words, word.String())
		}
		word.Reset()
		open = false
	}
	for i := 0; i < len(text); i++ {
		switch c := text[i]; c {
		case ' ', '\t', '\r':
			end()
			continue
		case '"', '\'':
			if n := strings.IndexByte(text[i+1:], c); n >= 0 {
				word.WriteString(text[i+1 : i+1+n])
				i, open = i+1+n, true
				continue
			}
		}
		word.WriteByte(text[i])
		open = true
	}
	end()
	return words
}

// startCommands work without anything behind them.
var startCommands = []string{"check", "doctor", "watch", "packages", "guard", "changes", "dashboard", "list", "status", "scan", "update", "version", "help"}

func (a App) explainText(text string) error {
	entries, err := handbook.LoadErrors(a.Handbook)
	if err != nil {
		return err
	}
	var s source
	if info, err := os.Stat(text); err == nil && info.Mode().IsRegular() { // files can be dropped on a terminal
		if s, err = explainInput(text, true, entries, a.Stdin, a.Stderr); err != nil {
			return err
		}
	} else if s.report, err = explain.Text(text, entries); err != nil {
		return err
	}
	out, done := dashboard.Colors(a.Stdout)
	defer done()
	printReports(out, []source{s})
	if hint := ageHint(a.Program, time.Now()); hint != "" && len(s.report.Findings) == 0 {
		fmt.Fprintf(out, "\n%s A newer version may know this error: oopsdex update\n", hint)
	}
	return nil
}
