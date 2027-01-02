package cli

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"golang.org/x/term"

	"github.com/ultradevx/oopsdex/internal/dashboard"
	"github.com/ultradevx/oopsdex/internal/guard"
	"github.com/ultradevx/oopsdex/internal/redact"
)

// exitNo is the exit code when somebody answered a question with no.
const exitNo = 1

func (t guardTask) list() (int, error) {
	if t.yes {
		return 0, errors.New("--yes needs a file, like: oopsdex guard --quarantine setup.exe --yes")
	}
	q, err := guard.OpenQuarantine(t.c.Data)
	if err != nil {
		return 0, err
	}
	list, broken, err := q.List()
	if err != nil {
		return 0, err
	}
	if t.asJSON {
		out := jsonQuarantine{Files: []jsonKept{}, Damaged: append([]string{}, broken...)}
		for _, f := range list {
			out.Files = append(out.Files, jsonOfKept(t.hide, f))
		}
		return exitOK, writeJSON(t.stdout, out)
	}
	if len(list) == 0 {
		dashboard.Title(t.stdout, dashboard.Calm, "The quarantine is empty.")
	} else {
		dashboard.Title(t.stdout, dashboard.Calm, count(len(list), "file is", "files are")+" in the quarantine.")
		dashboard.Note(t.stdout, "Nothing can start there.")
	}
	for _, f := range list {
		fmt.Fprintln(t.stdout)
		dashboard.Title(t.stdout, dashboard.Calm, fmt.Sprintf("%s, %s", printable(f.Name()), sizeText(f.Size)))
		dashboard.Facts(t.stdout, []dashboard.Fact{{Name: "ID", Text: f.ID}, {Name: "Moved", Text: f.Moved.Local().Format("2006-01-02 15:04")},
			{Name: "It was here", Text: printable(f.File)}, {Name: "Why", Text: printable(f.Why)}})
	}
	if len(broken) > 0 {
		fmt.Fprintln(t.stdout)
		dashboard.Title(t.stdout, dashboard.Careful, "These are damaged, so nobody can bring them back:")
		printNames(t.stdout, broken, len(broken))
	}
	if len(list) > 0 {
		fmt.Fprintln(t.stdout)
		dashboard.Next(t.stdout, dashboard.Step{Does: "Bring a file back to its place", Command: "oopsdex guard --restore " + list[0].ID})
	}
	return exitOK, nil
}

func (t guardTask) move() (int, error) {
	if !t.yes && !t.canAsk() {
		return 0, errors.New("this moves a file away, so Oopsdex asks first. Here, it can't ask. If you are sure, add --yes")
	}
	if !t.asJSON {
		sayFirst(t.stderr, "Oopsdex looks at the file first. Your antivirus program looks at it too, if there is one. This can take a minute.")
	}
	p, err := t.examine("stopped before the end. Nothing was moved")
	if err != nil {
		return 0, err
	}
	if !t.yes {
		out, done := dashboard.Colors(t.stderr)
		fmt.Fprintln(out)
		dashboard.Title(out, dashboard.Calm, fmt.Sprintf("%s is %s, %s.", printable(p.Name), p.What(), sizeText(p.Size)))
		dashboard.Quote(out, "  ", printable(p.File))
		printAbout(out, dotOf(p.Result()), printable(p.About()))
		fmt.Fprintln(out)
		done()
		if !t.ask("Move it into the quarantine? It can't start there, and you can bring it back.") {
			fmt.Fprintln(t.stderr, "Nothing was moved.")
			return exitNo, nil
		}
	}
	q, err := guard.OpenQuarantine(t.c.Data)
	if err != nil {
		return 0, err
	}
	f, err := q.Move(t.ctx, p)
	if errors.Is(err, context.Canceled) {
		return 0, errors.New("stopped before the end. Nothing was moved")
	} else if err != nil {
		return 0, err
	}
	t.remember(f.Record(guard.WhatMoved))
	opened := f.OpenedGuide(t.families, t.guides)
	if t.asJSON {
		out := jsonOfKept(t.hide, f)
		out.Opened, out.Do = guideJSON(opened), f.Do()
		return exitOK, writeJSON(t.stdout, out)
	}
	dashboard.Title(t.stdout, dashboard.Good, printable(f.Name())+" is in the quarantine now.")
	dashboard.Note(t.stdout, "It can't start there.")
	fmt.Fprintln(t.stdout)
	dashboard.Part(t.stdout, "Do", f.Do())
	if opened != nil && f.Running {
		printGuide(t.stdout, opened)
	} else if opened != nil {
		printOpenedCommands(t.stdout, guard.Opened{Guide: opened, Names: []string{f.Name()}})
	}
	fmt.Fprintln(t.stdout)
	dashboard.Next(t.stdout, dashboard.Step{Does: "Bring it back", Command: "oopsdex guard --restore " + f.ID})
	return exitOK, nil
}

func (t guardTask) restore() (int, error) {
	q, err := guard.OpenQuarantine(t.c.Data)
	if err != nil {
		return 0, err
	}
	list, _, err := q.List()
	if err != nil {
		return 0, err
	}
	for _, f := range list {
		if f.ID != t.name || f.Result != guard.Malware && f.Result != guard.Unwanted || t.yes {
			continue
		}
		if !t.canAsk() {
			return 0, fmt.Errorf("%s So Oopsdex asks before it brings the file back, and here, it can't ask. If you are sure, add --yes", f.Why)
		}
		out, done := dashboard.Colors(t.stderr)
		dashboard.Title(out, dashboard.Bad, printable(f.Why))
		dashboard.Quote(out, "  ", printable(f.File))
		fmt.Fprintln(out)
		done()
		if !t.ask("Do you really want to bring it back? Then it can start again.") {
			fmt.Fprintln(t.stderr, "Nothing was changed. The file stays in the quarantine.")
			return exitNo, nil
		}
	}
	f, err := q.Restore(t.ctx, t.name)
	switch {
	case errors.Is(err, guard.ErrNotKept):
		return 0, fmt.Errorf("there is no file with the ID %s in the quarantine. This shows all of them: oopsdex guard --quarantine", t.name)
	case errors.Is(err, context.Canceled):
		return 0, errors.New("stopped before the end. The file is still in the quarantine")
	case err != nil:
		return 0, err
	}
	t.remember(f.Record(guard.WhatRestored))
	if t.asJSON {
		return exitOK, writeJSON(t.stdout, jsonOfKept(t.hide, f))
	}
	dashboard.Title(t.stdout, dashboard.Good, printable(f.Name())+" is back at its place:")
	dashboard.Quote(t.stdout, "  ", printable(f.File))
	if f.Note != "" {
		dashboard.Quote(t.stdout, "  ", f.Note)
	}
	return exitOK, nil
}

// remember says whether the history has it.
func (t guardTask) remember(r guard.Record) bool {
	if err := guard.OpenHistory(t.c.Data).Add(r); err != nil {
		fmt.Fprintln(t.stderr, "Oopsdex couldn't write this into its history:", printableError(err))
		return false
	}
	return true
}

// canAsk says whether somebody sits in front of the terminal.
func (t guardTask) canAsk() bool {
	f, ok := t.stdin.(*os.File)
	return ok && term.IsTerminal(int(f.Fd())) && !t.asJSON
}

func (t guardTask) ask(question string) bool { return askYes(t.ctx, t.stdin, t.stderr, question) }

// askYes needs a clear yes. Everything else, and also Ctrl+C, is a no.
func askYes(ctx context.Context, r io.Reader, w io.Writer, question string) bool {
	fmt.Fprint(w, question+" [y/N] ")
	answer := make(chan string, 1)
	go func() {
		line, _ := bufio.NewReader(r).ReadString('\n')
		answer <- strings.ToLower(strings.TrimSpace(line))
	}()
	select {
	case <-ctx.Done():
		fmt.Fprintln(w)
		return false
	case a := <-answer:
		return a == "y" || a == "yes"
	}
}

// jsonQuarantine is the --json format of guard --quarantine, and jsonKept of one file there. Other tools depend
// on it: add fields freely, but don't rename or remove any.
type jsonQuarantine struct {
	Files   []jsonKept `json:"files"` // the newest first
	Damaged []string   `json:"damaged"`
}

type jsonKept struct {
	ID      string       `json:"id"`
	File    string       `json:"file"` // where it was
	Name    string       `json:"name"`
	Size    int64        `json:"size"`
	SHA256  string       `json:"sha256"`
	Moved   time.Time    `json:"moved"`
	Result  guard.Result `json:"result"` // what guard --file said about it
	Why     string       `json:"why"`
	Threats []string     `json:"threats"`
	URL     string       `json:"url,omitempty"` // where it came from
	Running bool         `json:"running,omitempty"`

	Kind           string     `json:"kind,omitempty"`            // what this malware does, like "stealer"
	OtherNames     int        `json:"other_names,omitempty"`     // the same file has more names on this disk, and can still start there
	RunningUnknown bool       `json:"running_unknown,omitempty"` // only right after the move: nobody knows whether it still runs
	StartedBy      []string   `json:"started_by,omitempty"`      // only right after the move: what still tries to start it
	Do             string     `json:"what_to_do,omitempty"`      // only right after the move
	Note           string     `json:"note,omitempty"`            // only right after it came back: what isn't the same as before
	Opened         *jsonGuide `json:"opened,omitempty"`          // only right after the move of malware: the steps for somebody who already started it
}

func jsonOfKept(hide *redact.Redactor, f guard.Kept) jsonKept {
	var startedBy []string
	for _, s := range f.StartedBy {
		startedBy = append(startedBy, s.From)
	}
	return jsonKept{ID: f.ID, File: f.File, Name: f.Name(), Size: f.Size, SHA256: f.SHA256, Moved: f.Moved, Result: f.Result, Why: f.Why,
		Threats: append([]string{}, f.Threats...), URL: hide.Line(f.Origin.URL), Running: f.Running, Kind: f.Kind, OtherNames: f.OtherNames,
		RunningUnknown: f.RunningUnknown, StartedBy: startedBy, Note: f.Note}
}
