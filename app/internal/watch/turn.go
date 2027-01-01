package watch

import (
	"errors"
	"slices"
	"strings"

	"github.com/ultradevx/oopsdex/internal/guard"
)

// Who can turn a program off that starts by itself, for the page.
const (
	turnsUser  = "user"  // there is a button for it
	turnsAdmin = "admin" // it is for all users of this computer
)

const startID = "start "

// whoOf asks at the look, and not when the page wants to show it: on Linux, this reads files.
func (w *Watch) whoOf(starts []guard.Start) map[string]guard.TurnsOff {
	out := map[string]guard.TurnsOff{}
	if w.o.Computer.WhoTurnsOff != nil {
		for _, s := range starts {
			out[startKey(s)] = w.o.Computer.WhoTurnsOff(s)
		}
	}
	return out
}

// turns gives the number for the button, and who can use it.
func (w *Watch) turns(s guard.Start) (id int, who string) {
	switch w.turnsOff[startKey(s)] {
	case guard.User:
		return w.idOf(startID + startKey(s)), turnsUser
	case guard.Administrator:
		return 0, turnsAdmin
	}
	return 0, ""
}

// Turn turns a program off that starts by itself, or on again. Its entry stays. This needs a click for exactly this program.
func (w *Watch) Turn(id int, off bool) error {
	w.mu.Lock()
	key := ""
	for k, i := range w.ids {
		if i == id && strings.HasPrefix(k, startID) {
			key = strings.TrimPrefix(k, startID)
		}
	}
	n := slices.IndexFunc(w.starts, func(s guard.Start) bool { return key != "" && startKey(s) == key })
	if n < 0 {
		w.mu.Unlock()
		return errGone
	}
	start := w.starts[n]
	w.mu.Unlock()

	err := w.o.Computer.TurnOff(start, off)
	w.lookNow()
	switch {
	case errors.Is(err, guard.ErrStartChanged):
		return &Problem{Says: "This entry has changed in the meantime, so Oopsdex changed nothing. Look at it again."}
	case err != nil:
		return ProblemOf("Your computer didn't let Oopsdex change this. It is the same as before.", err)
	}
	w.mu.Lock()
	starts := slices.Clone(w.starts) // somebody can read the old list right now
	for i := range starts {
		if startKey(starts[i]) == key {
			starts[i].Off = off
		}
	}
	w.starts = starts
	w.mu.Unlock()
	w.o.Changed()
	return nil
}
