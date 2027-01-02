// Package secrets is the page Hide secrets. It takes passwords, keys and personal data out of a log, like "oopsdex redact" in
// the terminal. The log itself never changes, and all of it stays on this computer, only in the memory.
package secrets

import (
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/ultradevx/oopsdex/app/internal/clean"
	"github.com/ultradevx/oopsdex/app/internal/watch"
	"github.com/ultradevx/oopsdex/internal/guard"
	"github.com/ultradevx/oopsdex/internal/handbook"
	"github.com/ultradevx/oopsdex/internal/redact"
)

// Options is what a Hider needs.
type Options struct {
	Checks  []handbook.Check // they know what a secret looks like
	Clean   *clean.Cleaner
	Changed func() // the page shows something old now
}

// Hider works on one text after the other. Its methods can be called at the same time.
type Hider struct {
	o Options

	mu   sync.Mutex
	stop context.CancelFunc // of the log that it reads now, or nil
	run  int                // the number of the last text
	last View
	text string // all of the result
}

// New makes a Hider.
func New(o Options) *Hider { return &Hider{o: o, last: View{State: StateReady}} }

// View is what the page shows, as JSON.
type View struct {
	State string `json:"state"`
	Title string `json:"title"`
	Says  string `json:"says"` // what is hidden, and that somebody must still look
	Text  string `json:"text"` // the start of the result
	More  bool   `json:"more"` // Text isn't all of it. Copy and Save have all
}

// The states of the page.
const (
	StateReady   = "ready"
	StateRunning = "running"
	StateDone    = "done"
)

// mostShown is how much of the result the page gets.
const mostShown = 100_000

// mostLog is how large a log can be. To hide the secrets of 1 MB takes up to a second. Tests have a smaller one.
var mostLog = 20 << 20

// Keep says what stays although it is personal. Passwords and keys never stay.
type Keep = redact.Keep

// Hide works on a text that somebody pasted.
func (h *Hider) Hide(text string, keep Keep) (View, error) {
	if strings.TrimSpace(text) == "" {
		return View{}, &watch.Problem{Says: "Paste a text first."}
	}
	out, says, err := h.hide(strings.NewReader(text), keep)
	if err != nil {
		return View{}, watch.ProblemOf("Oopsdex couldn't read this text.", err)
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	h.newRun(nil)
	h.done(out, says, "This text is ready")
	return h.last, nil
}

func (h *Hider) hide(in io.Reader, keep Keep) (out, says string, err error) {
	r := redact.New(h.o.Checks) // a new one for each text: it remembers names, and that a private key began
	r.Keep = keep
	var b limited
	err = redact.Copy(in, &b, r)
	return b.String(), r.Summary(), err
}

var errLarge = errors.New("it is packed, and too large without that. Take “oopsdex redact” in the terminal")

// limited keeps at most three times as much as the largest log. A packed one can be much larger than its file.
type limited struct{ bytes.Buffer }

func (l *limited) Write(b []byte) (int, error) {
	if l.Len()+len(b) > 3*mostLog {
		return 0, errLarge
	}
	return l.Buffer.Write(b)
}

// newRun ends the log that it reads now. The caller holds mu.
func (h *Hider) newRun(stop context.CancelFunc) int {
	if h.stop != nil {
		h.stop()
	}
	h.stop = stop
	h.run++
	return h.run
}

// done keeps a result. The caller holds mu.
func (h *Hider) done(text, says, title string) {
	h.text = text
	h.last = View{State: StateDone, Title: title, Says: says, Text: text}
	if len(text) > mostShown {
		cut := strings.LastIndexByte(text[:mostShown], '\n')
		if cut < 0 {
			cut = mostShown
		}
		h.last.Text, h.last.More = strings.ToValidUTF8(text[:cut], ""), true
	}
}

// Read works on a log. It comes from the window of the system, and never from the page. It doesn't wait.
func (h *Hider) Read(file string, keep Keep) error {
	if !guard.OnThisComputer(file) {
		return &watch.Problem{Says: "Oopsdex can only read a normal file on this computer."}
	}
	f, err := os.Open(file)
	if err != nil {
		return watch.ProblemOf("Oopsdex couldn't read this log.", err)
	}
	if info, err := f.Stat(); err != nil || info.Size() > int64(mostLog) {
		f.Close()
		return &watch.Problem{Says: "This log is too large for the app. For such a file, take “oopsdex redact” in the terminal."}
	}
	ctx, stop := context.WithCancel(context.Background())
	name := h.o.Clean.Name(filepath.Base(file))
	h.mu.Lock()
	run := h.newRun(stop)
	h.text, h.last = "", View{State: StateRunning, Title: "Reading " + name}
	h.mu.Unlock()
	h.o.Changed()
	go func() {
		defer stop()
		defer f.Close()
		out, says, err := h.hide(&untilStopped{ctx: ctx, r: f}, keep)
		h.mu.Lock()
		if h.run == run {
			h.stop = nil
			switch {
			case errors.Is(err, context.Canceled):
				h.last = View{State: StateDone, Title: "Stopped", Says: "There is no result of " + name + "."}
			case err != nil: // half of a log could look like all of it
				h.last = View{State: StateDone, Title: "Oopsdex couldn't read " + name, Says: h.o.Clean.Text(clean.Sentence(err.Error()))}
			default:
				h.done(out, says, name+" is ready")
			}
		}
		h.mu.Unlock()
		h.o.Changed()
	}()
	return nil
}

// Stop ends the log that it reads now.
func (h *Hider) Stop() {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.stop != nil {
		h.stop()
	}
}

// Forget takes the result out of the memory.
func (h *Hider) Forget() {
	h.mu.Lock()
	h.newRun(nil)
	h.text, h.last = "", View{State: StateReady}
	h.mu.Unlock()
	h.o.Changed()
}

// View gives the last result.
func (h *Hider) View() View {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.last
}

// Text gives all of the last result, to copy or to save it.
func (h *Hider) Text() (string, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.text == "" {
		return "", &watch.Problem{Says: "There is no result to take."}
	}
	return h.text, nil
}

// untilStopped ends a log when nobody waits for it any more.
type untilStopped struct {
	ctx context.Context
	r   io.Reader
}

func (u *untilStopped) Read(b []byte) (int, error) {
	if err := u.ctx.Err(); err != nil {
		return 0, err
	}
	return u.r.Read(b)
}
