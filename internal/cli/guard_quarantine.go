package cli

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"strings"
	"time"

	"golang.org/x/term"

	"github.com/ultradevx/oopsdex/internal/dashboard"
	"github.com/ultradevx/oopsdex/internal/guard"
	"github.com/ultradevx/oopsdex/internal/handbook"
	"github.com/ultradevx/oopsdex/internal/redact"
)

// keeper moves files into the quarantine and back.
type keeper struct {
	ctx            context.Context
	c              *Computer
	job            guardJob
	hide           *redact.Redactor
	stdin          io.Reader
	stdout, stderr io.Writer
}

// exitNo is the exit code when somebody answered a question with no.
const exitNo = 1

func (k keeper) list() (int, error) {
	if k.job.yes {
		return 0, errors.New("--yes needs a file, like: oopsdex guard --quarantine setup.exe --yes")
	}
	q, err := guard.OpenQuarantine(k.c.Data)
	if err != nil {
		return 0, err
	}
	list, broken, err := q.List()
	if err != nil {
		return 0, err
	}
	if k.job.asJSON {
		out := jsonQuarantine{Files: []jsonKept{}, Damaged: append([]string{}, broken...)}
		for _, f := range list {
			out.Files = append(out.Files, jsonOfKept(k.hide, f))
		}
		return exitOK, writeJSON(k.stdout, out)
	}
	if len(list) == 0 {
		fmt.Fprintln(k.stdout, "The quarantine is empty.")
	} else {
		fmt.Fprintf(k.stdout, "%s in the quarantine. Nothing can start there.\n", counted(len(list), "file is", "files are"))
	}
	for _, f := range list {
		fmt.Fprintf(k.stdout, "\n%s  %s, %s, moved on %s\n", f.ID, printable(f.Name()), sizeText(f.Size), f.Moved.Local().Format("2006-01-02 15:04"))
		fmt.Fprintln(k.stdout, "   It was here:")
		dashboard.Quote(k.stdout, "     ", printable(f.File))
		fmt.Fprintf(k.stdout, "   Why: %s\n", printable(f.Why))
	}
	if len(list) > 0 {
		fmt.Fprintln(k.stdout, "\nTo bring a file back to its place:")
		dashboard.Command(k.stdout, "oopsdex guard --restore "+list[0].ID)
	}
	if len(broken) > 0 {
		fmt.Fprintln(k.stdout, "\nThese are damaged, so nobody can bring them back:")
		printNames(k.stdout, broken, len(broken))
	}
	return exitOK, nil
}

func (k keeper) move(families []handbook.Family, signs []handbook.Sign) (int, error) {
	if !k.job.yes && !k.canAsk() {
		return 0, errors.New("this moves a file away, so Oopsdex asks first. Here, it can't ask. If you are sure, add --yes")
	}
	if !k.job.asJSON {
		fmt.Fprintln(k.stderr, "Oopsdex looks at the file first. Your antivirus program looks at it too, if there is one. This can take a minute.")
	}
	p, err := k.c.Examine(k.ctx, k.job.name, families, signs...)
	switch {
	case errors.Is(err, context.Canceled):
		return 0, errors.New("stopped before the end. Nothing was moved")
	case errors.Is(err, fs.ErrNotExist):
		return 0, fmt.Errorf("there is no file %s", k.job.name)
	case err != nil:
		return 0, err
	}
	if !k.job.yes {
		fmt.Fprintf(k.stderr, "\n%s is %s, %s.\n   %s\n%s\n\n", printable(p.Name), p.What(), sizeText(p.Size), printable(p.File), printable(p.About()))
		if !k.ask("Move it into the quarantine? It can't start there, and you can bring it back.") {
			fmt.Fprintln(k.stderr, "Nothing was moved.")
			return exitNo, nil
		}
	}
	q, err := guard.OpenQuarantine(k.c.Data)
	if err != nil {
		return 0, err
	}
	f, err := q.Move(k.ctx, p)
	if errors.Is(err, context.Canceled) {
		return 0, errors.New("stopped before the end. Nothing was moved")
	} else if err != nil {
		return 0, err
	}
	k.remember(f.Record(guard.WhatMoved))
	if k.job.asJSON {
		return exitOK, writeJSON(k.stdout, jsonOfKept(k.hide, f))
	}
	fmt.Fprintf(k.stdout, "%s is in the quarantine now, and can't start there.\n\n", printable(f.Name()))
	dashboard.Heading(k.stdout, "What to do")
	printText(k.stdout, f.Do())
	fmt.Fprintln(k.stdout, "\n   To bring it back:")
	dashboard.Command(k.stdout, "oopsdex guard --restore "+f.ID)
	return exitOK, nil
}

func (k keeper) restore() (int, error) {
	q, err := guard.OpenQuarantine(k.c.Data)
	if err != nil {
		return 0, err
	}
	list, _, err := q.List()
	if err != nil {
		return 0, err
	}
	for _, f := range list {
		if f.ID != k.job.name || f.Result != guard.Malware || k.job.yes {
			continue
		}
		if !k.canAsk() {
			return 0, fmt.Errorf("%s So Oopsdex asks before it brings the file back, and here, it can't ask. If you are sure, add --yes", f.Why)
		}
		fmt.Fprintf(k.stderr, "%s\n   %s\n\n", printable(f.Why), printable(f.File))
		if !k.ask("Do you really want to bring it back? Then it can start again.") {
			fmt.Fprintln(k.stderr, "Nothing was changed. The file stays in the quarantine.")
			return exitNo, nil
		}
	}
	f, err := q.Restore(k.ctx, k.job.name)
	switch {
	case errors.Is(err, guard.ErrNotKept):
		return 0, fmt.Errorf("there is no file with the ID %s in the quarantine. This shows all of them: oopsdex guard --quarantine", k.job.name)
	case errors.Is(err, context.Canceled):
		return 0, errors.New("stopped before the end. The file is still in the quarantine")
	case err != nil:
		return 0, err
	}
	k.remember(f.Record(guard.WhatRestored))
	if k.job.asJSON {
		return exitOK, writeJSON(k.stdout, jsonOfKept(k.hide, f))
	}
	fmt.Fprintf(k.stdout, "%s is back at its place:\n", printable(f.Name()))
	dashboard.Quote(k.stdout, "   ", printable(f.File))
	return exitOK, nil
}

func (k keeper) remember(r guard.Record) {
	if err := guard.OpenHistory(k.c.Data).Add(r); err != nil {
		fmt.Fprintln(k.stderr, "Oopsdex couldn't write this into its history:", printableError(err))
	}
}

// canAsk says whether somebody sits in front of the terminal.
func (k keeper) canAsk() bool {
	f, ok := k.stdin.(*os.File)
	return ok && term.IsTerminal(int(f.Fd())) && !k.job.asJSON
}

func (k keeper) ask(question string) bool { return askYes(k.ctx, k.stdin, k.stderr, question) }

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
}

func jsonOfKept(hide *redact.Redactor, f guard.Kept) jsonKept {
	return jsonKept{ID: f.ID, File: f.File, Name: f.Name(), Size: f.Size, SHA256: f.SHA256, Moved: f.Moved, Result: f.Result, Why: f.Why,
		Threats: append([]string{}, f.Threats...), URL: hide.Line(f.Origin.URL), Running: f.Running}
}
