package cli

import (
	"errors"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/ultradevx/oopsdex/internal/check"
	"github.com/ultradevx/oopsdex/internal/dashboard"
	"github.com/ultradevx/oopsdex/internal/handbook"
)

var errNoLook = errors.New("--look needs a terminal window, and this isn't one. Leave it out, or use --json for a program")

// person is somebody who can look through what a check found. Everything else gets only the text: a script, a hook, a
// pipe, CI and a task of an editor must never wait for a key.
type person struct {
	in     io.Reader
	out    io.Writer
	typed  bool // they chose the check on the start screen
	env    func(string) string
	direct func() (sure, never bool) // whether their shell started this program, and not a script. See startedDirectly
}

// terminalPerson is the one at the terminal of an App.
func terminalPerson(a App) person {
	return person{in: a.Stdin, out: a.Stdout, typed: a.startScreen, env: os.Getenv, direct: startedDirectly}
}

// notAPerson are variables of CI, of Git while it runs a hook, and of npm and make while they run a script.
var notAPerson = []string{"CI", "CONTINUOUS_INTEGRATION", "BUILD_NUMBER", "TF_BUILD", "GIT_INDEX_FILE", "GIT_EXEC_PATH", "PRE_COMMIT", "npm_lifecycle_event", "MAKELEVEL"}

// unsureWait is how long the question stays if nobody can say whether a script started Oopsdex.
const unsureWait = 10 * time.Second

// asks says whether the question after a check makes sense, and how long it waits. 0 is without an end.
func (p person) asks() (ok bool, limit time.Duration) {
	if !dashboard.IsTerminal(p.in, p.out) {
		return false, 0
	}
	return p.mayAsk()
}

func (p person) mayAsk() (ok bool, limit time.Duration) {
	for _, name := range notAPerson {
		if p.env(name) != "" {
			return false, 0
		}
	}
	if p.typed {
		return true, 0
	}
	switch sure, never := p.direct(); {
	case never:
		return false, 0
	case !sure:
		return true, unsureWait
	}
	return true, 0
}

// offerLook asks whether somebody wants to look through the findings, and shows them. With now, it doesn't ask. Whatever
// happens here, the result of the check stays the same.
func offerLook(p person, now bool, folder string, r check.Report, stdout, stderr io.Writer) {
	if len(r.Findings) == 0 {
		return
	}
	if !now {
		ok, limit := p.asks()
		if !ok {
			return
		}
		fmt.Fprintln(stdout)
		question := "Press `Enter` to look through them, or any other key to end."
		if limit > 0 {
			question += fmt.Sprintf(" It ends by itself after %d seconds.", int(limit.Seconds()))
		}
		dashboard.Question(stdout, question)
		if !dashboard.AskForEnter(p.in, p.out, limit) {
			return
		}
	}
	if err := dashboard.LookThrough(p.in, p.out, folder, problemsToLook(r)); err != nil {
		fmt.Fprintln(stderr, "Error:", printableError(err))
	}
}

func problemsToLook(r check.Report) []dashboard.Problem {
	var list []dashboard.Problem
	for _, f := range r.Findings {
		p := dashboard.Problem{Title: f.Check.Title, Fix: f.Check.Fix, Print: func(w io.Writer, place int) { printLook(w, f, place) }}
		for _, at := range f.Places {
			p.Places = append(p.Places, dashboard.Spot{File: at.File, Line: at.Line})
		}
		list = append(list, p)
	}
	return list
}

// mostInLook is how many places of one problem are below its answer. Nobody reads more on a screen.
const mostInLook = 200

// printLook shows one problem like printProblem, but only one of its places with the lines around it. The others are at
// the end.
func printLook(w io.Writer, f check.Finding, place int) {
	dashboard.Title(w, dashboard.Bad, f.Check.Title)
	note := "Possible problem"
	if len(f.Places) > 1 {
		note += fmt.Sprintf(", place %s of %s", thousands(place+1), thousands(len(f.Places)))
	}
	dashboard.Note(w, note)
	fmt.Fprintln(w)
	printProblemPlace(w, f.Places[place], true)
	fmt.Fprintln(w)
	printSections(w, "Risk", f.Check.Risk, handbook.WithLabels(f.Check.Fix, f.Check.Tests), f.Check.Links)
	fmt.Fprintln(w)
	dashboard.Note(w, "Is this line fine? Add a comment to it: `oopsdex:ignore` and the reason")
	if len(f.Places) == 1 {
		return
	}
	fmt.Fprintln(w)
	dashboard.Title(w, dashboard.Calm, "All "+plural(len(f.Places), "place"))
	for _, at := range f.Places[:min(len(f.Places), mostInLook)] {
		dashboard.Place(w, fmt.Sprintf("%s:%d", printable(at.File), at.Line))
	}
	if more := len(f.Places) - mostInLook; more > 0 {
		dashboard.Note(w, "… and "+plural(more, "more place")+" (--json shows all)")
	}
}
