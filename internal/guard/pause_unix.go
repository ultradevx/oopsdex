//go:build linux || darwin

package guard

import (
	"errors"
	"syscall"
	"time"
)

const pauseWorks = true

// pauseWait is how long the system has to freeze a program, or to wake it.
const pauseWait = time.Second

func (r Running) setPaused(pause bool) error {
	signal := syscall.SIGCONT
	if pause {
		signal = syscall.SIGSTOP // no program can say no to it
	}
	if err := r.signal(signal); errors.Is(err, errGone) {
		return ErrOther
	} else if err != nil {
		return err
	}
	for end := time.Now().Add(pauseWait); ; time.Sleep(10 * time.Millisecond) {
		now, ok := ActivityOf(r.PID)
		switch {
		case !ok:
			return ErrOther
		case now.Paused == pause:
			return nil
		case time.Now().After(end):
			return ErrStuck
		}
	}
}

// errGone means that the program ended in this moment.
var errGone = errors.New("it ended")

// stopSignals are what ends a program. A paused one only hears the question when it goes on, so it gets both, like in a shell.
func (r Running) stopSignals(force bool) []syscall.Signal {
	if force {
		return []syscall.Signal{syscall.SIGKILL}
	}
	if now, _ := ActivityOf(r.PID); now.Paused {
		return []syscall.Signal{syscall.SIGTERM, syscall.SIGCONT}
	}
	return []syscall.Signal{syscall.SIGTERM}
}
