package watch

import (
	"errors"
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

var backAfter = guard.BackAfter // for tests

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
		p.Pause = w.o.Computer.Pause != nil && running.MayPause()
	}
}

// StopProgram ends the program that waits at a port, after somebody said twice that they want it: with a click on the button,
// and with the answer to the question.
func (w *Watch) StopProgram(id int, force, sure bool) error {
	if !sure {
		return &Problem{Says: "Oopsdex needs a clear yes for this."}
	}
	running, name, stuck := w.programOf(id)
	if running == (guard.Running{}) {
		return errGone
	}
	list, _ := w.waiting()
	ending := guard.BeforeStop(running, list)
	err := w.o.Computer.Stop(running, force && stuck) // never by force without asking the program first
	if errors.Is(err, guard.ErrStuck) {
		w.ports.Lock()
		w.ports.stuck[running] = true
		w.ports.Unlock()
	}
	if err != nil {
		if says := guard.StopProblem(name, err); says != "" {
			return &Problem{Says: says}
		}
		return ProblemOf("Your computer didn't let Oopsdex stop "+name+". It is still running.", err)
	}

	time.Sleep(backAfter)
	list, _ = w.waiting()
	said, _ := ending.Says(name, list)
	w.ports.Lock()
	delete(w.ports.known, running)
	delete(w.ports.stuck, running)
	w.ports.said, w.ports.until = said, w.now().Add(saidFor)
	w.ports.Unlock()
	return nil
}

// programOf finds the program of a number.
func (w *Watch) programOf(id int) (running guard.Running, name string, stuck bool) {
	w.ports.Lock()
	defer w.ports.Unlock()
	for r, n := range w.ports.known {
		if n == id && id != 0 {
			running = r
		}
	}
	return running, w.clean(strings.TrimLeft(running.Program[len(folderOf(running.Program)):], `/\`), maxName), w.ports.stuck[running]
}

// PauseProgram freezes a program that waits at a port, or lets it go on.
func (w *Watch) PauseProgram(id int, pause, sure bool) error {
	if !sure {
		return &Problem{Says: "Oopsdex needs a clear yes for this."}
	}
	running, name, _ := w.programOf(id)
	if running == (guard.Running{}) || w.o.Computer.Pause == nil || w.o.Computer.Resume == nil {
		return errGone
	}
	change, said := w.o.Computer.Resume, name+" goes on."
	if pause {
		change, said = w.o.Computer.Pause, name+" is paused. Choose it in the list and click on “Go on” to wake it."
	}
	if err := change(running); err != nil {
		if says := guard.PauseProblem(name, err); says != "" {
			return &Problem{Says: says}
		}
		return ProblemOf("Your computer didn't let Oopsdex change "+name+".", err)
	}
	w.ports.Lock()
	w.ports.said, w.ports.until = said, w.now().Add(saidFor)
	w.ports.Unlock()
	return nil
}
