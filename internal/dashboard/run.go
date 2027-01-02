package dashboard

import (
	"errors"
	"fmt"
	"io"
	"os"
	"os/signal"
	"runtime/debug"
	"strings"
	"time"

	"github.com/ultradevx/oopsdex/internal/handbook"
	"github.com/ultradevx/oopsdex/internal/project"
	"github.com/ultradevx/oopsdex/internal/requests"
)

const (
	// A terminal sends an arrow as Esc and two more characters. If nothing
	// follows in this time, the user pressed the Esc key.
	escWait = 100 * time.Millisecond

	// Windows has no signal for a new window size, so every system asks again
	// this often, and also for new requests. It takes a few microseconds.
	sizeCheck = 150 * time.Millisecond
)

// Run shows the dashboard until the user quits. It always puts the terminal
// back as it was. With the port of an app, it also shows the requests to it; 0 means
// that there is none.
func Run(in io.Reader, out io.Writer, root string, exclude project.Exclude, appPort int, entries []handbook.Entry, checks []handbook.Check) error {
	signals := outsideSignals() // first, see there
	defer signal.Stop(signals)

	t, err := openTerminal(in, out)
	if err != nil {
		return err
	}
	t.help = newHelper()
	var app *requests.Recorder
	if appPort != 0 {
		if app, err = requests.Start(appPort); err != nil {
			t.restore()
			return err
		}
		defer app.Close()
	}
	return t.run(func() Data { return Read(root, exclude, entries, checks) }, app, signals, useColor())
}

// happened is what came of opening a file or copying a text.
type happened struct {
	says string
	ask  string // for the terminal, see askToCopy
}

// take gives the screen what the user pressed or typed. In one piece there can be a "/", and the search after it.
func (s *Screen) take(keys *typing, input []byte) []Action {
	var out []Action
	press := func(key Key) {
		if a := s.Press(key); a != Nothing {
			out = append(out, a)
		}
	}
	if !s.Typing() {
		keys.pending = append(keys.pending, input...)
		input = nil
	}
	for {
		if !s.Typing() {
			key, ok := keys.one()
			if !ok {
				return out
			}
			press(key)
			continue
		}
		strokes := keys.read(input)
		input = nil
		for _, st := range strokes {
			switch {
			case st.key != KeyNone:
				press(st.key)
			case s.Typing():
				s.Type(st.text)
			default: // these came after the search
				for _, r := range st.text {
					press(plainKeys[r])
				}
			}
		}
		if s.Typing() || len(strokes) == 0 {
			return out
		}
	}
}

// result is what a reading of the project ends with.
type result struct {
	data  Data
	crash string
}

// readInBackground keeps the keys working while a large project is read. A
// panic there would end the program without restoring the terminal, so it is
// caught and passed on.
func readInBackground(read func() Data) <-chan result {
	done := make(chan result, 1)
	go func() {
		defer func() {
			if p := recover(); p != nil {
				done <- result{crash: fmt.Sprintf("%v\n\n%s", p, debug.Stack())}
			}
		}()
		done <- result{data: read()}
	}()
	return done
}

func (t *terminal) run(read func() Data, app *requests.Recorder, signals <-chan os.Signal, color bool) error {
	columns, rows := t.size()
	return t.show(NewScreen(columns, rows, color), read, app, signals)
}

// show draws a screen and gives it the keys, until the user quits. Without read, the screen has everything already.
func (t *terminal) show(screen *Screen, read func() Data, app *requests.Recorder, signals <-chan os.Signal) error {
	// Runs after an error and a panic too. A panic is printed after that, when
	// the normal screen is back.
	defer func() {
		io.WriteString(t.screen, leaveScreen)
		t.restore()
	}()
	if _, err := io.WriteString(t.screen, enterScreen); err != nil {
		return err
	}

	keyboard := listen(t.keys)
	defer keyboard.stop()
	keyboard.next()

	columns, rows, color := screen.columns, screen.rows, screen.color
	screen.editor, screen.copies = t.help.editor, t.help.copy != nil
	version := 0
	if app != nil {
		screen.ShowRequests(requestsTab(app))
		screen.Press(KeyThirdTab)
	}
	var project <-chan result
	if read != nil {
		project = readInBackground(read)
	}
	sizes := time.NewTicker(sizeCheck)
	defer sizes.Stop()
	escTimer := time.NewTimer(escWait)
	defer escTimer.Stop()

	var fresh <-chan liveRead // one look at a live list
	var looked time.Time
	again := false // something changed since this look began
	ended := make(chan liveDone, 1)
	actsOn := ""
	lookAgain := func() {
		if screen.live != nil && fresh == nil {
			fresh, again = screen.live.read(), false
		}
	}
	lookAgain()

	var keys typing
	done := make(chan happened, 8)
	drawn := ""
	for {
		if now := encode(screen.Draw(), color); now != drawn {
			if _, err := io.WriteString(t.screen, now); err != nil {
				return fmt.Errorf("can't draw this screen: %w", err)
			}
			drawn = now
		}

		typed := false
		var actions []Action
		select {
		case r := <-keyboard.reads:
			if errors.Is(r.err, io.EOF) {
				return nil // the window was closed
			}
			if r.err != nil {
				return fmt.Errorf("can't read the keyboard: %w", r.err)
			}
			typed = true
			actions = screen.take(&keys, r.bytes)
			if keys.waiting() {
				escTimer.Reset(escWait)
			}
		case <-escTimer.C:
			for _, key := range keys.giveUp() {
				actions = append(actions, screen.Press(key))
			}
		case <-sizes.C:
			if c, r := t.size(); c != columns || r != rows {
				columns, rows = c, r
				screen.Resize(columns, rows)
				// The terminal moved the old rows around, so start from scratch.
				if _, err := io.WriteString(t.screen, "\x1b[0m\x1b[2J"); err != nil {
					return fmt.Errorf("can't draw this screen: %w", err)
				}
				drawn = ""
			}
			if screen.live != nil && (again || time.Since(looked) > screen.live.Every) {
				lookAgain()
			}
			if app != nil && app.Version() != version {
				version = app.Version()
				screen.ShowRequests(requestsTab(app))
			}
		case r := <-project:
			if r.crash != "" {
				panic(r.crash)
			}
			screen.Show(r.data)
		case r := <-fresh:
			if r.crash != "" {
				panic(r.crash)
			}
			fresh, looked = nil, time.Now()
			screen.showList(r.list)
		case r := <-ended:
			if r.crash != "" {
				panic(r.crash)
			}
			if r.Copy != "" {
				what := r.Says
				r.Says = ""
				go func() {
					says, ask := t.help.copyText(what, r.Copy)
					done <- happened{says, ask}
				}()
			}
			screen.finished(r.LiveResult, actsOn)
			again = true
		case h := <-done:
			screen.Say(h.says)
			if _, err := io.WriteString(t.screen, h.ask); err != nil {
				return fmt.Errorf("can't draw this screen: %w", err)
			}
		case sig := <-signals:
			if sig == os.Interrupt {
				return nil
			}
			return fmt.Errorf("this screen was stopped from outside (%v)", sig)
		}

		for _, action := range actions {
			it, _ := screen.chosen()
			switch action {
			case Quit:
				return nil
			case Act:
				actsOn = it.id
				screen.live.pending.start(ended)
			case Again:
				again = true
			case Reload:
				project = readInBackground(read)
			case OpenFile:
				root, at := screen.data.root, it.at
				screen.Say("Opening " + at.file + " in " + t.help.editor + "…")
				go func() {
					if says := t.help.openFile(root, at); says != "" {
						done <- happened{says: says}
					}
				}()
			case CopyFix:
				go func() {
					says, ask := t.help.copyText("fix", strings.TrimSpace(it.fix)+"\n")
					done <- happened{says, ask}
				}()
			}
		}
		if typed {
			keyboard.next()
		}
	}
}
