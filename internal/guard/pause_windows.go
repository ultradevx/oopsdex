package guard

import (
	"time"

	"golang.org/x/sys/windows"
)

const pauseWorks = false

func (r Running) setPaused(bool) error { return ErrNoPause }

func parentOf(int) int { return 0 }

// ActivityOf says since when a program runs. Windows only says it for the programs of the same user, mostly.
func ActivityOf(pid int) (a Activity, ok bool) {
	p, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, uint32(pid))
	if err != nil {
		return a, false
	}
	defer windows.CloseHandle(p)
	var started, ended, kernel, user windows.Filetime
	if err := windows.GetProcessTimes(p, &started, &ended, &kernel, &user); err != nil {
		return a, false
	}
	return Activity{Since: time.Unix(0, started.Nanoseconds())}, true
}
