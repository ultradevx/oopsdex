package watch

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/ultradevx/oopsdex/internal/guard"
)

// portStops remembers which running program the page means with a number. A number is never used again, so an old page can't
// stop another program.
type portStops struct {
	sync.Mutex
	next  int
	known map[guard.Running]int
	stuck map[guard.Running]bool // they got the question to end, and are still running
	said  string
	until time.Time // said is old then
}

const saidFor = 30 * time.Second

// backAfter is how long Oopsdex waits before it looks whether a program is back. A service or a tool that watches the code
// starts it again at once.
var backAfter = 1500 * time.Millisecond

func (p *portStops) saidNow(now time.Time) string {
	p.Lock()
	defer p.Unlock()
	if now.After(p.until) {
		p.said = ""
	}
	return p.said
}

// stopsOf says for the page who can stop the program of a port.
func (w *Watch) stopsOf(p *Port, l guard.Listener) {
	if w.o.Computer.WhoStops == nil {
		return
	}
	who, running := w.o.Computer.WhoStops(l)
	switch who {
	case guard.StopsDocker:
		p.Stops = "docker"
	case guard.StopsWSL:
		p.Stops = "wsl"
	case guard.StopsUser:
		w.ports.Lock()
		defer w.ports.Unlock()
		if w.ports.known == nil {
			w.ports.known, w.ports.stuck = map[guard.Running]int{}, map[guard.Running]bool{}
		}
		if w.ports.known[running] == 0 {
			w.ports.next++
			w.ports.known[running] = w.ports.next
		}
		p.Stops, p.Stop, p.Stuck = "user", w.ports.known[running], w.ports.stuck[running]
	}
}

// StopProgram ends the program that waits at a port, after somebody said twice that they want it: with a click on the button,
// and with the answer to the question.
func (w *Watch) StopProgram(id int, force, sure bool) error {
	if !sure {
		return &Problem{Says: "Oopsdex needs a clear yes for this."}
	}
	w.ports.Lock()
	var running guard.Running
	for r, n := range w.ports.known {
		if n == id && id != 0 {
			running = r
		}
	}
	stuck := w.ports.stuck[running]
	w.ports.Unlock()
	if running == (guard.Running{}) {
		return errGone
	}
	name := w.clean(strings.TrimLeft(running.Program[len(folderOf(running.Program)):], `/\`), maxName)
	var before []int // the ports that it has
	list, _ := w.o.Computer.Listeners()
	for _, l := range list {
		if port := int(l.At.Port()); l.PID == running.PID && !slices.Contains(before, port) {
			before = append(before, port)
		}
	}

	err := w.o.Computer.Stop(running, force && stuck) // never by force without asking the program first
	switch {
	case errors.Is(err, guard.ErrOther):
		return &Problem{Says: name + " isn't running any more, so Oopsdex stopped nothing."}
	case errors.Is(err, guard.ErrStuck):
		w.ports.Lock()
		w.ports.stuck[running] = true
		w.ports.Unlock()
		return &Problem{Says: name + " got the question to end, but it is still running. Maybe it is still saving something, or it waits for you. Look again in a moment. If it doesn't end, you can stop it by force."}
	case err != nil:
		return ProblemOf("Your computer didn't let Oopsdex stop "+name+". It is still running.", err)
	}

	time.Sleep(backAfter)
	back, taken := false, 0
	list, _ = w.o.Computer.Listeners()
	for _, l := range list {
		if port := int(l.At.Port()); slices.Contains(before, port) {
			back, taken = back || l.Program == running.Program, port
		}
	}
	says := name + " is stopped."
	switch {
	case back:
		says = name + " ended, but it is there again. Something starts it each time, like a service or a tool that watches your code. Stop that one instead."
	case taken != 0:
		says += fmt.Sprintf(" Another program still waits at port %d.", taken)
	case len(before) == 1:
		says += fmt.Sprintf(" Port %d is free now.", before[0])
	case len(before) > 1:
		says += " Its ports are free now."
	}
	w.ports.Lock()
	delete(w.ports.known, running)
	delete(w.ports.stuck, running)
	w.ports.said, w.ports.until = says, w.now().Add(saidFor)
	w.ports.Unlock()
	return nil
}
