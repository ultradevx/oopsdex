package cli

import (
	"fmt"
	"io"
	"runtime"
	"slices"
	"strings"

	"github.com/ultradevx/oopsdex/internal/dashboard"
	"github.com/ultradevx/oopsdex/internal/guard"
	"github.com/ultradevx/oopsdex/internal/handbook"
)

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

// printMalwareSteps says what to do about malware: the steps for the first program, the command that moves each file away,
// and the steps for somebody who opened it. If it ran already, these come first.
func printMalwareSteps(w io.Writer, steps string, programs []guard.Program, opened []guard.Opened) {
	fmt.Fprintln(w)
	dashboard.Heading(w, "What to do")
	if len(opened) > 0 && opened[0].Ran {
		names := opened[0].Names
		fmt.Fprintf(w, "   Somebody opened %s already: %s.\n\n", allNames(names, "and"), oneMany(len(names), "it runs, or it starts by itself", "they run, or they start by themselves"))
	}
	printText(w, steps)
	if len(opened) > 0 && opened[0].Ran {
		printGuide(w, opened[0].Guide)
		dashboard.Rule(w)
		opened = opened[1:]
	}
	printMoves(w, programs)
	printOpenedCommands(w, opened...)
}

// printWarnedSteps is for what an antivirus program warns about, but which isn't malware.
func printWarnedSteps(w io.Writer, steps string, programs []guard.Program) {
	fmt.Fprintln(w)
	dashboard.Heading(w, "What to do")
	printText(w, steps)
	printMoves(w, programs)
}

// printMoves shows the commands for the quarantine.
func printMoves(w io.Writer, programs []guard.Program) {
	var files []string
	for _, p := range programs {
		if p.CanMove() == nil {
			files = append(files, p.File)
		}
	}
	switch len(files) {
	case 0:
	case 1:
		fmt.Fprintln(w, "\n   This moves the file into the quarantine, and asks you first:")
	default:
		fmt.Fprintln(w, "\n   Each of these moves one file into the quarantine, and asks you first:")
	}
	for _, file := range files[:min(len(files), mostShown)] {
		printCommand(w, "oopsdex guard --quarantine", file)
	}
}

// printOpenedCommands leads somebody who opened malware to the steps for it.
func printOpenedCommands(w io.Writer, opened ...guard.Opened) {
	for _, o := range opened {
		start := "If you opened " + allNames(o.Names, "or") + " already, this"
		if o.Ran {
			start = "Somebody opened " + allNames(o.Names, "and") + " already. This"
		}
		fmt.Fprintf(w, "\n   %s shows what to do now, step by step:\n", start)
		dashboard.Command(w, "oopsdex guard --opened "+o.Guide.About())
	}
}

// allNames writes names of files as a part of a sentence.
func allNames(names []string, last string) string {
	if more := len(names) - mostNames; more > 0 {
		names = append(slices.Clone(names[:mostNames]), count(more, "other file", "other files"))
	}
	text := printable(strings.Join(names[:len(names)-1], ", "))
	if text != "" {
		text += " " + last + " "
	}
	return text + printable(names[len(names)-1])
}

func oneMany(n int, one, many string) string {
	if n == 1 {
		return one
	}
	return many
}

// printGetAntivirus leads to an antivirus program that Oopsdex can ask.
func printGetAntivirus(w io.Writer) {
	fmt.Fprintln(w, "\n   This shows, step by step, how to get an antivirus program that Oopsdex can ask, or how to turn it on:")
	dashboard.Command(w, "oopsdex guard --protection antivirus")
}

// printCommand shows a command with a name from outside, to copy. A file can have a name that a terminal reads as
// another command, so then nobody should copy it.
func printCommand(w io.Writer, command, name string) {
	if word, ok := shellWord(runtime.GOOS, name); ok {
		dashboard.Command(w, command+" "+word)
		return
	}
	fmt.Fprintln(w, "     The name of this file has hidden signs, or signs that a terminal can read as a command:")
	dashboard.Quote(w, "       ", printable(name))
	fmt.Fprintln(w, "     So don't copy it. Give the file a simple name first, which doesn't start it. Then take its new path:")
	dashboard.Command(w, command+` "the new path"`)
}

// shellWord writes a name so that a terminal reads it as one word and nothing in it as a command. ok is false if
// that isn't possible.
func shellWord(system, name string) (word string, ok bool) {
	if name != printable(name) {
		return "", false
	}
	const quotes = "\u2018\u2019\u201a\u201b\u201c\u201d\u201e" // for PowerShell, these are quotes too
	switch {
	case !strings.ContainsAny(name, "$`\"!%"+quotes) && (system == "windows" || !strings.Contains(name, `\\`) && !strings.HasSuffix(name, `\`)):
		return `"` + name + `"`, true
	case system != "windows" && strings.Contains(name, `\`):
		return "", false // fish reads \' in single quotes in another way than bash and zsh
	case system != "windows":
		return "'" + strings.ReplaceAll(name, "'", `'\''`) + "'", true
	case strings.ContainsAny(name, "'&|<>^\"%"+quotes):
		return "", false // the two terminals of Windows read these in different ways
	}
	return "'" + name + "'", true
}

// jsonGuide is a guide in the --json formats of guard. Other tools depend on it: add fields freely, but don't
// rename or remove any.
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
