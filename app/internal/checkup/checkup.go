// Package checkup looks if Oopsdex itself works: for somebody who has the feeling that something is wrong with it. It
// says for each thing what it means, and what to do. It changes nothing without a click.
package checkup

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/ultradevx/oopsdex/app/internal/remove"
	"github.com/ultradevx/oopsdex/app/internal/watch"
)

// State is how one thing is.
type State string

// The states. Look is for something that works, but that somebody can want in another way.
const (
	Good State = "good"
	Look State = "look"
	Bad  State = "bad"
)

// Check is one thing that Oopsdex looked at.
type Check struct {
	ID     string `json:"id"`
	State  State  `json:"state"`
	Title  string `json:"title"`
	Text   string `json:"text"`
	Button string `json:"button"` // what a click on its button does, or "" if there is none
}

// The checks with a button. The page sends these names.
const (
	watching = "watching"
	starts   = "starts"
	files    = "files"
)

// Startup is the start with the computer.
type Startup interface {
	Has() bool
	On() bool
	Set(on bool) error
}

// Options is what a Checkup needs.
type Options struct {
	Version, After, System string
	Program                remove.Program
	Config, Data           string // the folders of Oopsdex
	Health                 func() watch.Health
	Start                  func() // goes on with watching
	Startup                Startup
	Antivirus              func(context.Context) (name string, on, known bool)
	Online                 func(context.Context) (asked, answered bool) // asks GitHub for the newest version, if somebody wants that
	Download               func() error                                 // opens the page with the installer
	Changed                func()
}

// Checkup does it. Its methods can be called at the same time.
type Checkup struct {
	o       Options
	mu      sync.Mutex
	checks  []Check
	looking bool
	at      time.Time
	again   sync.WaitGroup // the looks after a repair, so that a test can wait for them
}

// New makes a Checkup. It looks at nothing before somebody asks for it.
func New(o Options) *Checkup { return &Checkup{o: o} }

// View is what the page shows.
type View struct {
	Looking bool    `json:"looking"`
	Title   string  `json:"title"`
	Text    string  `json:"text"`
	Checks  []Check `json:"checks"`
}

// View gives the last answers.
func (c *Checkup) View() View {
	c.mu.Lock()
	defer c.mu.Unlock()
	v := View{Looking: c.looking, Checks: append([]Check{}, c.checks...)}
	bad, look := 0, 0
	for _, k := range v.Checks {
		switch k.State {
		case Bad:
			bad++
		case Look:
			look++
		}
	}
	switch {
	case v.Looking || c.at.IsZero():
		v.Title, v.Text = "I look at Oopsdex itself", "It takes some seconds. You don't need to do anything."
	case bad == 1:
		v.Title, v.Text = "1 thing doesn't work", "The first line below says what to do."
	case bad > 1:
		v.Title, v.Text = fmt.Sprintf("%d things don't work", bad), "Begin with the first line below. It says what to do."
	case look > 0:
		v.Title, v.Text = "Oopsdex works", "You can make it a little better. The first line says how."
	default:
		v.Title, v.Text = "Oopsdex works", "You don't need to do anything."
	}
	return v
}

// Look checks everything again. It waits for the answers.
func (c *Checkup) Look(ctx context.Context) {
	c.mu.Lock()
	if c.looking {
		c.mu.Unlock()
		return
	}
	c.looking = true
	c.mu.Unlock()
	c.o.Changed()
	ctx, stop := context.WithTimeout(ctx, 20*time.Second)
	defer stop()
	list := []Check{c.files(), c.watching(), c.starts(), c.antivirus(ctx), c.folders(), c.quarantine(), c.online(ctx)}
	c.mu.Lock()
	c.checks, c.looking, c.at = nil, false, time.Now()
	for _, k := range list {
		if k.ID != "" {
			c.checks = append(c.checks, k)
		}
	}
	// What is broken comes first.
	order := []State{Bad, Look, Good}
	slices.SortStableFunc(c.checks, func(a, b Check) int { return slices.Index(order, a.State) - slices.Index(order, b.State) })
	c.mu.Unlock()
	c.o.Changed()
}

func (c *Checkup) files() Check {
	k := Check{ID: files, State: Good, Title: "The files of Oopsdex are there", Text: "You have version " + c.o.Version + "."}
	if c.o.Program.Kind != remove.Installer { // only the installer puts more than one file there
		return k
	}
	for _, name := range []string{filepath.Base(c.o.Program.Place), remove.Uninstaller} {
		if s, err := os.Stat(filepath.Join(filepath.Dir(c.o.Program.Place), name)); err != nil || s.Size() < 1000 {
			return Check{ID: files, State: Bad, Title: "A file of Oopsdex is missing", Button: "Get the installer",
				Text: name + " isn't there any more, or it is broken. Download the installer, open it, and choose “Repair it”. Your settings stay."}
		}
	}
	return k
}

func (c *Checkup) watching() Check {
	h := c.o.Health()
	switch {
	case h.Stopped:
		return Check{ID: watching, State: Look, Title: "Oopsdex is paused", Text: "Somebody clicked on Pause. Right now, it doesn't tell you what is new.", Button: "Watch again"}
	case h.Late:
		return Check{ID: watching, State: Bad, Title: "Oopsdex can't look at your computer", Text: "Something doesn't answer, for example a disk. Quit Oopsdex, and open it again. If that doesn't help, restart the computer."}
	}
	return Check{ID: watching, State: Good, Title: "Oopsdex is watching", Text: "It tells you when something new starts by itself."}
}

func (c *Checkup) starts() Check {
	if !c.o.Startup.Has() {
		return Check{}
	}
	if c.o.Startup.On() {
		return Check{ID: starts, State: Good, Title: "Oopsdex starts with the computer", Text: "So it watches from the beginning."}
	}
	return Check{ID: starts, State: Look, Title: "Oopsdex doesn't start with the computer", Text: "It only watches after you open it. Do you want that it watches from the beginning?", Button: "Turn it on"}
}

func (c *Checkup) antivirus(ctx context.Context) Check {
	name, on, known := c.o.Antivirus(ctx)
	if name == "" {
		name = "Your antivirus program"
	}
	switch {
	case !known:
		return Check{ID: "antivirus", State: Look, Title: "I can't see your antivirus program", Text: "Oopsdex works without it, but both together find more. On the page Home, you see more about it."}
	case !on:
		return Check{ID: "antivirus", State: Bad, Title: "Your antivirus program is off", Text: "Oopsdex works together with it, and can't replace it. On the page Home, click “Show me how”."}
	}
	return Check{ID: "antivirus", State: Good, Title: name + " is on", Text: "It works together with Oopsdex."}
}

// folders tries if Oopsdex can write down its settings. A full disk, or a program that protects folders, stops it.
func (c *Checkup) folders() Check {
	for _, folder := range []string{c.o.Config, c.o.Data} {
		err := os.MkdirAll(folder, 0o700)
		if err == nil {
			var f *os.File
			if f, err = os.CreateTemp(folder, ".checkup-*"); err == nil {
				_, err = f.WriteString("Oopsdex checks if it can write here.")
				err = errors.Join(err, f.Close(), os.Remove(f.Name()))
			}
		}
		if err != nil {
			return Check{ID: "folders", State: Bad, Title: "Oopsdex can't save your settings", Text: "Is the disk full? Delete something large, and check again. If the disk has space, your antivirus program can stop Oopsdex. Then allow Oopsdex there."}
		}
	}
	return Check{ID: "folders", State: Good, Title: "Oopsdex can save your settings", Text: "The disk has space, and nothing stops it."}
}

func (c *Checkup) quarantine() Check {
	n, err := remove.Count(c.o.Data)
	switch {
	case err != nil:
		return Check{ID: "quarantine", State: Bad, Title: "Oopsdex can't open the quarantine", Text: "The files in it can't start, so nothing bad happens. Restart the computer, and check again. Is it still like this? Then save the report below, and send it to us."}
	case n == 0:
		return Check{ID: "quarantine", State: Good, Title: "The quarantine works", Text: "It is empty."}
	case n == 1:
		return Check{ID: "quarantine", State: Good, Title: "The quarantine works", Text: "1 file is in it, and can't start."}
	}
	return Check{ID: "quarantine", State: Good, Title: "The quarantine works", Text: fmt.Sprintf("%d files are in it, and can't start.", n)}
}

func (c *Checkup) online(ctx context.Context) Check {
	switch asked, answered := c.o.Online(ctx); {
	case !asked:
		return Check{ID: "online", State: Good, Title: "Oopsdex doesn't look for new versions", Text: "You turned it off in the settings, or this copy can't update itself. Everything else works without the internet."}
	case !answered:
		return Check{ID: "online", State: Look, Title: "GitHub doesn't answer", Text: "Are you online? Only the look for a new version needs the internet. Everything else works without it."}
	}
	return Check{ID: "online", State: Good, Title: "GitHub answers", Text: "So Oopsdex can tell you when a new version is there."}
}

type unknown struct{}

func (unknown) Error() string  { return "this check has no button" }
func (unknown) Advice() string { return "Oopsdex can't repair this by itself." }

// Repair does what the button of a check says, and looks again.
func (c *Checkup) Repair(ctx context.Context, id string) error {
	switch id {
	case watching:
		c.o.Start()
	case starts:
		if !c.o.Startup.Has() {
			return unknown{}
		}
		if err := c.o.Startup.Set(true); err != nil {
			return err
		}
	case files:
		return c.o.Download()
	default:
		return unknown{}
	}
	c.again.Add(1)
	go func() {
		defer c.again.Done()
		c.Look(ctx)
	}()
	return nil
}

// Report is a text for somebody who wants to send us the answers. It has no names, no files and no folders in it, except
// for the name of the antivirus program.
func (c *Checkup) Report() (text, name string, ok bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.at.IsZero() {
		return "", "", false
	}
	var b strings.Builder
	fmt.Fprintf(&b, "Oopsdex %s on %s (%s)\n", c.o.Version, c.o.System, c.o.Program.Kind)
	if c.o.After != "" {
		fmt.Fprintf(&b, "A test version, after %s\n", c.o.After)
	}
	fmt.Fprintf(&b, "Checked on %s\n\n", c.at.Format("2006-01-02 15:04"))
	for _, k := range c.checks {
		fmt.Fprintf(&b, "[%s] %s\n       %s\n", k.State, k.Title, k.Text)
	}
	b.WriteString("\nSend it to support@oopsdex.com, or write it on https://github.com/ultradevx/oopsdex/issues. Oopsdex never sends it by itself.\n")
	return b.String(), "Oopsdex report " + c.at.Format("2006-01-02") + ".txt", true
}
