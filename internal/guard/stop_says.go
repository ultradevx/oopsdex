package guard

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"
)

// BackAfter is how long to wait after a stop before Ending.Says. A service or a tool that watches the code starts a program
// again at once.
const BackAfter = 1500 * time.Millisecond

// HeldPort is a port with TCP, or one with UDP.
type HeldPort struct {
	Number int
	UDP    bool
}

func heldOf(l Listener) HeldPort { return HeldPort{int(l.At.Port()), l.UDP} }

// String is like "port 3000", or "UDP port 5353".
func (h HeldPort) String() string {
	if h.UDP {
		return fmt.Sprintf("UDP port %d", h.Number)
	}
	return fmt.Sprintf("port %d", h.Number)
}

// Ending is a program that somebody wants to stop, with what it had before.
type Ending struct {
	running Running
	before  []HeldPort   // the ports that it has
	about   []HeldPort   // the ones that the answer is about
	twins   map[int]bool // other copies of the program that have one of these ports too. With UDP, many can share a port
}

// BeforeStop looks at the programs that wait right now.
func BeforeStop(r Running, list []Listener) Ending {
	e := Ending{running: r, twins: map[int]bool{}}
	for _, l := range list {
		if h := heldOf(l); l.PID == r.PID && !slices.Contains(e.before, h) {
			e.before = append(e.before, h)
		}
	}
	for _, l := range list {
		if l.PID != r.PID && l.Program == r.Program && slices.Contains(e.before, heldOf(l)) {
			e.twins[l.PID] = true
		}
	}
	// The answer is about its ports with TCP. Only a program without them gets one about its UDP ports.
	e.about = slices.DeleteFunc(slices.Clone(e.before), func(h HeldPort) bool { return h.UDP })
	if len(e.about) == 0 {
		e.about = e.before
	}
	return e
}

// Ports are all that the program has.
func (e Ending) Ports() []HeldPort { return e.before }

// Says tells what came of it, after BackAfter. done is false if the program is there again.
func (e Ending) Says(name string, list []Listener) (says string, done bool) {
	back, taken := false, HeldPort{}
	for _, l := range list {
		h := heldOf(l)
		back = back || slices.Contains(e.before, h) && l.Program == e.running.Program && !e.twins[l.PID]
		if slices.Contains(e.about, h) {
			taken = h
		}
	}
	says = name + " is stopped."
	switch {
	case back:
		return name + " ended, but it is there again. Something starts it each time, like a service or a tool that watches your code. Stop that one instead.", false
	case taken != HeldPort{}:
		says += " Another program still waits at " + taken.String() + "."
	case len(e.about) == 1:
		port := e.about[0].String()
		says += " " + strings.ToUpper(port[:1]) + port[1:] + " is free now."
	case len(e.about) > 1:
		says += " Its ports are free now."
	}
	return says, true
}

// StopProblem says why a program didn't end. It is "" for an error of the system, which each place explains in its own way.
func StopProblem(name string, err error) string {
	switch {
	case errors.Is(err, ErrOther):
		return name + " isn't running any more, so Oopsdex stopped nothing."
	case errors.Is(err, ErrStuck):
		return name + " got the question to end, but it is still running. Maybe it is still saving something, or it waits for you. Look again in a moment. If it doesn't end, you can stop it by force."
	}
	return ""
}

// PauseProblem is the same for Pause and Resume.
func PauseProblem(name string, err error) string {
	switch {
	case errors.Is(err, ErrOther):
		return name + " isn't running any more, so Oopsdex changed nothing."
	case errors.Is(err, ErrHoldsUs):
		return "Oopsdex runs in " + name + ". If it freezes, you can't wake it again from here, so Oopsdex left it alone."
	case errors.Is(err, ErrStuck):
		return name + " didn't stay like that. Something changed it back at once, like the program that started it."
	case errors.Is(err, ErrNoPause):
		return "Oopsdex can't pause programs on this system."
	}
	return ""
}
