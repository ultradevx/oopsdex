package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/signal"
	"strings"

	"github.com/ultradevx/oopsdex/internal/guard"
	"github.com/ultradevx/oopsdex/internal/handbook"
	"github.com/ultradevx/oopsdex/internal/redact"
)

// guardTasks are the options of guard that do one thing with one name. The text is what somebody reads if the
// name is missing. "" means that it works without one too.
var guardTasks = map[string]string{
	"--file":       "--file needs a program, like: oopsdex guard --file setup.exe",
	"--scan":       "",
	"--quarantine": "",
	"--restore":    "--restore needs an ID. This shows them: oopsdex guard --quarantine",
	"--opened":     "",
	"--protection": "",
}

// guardTask is one of them with everything that it needs.
type guardTask struct {
	what   string // like "--scan"
	name   string // a file, a folder, an ID or a kind of malware. "" if nobody named one
	asJSON bool
	yes    bool

	ctx            context.Context
	c              *Computer
	families       []handbook.Family
	guides         []handbook.Guide
	signs          []handbook.Sign
	hide           *redact.Redactor
	stdin          io.Reader
	stdout, stderr io.Writer
}

// takeGuardTask reads the arguments for one of guardTasks. ok is false if none of them is there.
func takeGuardTask(args []string) (t guardTask, ok bool, err error) {
	var names, others []string
	for i := 0; i < len(args); i++ {
		a := args[i]
		option, value, has := strings.Cut(a, "=")
		_, isTask := guardTasks[option]
		switch {
		case isTask && t.what == option:
			return t, true, fmt.Errorf("%s takes one name at a time", option)
		case isTask && ok:
			return t, true, fmt.Errorf("%s and %s don't work together. Use one of them", t.what, option)
		case isTask:
			t.what, ok = option, true
			if !has && i+1 < len(args) && !strings.HasPrefix(args[i+1], "--") {
				i++
				value, has = args[i], true // also a name like -x.exe
			}
			if has {
				names = append(names, value)
			}
		case a == "--json":
			t.asJSON = true
		case a == "--yes":
			t.yes = true
		case strings.HasPrefix(a, "-"):
			others = append(others, a)
		default:
			names = append(names, a)
		}
	}
	if !ok {
		return t, false, nil
	}
	if t.yes && t.what != "--quarantine" && t.what != "--restore" {
		others = append(others, "--yes")
	}
	missing := guardTasks[t.what]
	switch {
	case len(others) > 0:
		return t, true, fmt.Errorf("%s and %s don't work together", t.what, others[0])
	case len(names) > 1:
		return t, true, fmt.Errorf(`%s takes one name at a time, and %q is a second one. Does it have a space? Then write it in "quotes"`, t.what, names[1])
	case missing != "" && (len(names) == 0 || names[0] == ""):
		return t, true, errors.New(missing)
	case len(names) == 1 && names[0] == "" && t.what != "--opened": // like an empty variable in a script
		return t, true, fmt.Errorf("%s got an empty name", t.what)
	case len(names) == 1:
		t.name = names[0]
	}
	return t, true, nil
}

// run does it. Only --quarantine with a file and --restore change something, and only that one file.
func (t guardTask) run(c *Computer, book fs.FS, checks []handbook.Check) (code int, err error) {
	if t.families, err = handbook.LoadFamilies(book); err != nil {
		return 0, err
	}
	if t.guides, err = handbook.LoadGuides(book); err != nil {
		return 0, err
	}
	if t.what == "--opened" { // it needs nothing from the computer, so nothing there can stop it
		return t.opened()
	}
	if t.c = c; c == nil {
		if t.c, err = thisComputer(); err != nil {
			return 0, err
		}
	}
	t.hide = ownRedactor(checks)
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	context.AfterFunc(ctx, stop) // a second Ctrl+C ends the program at once
	t.ctx = ctx
	switch {
	case t.what == "--file":
		return t.file()
	case t.what == "--scan":
		return t.scan()
	case t.what == "--protection":
		return t.protection()
	case t.what == "--restore":
		return t.restore()
	case t.name == "":
		return t.list()
	}
	return t.move()
}

// examine looks at the file with this name. stopped is what somebody reads after Ctrl+C.
func (t guardTask) examine(stopped string) (guard.Program, error) {
	p, err := t.c.Examine(t.ctx, t.name, t.families, t.signs...)
	switch {
	case errors.Is(err, context.Canceled):
		return p, errors.New(stopped)
	case errors.Is(err, fs.ErrNotExist):
		return p, fmt.Errorf("there is no file %s", t.name)
	}
	return p, err
}

// ownRedactor hides passwords and keys. The rest stays, because it's their own computer.
func ownRedactor(checks []handbook.Check) *redact.Redactor {
	hide := redact.New(checks)
	hide.Keep = redact.Keep{IPs: true, Emails: true, Users: true}
	return hide
}

// kindOf gives one of the kinds of malware in the handbook for a kind like "stealer", a name like "Akira", or what an
// antivirus program says. "" if nobody knows.
func kindOf(families []handbook.Family, name string) string {
	for _, k := range handbook.FamilyKinds {
		if strings.EqualFold(k.ID, strings.TrimSpace(name)) {
			return k.ID
		}
	}
	if kind := handbook.ThreatKind(families, name); kind != "" {
		return kind
	}
	return handbook.NamedKind(families, name)
}
