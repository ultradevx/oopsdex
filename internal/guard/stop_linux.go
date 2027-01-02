package guard

import (
	"bytes"
	"errors"
	"os"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
)

// runningOf describes a running program. mine is false if it belongs to another user, or if Oopsdex runs as the
// administrator: then everything would be its own.
func runningOf(pid int) (r Running, mine bool) {
	info, err := os.Stat(procFile(pid, ""))
	if err != nil {
		return r, false
	}
	about, ok := info.Sys().(*syscall.Stat_t)
	stat, err := os.ReadFile(procFile(pid, "stat"))
	if !ok || err != nil {
		return r, false
	}
	mounts, _ := os.ReadFile("/proc/self/mounts")
	r = Running{PID: pid, Program: programFile(pid, mounts), Started: startedIn(stat)}
	return r, int(about.Uid) == os.Getuid() && os.Getuid() != 0 && r.Started != 0
}

func startedOf(pid int) (started uint64, mine bool) {
	r, mine := runningOf(pid)
	return r.Started, mine
}

// startedIn reads the 22nd part of /proc/<number>/stat. The second one is the name, and can have spaces and brackets. A
// program that ended, and that only its parent still has to notice, counts as gone.
func startedIn(stat []byte) uint64 {
	ok, f := partsOf(stat)
	if !ok || f[0][0] == 'Z' || f[0][0] == 'X' {
		return 0
	}
	n, _ := strconv.ParseUint(string(f[19]), 10, 64)
	return n
}

// partsOf gives the parts behind the name: first the state, and then the number of the parent.
func partsOf(stat []byte) (ok bool, f [][]byte) {
	end := bytes.LastIndexByte(stat, ')')
	if end < 0 {
		return false, nil
	}
	f = bytes.Fields(stat[end+1:])
	return len(f) >= 20, f
}

// signal sends signals to exactly this program.
func (r Running) signal(signals ...syscall.Signal) error {
	// It stays the same program from here on, also if it ends and another one gets its number.
	p, err := os.FindProcess(r.PID)
	if err != nil {
		return ErrOther
	}
	defer p.Release()
	if now, mine := runningOf(r.PID); !mine || now != r {
		return ErrOther
	}
	for _, signal := range signals {
		if err := p.Signal(signal); errors.Is(err, os.ErrProcessDone) {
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
	return r.waitForEnd()
}

func (r Running) waitForEnd() error {
	for end := time.Now().Add(stopWait); ; time.Sleep(50 * time.Millisecond) {
		if now, _ := runningOf(r.PID); now.Started != r.Started {
			return nil
		}
		if time.Now().After(end) {
			return ErrStuck
		}
	}
}

// ActivityOf reads what a program does, and since when.
func ActivityOf(pid int) (a Activity, ok bool) {
	stat, err := os.ReadFile(procFile(pid, "stat"))
	if err != nil {
		return a, false
	}
	_, f := partsOf(stat)
	started := startedIn(stat)
	if started == 0 {
		return a, false
	}
	if boot := bootTime(); !boot.IsZero() {
		a.Since = startTime(boot, started)
	}
	a.Paused = f[0][0] == 'T'
	return a, true
}

// startTime is when a program started, or zero if the number can't be right. Linux counts 100 in a second, for every program
// that reads /proc.
func startTime(boot time.Time, started uint64) time.Time {
	const one, most = time.Second / 100, 100 * 60 * 60 * 24 * 365 * 100 // no computer runs for 100 years
	if started > most {
		return time.Time{}
	}
	return boot.Add(time.Duration(started) * one)
}

func parentOf(pid int) int {
	stat, _ := os.ReadFile(procFile(pid, "stat"))
	ok, f := partsOf(stat)
	if !ok {
		return 0
	}
	parent, _ := strconv.Atoi(string(f[1]))
	return parent
}

// bootTime is when this computer started.
var bootTime = sync.OnceValue(func() time.Time {
	data, _ := os.ReadFile("/proc/stat")
	for line := range strings.Lines(string(data)) {
		if seconds, ok := strings.CutPrefix(line, "btime "); ok {
			if n, err := strconv.ParseInt(strings.TrimSpace(seconds), 10, 64); err == nil {
				return time.Unix(n, 0)
			}
		}
	}
	return time.Time{}
})
