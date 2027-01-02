package guard

import (
	"bytes"
	"errors"
	"os"
	"strconv"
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
	end := bytes.LastIndexByte(stat, ')')
	if end < 0 {
		return 0
	}
	f := bytes.Fields(stat[end+1:])
	if len(f) < 20 || f[0][0] == 'Z' || f[0][0] == 'X' {
		return 0
	}
	n, _ := strconv.ParseUint(string(f[19]), 10, 64)
	return n
}

func (r Running) stop(force bool) error {
	// It stays the same program from here on, also if it ends and another one gets its number.
	p, err := os.FindProcess(r.PID)
	if err != nil {
		return ErrOther
	}
	defer p.Release()
	if now, mine := runningOf(r.PID); !mine || now != r {
		return ErrOther
	}
	signal := syscall.SIGTERM
	if force {
		signal = syscall.SIGKILL
	}
	if err := p.Signal(signal); errors.Is(err, os.ErrProcessDone) {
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
