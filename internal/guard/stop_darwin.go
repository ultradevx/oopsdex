package guard

import (
	"errors"
	"os"
	"syscall"
	"time"

	"golang.org/x/sys/unix"
)

// runningOf describes a running program. mine is false if it belongs to another user, or if Oopsdex runs as the
// administrator: then everything would be its own.
func runningOf(pid int) (r Running, mine bool) {
	r, mine = startOf(pid)
	if mine {
		r.Program = programsOf([]int{pid})[pid]
	}
	return r, mine
}

// startedOf doesn't ask for the file, because that takes long.
func startedOf(pid int) (started uint64, mine bool) {
	r, mine := startOf(pid)
	return r.Started, mine
}

func startOf(pid int) (r Running, mine bool) {
	about, err := unix.SysctlKinfoProc("kern.proc.pid", pid)
	const zombie = 5
	if err != nil || int(about.Proc.P_pid) != pid || about.Proc.P_stat == zombie {
		return r, false
	}
	r = Running{PID: pid, Started: uint64(about.Proc.P_starttime.Sec)*1e6 + uint64(about.Proc.P_starttime.Usec)}
	return r, int(about.Eproc.Ucred.Uid) == os.Getuid() && os.Getuid() != 0
}

// signal sends signals to exactly this program.
func (r Running) signal(signals ...syscall.Signal) error {
	if now, mine := runningOf(r.PID); !mine || now != r {
		return ErrOther
	}
	for _, signal := range signals {
		// The question above takes a moment, so this looks once more, right before it.
		if now, mine := startOf(r.PID); !mine || now.Started != r.Started {
			return ErrOther
		}
		if err := syscall.Kill(r.PID, signal); errors.Is(err, syscall.ESRCH) {
			return errGone
		} else if err != nil {
			return err
		}
	}
	return nil
}

func (r Running) stop(force bool) error {
	if err := r.signal(r.stopSignals(force)...); errors.Is(err, errGone) {
		return nil
	} else if err != nil {
		return err
	}
	for end := time.Now().Add(stopWait); ; time.Sleep(50 * time.Millisecond) {
		if now, _ := startOf(r.PID); now.Started != r.Started {
			return nil
		}
		if time.Now().After(end) {
			return ErrStuck
		}
	}
}

// ActivityOf asks what a program does, and since when.
func ActivityOf(pid int) (a Activity, ok bool) {
	about, err := unix.SysctlKinfoProc("kern.proc.pid", pid)
	const stopped, zombie = 4, 5
	if err != nil || int(about.Proc.P_pid) != pid || about.Proc.P_stat == zombie {
		return a, false
	}
	started := about.Proc.P_starttime
	return Activity{Since: time.Unix(started.Sec, int64(started.Usec)*1000), Paused: about.Proc.P_stat == stopped}, true
}

func parentOf(pid int) int {
	about, err := unix.SysctlKinfoProc("kern.proc.pid", pid)
	if err != nil {
		return 0
	}
	return int(about.Eproc.Ppid)
}
