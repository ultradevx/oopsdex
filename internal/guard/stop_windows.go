package guard

import (
	"golang.org/x/sys/windows"
)

// runningOf describes a running program. mine is false if it belongs to another user.
func runningOf(pid int) (r Running, mine bool) {
	p, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, uint32(pid))
	if err != nil {
		return r, false
	}
	defer windows.CloseHandle(p)
	return runningIn(p, pid)
}

func startedOf(pid int) (started uint64, mine bool) {
	r, mine := runningOf(pid)
	return r.Started, mine
}

// runningIn is for a program that is open already, so its number can't go to another one.
func runningIn(p windows.Handle, pid int) (r Running, mine bool) {
	var started, ended, kernel, user windows.Filetime
	if err := windows.GetProcessTimes(p, &started, &ended, &kernel, &user); err != nil {
		return r, false
	}
	name := make([]uint16, windows.MAX_LONG_PATH)
	size := uint32(len(name))
	if err := windows.QueryFullProcessImageName(p, 0, &name[0], &size); err != nil {
		return r, false
	}
	r = Running{PID: pid, Program: windows.UTF16ToString(name[:size]), Started: uint64(started.HighDateTime)<<32 | uint64(started.LowDateTime)}
	var token windows.Token
	if err := windows.OpenProcessToken(p, windows.TOKEN_QUERY, &token); err != nil {
		return r, false
	}
	defer token.Close()
	whose, err := token.GetTokenUser()
	own, err2 := windows.GetCurrentProcessToken().GetTokenUser()
	return r, err == nil && err2 == nil && whose.User.Sid.Equals(own.User.Sid)
}

func (r Running) stop(bool) error {
	p, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION|windows.PROCESS_TERMINATE|windows.SYNCHRONIZE, false, uint32(r.PID))
	if err == windows.ERROR_INVALID_PARAMETER { // there is no such number
		return ErrOther
	} else if err != nil {
		return err
	}
	defer windows.CloseHandle(p)
	if now, mine := runningIn(p, r.PID); !mine || now != r {
		return ErrOther
	}
	if gone, _ := windows.WaitForSingleObject(p, 0); gone == windows.WAIT_OBJECT_0 {
		return nil
	}
	if err := windows.TerminateProcess(p, 1); err != nil {
		return err
	}
	if gone, err := windows.WaitForSingleObject(p, uint32(stopWait.Milliseconds())); err != nil {
		return err
	} else if gone != windows.WAIT_OBJECT_0 {
		return ErrStuck
	}
	return nil
}
