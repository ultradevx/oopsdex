package guard

import (
	"errors"
	"os"
	"time"
)

// Activity is what a program does right now.
type Activity struct {
	Since  time.Time // when it started. Zero if the system doesn't say it
	Paused bool      // it is frozen, by Oopsdex or by something else. It keeps its ports, but answers nobody
}

// Runs says since when it runs, like "since 14:02, for 3 hours", or "" if nobody knows.
func (a Activity) Runs(now time.Time) string {
	from := a.Since
	if from.IsZero() {
		return ""
	}
	at := from.Format("15:04")
	if from.YearDay() != now.YearDay() || from.Year() != now.Year() {
		at = from.Format("2 January, 15:04")
	}
	d, long := now.Sub(from), "less than a minute"
	switch {
	case d >= 48*time.Hour:
		long = counted(int(d.Hours()/24), "day", "days")
	case d >= time.Hour:
		long = counted(int(d.Hours()), "hour", "hours")
	case d >= time.Minute:
		long = counted(int(d.Minutes()), "minute", "minutes")
	}
	return "since " + at + ", for " + long
}

var (
	// ErrHoldsUs means that Oopsdex runs in this program, like in a terminal. Nobody could go on from there.
	ErrHoldsUs = errors.New("Oopsdex runs in this program")
	// ErrNoPause means that Oopsdex can't pause programs on this system.
	ErrNoPause = errors.New("Oopsdex can't pause programs on this system")
)

// PauseWorks says whether Oopsdex can pause programs here. Windows has no official way: the one that some tools use isn't
// documented, and nobody can see afterwards how often a program was paused.
func PauseWorks() bool { return pauseWorks }

// MayPause says whether somebody can pause a program. WhoStops has to say StopsUser for it. The terminal where Oopsdex runs,
// and everything that this terminal runs in, must stay awake.
func (r Running) MayPause() bool { return pauseWorks && r.Started != 0 && !holdsUs(r.PID) }

// Pause freezes exactly this program. It keeps its ports and its memory, and whoever asks it for something waits until Resume.
// It stays like this after Oopsdex ends.
func (r Running) Pause() error { return r.freeze(true) }

// Resume lets it go on.
func (r Running) Resume() error { return r.freeze(false) }

func (r Running) freeze(pause bool) error {
	switch {
	case !pauseWorks:
		return ErrNoPause
	case r.PID <= 4 || r.PID == os.Getpid() || r.Started == 0:
		return ErrOther
	case pause && holdsUs(r.PID):
		return ErrHoldsUs
	}
	return r.setPaused(pause)
}

// HoldsUs says whether Oopsdex runs in this program, like in a terminal. To stop it ends Oopsdex too.
func (r Running) HoldsUs() bool { return holdsUs(r.PID) }

// holdsUs says whether a program started Oopsdex, or one of the programs in between.
func holdsUs(pid int) bool {
	const most = 100 // nobody has that many, and the numbers can't go in circles forever
	up := os.Getppid()
	for range most {
		if up <= 1 {
			return false
		}
		if up == pid {
			return true
		}
		up = parentOf(up)
	}
	return true // nobody knows
}
